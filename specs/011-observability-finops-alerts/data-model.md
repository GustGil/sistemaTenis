# Data Model & Metric Catalog: 011-observability-finops-alerts

## 1. Catálogo de Métricas Prometheus (`trainki_*`)

| Métrica | Tipo | Labels | Buckets / Valores | Origem |
|---|---|---|---|---|
| `trainki_http_requests_total` | CounterVec | `method`, `route`, `status_code` | `route` = `c.FullPath()` (ou `unmatched`) | `internal/metrics/middleware.go` |
| `trainki_http_request_duration_seconds` | HistogramVec | `method`, `route` | Default HTTP buckets (`0.005`..`10s`) | `internal/metrics/middleware.go` |
| `trainki_rag_stage_duration_seconds` | HistogramVec | `stage` | `query_rewrite`, `vector_search`, `rerank`, `llm_generation` | `internal/rag/service.go` |
| `trainki_rag_adherence_percentage` | Histogram | — | `50, 60, 70, 78, 85, 90, 95, 100` | `internal/rag/service.go` |
| `trainki_chat_guardrail_triggers_total` | CounterVec | `reason` | `no_candidates`, `below_threshold`, `llm_unavailable` | `internal/rag/service.go` |
| `trainki_chat_feedback_total` | CounterVec | `feedback` | `POSITIVE`, `NEGATIVE` | `internal/api/handlers/chat_handler.go` |
| `trainki_llm_tokens_total` | CounterVec | `model`, `token_type` | `token_type`: `prompt`, `completion` | `internal/llm/gemini.go` |
| `trainki_llm_estimated_cost_usd_total` | CounterVec | `model` | Incremento float64 em USD por chamada | `internal/llm/gemini.go` |
| `trainki_scraper_items_total` | CounterVec | `status`, `source` | `status`: `AUTO_VALIDATED`, `HUMAN_VERIFICATION`, `REJECTED` | `internal/collector/service.go` & `internal/validator/service.go` |
| `trainki_scraper_duration_seconds` | HistogramVec | `source` | `source` = domínio normalizado | `internal/collector/service.go` |
| `trainki_scraper_errors_total` | CounterVec | `source`, `error_type` | `error_type`: `timeout`, `http_error`, `fetch_error`, `llm_error` | `internal/collector/service.go` |
| `trainki_modality_searches_total` | CounterVec | `modality` | Slug canônico (`road_running`, `trail_running`, `basketball`, etc.) | `internal/api/handlers/sneaker_handler.go` |

Além das 12 séries `trainki_*`, o registry inclui `collectors.NewGoCollector()` (`go_*`) e `collectors.NewProcessCollector(...)` (`process_*`).

---

## 2. Tabela de Preços FinOps (`ModelPricing`)

Valores de referência por **1.000.000 de tokens** em USD (`internal/metrics/pricing.go`):

| Modelo | Input USD / 1M | Output USD / 1M |
|---|---|---|
| `gemini-2.5-flash` | `0.15` | `0.60` |
| `gemini-2.5-flash-lite` | `0.10` | `0.40` |
| `gemini-2.0-flash` | `0.10` | `0.40` |
| `gemini-2.0-flash-lite` | `0.075` | `0.30` |
| `gemini-3.1-pro-preview` | `1.25` | `10.00` |
| `gemini-embedding-001` | `0.15` | `0.00` |
| Default desconhecido | `0.15` | `0.60` |

Fórmula:
$$\text{cost\_usd} = \frac{\text{prompt\_tokens}}{1{,}000{,}000} \times \text{InputPer1M} + \frac{\text{completion\_tokens}}{1{,}000{,}000} \times \text{OutputPer1M}$$

---

## 3. Normalização do Label `source`

- Entrada: URL completa da fonte ou do tênis (ex.: `https://www.RunRepeat.com/nike-pegasus-41?ref=1`).
- Saída: `runrepeat.com` (lowercase, sem porta, sem `www.`).
- Fallback quando URL vazia ou inválida: `unknown`.
