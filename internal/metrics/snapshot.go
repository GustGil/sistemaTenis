package metrics

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	dto "github.com/prometheus/client_model/go"
)

// ObservabilitySnapshot consolida em JSON as métricas Prometheus para exibição no painel /admin.
type ObservabilitySnapshot struct {
	GeneratedAt time.Time        `json:"generated_at"`
	Links       ObservabilityURLs `json:"links"`
	FinOps      FinOpsSnapshot   `json:"finops"`
	RAG         RAGSnapshot      `json:"rag"`
	Scraper     ScraperSnapshot  `json:"scraper"`
	Demand      DemandSnapshot   `json:"demand"`
	SRE         SRESnapshot      `json:"sre"`
	Alerts      []AlertStatus    `json:"alerts"`
}

type ObservabilityURLs struct {
	GrafanaURL    string `json:"grafana_url"`
	PrometheusURL string `json:"prometheus_url"`
}

type FinOpsSnapshot struct {
	TotalCostUSD      float64              `json:"total_cost_usd"`
	TotalCostBRL      float64              `json:"total_cost_brl"`
	USDBRLRate        float64              `json:"usd_brl_rate"`
	DailyBudgetUSD    float64              `json:"daily_budget_usd"`
	CostPerChatUSD    float64              `json:"cost_per_chat_usd"`
	PromptTokens      float64              `json:"prompt_tokens"`
	CompletionTokens  float64              `json:"completion_tokens"`
	ByModel           []ModelUsageSnapshot `json:"by_model"`
}

type ModelUsageSnapshot struct {
	Model            string  `json:"model"`
	PromptTokens     float64 `json:"prompt_tokens"`
	CompletionTokens float64 `json:"completion_tokens"`
	CostUSD          float64 `json:"cost_usd"`
}

type RAGSnapshot struct {
	Stages            []StageLatencySnapshot `json:"stages"`
	AdherenceAvgPct   float64                `json:"adherence_avg_pct"`
	AdherenceSamples  uint64                 `json:"adherence_samples"`
	GuardrailTotal    float64                `json:"guardrail_total"`
	GuardrailByReason map[string]float64     `json:"guardrail_by_reason"`
	FeedbackPositive  float64                `json:"feedback_positive"`
	FeedbackNegative  float64                `json:"feedback_negative"`
	SatisfactionPct   float64                `json:"satisfaction_pct"`
}

type StageLatencySnapshot struct {
	Stage string  `json:"stage"`
	Count uint64  `json:"count"`
	AvgMS float64 `json:"avg_ms"`
	P95MS float64 `json:"p95_ms"`
}

type ScraperSnapshot struct {
	AutoValidated        float64               `json:"auto_validated"`
	HumanVerification    float64               `json:"human_verification"`
	Rejected             float64               `json:"rejected"`
	AutonomyPct          float64               `json:"autonomy_pct"`
	HumanVerificationPct float64               `json:"human_verification_pct"`
	ErrorsTotal          float64               `json:"errors_total"`
	ErrorsBySource       []ScraperErrorBucket  `json:"errors_by_source"`
	BySource             []ScraperSourceBucket `json:"by_source"`
}

type ScraperSourceBucket struct {
	Source            string  `json:"source"`
	AutoValidated     float64 `json:"auto_validated"`
	HumanVerification float64 `json:"human_verification"`
	Rejected          float64 `json:"rejected"`
	AvgDurationMS     float64 `json:"avg_duration_ms"`
}

type ScraperErrorBucket struct {
	Source    string  `json:"source"`
	ErrorType string  `json:"error_type"`
	Count     float64 `json:"count"`
}

type DemandSnapshot struct {
	Modalities []ModalityDemandItem `json:"modalities"`
}

type ModalityDemandItem struct {
	Modality string  `json:"modality"`
	Searches float64 `json:"searches"`
}

type SRESnapshot struct {
	RequestsTotal float64             `json:"requests_total"`
	Errors4xx     float64             `json:"errors_4xx"`
	Errors5xx     float64             `json:"errors_5xx"`
	Error5xxPct   float64             `json:"error_5xx_pct"`
	ChatP95MS     float64             `json:"chat_p95_ms"`
	Goroutines    float64             `json:"goroutines"`
	MemoryRSSMB   float64             `json:"memory_rss_mb"`
	Routes        []RouteStatsSummary `json:"routes"`
}

type RouteStatsSummary struct {
	Route  string  `json:"route"`
	Method string  `json:"method"`
	Count  uint64  `json:"count"`
	AvgMS  float64 `json:"avg_ms"`
	P95MS  float64 `json:"p95_ms"`
}

