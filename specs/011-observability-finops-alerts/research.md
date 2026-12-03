# Research: Observabilidade, FinOps e Alertas com Prometheus & Grafana

**Feature**: `011-observability-finops-alerts` | **Date**: 2026-12-03

## 1. Registro Prometheus e Isolamento de Testes
- **Decision**: Criar `internal/metrics` com um `Registry` dedicado (`prometheus.NewRegistry()`) que registra `collectors.NewGoCollector()`, `collectors.NewProcessCollector(...)` e todas as métricas `trainki_*`, expondo um `http.Handler` via `promhttp.HandlerFor(reg, promhttp.HandlerOpts{})`.
- **Rationale**: Evita colisões no `prometheus.DefaultRegisterer` durante execução paralela de testes Go (`go test ./...`) e permite instanciar registros isolados por teste unitário sem estado global poluído, além de expor um singleton padrão (`Default()`) para a API e workers.
- **Alternatives considered**: Registrar tudo em `prometheus.DefaultRegisterer` global — rejeitado por dificultar reset determinístico entre testes.

## 2. Segurança do Endpoint `/metrics` com Basic Auth
- **Decision**: Proteger `GET /metrics` com middleware Gin utilizando `crypto/subtle.ConstantTimeCompare` contra `METRICS_BASIC_AUTH_USER` e `METRICS_BASIC_AUTH_PASS`. Quando qualquer uma das variáveis estiver vazia, o middleware falha fechado retornando `401 Unauthorized` com header `WWW-Authenticate: Basic realm="metrics"`.
- **Rationale**: Atende diretamente à clarificação de segurança (fail-closed uniforme em `401`) e permite scrape autenticado tanto pelo Prometheus local (`prometheus.yml`) quanto pelo Grafana Cloud em produção (Render) via HTTPS.
- **Alternatives considered**: Expor `/metrics` sem autenticação em dev — rejeitado para evitar vazamento acidental em deploys sem env var.

## 3. Normalização de Rotas HTTP e Cardinalidade de Labels
- **Decision**: No middleware global de `internal/api/router.go`, usar `c.FullPath()` (template parametrizado do Gin, ex.: `/api/v1/sneakers/:id`) e mapear rotas não casadas (`""`) para `"unmatched"`, mantendo baixa cardinalidade.
- **Rationale**: Evita explosão de séries temporais no Prometheus por IDs de tênis, `sessionId` ou `turnId` na URL.
- **Alternatives considered**: Usar `c.Request.URL.Path` bruto — rejeitado por causar explosão de cardinalidade.

## 4. Tabela de Preços FinOps (Gemini)
- **Decision**: Manter tabela de preços por 1M de tokens (`input_per_1m_usd`, `output_per_1m_usd`) configurável em `internal/metrics/pricing.go` para `gemini-2.5-flash`, `gemini-2.5-flash-lite`, `gemini-2.0-flash`, `gemini-3.1-pro-preview`, `gemini-embedding-001` e fallback seguro (`$0.15 / $0.60` por 1M ou override via env), contabilizando tokens e USD automaticamente em `internal/llm/gemini.go` via `UsageMetadata`.
- **Rationale**: `GenerateContentResponse.UsageMetadata` já retorna `PromptTokenCount` e `CandidatesTokenCount` em todas as chamadas Gemini; centralizar a contabilização em `generateContentWithRetry` + `tryFallbackChain` + `EmbedText` garante 100% de cobertura incluindo chamadas com fallback de modelo.
- **Alternatives considered**: Calcular custo apenas no `rag/service.go` — rejeitado porque deixaria descoberta, extração, coesão e geração de queries de fora do FinOps.

## 5. Provisionamento Prometheus & Grafana no Docker Compose
- **Decision**: Adicionar `prometheus` (`prom/prometheus`) e `grafana` (`grafana/grafana`) no `docker-compose.yml` compartilhando `trainki-net`, com `docs/observability/prometheus.yml` usando `basic_auth` por arquivo/env substituição via entrypoint/config e `docs/observability/grafana/provisioning/` carregando datasource Prometheus, 4 dashboards JSON (`docs/observability/grafana/dashboards/`) e 4 regras de alerta (`docs/observability/grafana/provisioning/alerting/`).
- **Rationale**: Garante `docker compose up` funcional zero-touch (sem configuração manual na UI) e versionamento Git completo de dashboards e alertas.
- **Alternatives considered**: Configurar dashboards manualmente na UI do Grafana — rejeitado por não ser reproduzível nem versionável.
