---

description: "Task list for Backend REST API, Auth & Pipeline Control"
---

# Tasks: API Backend REST, Autenticação e Controle do Pipeline

**Input**: Design documents from `specs/003-backend-rest-api/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/data-model.md), [openapi-summary.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/contracts/openapi-summary.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (`httptest` para handlers Gin, middlewares RBAC, serviço auth, controlador idempotente do pipeline e comparador).

**Organization**: Tarefas organizadas por User Story (`US1`–`US4`) para entrega incremental e testável de forma independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependência de tarefas incompletas)
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`, `US4`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Dependências HTTP/JWT e estrutura de pacotes da API.

- [X] T001 Adicionar dependências `github.com/gin-gonic/gin` e `github.com/golang-jwt/jwt/v5` em `go.mod` e sincronizar `go.sum`
- [X] T002 [P] Criar estrutura de pacotes `internal/auth/`, `internal/care/`, `internal/pipeline/`, `internal/api/middleware/`, `internal/api/handlers/` e `cmd/api/`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Modelos compartilhados, envelope padrão de resposta HTTP e utilitários de roteamento bloqueantes para todas as stories.

**⚠️ CRITICAL**: Nenhuma User Story pode iniciar antes da conclusão desta fase.

- [X] T003 Evoluir `internal/models/models.go` adicionando `Ratings` (inteiros `0–100`: `Cushioning`, `Grip`, `Comfort`, `Weight`, `Durability`), `Brand`, `PriceCents` em `Tenis`, além das structs `User` (`Role` `"user"`/`"admin"`, `PasswordHash` `json:"-"`) e `CareGuide`
- [X] T004 [P] Implementar envelope padrão de resposta JSON (`Success`, `SuccessWithMeta`, `Error`) e mapeamento consistente de códigos HTTP em `internal/api/response.go`
- [X] T005 [P] Implementar estrutura base do router Gin (`gin.New()`, `gin.Recovery()`, logger estruturado e registro modular de rotas `/health` e `/api/v1/*`) em `internal/api/router.go`

**Checkpoint**: Fundação pronta — User Stories podem iniciar.

---

## Phase 3: User Story 1 - Autenticação Segura e RBAC (Priority: P1) 🎯 MVP

**Goal**: Cadastro (`role = "user"` padrão), login emitindo JWT em cookie `HttpOnly`/`Secure`/`SameSite=Lax`, logout idempotente, `/auth/me` e middlewares `RequireAuth` (`401`) e `RequireAdmin` (`403`).

**Independent Test**: Testar via `httptest` registro, tentativa de e-mail duplicado (`409`), login verificando flags do cookie `Set-Cookie`, acesso negado (`401` sem cookie, `403` para `role = "user"` em rota admin) e logout idempotente.

### Tests for User Story 1

- [X] T006 [P] [US1] Criar testes unitários de hash bcrypt, geração/validação de JWT e registro duplicado em `internal/auth/service_test.go`
- [X] T007 [P] [US1] Criar testes `httptest` para middlewares `RequireAuth` (`401`) e `RequireAdmin` (`403` vs `200`) em `internal/api/middleware/auth_test.go`

### Implementation for User Story 1

- [X] T008 [P] [US1] Implementar `UserRepository` e `MongoUserRepository` (índice único `uniq_user_email` em `email` normalizado) em `internal/auth/repository.go`
- [X] T009 [US1] Implementar `AuthService` (`Register`, `Login`, `VerifyToken`) com `bcrypt` e `jwt/v5` em `internal/auth/service.go`
- [X] T010 [US1] Implementar middlewares `RequireAuth` (leitura de cookie `trainki_session`) e `RequireAdmin` (`403 Forbidden`) em `internal/api/middleware/auth.go`
- [X] T011 [US1] Implementar `AuthHandler` (`POST /auth/register`, `POST /auth/login` com cookie `HttpOnly`/`SameSite=Lax`/`Secure` configurável, `POST /auth/logout` idempotente, `GET /auth/me`) em `internal/api/handlers/auth_handler.go`

**Checkpoint**: Autenticação e RBAC operacionais e testados via `httptest`.

---

## Phase 4: User Story 2 - Catálogo Filtrado, Comparador e CRUD Idempotente (Priority: P1)

**Goal**: Listagem paginada com filtros (`category`, `brand`, `min_price_cents`, `max_price_cents`, ratings mínimos `0–100`), busca por ID, comparador (`>= 2` IDs distintos com `winners`), criação idempotente (`201`/`200`), atualização (`PUT`) e remoção (`DELETE` limpando `search_queries`).

**Independent Test**: Testar via `httptest` com repositório fake todos os filtros, validações de rating fora de `0–100`, comparador, criação idempotente (`201` na primeira chamada e `200` na repetida), `PUT` e `DELETE` protegidos por `RequireAdmin`.

### Tests for User Story 2