type AlertStatus struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Severity  string `json:"severity"`
	State     string `json:"state"` // "ok" | "warning" | "critical"
	Summary   string `json:"summary"`
	Threshold string `json:"threshold"`
}

// Snapshot agrega o estado atual do Registry Prometheus para consumo do painel /admin.
func (r *Registry) Snapshot() ObservabilitySnapshot {
	if r == nil {
		r = Default()
	}

	usdBrl := parseEnvFloat("USD_BRL_RATE", 5.80)
	dailyBudget := parseEnvFloat("FINOPS_DAILY_BUDGET_USD", 5.0)
	grafanaURL := strings.TrimSpace(os.Getenv("GRAFANA_PUBLIC_URL"))
	if grafanaURL == "" {
		grafanaURL = "http://localhost:3001"
	}
	promURL := strings.TrimSpace(os.Getenv("PROMETHEUS_PUBLIC_URL"))
	if promURL == "" {
		promURL = "http://localhost:9090"
	}

	snap := ObservabilitySnapshot{
		GeneratedAt: time.Now().UTC(),
		Links: ObservabilityURLs{
			GrafanaURL:    grafanaURL,
			PrometheusURL: promURL,
		},
		FinOps: FinOpsSnapshot{
			USDBRLRate:     usdBrl,
			DailyBudgetUSD: dailyBudget,
			ByModel:        []ModelUsageSnapshot{},
		},
		RAG: RAGSnapshot{
			Stages:            []StageLatencySnapshot{},
			GuardrailByReason: map[string]float64{},
		},
		Scraper: ScraperSnapshot{
			ErrorsBySource: []ScraperErrorBucket{},
			BySource:       []ScraperSourceBucket{},
		},
		Demand: DemandSnapshot{
			Modalities: []ModalityDemandItem{},
		},
		SRE: SRESnapshot{
			Routes: []RouteStatsSummary{},
		},
	}

	families, err := r.prom.Gather()
	if err != nil {
		return snap
	}

	modelMap := map[string]*ModelUsageSnapshot{}
	ensureModel := func(m string) *ModelUsageSnapshot {
		if entry, ok := modelMap[m]; ok {
			return entry
		}
		entry := &ModelUsageSnapshot{Model: m}
		modelMap[m] = entry
		return entry
	}

	sourceMap := map[string]*ScraperSourceBucket{}
	ensureSource := func(src string) *ScraperSourceBucket {
		if entry, ok := sourceMap[src]; ok {
			return entry
		}
		entry := &ScraperSourceBucket{Source: src}
		sourceMap[src] = entry
		return entry
	}

	var chatSuccessCount float64

	for _, mf := range families {
		name := mf.GetName()
		for _, m := range mf.GetMetric() {
			lbls := labelsMap(m.GetLabel())
			switch name {
			case "go_goroutines":
				snap.SRE.Goroutines = m.GetGauge().GetValue()
			case "process_resident_memory_bytes":
				snap.SRE.MemoryRSSMB = m.GetGauge().GetValue() / (1024 * 1024)
			case "trainki_llm_tokens_total":
				val := m.GetCounter().GetValue()
				entry := ensureModel(lbls["model"])
				if lbls["token_type"] == "prompt" {
					entry.PromptTokens += val
					snap.FinOps.PromptTokens += val
				} else if lbls["token_type"] == "completion" {
					entry.CompletionTokens += val
					snap.FinOps.CompletionTokens += val
				}
			case "trainki_llm_estimated_cost_usd_total":
				val := m.GetCounter().GetValue()
				entry := ensureModel(lbls["model"])
				entry.CostUSD += val
				snap.FinOps.TotalCostUSD += val
			case "trainki_rag_stage_duration_seconds":
				h := m.GetHistogram()
				cnt := h.GetSampleCount()
				avgMS := 0.0
				if cnt > 0 {
					avgMS = (h.GetSampleSum() / float64(cnt)) * 1000.0
				}
				snap.RAG.Stages = append(snap.RAG.Stages, StageLatencySnapshot{
					Stage: lbls["stage"],
					Count: cnt,
					AvgMS: avgMS,
					P95MS: histogramQuantile(h, 0.95) * 1000.0,
				})
			case "trainki_rag_adherence_percentage":
				h := m.GetHistogram()
				snap.RAG.AdherenceSamples = h.GetSampleCount()
				if h.GetSampleCount() > 0 {
					snap.RAG.AdherenceAvgPct = h.GetSampleSum() / float64(h.GetSampleCount())
				}
			case "trainki_chat_guardrail_triggers_total":
				val := m.GetCounter().GetValue()
				reason := lbls["reason"]
				snap.RAG.GuardrailTotal += val
				snap.RAG.GuardrailByReason[reason] += val
			case "trainki_chat_feedback_total":
				val := m.GetCounter().GetValue()
				if lbls["feedback"] == "POSITIVE" {
					snap.RAG.FeedbackPositive += val
				} else if lbls["feedback"] == "NEGATIVE" {
					snap.RAG.FeedbackNegative += val
				}
			case "trainki_scraper_items_total":
				val := m.GetCounter().GetValue()
				sb := ensureSource(lbls["source"])
				switch lbls["status"] {
				case "AUTO_VALIDATED":
					snap.Scraper.AutoValidated += val
					sb.AutoValidated += val
				case "HUMAN_VERIFICATION":
					snap.Scraper.HumanVerification += val
					sb.HumanVerification += val
				case "REJECTED":
					snap.Scraper.Rejected += val
					sb.Rejected += val
				}
			case "trainki_scraper_duration_seconds":
				h := m.GetHistogram()
				if h.GetSampleCount() > 0 {
					sb := ensureSource(lbls["source"])
					sb.AvgDurationMS = (h.GetSampleSum() / float64(h.GetSampleCount())) * 1000.0
				}
			case "trainki_scraper_errors_total":
				val := m.GetCounter().GetValue()
				snap.Scraper.ErrorsTotal += val
				snap.Scraper.ErrorsBySource = append(snap.Scraper.ErrorsBySource, ScraperErrorBucket{
					Source:    lbls["source"],
					ErrorType: lbls["error_type"],
					Count:     val,
				})
			case "trainki_modality_searches_total":
				snap.Demand.Modalities = append(snap.Demand.Modalities, ModalityDemandItem{
					Modality: lbls["modality"],
					Searches: m.GetCounter().GetValue(),
				})
			case "trainki_http_requests_total":
				val := m.GetCounter().GetValue()
				snap.SRE.RequestsTotal += val
				code := lbls["status_code"]
				if strings.HasPrefix(code, "4") {
					snap.SRE.Errors4xx += val
				} else if strings.HasPrefix(code, "5") {
					snap.SRE.Errors5xx += val
				}
				if lbls["route"] == "/api/v1/chat/recommendations" && code == "200" {
					chatSuccessCount += val
				}
			case "trainki_http_request_duration_seconds":
				h := m.GetHistogram()
				cnt := h.GetSampleCount()
				avgMS := 0.0
				if cnt > 0 {
					avgMS = (h.GetSampleSum() / float64(cnt)) * 1000.0
				}
				p95MS := histogramQuantile(h, 0.95) * 1000.0
				route := lbls["route"]
				if route == "/api/v1/chat/recommendations" && p95MS > snap.SRE.ChatP95MS {
					snap.SRE.ChatP95MS = p95MS
				}
				snap.SRE.Routes = append(snap.SRE.Routes, RouteStatsSummary{
					Route:  route,
					Method: lbls["method"],
					Count:  cnt,
					AvgMS:  avgMS,
					P95MS:  p95MS,
				})
			}
		}
	}

	snap.FinOps.TotalCostBRL = snap.FinOps.TotalCostUSD * usdBrl
	if chatSuccessCount > 0 {
		snap.FinOps.CostPerChatUSD = snap.FinOps.TotalCostUSD / chatSuccessCount
	}
	for _, entry := range modelMap {
		snap.FinOps.ByModel = append(snap.FinOps.ByModel, *entry)
	}
	sort.Slice(snap.FinOps.ByModel, func(i, j int) bool {
		return snap.FinOps.ByModel[i].CostUSD > snap.FinOps.ByModel[j].CostUSD
	})

	if totalFB := snap.RAG.FeedbackPositive + snap.RAG.FeedbackNegative; totalFB > 0 {
		snap.RAG.SatisfactionPct = (snap.RAG.FeedbackPositive / totalFB) * 100.0
	}

	totalScraper := snap.Scraper.AutoValidated + snap.Scraper.HumanVerification + snap.Scraper.Rejected
	if totalScraper > 0 {
		snap.Scraper.AutonomyPct = (snap.Scraper.AutoValidated / totalScraper) * 100.0
		snap.Scraper.HumanVerificationPct = (snap.Scraper.HumanVerification / totalScraper) * 100.0
	}
	for _, sb := range sourceMap {
		snap.Scraper.BySource = append(snap.Scraper.BySource, *sb)
	}
	sort.Slice(snap.Scraper.BySource, func(i, j int) bool {
		return sbTotal(*&snap.Scraper.BySource[i]) > sbTotal(*&snap.Scraper.BySource[j])
	})
	sort.Slice(snap.Demand.Modalities, func(i, j int) bool {
		return snap.Demand.Modalities[i].Searches > snap.Demand.Modalities[j].Searches
	})
	sort.Slice(snap.SRE.Routes, func(i, j int) bool {
		return snap.SRE.Routes[i].Count > snap.SRE.Routes[j].Count
	})
	if snap.SRE.RequestsTotal > 0 {
		snap.SRE.Error5xxPct = (snap.SRE.Errors5xx / snap.SRE.RequestsTotal) * 100.0
	}

	snap.Alerts = evaluateAlerts(snap)
	return snap
}

