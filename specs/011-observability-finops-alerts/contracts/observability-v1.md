# Contracts: Observabilidade, Prometheus & Grafana (`011-observability-finops-alerts`)

## 1. Endpoint HTTP `GET /metrics`

- **Autenticação**: HTTP Basic Auth obrigatória (`METRICS_BASIC_AUTH_USER` / `METRICS_BASIC_AUTH_PASS`).
- **Comportamento Fail-Closed**:
  - Credenciais ausentes no ambiente OU ausentes/inválidas no header `Authorization`:
    - Status: `401 Unauthorized`
    - Header: `WWW-Authenticate: Basic realm="trainki-metrics"`
  - Credenciais válidas (`subtle.ConstantTimeCompare`):
    - Status: `200 OK`
    - Content-Type: `text/plain; version=0.0.4; charset=utf-8` (padrão `promhttp`)
    - Body: Métricas `trainki_*`, `go_*`, `process_*`.

---

## 2. Variáveis de Ambiente

| Variável | Obrigatória | Default Local | Uso |
|---|---|---|---|
| `METRICS_BASIC_AUTH_USER` | Sim (para coleta) | `prometheus` (no `.env.example` / Compose) | Usuário Basic Auth de `GET /metrics` |
| `METRICS_BASIC_AUTH_PASS` | Sim (para coleta) | `change-me-metrics` (no `.env.example` / Compose) | Senha Basic Auth de `GET /metrics` |
| `FINOPS_DAILY_BUDGET_USD` | Não | `5.0` | Teto diário (24h) de custo LLM para alerta FinOps |
| `USD_BRL_RATE` | Não | `5.80` | Taxa de conversão USD → BRL nos painéis Grafana |
| `ALERT_WEBHOOK_URL` | Não | `http://localhost:9999/webhook` | URL de destino do contact point Webhook no Grafana |
| `GRAFANA_ADMIN_USER` | Não | `admin` | Usuário inicial do Grafana no Docker Compose |
| `GRAFANA_ADMIN_PASSWORD` | Não | `admin` | Senha inicial do Grafana no Docker Compose |

---

## 3. Regras de Alerta Grafana (`docs/observability/grafana/provisioning/alerting/alerts.yml`)

| Regra | Condição PromQL | Janela | Severidade |
|---|---|---|---|
| **Quebra de Scraper** | `sum(rate(trainki_scraper_items_total{status="HUMAN_VERIFICATION"}[1h])) / clamp_min(sum(rate(trainki_scraper_items_total[1h])), 1e-9) > 0.30` | `1h` (`for: 5m`) | `critical` |
| **Degradação de Latência do Chat** | `histogram_quantile(0.95, sum(rate(trainki_http_request_duration_seconds_bucket{route="/api/v1/chat/recommendations"}[5m])) by (le)) > 5` | `5m` (`for: 5m`) | `critical` |
| **Orçamento FinOps Diário** | `sum(increase(trainki_llm_estimated_cost_usd_total[24h])) > 5.0` (parametrizado via `FINOPS_DAILY_BUDGET_USD`) | `24h` (`for: 1m`) | `warning` |
| **Pico de Bloqueio por Guardrail** | `sum(rate(trainki_chat_guardrail_triggers_total[30m])) > 1.5 * clamp_min(sum(rate(trainki_chat_guardrail_triggers_total[30m] offset 30m)), 0.001)` | `30m` (`for: 5m`) | `warning` |
