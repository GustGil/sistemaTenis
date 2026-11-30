package llm

import (
	"context"
	"math"
	"sistemaTenis/internal/models"
	"strings"
	"testing"
	"time"
)

func TestParseQueriesResponse_ValidAndInvalid(t *testing.T) {
	got, err := ParseQueriesResponse(`{"queries":["Nike Pegasus 41 review","Nike Pegasus 41 cushioning"]}`)
	if err != nil {
		t.Fatalf("expected valid JSON to parse, got %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 queries, got %d", len(got))
	}

	invalidCases := []string{
		"",
		"   ",
		"not-json",
		`{"queries":[]}`,
		`{}`,
	}
	for _, raw := range invalidCases {
		if _, err := ParseQueriesResponse(raw); err == nil {
			t.Errorf("expected error for invalid payload %q", raw)
		}
	}
}

func TestParseExtractedSpecsAndEvaluationResponse(t *testing.T) {
	specsJSON := `{
		"dimensions":{"length_mm":285,"width_mm":102,"height_mm":115,"foam_height_mm":37},
		"technical_specs":{
			"cushioning_technology":"ReactX + Air Zoom",
			"outsole_pattern":"waffle",
			"materials_by_part":{"upper":"Engineered Mesh","midsole":"ReactX Foam","outsole":"Rubber","lining":"Textile"}
		}
	}`
	specs, err := ParseExtractedSpecsResponse(specsJSON)
	if err != nil {
		t.Fatalf("expected valid specs JSON, got %v", err)
	}
	if specs.Dimensions.FoamHeightMM != 37 || specs.TechnicalSpecs.CushioningTechnology != "ReactX + Air Zoom" {
		t.Fatalf("unexpected parsed specs: %+v", specs)
	}

	if _, err := ParseExtractedSpecsResponse(`{"dimensions":{},"technical_specs":{}}`); err == nil {
		t.Fatal("expected error for empty technical specs")
	}

	evalJSON := `{"approved":false,"reason":"Faltam informações de solado e cabedal","missing_fields":["outsole_pattern","upper"]}`
	evalOut, err := ParseEvaluationResponse(evalJSON)
	if err != nil {
		t.Fatalf("expected valid evaluation JSON, got %v", err)
	}
	if evalOut.Approved || len(evalOut.MissingFields) != 2 {
		t.Fatalf("unexpected evaluation outcome: %+v", evalOut)
	}

	if _, err := ParseEvaluationResponse(`{"approved":true}`); err == nil {
		t.Fatal("expected error when evaluation reason is empty")
	}
}

func TestParseExtractionEvaluationResponse_UnifiedCriteriaAndSnippets(t *testing.T) {
	longSnippet := strings.Repeat("A", 300)
	validUnifiedJSON := `{
		"dimensions": {"length_mm": 0, "width_mm": 0, "height_mm": 0, "foam_height_mm": 37},
		"technical_specs": {
			"cushioning_technology": "ReactX + Dual Air Zoom",
			"outsole_pattern": "",
			"materials_by_part": {
				"upper": "Engineered Mesh",
				"midsole": "ReactX Foam",
				"outsole": "",
				"lining": ""
			}
		},
		"source_snippets": [
			{"field": "midsole", "source_url": "https://runrepeat.com/nike-pegasus-41", "snippet": "` + longSnippet + `"}
		],
		"evaluation": {
			"approved": true,
			"reason": "Tecnologia de amortecimento e materiais principais comprovados pelas fontes.",
			"missing_fields": []
		}
	}`

	res, err := ParseExtractionEvaluationResponse(validUnifiedJSON)
	if err != nil {
		t.Fatalf("expected valid unified JSON to parse, got %v", err)
	}
	if !res.Evaluation.Approved {
		t.Fatalf("expected approved=true even when optional dimensions/lining are omitted, got reason=%s", res.Evaluation.Reason)
	}
	if len(res.SourceSnippets) != 1 {
		t.Fatalf("expected 1 source snippet, got %d", len(res.SourceSnippets))
	}
	if len([]rune(res.SourceSnippets[0].Snippet)) != models.MaxSourceSnippetLength {
		t.Fatalf("expected snippet truncated to %d chars, got %d", models.MaxSourceSnippetLength, len([]rune(res.SourceSnippets[0].Snippet)))
	}

	// Caso onde o LLM marcou approved=true, mas faltou o mínimo de 2 materiais principais: deve ser reprovado pelo guardião de contrato.
	insufficientMaterialsJSON := `{
		"dimensions": {},
		"technical_specs": {
			"cushioning_technology": "ZoomX",
			"materials_by_part": {"upper": "Mesh"}
		},
		"source_snippets": [
			{"field": "cushioning_technology", "source_url": "https://nike.com/p", "snippet": "ZoomX foam"}
		],
		"evaluation": {
			"approved": true,
			"reason": "Parcial"
		}
	}`
	insufficientRes, err := ParseExtractionEvaluationResponse(insufficientMaterialsJSON)
	if err != nil {
		t.Fatalf("expected JSON to parse, got %v", err)
	}
	if insufficientRes.Evaluation.Approved {
		t.Fatal("expected Approved overridden to false when fewer than 2 primary materials are present")
	}
	if len(insufficientRes.Evaluation.MissingFields) == 0 {
		t.Fatal("expected MissingFields populated when minimum criteria fail")
	}

	// Payloads inválidos
	for _, invalid := range []string{"", "  ", "{bad", `{"dimensions":{},"technical_specs":{},"source_snippets":[],"evaluation":{"approved":true,"reason":""}}`} {
		if _, err := ParseExtractionEvaluationResponse(invalid); err == nil {
			t.Fatalf("expected error for invalid unified payload %q", invalid)
		}
	}
}