func sbTotal(b ScraperSourceBucket) float64 {
	return b.AutoValidated + b.HumanVerification + b.Rejected
}

func evaluateAlerts(snap ObservabilitySnapshot) []AlertStatus {
	scraperState := "ok"
	if snap.Scraper.HumanVerificationPct > 30 {
		scraperState = "critical"
	} else if snap.Scraper.HumanVerificationPct > 15 {
		scraperState = "warning"
	}

	chatLatencyState := "ok"
	if snap.SRE.ChatP95MS > 5000 {
		chatLatencyState = "critical"
	} else if snap.SRE.ChatP95MS > 3000 {
		chatLatencyState = "warning"
	}

	finopsState := "ok"
	if snap.FinOps.TotalCostUSD > snap.FinOps.DailyBudgetUSD {
		finopsState = "critical"
	} else if snap.FinOps.TotalCostUSD > snap.FinOps.DailyBudgetUSD*0.75 {
		finopsState = "warning"
	}

	guardrailState := "ok"
	if snap.RAG.GuardrailTotal >= 20 {
		guardrailState = "warning"
	}

	return []AlertStatus{
		{
			ID:        "scraper_breakage",
			Title:     "Quebra de Scraper",
			Severity:  "critical",
			State:     scraperState,
			Summary:   "Retenção em HUMAN_VERIFICATION: " + strconv.FormatFloat(snap.Scraper.HumanVerificationPct, 'f', 1, 64) + "%",
			Threshold: "< 30%",
		},
		{
			ID:        "chat_latency_p95",
			Title:     "Latência P95 do Chat",
			Severity:  "critical",
			State:     chatLatencyState,
			Summary:   "P95 atual: " + strconv.FormatFloat(snap.SRE.ChatP95MS, 'f', 0, 64) + " ms",
			Threshold: "< 5000 ms",
		},
		{
			ID:        "finops_budget",
			Title:     "Orçamento FinOps",
			Severity:  "warning",
			State:     finopsState,
			Summary:   "Custo acumulado: $" + strconv.FormatFloat(snap.FinOps.TotalCostUSD, 'f', 4, 64) + " USD",
			Threshold: "< $" + strconv.FormatFloat(snap.FinOps.DailyBudgetUSD, 'f', 2, 64) + " USD",
		},
		{
			ID:        "guardrail_triggers",
			Title:     "Bloqueios por Guardrail",
			Severity:  "warning",
			State:     guardrailState,
			Summary:   "Total de bloqueios: " + strconv.FormatFloat(snap.RAG.GuardrailTotal, 'f', 0, 64),
			Threshold: "Estável",
		},
	}
}

func labelsMap(pairs []*dto.LabelPair) map[string]string {
	out := make(map[string]string, len(pairs))
	for _, p := range pairs {
		out[p.GetName()] = p.GetValue()
	}
	return out
}

func histogramQuantile(h *dto.Histogram, q float64) float64 {
	if h == nil || h.GetSampleCount() == 0 {
		return 0
	}
	buckets := h.GetBucket()
	if len(buckets) == 0 {
		return 0
	}
	target := q * float64(h.GetSampleCount())
	var prevCount uint64
	var prevBound float64
	for _, b := range buckets {
		cnt := b.GetCumulativeCount()
		bound := b.GetUpperBound()
		if float64(cnt) >= target {
			if bound > 1e9 {
				return prevBound
			}
			span := float64(cnt - prevCount)
			if span <= 0 {
				return bound
			}
			frac := (target - float64(prevCount)) / span
			return prevBound + frac*(bound-prevBound)
		}
		prevCount = cnt
		prevBound = bound
	}
	return prevBound
}

func parseEnvFloat(key string, fallback float64) float64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}
