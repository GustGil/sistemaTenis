---

description: "Task list for 010-rag-modalities-admin-evolution"
---

# Tasks: Evolução do Recomendador IA, Busca por Modalidade, Comparador, Pipeline de Coleta e Governança Admin

**Input**: Design documents from `/specs/010-rag-modalities-admin-evolution/`
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/api-v1.md`, `quickstart.md`

**Organization**: Tarefas organizadas por User Story (`US1`–`US4`) para permitir implementação, teste e entrega incremental independente (MVP = `US1`).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependência pendente)
- **[Story]**: User Story correspondente (`US1`, `US2`, `US3`, `US4`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Inicializar pacotes e constantes compartilhadas para a evolução do catálogo, settings e auditoria.

- [x] T001 Create standardized modality constants and normalization helper (`road_running`, `trail_running`, `basketball`, `training_gym`, `tennis_court`, `volleyball`, `casual_daily`) in `internal/models/modalities.go`
- [x] T002 [P] Create `internal/settings/doc.go` and package skeleton for runtime `system_settings`
- [x] T003 [P] Create `internal/audit/doc.go` and package skeleton for `chat_sessions` and `chat_turns`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Estender modelos de dados, interfaces de provedores, repositórios e índices MongoDB usados por múltiplas stories.

**⚠️ CRITICAL**: Concluir antes de iniciar as fases `US1`–`US4`.

- [x] T004 Extend `models.Tenis`, `models.Ratings`, `models.AthleteRef`, and add `StatusHumanVerification` (`"HUMAN_VERIFICATION"`) and `ConflictReason` in `internal/models/models.go`
- [x] T005 [P] Add `SystemSettings` (`similarity_threshold`, `commercial_priorities`) and `ChatSession` / `ChatTurn` structs in `internal/models/admin_rag.go`
- [x] T006 [P] Extend `internal/llm/provider.go` interfaces with query rewriting (`RewriteAndExtractQuery`), qualification response, token usage metadata, and enriched extraction fields
- [x] T007 Implement `internal/settings/repository.go` (`GetRuntimeSettings`, `SaveRuntimeSettings`, `EnsureIndexes`) with default `similarity_threshold = 0.70` and validation (`0.30..0.95`)
- [x] T008 [P] Implement `internal/audit/repository.go` (`CreateSession`, `AppendTurn`, `RecordFeedback`, `ListSessions`, `GetSessionDetail`, `EnsureIndexes`) for `chat_sessions` and `chat_turns`
- [x] T009 Update `internal/product/storage.go` (`EnsureIndexes` with `idx_shoe_modalities_status`, `ListFiltered` supporting `Modality` and `Search`, and `UpsertBasic`/`SaveExtractedSpecs` preserving new fields)
- [x] T010 Update `internal/vectorizer/vector_index.go` to include `modalities` filter field in `DefaultVectorIndexDefinitions` and exclude `HUMAN_VERIFICATION` from vector queries

**Checkpoint**: Modelos, repositórios base e contratos de interface prontos — User Stories podem avançar em paralelo.

---

## Phase 3: User Story 1 - Recomendador IA Qualificado, Aderência Dinâmica e Fontes (Priority: P1) 🎯 MVP

**Goal**: Entregar o fluxo completo do `/chat` autenticado com no máximo 1 rodada de qualificação, query rewriting + pré-filtros + re-ranking pelo threshold dinâmico, bônus comercial só no desempate, cardinalidade dinâmica (`1`/`2`/`3`), porcentagem de aderência, fontes e feedback *Útil*/*Não útil*.

**Independent Test**: Testar `/chat` com pedido vago (1 rodada de 2–3 perguntas), resposta qualificada retornando `1` (`>=90%`), `2` (`78–89%`) ou `3` (`<78%`) tênis com `adherence_pct` e fontes, fallback quando abaixo do threshold e persistência de feedback.

### Tests for User Story 1

- [x] T011 [P] [US1] Add unit tests for query rewriting, 1-round qualification, dynamic cardinality (1/2/3), technical adherence %, and commercial tie-break in `internal/rag/service_test.go`
- [x] T012 [P] [US1] Add HTTP contract tests for `POST /api/v1/chat/recommendations` (session, qualification, adherence) and `POST /api/v1/chat/turns/:turnId/feedback` in `internal/api/handlers/handlers_test.go`

### Implementation for User Story 1

- [x] T013 [US1] Implement `RewriteAndExtractQuery` and structured qualification/token-usage extraction in `internal/llm/gemini.go`
- [x] T014 [US1] Update `internal/rag/service.go` to read `settings.Repository` per request, enforce max 1 qualification round (`skip_qualification` support), apply metadata filters + `similarity_threshold`, compute technical `adherence_pct`, apply commercial `boost_weight` only for tie-breaking/ordering, enforce 1/2/3 cardinality, and record `ChatSession`/`ChatTurn` via `internal/audit`
- [x] T015 [US1] Update `internal/api/handlers/chat_handler.go` to accept `session_id` and `skip_qualification`, expose `POST /api/v1/chat/turns/:turnId/feedback`, and register routes in `cmd/api/main.go`
- [x] T016 [US1] Add `submitChatFeedback(turnId, feedback)` and `session_id` / `skip_qualification` support in `web/SistemaTenis/src/api/client.js`
- [x] T017 [US1] Update `web/SistemaTenis/src/pages/ChatPage.jsx` to support multi-turn session state, qualification prompt UI with "Recomendar direto" option, `adherence_pct` badge, clickable source links, and **Útil** / **Não útil** feedback buttons (PT/EN via `useI18n`)

**Checkpoint**: `US1` (MVP) funcional e testável ponta a ponta no `/chat`.

---

## Phase 4: User Story 2 - Busca por Modalidade, Ficha Rica de Produto e Comparador Lado a Lado (Priority: P2)

**Goal**: Habilitar filtragem por modalidade com contadores no catálogo (`/sneakers`), ficha enriquecida do tênis (badges de modalidade, descrição rica e seção *"Atletas que usam este modelo"*) e comparador lado a lado (2 a 4 modelos) com selo *"Melhor Escolha"*, vencedor por atributo, bloco *"Tênis ideal para..."* e pares sugeridos.

**Independent Test**: Selecionar modalidade no `/sneakers` e combinar com busca textual; abrir detalhe de produto verificando descrição rica + atletas; abrir `/compare` com 2+ modelos verificando vencedor geral, vencedor por atributo, *"Tênis ideal para..."* e sugestões de comparação.

### Tests for User Story 2

- [x] T018 [P] [US2] Add repository and handler tests for `GET /api/v1/sneakers?modality=&search=`, `GET /api/v1/sneakers/modalities`, and extended `POST /api/v1/sneakers/compare` in `internal/product/storage_test.go` and `internal/api/handlers/handlers_test.go`

### Implementation for User Story 2

- [x] T019 [US2] Implement `ListModalitiesWithCount(ctx)` in `internal/product/storage.go` counting only validated (`vectorized`) sneakers per canonical modality
- [x] T020 [US2] Add `GetModalities` (`GET /api/v1/sneakers/modalities`), extend `List` (`?modality=&search=`), and extend `Compare` (`overall_winner_id`, `attribute_winners`, `suggested_pairs`) in `internal/api/handlers/sneaker_handler.go`
- [x] T021 [P] [US2] Add `getSneakerModalities()` and update `listSneakers({ modality, search, ... })` in `web/SistemaTenis/src/api/client.js`
- [x] T022 [US2] Add interactive **Busca por Modalidade** bar (cards/pills with icon, label, count) + combined search and quick actions to compare/chat in `web/SistemaTenis/src/pages/CatalogPage.jsx`
- [x] T023 [P] [US2] Render modality badges, rich editorial description, *"Tênis ideal para..."*, and **"Atletas que usam este modelo"** section with image fallback in `web/SistemaTenis/src/pages/SneakerDetailPage.jsx`
- [x] T024 [US2] Redesign `web/SistemaTenis/src/pages/ComparePage.jsx` with side-by-side cards (2 to 4 models), `"Melhor Escolha"` winner highlight, per-attribute winner indicator, `"Tênis ideal para..."` block, and `"Comparações recomendadas"` selector

**Checkpoint**: `US2` funcional e testável de forma independente no catálogo, detalhe e comparador.

---

## Phase 5: User Story 3 - Fila de Verificação Humana e Extração Enriquecida no Pipeline (Priority: P3)

**Goal**: Capturar descrição editorial, `ideal_for`, `modalities` e `athletes` na coleta; reter itens com conflitos/dados críticos ausentes em `HUMAN_VERIFICATION` com `conflict_reason`; e disponibilizar a aba **Verificação Humana** no `/admin` com edição manual, **Aprovar** (publica + vetoriza) e **Reprovar** (descarta extração e re-enfileira).

**Independent Test**: Simular validação com conflito gerando `HUMAN_VERIFICATION` (ausente do catálogo público); editar e aprovar item no `/admin` verificando transição para vetorização; reprovar item verificando retorno à fila de coleta.

### Tests for User Story 3

- [x] T025 [P] [US3] Add unit tests for `HUMAN_VERIFICATION` retention in `internal/validator/service_test.go` and approve/reject endpoints in `internal/api/handlers/handlers_test.go`

### Implementation for User Story 3

- [x] T026 [US3] Extend extraction prompt and JSON Schema in `internal/promptGenerator/` and `internal/llm/gemini.go` (`ExtractAndEvaluateSpecs`) to extract `editorial_description`, `ideal_for`, `modalities`, and `athletes`
- [x] T027 [US3] Update `internal/collector/service.go` and `internal/validator/service.go` to detect source conflicts or missing critical specs and persist `status: "HUMAN_VERIFICATION"` + `conflict_reason` instead of advancing to `data fully collected`
- [x] T028 [US3] Implement `ListHumanVerification`, `ApproveHumanVerification`, and `RejectHumanVerification` repository methods in `internal/product/storage.go` (emitting SSE events and triggering vectorization on approve)
- [x] T029 [US3] Add `GET /api/v1/pipeline/human-verification`, `POST /api/v1/pipeline/human-verification/:id/approve`, and `POST /api/v1/pipeline/human-verification/:id/reject` in `internal/api/handlers/pipeline_handler.go`
- [x] T030 [US3] Add API client helpers and build the **Verificação Humana** tab (list, `conflict_reason` alert, editable fields, Approve/Reject actions) in `web/SistemaTenis/src/api/client.js` and `web/SistemaTenis/src/pages/PipelineDashboard.jsx`

**Checkpoint**: `US3` funcional e isolando registros duvidosos até revisão humana no `/admin`.

---

## Phase 6: User Story 4 - Governança Admin em Tempo Real, Raio-X RAG e Auditoria de Conversas (Priority: P4)

**Goal**: Expor configurações em tempo real (`system_settings` com slider de rigor `similarity_threshold` e regras comerciais de marcas sem redeploy), aba de **Auditoria de Conversas** com 5 filtros e inspeção completa, e painel lateral **Raio-X RAG** exclusivo para admins no `/chat`.

**Independent Test**: Alterar slider e priorização comercial no `/admin` e confirmar efeito imediato no próximo turno do `/chat`; confirmar que admin vê painel lateral com chunks + latência `ms` no `/chat` e usuário comum não; testar os 5 filtros e detalhe na Auditoria.

### Tests for User Story 4

- [x] T031 [P] [US4] Add admin-only RBAC and contract tests for `GET/PUT /api/v1/admin/settings`, `GET /api/v1/admin/chat-audits` (5 filters), `GET /api/v1/admin/chat-audits/:sessionId`, and `rag_diagnostics` visibility in `internal/api/handlers/handlers_test.go`

### Implementation for User Story 4

- [x] T032 [US4] Populate `rag_diagnostics` (`rewritten_query`, `similarity_threshold`, `chunks`, `latency`) in `internal/api/handlers/chat_handler.go` strictly when `user.role == "admin"`
- [x] T033 [P] [US4] Create `internal/api/handlers/admin_handler.go` implementing `GetSettings`, `UpdateSettings`, `ListChatAudits`, and `GetChatAuditDetail` under admin middleware and wire in `cmd/api/main.go`
- [x] T034 [US4] Add `getAdminSettings`, `updateAdminSettings`, `listChatAudits`, and `getChatAuditDetail` in `web/SistemaTenis/src/api/client.js`
- [x] T035 [US4] Add right-side real-time **Raio-X RAG** drawer/panel (chunks, similarity scores, `vector_search_ms`, `llm_generation_ms`, `total_ms`) visible only when `user?.role === 'admin'` in `web/SistemaTenis/src/pages/ChatPage.jsx`
- [x] T036 [US4] Add **Guardrails & Regras Comerciais** tab (slider `similarity_threshold` + brand boost rules) and **Auditoria de Conversas** tab (5 quick filters + session inspector showing history, RAG flow, chunks/scores, tokens, latency) in `web/SistemaTenis/src/pages/PipelineDashboard.jsx`

**Checkpoint**: `US4` funcional com governança sem redeploy e observabilidade completa.

---

## Phase 7: Polish & Cross-Cutting Concerns (RF11)

**Purpose**: Revisão geral de UI/UX, consistência PT/EN, acessibilidade e validação final de ponta a ponta.

- [x] T037 [P] Audit and standardize spacing, typography hierarchy, contrast, loading skeletons, empty states, action toasts/badges, and mobile responsiveness across `CatalogPage.jsx`, `SneakerDetailPage.jsx`, `ComparePage.jsx`, `ChatPage.jsx`, and `PipelineDashboard.jsx`
- [x] T038 [P] Update bilingual dictionary and unit tests for all new UI strings in `web/SistemaTenis/src/i18n/translations.js` and `web/SistemaTenis/src/utils/frontend.test.js`
- [x] T039 Run full validation suite (`go test ./...`, `npm --prefix "web\SistemaTenis" run lint`, `npm --prefix "web\SistemaTenis" test`, `npm --prefix "web\SistemaTenis" run build`) and verify scenarios in `specs/010-rag-modalities-admin-evolution/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)** → **Phase 2 (Foundational)**: bloqueia todas as stories.
- **Phases 3–6 (`US1`–`US4`)**: todas dependem apenas da Phase 2 e podem avançar em paralelo ou em ordem de prioridade (`US1` → `US2` → `US3` → `US4`).
- **Phase 7 (Polish / RF11)**: executa após conclusão das stories desejadas.

