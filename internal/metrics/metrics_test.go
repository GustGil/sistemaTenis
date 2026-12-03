package metrics

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestEstimateLLMCostUSD(t *testing.T) {
	cost := EstimateLLMCostUSD("gemini-2.5-flash", 1_000_000, 1_000_000)
	if math.Abs(cost-0.75) > 1e-9 {
		t.Fatalf("expected 0.75 USD for 1M/1M gemini-2.5-flash, got %v", cost)
	}

	unknownCost := EstimateLLMCostUSD("custom-model-v9", 500_000, 0)
	if math.Abs(unknownCost-0.075) > 1e-9 {
		t.Fatalf("expected fallback 0.075 USD, got %v", unknownCost)
	}

	if EstimateLLMCostUSD("gemini-2.5-flash", 0, 0) != 0 {
		t.Fatal("expected 0 cost when tokens are zero")
	}
}

func TestNormalizeSourceDomain(t *testing.T) {
	cases := map[string]string{
		"https://www.RunRepeat.com/nike-pegasus-41?utm=1": "runrepeat.com",
		"http://weartesters.com/review/shoe":              "weartesters.com",
		"nike.com.br/tenis":                               "nike.com.br",
		"":                                                "unknown",
		"   ":                                             "unknown",
	}
	for raw, want := range cases {
		if got := NormalizeSourceDomain(raw); got != want {
			t.Errorf("NormalizeSourceDomain(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestBasicAuthMetricsHandler_FailClosedAndSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	reg := NewRegistry()
	reg.IncModalitySearch("road_running")
	reg.RecordLLMUsage("gemini-2.5-flash", 1000, 500)
	reg.ObserveRAGStage("vector_search", 45*time.Millisecond)
	reg.ObserveAdherence(91)
	reg.IncGuardrailTrigger("below_threshold")
	reg.IncChatFeedback("POSITIVE")
	reg.IncScraperItem("AUTO_VALIDATED", "https://www.runrepeat.com/pegasus")

	r := gin.New()
	r.Use(HTTPMiddleware(reg))
	r.GET("/metrics", BasicAuthMetricsHandler(reg))
	r.GET("/api/v1/sneakers/:id", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Trigger routed HTTP metric with dynamic ID to verify template normalization.
	apiRec := httptest.NewRecorder()
	r.ServeHTTP(apiRec, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers/abc123", nil))
	if apiRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on api route, got %d", apiRec.Code)
	}

	// 1. Unset env vars -> 401 fail-closed
	t.Setenv("METRICS_BASIC_AUTH_USER", "")
	t.Setenv("METRICS_BASIC_AUTH_PASS", "")
	recUnset := httptest.NewRecorder()
	reqUnset := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	reqUnset.SetBasicAuth("prometheus", "secret")
	r.ServeHTTP(recUnset, reqUnset)
	if recUnset.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when env vars unset, got %d", recUnset.Code)
	}

	// 2. Wrong credentials -> 401
	t.Setenv("METRICS_BASIC_AUTH_USER", "prometheus")
	t.Setenv("METRICS_BASIC_AUTH_PASS", "super-secret")
	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	reqBad.SetBasicAuth("prometheus", "wrong")
	r.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", recBad.Code)
	}

	// 3. Valid credentials -> 200 with trainki_* and go_* metrics and template route
	recOK := httptest.NewRecorder()
	reqOK := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	reqOK.SetBasicAuth("prometheus", "super-secret")
	r.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid basic auth, got %d", recOK.Code)
	}

	body := recOK.Body.String()
	expectedSnippets := []string{
		`go_goroutines`,
		`trainki_http_requests_total{method="GET",route="/api/v1/sneakers/:id",status_code="200"}`,
		`trainki_modality_searches_total{modality="road_running"}`,
		`trainki_llm_tokens_total{model="gemini-2.5-flash",token_type="prompt"}`,
		`trainki_llm_estimated_cost_usd_total{model="gemini-2.5-flash"}`,
		`trainki_rag_stage_duration_seconds_count{stage="vector_search"}`,
		`trainki_rag_adherence_percentage_count`,
		`trainki_chat_guardrail_triggers_total{reason="below_threshold"}`,
		`trainki_chat_feedback_total{feedback="POSITIVE"}`,
		`trainki_scraper_items_total{source="runrepeat.com",status="AUTO_VALIDATED"}`,
	}
	for _, want := range expectedSnippets {
		if !strings.Contains(body, want) {
			t.Errorf("expected /metrics output to contain %q", want)
		}
	}
	if strings.Contains(body, "/api/v1/sneakers/abc123") {
		t.Fatal("route label must use template /api/v1/sneakers/:id, not raw path with ID")
	}

	snap := reg.Snapshot()
	if snap.FinOps.TotalCostUSD <= 0 || snap.FinOps.TotalCostBRL <= 0 {
		t.Fatalf("expected positive FinOps costs in snapshot, got %+v", snap.FinOps)
	}
	if snap.RAG.SatisfactionPct != 100 || snap.RAG.AdherenceAvgPct != 91 {
		t.Fatalf("expected RAG satisfaction=100 adherence=91, got %+v", snap.RAG)
	}
	if snap.Scraper.AutonomyPct != 100 || len(snap.Alerts) != 4 {
		t.Fatalf("expected autonomy=100 and 4 alerts, got autonomy=%v alerts=%d", snap.Scraper.AutonomyPct, len(snap.Alerts))
	}
}
