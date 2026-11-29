---

description: "Task list for Automated Sneaker Search Query Storage"
---

# Tasks: Armazenamento Automatizado de Queries de Busca

**Input**: Design documents from `specs/001-automated-query-storage/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/data-model.md), [query-generation-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/contracts/query-generation-contracts.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (testes unitários determinísticos com mocks/fakes, testes de idempotência, validação de JSON Schema e integração com MongoDB).

**Organization**: Tarefas agrupadas por User Story (`US1`–`US4`) para permitir implementação e validação incremental independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependência de tarefas incompletas)
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`, `US4`)

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Preparação de dependências, correção do ciclo de conexão existente e estrutura de pacotes Go.

- [X] T001 Adicionar dependência do SDK oficial do Google Gemini (`google.golang.org/genai`) em `go.mod` e atualizar `go.sum`
- [X] T002 Corrigir o bug de desconexão em `Disconnect()` (`if client == nil { return nil }`) preservando `Connect()`, `InsertAny`, `ProjectionAny` e `GetAnyByID` em `repository/repository.go`
- [X] T003 [P] Criar estrutura de pacotes `internal/llm/` e `internal/queryStorage/` conforme `plan.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Modelos, contratos de interface, prompt agnóstico de SDK, índices MongoDB e eventos estruturados exigidos por todas as stories.

**⚠️ CRITICAL**: Nenhuma User Story pode iniciar antes da conclusão desta fase.

- [X] T004 Adicionar constantes de status (`StatusPending`, `StatusGeneratedQueries`, `QueryStatusPendingSearch`, `QueryStatusExecuted`, `QueryStatusArchived`) e struct `SearchQuery` (`ID`, `SneakerID bson.ObjectID` obrigatório, `Query`, `NormalizedQuery`, `Status`, `GenerationBatchID`, `CreatedAt`, `UpdatedAt`) preservando `Tenis` (sem espelhamento de array) em `internal/models/models.go`
- [X] T005 [P] Definir interface `LLMProvider` (`GenerateSearchQueries(ctx context.Context, sneaker models.Tenis) ([]string, error)`) em `internal/llm/provider.go`
- [X] T006 [P] Refatorar `internal/promptGenerator/prompt.go` para retornar prompt agnóstico de SDK (removendo acoplamento `ollamago`) e corrigir a ordem invertida dos argumentos `Category` e `Price` em `fmt.Sprintf`
- [X] T007 [P] Definir `PipelineEvent` (`Timestamp`, `Stage`, `SneakerID`, `Status`, `BatchID`, `Count`, `Error`) e emissor estruturado em `internal/queryGenerator/events.go`
- [X] T008 Definir interface `QueryRepository` e implementar `EnsureIndexes(ctx)` criando índice único parcial `{ sneaker_id: 1, normalized_query: 1 }` (`status in ["pending_search", "executed"]`) e índice `{ sneaker_id: 1, status: 1 }` na coleção `search_queries` em `internal/queryStorage/repository.go`

**Checkpoint**: Fundação pronta — implementação das User Stories pode prosseguir.

---

## Phase 3: User Story 1 - Geração Automatizada e Armazenamento Vinculado de Queries (Priority: P1) 🎯 MVP

**Goal**: Gerar automaticamente queries via Gemini (Structured Outputs) para cada tênis `"pending"`, persistir cada query na coleção `search_queries` com referência obrigatória `sneaker_id` e avançar o tênis para `"generated queries"`.

**Independent Test**: Executar o fluxo com tênis `"pending"` (com mock de `LLMProvider` em unit test e/ou `go run ./cmd/searchAgent`) e validar que todas as queries em `search_queries` referenciam o `sneaker_id` correto e o tênis avançou para `"generated queries"`.

### Tests for User Story 1

- [X] T009 [P] [US1] Criar testes unitários de formatação do prompt (verificando ordem correta de `Name`, `Category`, `Price`, `Url`) em `internal/promptGenerator/prompt_test.go`
- [X] T010 [P] [US1] Criar testes unitários do fluxo principal (geração em lote `"pending"`, vínculo obrigatório `sneaker_id`, transição para `"generated queries"` e caso vazio sem erros) com mocks de `LLMProvider` e `QueryRepository` em `internal/queryGenerator/queryGenerator_test.go`

### Implementation for User Story 1

- [X] T011 [P] [US1] Implementar `GeminiProvider` em `internal/llm/gemini.go` utilizando `ResponseMIMEType: "application/json"` e JSON Schema estrito (`required: ["queries"]`, `minItems: 1`, `minLength: 3`, `additionalProperties: false`)
- [X] T012 [US1] Implementar `FindPendingSneakers`, `UpsertQueries` (definindo `sneaker_id`, `status: "pending_search"`, `generation_batch_id`, `created_at`, `updated_at`) e `MarkSneakerGenerated` (filtro condicional `{ _id: sneakerID, status: "pending" }`) em `internal/queryStorage/repository.go`
- [X] T013 [US1] Implementar serviço orquestrador `Service.ProcessPending(ctx)` em `internal/queryGenerator/queryGenerator.go` iterando tênis `"pending"`, acionando `LLMProvider`, persistindo queries vinculadas e atualizando status do tênis
- [X] T014 [US1] Atualizar `cmd/searchAgent/main.go` para carregar `.env` (`MONGOSTRING`, `GEMINI_API_KEY`), garantir índices (`EnsureIndexes`), injetar `GeminiProvider` e `QueryRepository` e executar `ProcessPending` com `context.Context`

**Checkpoint**: User Story 1 funcional e testável de forma independente (MVP operacional).

---

## Phase 4: User Story 2 - Execução Idempotente e Deduplicação por Tênis (Priority: P2)

**Goal**: Garantir que reexecuções ou listas com duplicatas normalizadas não gerem queries duplicadas por tênis e que regenerações arquivem queries anteriores (`archived`) antes de ativar as novas.

**Independent Test**: Reexecutar `ProcessPending` sobre o mesmo tênis e sobre listas com variações de espaço/caixa, verificando 0 duplicatas em `search_queries`, além de validar que regeneração explícita marca queries anteriores como `archived`.

### Tests for User Story 2

- [X] T015 [P] [US2] Adicionar testes unitários de normalização (`TrimSpace`, colapso de espaços, `ToLower`), deduplicação em lote e arquivamento em regeneração em `internal/queryGenerator/queryGenerator_test.go`
- [X] T016 [P] [US2] Criar testes de integração de idempotência (`UpsertQueries` repetido e `ArchiveActiveBySneaker` com índice único parcial) em `internal/queryStorage/repository_test.go`

### Implementation for User Story 2

- [X] T017 [US2] Implementar função pura `NormalizeAndDeduplicate(raw []string)` (removendo vazias, aplicando trim/colapso de espaços e deduplicando por chave `normalized_query`) em `internal/queryGenerator/queryGenerator.go`
- [X] T018 [US2] Implementar `ArchiveActiveBySneaker(ctx, sneakerID)` (atualizando `status` de `pending_search`/`executed` para `archived` com `updated_at`) em `internal/queryStorage/repository.go`
- [X] T019 [US2] Integrar modo de regeneração explícita (`RegenerateForSneaker(ctx, sneakerID)`) arquivando queries ativas antes do *upsert* das novas em `internal/queryGenerator/queryGenerator.go`

**Checkpoint**: Idempotência, deduplicação e arquivamento validados sem duplicidade.

---

## Phase 5: User Story 3 - Consulta e Rastreabilidade de Queries por Tênis (Priority: P2)

**Goal**: Permitir recuperar todas as queries armazenadas para um `sneaker_id` específico, filtrando por estado de execução (`pending_search`, `executed`, `archived`) e expondo metadados de criação/lote.

**Independent Test**: Inserir queries para dois tênis distintos e consultar `FindBySneakerID` com e sem filtro `onlyPending`, confirmando isolamento exato por `sneaker_id` e presença dos timestamps.

### Tests for User Story 3

- [X] T020 [P] [US3] Adicionar testes de integração para `FindBySneakerID` (filtro por `sneaker_id` e flag `onlyPending`) em `internal/queryStorage/repository_test.go`

### Implementation for User Story 3

- [X] T021 [US3] Implementar `FindBySneakerID(ctx, sneakerID, onlyPending)` ordenando por `created_at` e filtrando por `status: "pending_search"` quando `onlyPending == true` em `internal/queryStorage/repository.go`
- [X] T022 [US3] Expor método de consulta `GetQueriesBySneaker(ctx, sneakerID, onlyPending)` no serviço em `internal/queryGenerator/queryGenerator.go` para consumo futuro pela Etapa 3 (Collector) e API

**Checkpoint**: Rastreabilidade e consulta por `sneaker_id` operacionais.

---

## Phase 6: User Story 4 - Validação Estrutural e Isolamento de Falhas (Priority: P3)

**Goal**: Rejeitar respostas vazias ou inválidas antes de tocar no banco e isolar falhas por tênis em lote, mantendo tênis com erro em `"pending"` com 0 queries parciais gravadas.

**Independent Test**: Simular erro de rede ou resposta vazia do `LLMProvider` para o primeiro tênis de um lote de dois tênis `"pending"` e confirmar que o primeiro permanece `"pending"` com 0 queries e o segundo avança para `"generated queries"`.

### Tests for User Story 4

- [X] T023 [P] [US4] Adicionar testes unitários de falha isolada em lote, resposta vazia/inválida do `LLMProvider`, nome de tênis vazio e emissão de `PipelineEvent` de erro em `internal/queryGenerator/queryGenerator_test.go`

### Implementation for User Story 4

- [X] T024 [US4] Implementar validação pré-chamada (`sneaker.Name != ""`) e validação pós-LLM (rejeitar lista vazia após `NormalizeAndDeduplicate`) antes de qualquer escrita em `internal/queryGenerator/queryGenerator.go`
- [X] T025 [US4] Garantir isolamento de erro por item no loop em lote de `ProcessPending`, emitindo `PipelineEvent` com `Status: "failed"` e mantendo o tênis em `"pending"` em `internal/queryGenerator/queryGenerator.go`

**Checkpoint**: Todas as User Stories (`US1`–`US4`) implementadas, isoladas e testáveis.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Verificação final de qualidade, testes completos e alinhamento documental.

- [X] T026 [P] Verificar preservação da Etapa 1 executando compilação de `cmd/basicCollector/main.go` (`go build ./...`)
- [X] T027 Executar suíte completa de testes unitários e de integração (`go test -v ./...`) conforme `specs/001-automated-query-storage/quickstart.md`
- [X] T028 [P] Atualizar `docs/GAP_ANALYSIS.md` marcando o progresso da Etapa 2 após conclusão da implementação

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: Sem dependências — inicia imediatamente.
- **Phase 2 (Foundational)**: Depende da Phase 1 — **BLOQUEIA** todas as User Stories.
- **Phase 3 (US1 - P1)**: Depende da Phase 2 — entrega o MVP completo.
- **Phase 4 (US2 - P2)**: Depende da Phase 2 e estende `internal/queryGenerator` e `internal/queryStorage` introduzidos na US1.
- **Phase 5 (US3 - P2)**: Depende da Phase 2 e pode ser desenvolvida em paralelo à US2 após US1 (em arquivos/métodos distintos).
- **Phase 6 (US4 - P3)**: Depende da Phase 3 (`ProcessPending`).
- **Phase 7 (Polish)**: Depende das stories concluídas.

### Parallel Opportunities

- Na **Phase 2**: `T005`, `T006`, `T007` podem rodar em paralelo após `T004`.
- Na **Phase 3 (US1)**: `T009`, `T010`, `T011` podem rodar em paralelo antes da integração em `T013` e `T014`.
- Na **Phase 4 (US2)**: `T015` e `T016` podem rodar em paralelo.
- Na **Phase 7**: `T026` e `T028` podem rodar em paralelo.

---

## Parallel Example: User Story 1

```text
# Paralelo antes da orquestração:
T009 [P] [US1] internal/promptGenerator/prompt_test.go
T010 [P] [US1] internal/queryGenerator/queryGenerator_test.go
T011 [P] [US1] internal/llm/gemini.go
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Concluir Phase 1 (Setup) + Phase 2 (Foundational).
2. Concluir Phase 3 (`US1`: `T009`–`T014`).
3. **STOP & VALIDATE**: Executar `go test ./internal/...` e testar geração vinculada de queries com `go run ./cmd/searchAgent`.

### Incremental Delivery

1. Setup + Foundational → base desacoplada pronta.
2. `US1` → geração automatizada + referência `sneaker_id` (MVP).
3. `US2` → idempotência, deduplicação e arquivamento em regeneração.
4. `US3` → consulta e rastreabilidade por `sneaker_id`.
5. `US4` → validação estrita e isolamento de falhas em lote.
6. Polish → validação final de build e suíte `go test -v ./...`.
