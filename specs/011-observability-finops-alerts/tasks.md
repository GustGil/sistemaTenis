# Tasks: Observabilidade, FinOps e Alertas com Prometheus & Grafana

**Input**: Design documents from `specs/011-observability-finops-alerts/`  
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/observability-v1.md`, `quickstart.md`

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (`US1`, `US2`, `US3`, `US4`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Dependências Go e variáveis de ambiente para coleta segura e FinOps.

- [x] T001 Add `github.com/prometheus/client_golang` dependency in `go.mod` and `go.sum`
- [x] T002 [P] Document `METRICS_BASIC_AUTH_USER`, `METRICS_BASIC_AUTH_PASS`, `FINOPS_DAILY_BUDGET_USD`, `USD_BRL_RATE`, `ALERT_WEBHOOK_URL`, `GRAFANA_ADMIN_USER`, and `GRAFANA_ADMIN_PASSWORD` in `.env.example`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Núcleo central de métricas `internal/metrics` (registro isolado, tabela de preços FinOps, middleware HTTP e Basic Auth fail-closed) bloqueando todas as user stories.

- [x] T003 Create `internal/metrics/metrics.go` defining `Registry`, `Default()`, Go/Process collectors (`collectors.NewGoCollector()`, `collectors.NewProcessCollector()`), and all 12 `trainki_*` metric families (`http`, `rag`, `chat`, `llm`, `scraper`, `modality`)
- [x] T004 [P] Create `internal/metrics/pricing.go` with `EstimateLLMCostUSD(model, promptTokens, completionTokens)` table and `NormalizeSourceDomain(rawURL)` helper (lowercase host without `www.`, fallback `unknown`)
- [x] T005 [P] Create `internal/metrics/middleware.go` implementing Gin HTTP instrumentation middleware (`c.FullPath()` template normalization, `trainki_http_requests_total`, `trainki_http_request_duration_seconds`) and fail-closed Basic Auth handler (`401 Unauthorized` when unset or invalid) + unit tests in `internal/metrics/metrics_test.go`

**Checkpoint**: `go test ./internal/metrics/...` passando; registry, Basic Auth e FinOps pricing validados.

---

## Phase 3: User Story 1 - Coleta Segura de Métricas da API, RAG e FinOps (Priority: P1) 🎯 MVP

**Goal**: Expor `GET /metrics` protegido por Basic Auth e instrumentar rotas HTTP, etapas do RAG, aderência, guardrails, feedback do chat e consumo/custo de tokens Gemini.

**Independent Test**: Acessar `GET /metrics` sem credenciais (`401`) e com credenciais válidas (`200` com `trainki_*` + `go_*`); executar recomendação no `/chat` e feedback validando incremento imediato nos contadores e histogramas.

### Tests for User Story 1

- [x] T006 [P] [US1] Add contract tests for `GET /metrics` (`401` missing/invalid auth, `200` valid auth) and `trainki_http_*` / `trainki_chat_feedback_total` increments in `internal/api/handlers/handlers_test.go`

### Implementation for User Story 1

- [x] T007 [US1] Wire `metrics.HTTPMiddleware()` globally and register `GET /metrics` protected by `metrics.BasicAuthMetricsHandler` in `internal/api/router.go`
- [x] T008 [P] [US1] Instrument `trainki_llm_tokens_total` (`model`, `token_type`) and `trainki_llm_estimated_cost_usd_total` (`model`) across `generateContentWithRetry`, `tryFallbackChain`, and `EmbedText` in `internal/llm/gemini.go`
- [x] T009 [P] [US1] Instrument `trainki_rag_stage_duration_seconds` (`query_rewrite`, `vector_search`, `rerank`, `llm_generation`), `trainki_rag_adherence_percentage`, and `trainki_chat_guardrail_triggers_total` in `internal/rag/service.go`
- [x] T010 [P] [US1] Instrument `trainki_chat_feedback_total` (`POSITIVE` / `NEGATIVE`) in `RecordFeedback` in `internal/api/handlers/chat_handler.go`

**Checkpoint**: `US1` (MVP) funcional e verificável via `/metrics` e `go test ./...`.

---

## Phase 4: User Story 2 - Telemetria do Pipeline de Coleta (Scraper) e Demanda por Modalidade (Priority: P2)

**Goal**: Instrumentar duração, erros e desfecho de coleta/validação (`AUTO_VALIDATED`, `HUMAN_VERIFICATION`, `REJECTED`) e contagem de buscas por modalidade no catálogo.

**Independent Test**: Executar busca por modalidade (`/api/v1/sneakers?modality=road_running`) e ciclo de coleta/validação verificando `trainki_modality_searches_total` e `trainki_scraper_*` em `/metrics`.

### Tests for User Story 2

- [x] T011 [P] [US2] Add unit tests verifying `trainki_modality_searches_total` increment in `internal/api/handlers/handlers_test.go` and `trainki_scraper_items_total` increments (`AUTO_VALIDATED`, `HUMAN_VERIFICATION`, `REJECTED`) in `internal/validator/service_test.go`

### Implementation for User Story 2

- [x] T012 [US2] Instrument `trainki_modality_searches_total` (`modality`) when normalized modality filter is queried in `internal/api/handlers/sneaker_handler.go`
- [x] T013 [P] [US2] Instrument `trainki_scraper_duration_seconds` and `trainki_scraper_errors_total` (`source`, `error_type`) using `NormalizeSourceDomain` in `internal/collector/service.go`
- [x] T014 [P] [US2] Instrument `trainki_scraper_items_total` (`AUTO_VALIDATED`, `HUMAN_VERIFICATION`, `REJECTED`, `source`) in `internal/collector/service.go` and `internal/validator/service.go`

**Checkpoint**: `US2` funcional e testável de forma independente em `/metrics`.

---

## Phase 5: User Story 3 - Stack Docker + Dashboards Executivos Provisionados (Priority: P3)

**Goal**: Adicionar `prometheus` e `grafana` ao `docker-compose.yml` com scrape a cada `15s` e provisionamento automático de datasource + 4 dashboards JSON com semáforos visuais e linhas de threshold.

**Independent Test**: Subir `docker compose up` e confirmar Prometheus scraping API (`UP`) e Grafana carregado automaticamente com os 4 dashboards JSON funcionais.

- [x] T015 [US3] Create `docs/observability/prometheus.yml` configured for 15s scrape of `api:8080/metrics` with Basic Auth
- [x] T016 [P] [US3] Create Grafana provisioning configs in `docs/observability/grafana/provisioning/datasources/prometheus.yml` and `docs/observability/grafana/provisioning/dashboards/dashboards.yml`
- [x] T017 [P] [US3] Create Dashboard 1 (`01-finops-rag-health.json`) and Dashboard 2 (`02-scraper-governance.json`) in `docs/observability/grafana/dashboards/` with dynamic variables, traffic-light thresholds (Green/Yellow/Red), and SLA threshold lines
- [x] T018 [P] [US3] Create Dashboard 3 (`03-demand-catalog-gaps.json`) and Dashboard 4 (`04-sre-go-infra.json`) in `docs/observability/grafana/dashboards/` with dynamic variables, traffic-light thresholds, and SLA threshold lines
- [x] T019 [US3] Add `prometheus` and `grafana` services with persistent volumes (`prometheus_data`, `grafana_data`) and `trainki-net` networking to `docker-compose.yml`

**Checkpoint**: `US3` validado com `docker compose config` e carregamento completo dos 4 dashboards.

---

## Phase 6: User Story 4 - Alertas Automáticos Proativos (Priority: P4)

**Goal**: Provisionar as 4 regras de alerta contínuas no Grafana (Quebra de Scraper, Degradação de Latência do Chat, Orçamento FinOps Diário, Pico de Guardrail) e contact point Webhook configurável.

**Independent Test**: Validar sintaxe YAML de `alerts.yml` e `contactpoints.yml` e confirmar que as 4 regras são carregadas automaticamente pelo Grafana.

- [x] T020 [US4] Create Grafana alerting contact point and notification policy provisioning in `docs/observability/grafana/provisioning/alerting/contactpoints.yml` supporting `ALERT_WEBHOOK_URL`
- [x] T021 [US4] Create the 4 alert rules (`Quebra de Scraper`, `Degradação de Latência do Chat`, `Alerta de Orçamento FinOps`, `Pico de Bloqueio por Guardrail`) in `docs/observability/grafana/provisioning/alerting/alerts.yml`

**Checkpoint**: `US4` provisionada com as 4 regras de alerta e contact point prontos.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Validação final de ponta a ponta (testes Go, lint/build JSON/YAML, `docker compose config` e `quickstart.md`).

- [x] T022 Run full Go test suite (`go test -count=1 ./...`), validate all Grafana JSON dashboards and YAML configs, verify `docker compose config`, and review `specs/011-observability-finops-alerts/quickstart.md`

---

## Dependencies & Execution Order

- **Phase 1 (Setup)** → **Phase 2 (Foundational)**: bloqueia todas as user stories.
- **Phases 3–6 (`US1`–`US4`)**: dependem da Phase 2; `US1` e `US2` (backend Go) podem avançar em paralelo ou em sequência, e `US3`–`US4` (infra/Grafana) dependem dos nomes exatos de métricas definidos na Phase 2 (`data-model.md`).
- **Phase 7 (Polish)**: executa após conclusão das stories desejadas.

## Implementation Strategy

1. **MVP First (`US1`)**: Setup + Foundational + `US1` entregam `/metrics` seguro, saúde HTTP, métricas RAG e FinOps USD já coletáveis em produção (Render + Grafana Cloud) e localmente.
2. **Incremental**: `US2` adiciona governança do scraper e demanda por modalidade; `US3` + `US4` completam a stack local Docker com os 4 dashboards e 4 alertas.
