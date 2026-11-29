---

description: "Task list for Pipeline Control Dashboard and State Tables (PRD Section 3.3)"
---

# Tasks: Dashboard de Controle e Tabelas por Estado do Pipeline

**Input**: Design documents from `specs/007-pipeline-control-dashboard/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/007-pipeline-control-dashboard/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/007-pipeline-control-dashboard/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/007-pipeline-control-dashboard/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/007-pipeline-control-dashboard/data-model.md), [stage33-dashboard-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/007-pipeline-control-dashboard/contracts/stage33-dashboard-contracts.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (testes Go `httptest`/repositório para pausa, rollback e RBAC + `oxlint`/`vite build` no frontend).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`)

---

## Phase 1: Setup (Frontend TailwindCSS & Proxy)

- [X] T001 Instalar e configurar TailwindCSS (`@tailwindcss/vite` / `tailwindcss`) e proxy `/api` → `http://localhost:8080` em `web/SistemaTenis/package.json`, `web/SistemaTenis/vite.config.js` e `web/SistemaTenis/src/index.css`

---

## Phase 2: Foundational (Blocking Prerequisites)

- [X] T002 Evoluir `internal/models/models.go` adicionando `Paused`, `PausedReason` e `PausedAt` em `Tenis`
- [X] T003 Estender `ShoeRepository` e `MongoShoeRepository` em `internal/product/storage.go` com `ListPipelineBoard`, `SetPaused`, `RollbackToStage` e filtro `paused: { $ne: true }` em `ClaimNextForCollection`, `ClaimNextForValidation` e `ClaimNextForVectorization` (atualizando stubs nos testes existentes)
- [X] T004 [P] Garantir que `internal/queryGenerator/queryGenerator.go` ignore tênis com `Paused == true` ao processar `"pending"`

**Checkpoint**: Fundação de persistência e bloqueio de pausa pronta — User Stories podem iniciar.

---

## Phase 3: User Story 1 - Tabelas por Estado com Movimentação em Tempo Real (Priority: P1) 🎯 MVP

**Goal**: Exibir 6 tabelas por estado (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized`, `failed`) e mover cada tênis entre tabelas automaticamente via SSE.

- [X] T005 [US1] Adicionar endpoint `GET /api/v1/pipeline/sneakers` em `internal/api/handlers/pipeline_handler.go` retornando itens e contagens agrupadas por estado
- [X] T006 [P] [US1] Criar cliente HTTP (`credentials: 'include'`) e assinatura SSE (`EventSource`) em `web/SistemaTenis/src/api/client.js`
- [X] T007 [US1] Implementar `web/SistemaTenis/src/components/StateTable.jsx` e `web/SistemaTenis/src/pages/PipelineDashboard.jsx` exibindo as 6 tabelas por estado, badges de subetapa e movimentação ao vivo via eventos SSE (`status`/`pipeline`) com ressincronização na reconexão

---

## Phase 4: User Story 2 - Controle Granular por Tênis: Parar e Voltar Processo (Priority: P1)

**Goal**: Permitir parar/retomar um tênis específico e voltar o processo (*rollback* manual com seletor de estágio anterior) diretamente nas linhas das tabelas, com emissão de `PipelineEvent`.

- [X] T008 [US2] Implementar `POST /api/v1/pipeline/sneakers/:id/pause`, `POST /api/v1/pipeline/sneakers/:id/resume` e `POST /api/v1/pipeline/sneakers/:id/rollback` em `internal/api/handlers/pipeline_handler.go` emitindo `PipelineEvent` no `pipeline.Controller`
- [X] T009 [P] [US2] Adicionar ações de linha (**Parar processo** / **Retomar** e **Voltar processo** com seletor de estágios anteriores válidos) em `web/SistemaTenis/src/components/StateTable.jsx` e `web/SistemaTenis/src/pages/PipelineDashboard.jsx`
- [X] T010 [P] [US2] Adicionar testes unitários e HTTP cobrindo listagem por estado, pausa/retomada idempotente, rollback manual válido/inválido (`pending`) e proteção RBAC `admin` em `internal/api/handlers/handlers_test.go`

---

## Phase 5: User Story 3 - Controle Global do Pipeline e Autenticação Admin (Priority: P2)

**Goal**: Encadear Etapas 2–5 no `pipeline.Controller` (`Iniciar` / `Parar processo completo`) com cancelamento gracioso e tela de login administrativo em React.

- [X] T011 [US3] Encadear Etapas 2 (`queryGenerator`), 3 (`collector`), 4 (`validator`) e 5 (`vectorizer`) no runner do `pipeline.Controller` em `cmd/api/main.go` encaminhando eventos SSE ao vivo
- [X] T012 [P] [US3] Implementar `web/SistemaTenis/src/pages/LoginPage.jsx` e roteamento autenticado em `web/SistemaTenis/src/App.jsx`
- [X] T013 [US3] Integrar controles globais (**Iniciar processo completo** / **Parar processo completo**), indicador SSE e feed de eventos ao vivo no cabeçalho de `web/SistemaTenis/src/pages/PipelineDashboard.jsx`

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T014 Executar `go build ./...` e `go test -count=1 ./...` validando toda a suíte Go
- [X] T015 [P] Executar `npm run lint` e `npm run build` em `web/SistemaTenis/` validando o frontend React + TailwindCSS
- [X] T016 [P] Atualizar `docs/GAP_ANALYSIS.md` refletindo a implementação do Dashboard em Tempo Real (Seção 3.3) e Frontend de Controle