### Parallel Execution Examples

- **Phase 2**: `T004`, `T005`, `T006` em paralelo; depois `T007`, `T008`, `T009`, `T010`.
- **US1**: `T011` + `T012` em paralelo antes da implementação; depois backend (`T013`–`T015`) e cliente frontend (`T016`).
- **US2**: `T019`–`T020` (backend) em paralelo com `T021`–`T023` (frontend catálogo e detalhe).
- **US3 & US4**: podem ser desenvolvidas por frentes paralelas após a Phase 2, convergindo apenas na adição das abas em `PipelineDashboard.jsx`.

---

## Implementation Strategy

### MVP First (User Story 1)
1. Completar Phase 1 (Setup) + Phase 2 (Foundational).
2. Entregar Phase 3 (`US1` — Recomendador IA qualificado, aderência `%`, cardinalidade `1`/`2`/`3`, fontes e feedback).
3. Validar `US1` de forma independente antes de expandir para `US2`–`US4`.

### Incremental Delivery
- Entrega 1 (MVP): `US1` (`/chat` evoluído)
- Entrega 2: `US2` (Modalidades + Ficha Rica + Comparador)
- Entrega 3: `US3` (Extração enriquecida + Fila Verificação Humana)
- Entrega 4: `US4` (Guardrails em tempo real + Raio-X Admin + Auditoria) + Phase 7 (Revisão UI/UX RF11)
