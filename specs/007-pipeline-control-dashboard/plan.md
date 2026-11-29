# Implementation Plan: Dashboard de Controle e Tabelas por Estado do Pipeline

**Branch**: `007-pipeline-control-dashboard` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/007-pipeline-control-dashboard/spec.md)  
**Input**: Feature specification from `/specs/007-pipeline-control-dashboard/spec.md`

## Summary

Implementar a camada completa de orquestração e o dashboard administrativo em tempo real da Seção 3.3 do PRD: estender `Tenis` com controle de pausa individual (`Paused`), respeitar `paused != true` nas reivindicações das Etapas 2–5, adicionar endpoints administrativos idempotentes de listagem por estado, pausa/retomada por tênis e *rollback* manual para estágio anterior escolhido (`GET /api/v1/pipeline/sneakers`, `POST /api/v1/pipeline/sneakers/:id/pause|resume|rollback`), encadear as Etapas 2–5 no `pipeline.Controller` com broadcast SSE unificado e construir a interface em React + TailwindCSS (`web/SistemaTenis/`) exibindo **6 tabelas por estado** com movimentação automática de linhas via SSE e controles globais/granulares.

## Technical Context

**Language/Version**: Go `1.25.1` (backend `sistemaTenis`) + React `19.2.8` / Vite `8.3.0` / TailwindCSS (frontend `web/SistemaTenis/`)  
**Primary Dependencies**: `github.com/gin-gonic/gin`, `go.mongodb.org/mongo-driver/v2`, `tailwindcss`  
**Storage**: MongoDB (`SneakerDB`, coleção `shoe` e `search_queries`)  
**Testing**: `go test` (`httptest`, fakes de repositório/pipeline) e `npm run build` / `npm run lint` (`oxlint`) no frontend  
**Target Platform**: API REST + SSE (`cmd/api`) e SPA React (`web/SistemaTenis`)  
**Constraints**: Operações idempotentes, proteção RBAC `admin` via cookie JWT `HttpOnly`, movimentação em tempo real sem duplicação entre as 6 tabelas

## Constitution Check

- **I. Qualidade de Código**: **PASS** — Binding/validação estrita no Gin, funções puras para mapa de transições válidas de rollback e componentes React coesos.
- **II. Idempotência e Confiabilidade**: **PASS** — Pausa, retomada, *rollback* manual e `start`/`stop` globais são idempotentes e atômicos no MongoDB.
- **III. Desacoplamento de Provedores**: **PASS** — Orquestração na API usa as interfaces `LLMProvider`, `SearchProvider`, `CollectorLLM`, `ValidatorRatingLLM` e `EmbeddingProvider`.
- **IV. Precisão de Dados e Armazenamento Enxuto**: **PASS** — *Rollback* manual limpa apenas artefatos inconsistentes de etapas posteriores quando recua abaixo delas.
- **V. Observabilidade e Segurança**: **PASS** — Endpoints sob grupo `admin` (`HttpOnly` JWT + `RequireAdmin`), emitindo `PipelineEvent` via SSE para toda transição, pausa, retomada e *rollback*.
- **VI. Compatibilidade e Migrações**: **PASS** — Campos `paused`, `paused_reason`, `paused_at` são aditivos (`omitempty`); rotas existentes (`/api/v1/pipeline/start|stop|status|events`) permanecem intactas.

## Project Structure

```text
cmd/api/
└── main.go                                 # Encadeia Etapas 2-5 no pipeline.Controller com broadcast SSE

internal/
├── models/models.go                        # Adiciona Paused, PausedReason, PausedAt em Tenis
├── product/storage.go                      # Adiciona ListPipelineBoard, SetPaused, RollbackToStage + filtro paused != true nos Claims
├── queryGenerator/queryGenerator.go        # Ignora tênis pausados em ProcessPending
├── pipeline/controller.go                  # Emissão de eventos granulares e integração com controle por tênis
└── api/handlers/
    ├── pipeline_handler.go                 # Adiciona GET /sneakers, POST /sneakers/:id/pause, /resume, /rollback
    └── handlers_test.go                    # Testes HTTP para listagem, pausa, retomada, rollback e RBAC

web/SistemaTenis/
├── package.json                            # Adiciona tailwindcss / @tailwindcss/vite
├── vite.config.js                          # Configura plugin Tailwind + proxy /api -> localhost:8080
└── src/
    ├── index.css                           # Diretivas TailwindCSS
    ├── api/client.js                       # Cliente fetch (credentials: include) + assinatura SSE
    ├── pages/LoginPage.jsx                 # Login administrativo
    ├── pages/PipelineDashboard.jsx         # Cabeçalho global + 6 tabelas por estado + log SSE ao vivo
    ├── components/StateTable.jsx           # Tabela por estado com ações "Parar/Retomar" e "Voltar processo"
    └── App.jsx                             # Roteamento entre Login e Dashboard
```

## Complexity Tracking

Nenhuma violação à Constituição detectada.
