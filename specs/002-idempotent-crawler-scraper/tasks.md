---

description: "Task list for Idempotent Crawler, Scraper, and MongoDB Persistence"
---

# Tasks: Coleta Básica Idempotente (Crawler, Scraper e Persistência)

**Input**: Design documents from `specs/002-idempotent-crawler-scraper/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/data-model.md), [crawler-scraper-repository.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/contracts/crawler-scraper-repository.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (testes `httptest` sem rede externa para Crawler/Scraper, testes unitários de idempotência/isolamento e testes de integração CRUD no MongoDB).

**Organization**: Tarefas organizadas por User Story (`US1`–`US4`) para entrega incremental e testável de forma independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependência de tarefas incompletas)
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`, `US4`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Preparação de conexão segura e evolução compatível do modelo `Tenis`.

- [X] T001 Adicionar `ConnectWithError(ctx context.Context) error` em `repository/repository.go` retornando erros explícitos (sem `panic` nem retorno silencioso) e preservando `Connect()` legado
- [X] T002 [P] Adicionar campo opcional `CreatedAt time.Time` (`bson:"created_at,omitempty"`) em `models.Tenis` mantendo compatibilidade com `UpdatedAt` e campos existentes em `internal/models/models.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Contrato do repositório `ShoeRepository` e índices únicos na coleção `shoe` bloqueantes para todas as stories.

**⚠️ CRITICAL**: Nenhuma User Story pode iniciar antes da conclusão desta fase.

- [X] T003 Definir interface `ShoeRepository` (`EnsureIndexes`, `UpsertBasic`, `GetByID`, `ListKnownURLs`, `Update`, `DeleteByID`) e struct `MongoShoeRepository` em `internal/product/storage.go`
- [X] T004 Implementar `EnsureIndexes(ctx)` criando índice único `uniq_shoe_url` (`{ url: 1 }`) e índice `idx_shoe_status` (`{ status: 1 }`) na coleção `shoe` em `internal/product/storage.go`

**Checkpoint**: Fundação pronta — implementação das User Stories pode prosseguir.

---

## Phase 3: User Story 1 - Descoberta Idempotente e Normalizada de URLs (Crawler) (Priority: P1) 🎯 MVP

**Goal**: Eliminar estado global mutável do Crawler, normalizar URLs canônicas, aplicar limite `MaxPages` e domínios permitidos por instância, e ignorar URLs já cadastradas.

**Independent Test**: Executar `Crawler.Crawl(ctx)` contra servidor `httptest` com links de navegação, produtos inéditos, links com `#fragment` e `KnownURLs`, validando saída deduplicada e zero vazamento de estado entre execuções sequenciais.

### Tests for User Story 1

- [X] T005 [P] [US1] Criar testes unitários e `httptest` para `Crawler` (normalização de URL, limite `MaxPages`, exclusão de `KnownURLs`, isolamento de domínios e duas execuções sequenciais sem vazamento de estado) em `internal/crawler/crawler_test.go`

### Implementation for User Story 1

- [X] T006 [P] [US1] Refatorar `internal/crawler/parse.go` adicionando `NormalizeURL` canônica (trim, lowercase em scheme/host, remoção de `#fragment` e barra final redundante) e classificadores padrão configuráveis (`DefaultIsProduct`, `DefaultIsNavLink`)
- [X] T007 [US1] Refatorar `internal/crawler/service.go`, `internal/crawler/collector.go`, `internal/crawler/visitor.go` e `internal/crawler/storage.go` para struct `Crawler` com `Config` explícita e estado interno isolado (removendo todas as variáveis globais mutáveis)

**Checkpoint**: Crawler isolado e testável de forma independente via `httptest`.

---

## Phase 4: User Story 2 - Extração Estruturada e Descarte de HTML Bruto (Scraper) (Priority: P1)

**Goal**: Extrair nome, categoria normalizada, preço e URL canônica usando clone isolado do collector por URL (`c.Clone()`), validar campos obrigatórios, atribuir status `"pending"` e descartar HTML bruto imediatamente.

**Independent Test**: Executar `Scraper.ScrapeProduct` e `Scraper.ScrapeAndSave` contra servidor `httptest` com páginas válidas, páginas sem nome e erros HTTP 404/500, confirmando ausência de acúmulo de callbacks e isolamento de falhas por URL.

### Tests for User Story 2

- [X] T008 [P] [US2] Criar testes `httptest` para `Scraper` (extração válida com status `"pending"`, múltiplas URLs sequenciais sem vazamento de callbacks `OnHTML`, rejeição de produto sem nome e isolamento de erro HTTP no lote) em `internal/scraper/scraper_test.go`

### Implementation for User Story 2

