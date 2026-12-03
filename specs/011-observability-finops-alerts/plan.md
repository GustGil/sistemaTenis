# Implementation Plan: Observabilidade, FinOps e Alertas com Prometheus & Grafana

**Branch**: `011-observability-finops-alerts` | **Date**: 2026-12-03 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/011-observability-finops-alerts/spec.md)  
**Input**: Feature specification from `specs/011-observability-finops-alerts/spec.md`

## Summary

Instrumentar o backend Go (`internal/metrics`, middleware HTTP em `internal/api/router.go`, RAG/Chat, provedor Gemini FinOps, scraper/validador e busca por modalidade), expor `GET /metrics` protegido por HTTP Basic Auth fail-closed (`401`), e provisionar a stack completa Prometheus + Grafana no `docker-compose.yml` com 4 dashboards JSON versionados (semáforos Verde/Amarelo/Vermelho e linhas de threshold) e 4 regras de alerta automáticas em `docs/observability/`.

## Technical Context

**Language/Version**: Go `1.26.0` (`sistemaTenis`), YAML/JSON para Prometheus e Grafana  
**Primary Dependencies**: `github.com/prometheus/client_golang` (`prometheus`, `promhttp`, `collectors`), `github.com/gin-gonic/gin`, `google.golang.org/genai`, Docker Compose (`prom/prometheus`, `grafana/grafana`)  
**Storage**: Séries temporais em memória no processo Go expostas via `/metrics` e armazenadas em volume persistente do Prometheus (`prometheus_data`) + volume Grafana (`grafana_data`)  
**Testing**: `go test ./...` (testes unitários de registro, Basic Auth `/metrics`, middleware HTTP, FinOps pricing, RAG/LLM/Scraper/Catálogo) + validação sintática YAML/JSON e `docker compose config`  
**Target Platform**: Linux containers (`Dockerfile` / `docker-compose.yml` / Render) e desenvolvimento local Windows/Linux  
**Project Type**: Monólito modular Go + SPA React + infraestrutura Docker Compose  
**Performance Goals**: Overhead médio de instrumentação `< 2 ms` por requisição HTTP; zero bloqueio em rotas `/api/v1/*`; scrape a cada `15s`  
**Constraints**: Preservar compatibilidade retroativa de todas as rotas `/api/v1/*`; cardinalidade limitada por template de rota (`c.FullPath()`) e domínio normalizado (`source`); fail-closed `401` em `/metrics`  
**Scale/Scope**: 12 famílias de métricas customizadas `trainki_*`, 4 dashboards JSON, 4 regras de alerta Grafana

## Constitution Check

- **I. Qualidade de Código**: Pacote `internal/metrics` coeso, helpers de normalização de domínio e cálculo de custo isolados, erros nunca silenciados. **OK**.
- **II. Idempotência e Confiabilidade**: Instrumentação não altera transições de estado nem quebra idempotência do pipeline; apenas observa eventos. **OK**.
- **III. Desacoplamento**: Interfaces `LLMProvider`, `SearchProvider` e repositórios permanecem intactos; `internal/metrics` é dependência transversal leve sem acoplar domínio a HTTP. **OK**.
- **IV. Precisão & Higiene**: Zero alteração de esquema MongoDB ou armazenamento de HTML bruto. **OK**.
- **V. Segurança & Observabilidade**: `GET /metrics` protegido por Basic Auth (`crypto/subtle.ConstantTimeCompare`), fail-closed `401`. **OK**.
- **VI. Compatibilidade de APIs**: Rotas `/api/v1/*`, `/health` e contratos JSON existentes permanecem 100% preservados. **OK**.

## Project Structure

### Documentation (this feature)

```text
specs/011-observability-finops-alerts/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── checklists/
│   └── requirements.md
└── contracts/
    └── observability-v1.md
```

### Source Code (repository root)

```text
internal/
├── metrics/
│   ├── metrics.go           # Registry, coletores Go/Process e todas as métricas trainki_*
│   ├── pricing.go           # Tabela FinOps USD/1M tokens por modelo + NormalizeSourceDomain
│   ├── middleware.go        # Gin HTTP middleware (trainki_http_*) + BasicAuthMetricsHandler
│   └── metrics_test.go      # Testes unitários de registro, Basic Auth, pricing e cardinalidade
├── api/
│   ├── router.go            # Registra middleware global HTTP + GET /metrics (Basic Auth)
│   └── handlers/
│       ├── chat_handler.go      # Registra trainki_chat_feedback_total (POSITIVE / NEGATIVE)
│       ├── sneaker_handler.go   # Registra trainki_modality_searches_total
│       └── handlers_test.go     # Testes de contrato /metrics (401/200) e contadores HTTP/chat/modalidade
├── llm/
│   └── gemini.go            # Registra trainki_llm_tokens_total e trainki_llm_estimated_cost_usd_total
├── rag/
│   └── service.go           # Registra trainki_rag_stage_duration_seconds, adherence e guardrail triggers
├── collector/
│   └── service.go           # Registra trainki_scraper_duration_seconds e trainki_scraper_errors_total
└── validator/
    └── service.go           # Registra trainki_scraper_items_total (AUTO_VALIDATED, HUMAN_VERIFICATION, REJECTED)

docs/observability/
├── prometheus.yml
└── grafana/
    ├── provisioning/
    │   ├── datasources/prometheus.yml
    │   ├── dashboards/dashboards.yml
    │   └── alerting/alerts.yml
    └── dashboards/
        ├── 01-finops-rag-health.json
        ├── 02-scraper-governance.json
        ├── 03-demand-catalog-gaps.json
        └── 04-sre-go-infra.json

docker-compose.yml           # Serviços prometheus e grafana + volumes persistentes
.env.example                 # Variáveis METRICS_BASIC_AUTH_USER, METRICS_BASIC_AUTH_PASS, FINOPS_DAILY_BUDGET_USD, USD_BRL_RATE, ALERT_WEBHOOK_URL
```

**Structure Decision**: Toda a instrumentação fica centralizada em `internal/metrics` com chamadas pontuais nos pacotes existentes (`api`, `llm`, `rag`, `collector`, `validator`), enquanto a infraestrutura de coleta e visualização fica isolada em `docs/observability/` e `docker-compose.yml`.

## Complexity Tracking

Nenhuma violação à Constituição; nenhuma exceção necessária.