- [X] T012 [P] [US2] Criar testes `httptest` para `SneakerHandler` (listagem filtrada/paginada, validação `0–100`, comparador com `< 2` IDs e `winners`, `POST` idempotente `201`/`200`, `PUT` e `DELETE`) em `internal/api/handlers/handlers_test.go`

### Implementation for User Story 2

- [X] T013 [US2] Estender `ShoeRepository` e `MongoShoeRepository` com `ListFiltered(ctx, SneakerFilter)`, `FindByIDs(ctx, ids)`, `FindByURL(ctx, url)` e índice `idx_shoe_catalog_filter` em `internal/product/storage.go`
- [X] T014 [US2] Implementar `SneakerHandler` (`GET /sneakers`, `GET /sneakers/:id`, `GET /sneakers/compare`, `POST /sneakers` retornando `201`/`200`, `PUT /sneakers/:id`, `DELETE /sneakers/:id`) com binding estrito na borda em `internal/api/handlers/sneaker_handler.go`

**Checkpoint**: Catálogo completo, comparador e CRUD idempotente funcionais.

---

## Phase 5: User Story 3 - Controle Idempotente do Pipeline e SSE (Priority: P2)

**Goal**: Controle exclusivo e idempotente (`Start`/`Stop`/`Status`) com cancelamento gracioso por `context.Context` e `Broker` SSE transmitindo `PipelineEvent` sem vazamento de assinantes.

**Independent Test**: Testar `Controller` sob concorrência (`Start` duplo não duplica worker, `Stop` duplo não falha, desconexão SSE remove assinante) e endpoints `/pipeline/start`, `/pipeline/stop`, `/pipeline/status`, `/pipeline/events` via `httptest`.

### Tests for User Story 3

- [X] T015 [P] [US3] Criar testes unitários de concorrência e idempotência do `Controller` e `Broker` SSE em `internal/pipeline/controller_test.go`
- [X] T016 [P] [US3] Adicionar testes `httptest` para `/pipeline/start`, `/pipeline/stop`, `/pipeline/status` e stream `/pipeline/events` em `internal/api/handlers/handlers_test.go`

### Implementation for User Story 3

- [X] T017 [US3] Implementar `pipeline.Controller` (`sync.Mutex`, `Start`, `Stop`, `Status`, `Broker` pub/sub para `queryGenerator.PipelineEvent`) em `internal/pipeline/controller.go`
- [X] T018 [US3] Implementar `PipelineHandler` (`POST /pipeline/start`, `POST /pipeline/stop`, `GET /pipeline/status`, `GET /pipeline/events` SSE) protegido por `RequireAdmin` em `internal/api/handlers/pipeline_handler.go`

**Checkpoint**: Controle operacional e streaming SSE em tempo real operacionais.

---

## Phase 6: User Story 4 - Guias de Cuidados, Healthcheck e Composition Root (Priority: P3)

**Goal**: Módulo de guias de cuidados (`GET /api/v1/care-guides`), healthcheck (`GET /health`) e entrypoint `cmd/api/main.go` com inicialização de índices e graceful shutdown.

**Independent Test**: Testar `CareHandler` e `HealthHandler` via `httptest` e compilar `cmd/api/main.go`.

### Tests for User Story 4

- [X] T019 [P] [US4] Adicionar testes `httptest` para `CareHandler` e `HealthHandler` (up/down) em `internal/api/handlers/handlers_test.go`

### Implementation for User Story 4

- [X] T020 [P] [US4] Implementar `CareGuideRepository` e `CareService` (índice único `uniq_care_material` e filtro opcional por `material`) em `internal/care/repository.go` e `internal/care/service.go`
- [X] T021 [P] [US4] Implementar `CareHandler` (`GET /care-guides`) e `HealthHandler` (`GET /health`) em `internal/api/handlers/care_handler.go` e `internal/api/handlers/health_handler.go`
- [X] T022 [US4] Implementar composition root e servidor HTTP com graceful shutdown em `cmd/api/main.go` e conectar todas as rotas em `internal/api/router.go`

**Checkpoint**: Servidor API completo compilando e todas as rotas conectadas.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Validação final de build, testes e atualização do `GAP_ANALYSIS.md`.

- [X] T023 Executar `go build ./...` e `go test -count=1 -v ./...` validando toda a suíte unitária e compilação dos 4 binários (`basicCollector`, `searchAgent`, `databaseTest`, `api`)
- [X] T024 [P] Atualizar `docs/GAP_ANALYSIS.md` refletindo a implementação da API REST (Gin), Auth JWT/RBAC, CRUD exposto, Comparador, Controle `start`/`stop` + SSE e Guias de Cuidados

---

## Dependencies & Execution Order

- **Phase 1 (Setup)** → **Phase 2 (Foundational)** → **Phases 3, 4, 5, 6 (`US1`–`US4`)** → **Phase 7 (Polish)**.
- `US1` (Auth/RBAC) bloqueia a proteção das rotas de `US2` e `US3` no router (`T022`), mas os handlers e serviços de `US2`, `US3` e `US4` podem ser desenvolvidos e testados em paralelo após Phase 2.