func TestParseCohesionResponse_ValidAndInvalid(t *testing.T) {
	approved, err := ParseCohesionResponse(`{"approved":true,"reason":"Especificações técnicas coerentes com o modelo de corrida.","inconsistencies":[]}`)
	if err != nil {
		t.Fatalf("expected valid approved cohesion response, got %v", err)
	}
	if !approved.Approved || approved.Reason == "" {
		t.Fatalf("unexpected approved cohesion outcome: %+v", approved)
	}

	rejected, err := ParseCohesionResponse(`{"approved":false,"reason":"Altura de espuma incompatível com tênis minimalista","inconsistencies":["foam_height_mm muito alto"]}`)
	if err != nil {
		t.Fatalf("expected valid rejected cohesion response, got %v", err)
	}
	if rejected.Approved || len(rejected.Inconsistencies) != 1 {
		t.Fatalf("unexpected rejected cohesion outcome: %+v", rejected)
	}

	invalidCases := []string{
		"",
		"   ",
		"not-json",
		`{"approved":true}`,
		`{"approved":false,"reason":"   "}`,
	}
	for _, raw := range invalidCases {
		if _, err := ParseCohesionResponse(raw); err == nil {
			t.Errorf("expected error for invalid cohesion payload %q", raw)
		}
	}
}

func TestParseRatingsResponse_ValidAndInvalid(t *testing.T) {
	validCases := []struct {
		name string
		raw  string
	}{
		{
			name: "typical ratings",
			raw:  `{"cushioning":88,"grip":82,"comfort":90,"weight":79,"durability":85}`,
		},
		{
			name: "boundary values 0 and 100",
			raw:  `{"cushioning":0,"grip":100,"comfort":0,"weight":100,"durability":50}`,
		},
	}

	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			ratings, err := ParseRatingsResponse(tc.raw)
			if err != nil {
				t.Fatalf("expected valid ratings JSON, got %v", err)
			}
			if err := ratings.Validate(); err != nil {
				t.Fatalf("expected parsed ratings to validate, got %v", err)
			}
		})
	}

	invalidCases := []struct {
		name string
		raw  string
	}{
		{name: "empty", raw: ""},
		{name: "whitespace", raw: "   "},
		{name: "malformed json", raw: "not-json"},
		{name: "negative rating", raw: `{"cushioning":-1,"grip":80,"comfort":80,"weight":80,"durability":80}`},
		{name: "above 100 rating", raw: `{"cushioning":80,"grip":101,"comfort":80,"weight":80,"durability":80}`},
		{name: "float rating", raw: `{"cushioning":85.5,"grip":80,"comfort":80,"weight":80,"durability":80}`},
		{name: "string rating", raw: `{"cushioning":"85","grip":80,"comfort":80,"weight":80,"durability":80}`},
		{name: "missing field", raw: `{"cushioning":85,"grip":80,"comfort":80,"weight":80}`},
		{name: "null field", raw: `{"cushioning":85,"grip":80,"comfort":80,"weight":80,"durability":null}`},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseRatingsResponse(tc.raw); err == nil {
				t.Errorf("expected error for invalid ratings payload (%s): %q", tc.name, tc.raw)
			}
		})
	}
}