- [X] T009 [US2] Refatorar `internal/scraper/collector.go` e `internal/scraper/extract.go` para struct `Scraper` utilizando `c.Clone()` por requisição, validação obrigatória (`Name != ""`, `Url != ""`), status `"pending"` e descarte imediato do HTML bruto
- [X] T010 [US2] Refatorar `internal/scraper/service.go` implementando `ScrapeAndSave(ctx, urls, repo)` com isolamento de falhas por URL, respeito a `ctx.Err()` e retorno de `ScrapeResult` (`Total`, `Saved`, `Failed`)

**Checkpoint**: Crawler + Scraper funcionais e testáveis sem rede externa.

---

## Phase 5: User Story 3 - Persistência Idempotente e CRUD Completo no Repositório (Priority: P2)

**Goal**: Implementar persistência *insert-if-absent* (`$setOnInsert` exclusivo por `url` canônica) e completar todas as operações CRUD (`GetByID`, `ListKnownURLs`, `Update`, `DeleteByID` com remoção das queries vinculadas em `search_queries` por `sneaker_id`).

**Independent Test**: Executar testes de validação e integração MongoDB comprovando que `UpsertBasic` repetido mantém 1 documento sem sobrescrever campos/status existentes, e que `GetByID`, `Update` e `DeleteByID` (incluindo limpeza de `search_queries`) funcionam com erros explícitos para IDs inexistentes.

### Tests for User Story 3

- [X] T011 [P] [US3] Criar testes de validação de entrada e de integração CRUD/idempotência (`UpsertBasic` *insert-if-absent*, `GetByID`, `ListKnownURLs`, `Update`, `DeleteByID` removendo também `search_queries` vinculadas) em `internal/product/storage_test.go`

### Implementation for User Story 3

- [X] T012 [US3] Implementar `UpsertBasic` (`UpdateOne` com `SetUpsert(true)` e `$setOnInsert` exclusivo preservando documentos já existentes) e `ListKnownURLs` em `internal/product/storage.go`
- [X] T013 [US3] Implementar `GetByID`, `Update` (verificando `MatchedCount == 0`) e `DeleteByID` (removendo fisicamente em `shoe` e removendo queries vinculadas em `search_queries` por `sneaker_id`) em `internal/product/storage.go`

**Checkpoint**: Repositório completo com CRUD e idempotência validados.

---

## Phase 6: User Story 4 - Qualidade de Código, Orquestração CLI e Observabilidade (Priority: P3)

**Goal**: Integrar Crawler, Scraper e `MongoShoeRepository` no entrypoint `cmd/basicCollector/main.go` com `context.Context`, cancelamento seguro, tratamento explícito de erros (zero `panic`) e logs estruturados, mantendo compatibilidade dos helpers legados.

**Independent Test**: Compilar e executar testes completos (`go build ./...`, `go test -count=1 -v ./...`) verificando zero `panic` nos fluxos refatorados e preservação de `cmd/searchAgent`.

### Implementation for User Story 4

- [X] T014 [US4] Atualizar `cmd/basicCollector/main.go` para usar `repository.ConnectWithError`, `EnsureIndexes`, `ListKnownURLs`, `crawler.NewCrawler`, `scraper.NewScraper`, `ScrapeAndSave` e `Disconnect()` com tratamento explícito de erros e `signal.NotifyContext`
- [X] T015 [P] [US4] Preservar funções legadas de `internal/product/storage.go` (`SaveBasic`, `GetShoesByParam`) apenas como wrappers compatíveis ou garantir que nenhum caller ativo quebre durante a transição

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Verificação final de compilação, testes e atualização de status no `GAP_ANALYSIS.md`.

- [X] T016 Executar `go build ./...` e `go test -count=1 -v ./...` validando todos os pacotes e cenários de `specs/002-idempotent-crawler-scraper/quickstart.md`
- [X] T017 [P] Atualizar `docs/GAP_ANALYSIS.md` refletindo a conclusão da Etapa 1 idempotente e CRUD completo (`DELETE`)

---

## Dependencies & Execution Order

- **Phase 1 (Setup)**: Sem dependências.
- **Phase 2 (Foundational)**: Depende da Phase 1 — bloqueia `US1`–`US4`.
- **Phase 3 (`US1` - Crawler)** e **Phase 4 (`US2` - Scraper)**: Podem rodar em paralelo após Phase 2 (`US2` consome `product.ShoeRepository` definido na Phase 2).
- **Phase 5 (`US3` - Repositório CRUD)**: Depende da Phase 2 e pode rodar em paralelo com `US1`/`US2`.
- **Phase 6 (`US4` - Integração CLI)**: Depende de `US1`, `US2` e `US3`.
- **Phase 7 (Polish)**: Depende de todas as stories concluídas.