func TestValidateEmbedding_ValidAndInvalid(t *testing.T) {
	valid := make([]float32, EmbeddingDimensions)
	for i := range valid {
		valid[i] = float32(i) * 0.001
	}
	if err := ValidateEmbedding(valid); err != nil {
		t.Fatalf("expected valid 768d embedding, got %v", err)
	}

	if err := ValidateEmbedding(nil); err == nil {
		t.Fatal("expected error for nil embedding")
	}
	if err := ValidateEmbedding([]float32{0.1, 0.2}); err == nil {
		t.Fatal("expected error for wrong dimensionality")
	}

	withNaN := make([]float32, EmbeddingDimensions)
	withNaN[10] = float32(math.NaN())
	if err := ValidateEmbedding(withNaN); err == nil {
		t.Fatal("expected error for NaN value in embedding")
	}

	withInf := make([]float32, EmbeddingDimensions)
	withInf[767] = float32(math.Inf(1))
	if err := ValidateEmbedding(withInf); err == nil {
		t.Fatal("expected error for Inf value in embedding")
	}
}

func TestParseRecommendationResponse_ValidAndInvalid(t *testing.T) {
	validJSON := `{
		"answer": "Para corrida longa com maciez e aderência no molhado, recomendo o Nike Pegasus 41.",
		"recommendations": [
			{"sneaker_id": "660ac790889ad3acad31ec47", "justification": "Possui amortecimento 88 e aderência 84 com solado waffle."}
		]
	}`
	got, err := ParseRecommendationResponse(validJSON)
	if err != nil {
		t.Fatalf("expected valid recommendation JSON, got %v", err)
	}
	if len(got.Recommendations) != 1 || got.Recommendations[0].SneakerID != "660ac790889ad3acad31ec47" {
		t.Fatalf("unexpected parsed recommendation: %+v", got)
	}

	invalidCases := []string{
		"",
		"   ",
		"not-json",
		`{"answer":"","recommendations":[]}`,
		`{"answer":"ok","recommendations":[{"sneaker_id":"","justification":"bom"}]}`,
		`{"answer":"ok","recommendations":[{"sneaker_id":"123","justification":"  "}]}`,
	}
	for _, raw := range invalidCases {
		if _, err := ParseRecommendationResponse(raw); err == nil {
			t.Errorf("expected error for invalid recommendation payload %q", raw)
		}
	}
}

func TestParseRetryDelay(t *testing.T) {
	msg := "Error 429, Please retry in 56.213s., Status: RESOURCE_EXHAUSTED"
	d := parseRetryDelay(msg)
	if d < 57*time.Second || d > 58*time.Second {
		t.Fatalf("expected ~57s delay, got %s", d)
	}
	if def := parseRetryDelay("unknown"); def != 60*time.Second {
		t.Fatalf("expected 60s default delay, got %s", def)
	}
}

func TestWaitRateLimit_EnforcesSpacingAndContextCancel(t *testing.T) {
	p := &GeminiProvider{minInterval: 30 * time.Millisecond}
	start := time.Now()
	if err := p.waitRateLimit(context.Background()); err != nil {
		t.Fatalf("first waitRateLimit failed: %v", err)
	}
	if err := p.waitRateLimit(context.Background()); err != nil {
		t.Fatalf("second waitRateLimit failed: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 25*time.Millisecond {
		t.Fatalf("expected second call to wait ~30ms, elapsed %s", elapsed)
	}

	p.SetMaxRPM(1) // 1 minuto entre chamadas
	_ = p.waitRateLimit(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := p.waitRateLimit(ctx); err == nil {
		t.Fatal("expected context deadline exceeded while waiting for rate limit")
	}
}
