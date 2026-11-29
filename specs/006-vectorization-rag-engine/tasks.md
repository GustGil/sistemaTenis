---

description: "Task list for Vectorization and Vector Indexing (Stage 5)"
---

# Tasks: Vetorização e Indexação Vetorial (Etapa 5)

**Input**: Design documents from `specs/006-vectorization-rag-engine/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/data-model.md), [stage5-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/contracts/stage5-contracts.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (validação estrita `768d`, idempotência de glossário/tênis, *rollback* limitado e testes concorrentes de *worker pool*).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependências)
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`)

---

## Phase 1: Setup (Shared Infrastructure)

- [X] T001 Criar estrutura dos pacotes `internal/glossary/`, `internal/vectorizer/` e `cmd/vectorizer/` com `doc.go` e `main.go` placeholder conforme `plan.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

**⚠️ CRITICAL**: Nenhuma User Story pode iniciar antes da conclusão desta fase.

- [X] T002 Evoluir `internal/models/models.go` adicionando `StatusVectorizing`, `StatusVectorized`, `StatusVectorizationFailed`, `TechnologyGlossaryEntry` e campos de vetor/tentativa (`Embedding`, `UpdatedAt`, `VectorizationAttempts`, `LastVectorizationError`, `VectorizationStartedAt`) em `Tenis`
- [X] T003 [P] Definir constante `EmbeddingDimensions = 768` e interface `EmbeddingProvider` (`EmbedText`) em `internal/llm/provider.go`
- [X] T004 Estender `ShoeRepository` e `MongoShoeRepository` em `internal/product/storage.go` com `ClaimNextForVectorization`, `SaveVectorizedEmbedding` e `RollbackVectorization` (e atualizar stubs em testes existentes)

**Checkpoint**: Fundação pronta — User Stories podem iniciar em paralelo ou sequencialmente.

---

## Phase 3: User Story 1 - Vetorização Idempotente de Tênis Validados (Priority: P1) 🎯 MVP

**Goal**: Converter dados consolidados de tênis em `"data fully collected"` para texto canônico, gerar e validar embedding de `768` dimensões finitas via `GeminiProvider` e transicionar atomicamente para `"vectorized"`.

**Independent Test**: Submeter tênis em `"data fully collected"`, validar geração/validação de `768` dimensões e transição para `"vectorized"`, e confirmar rejeição de vetores inválidos (`!= 768`, `NaN`/`Inf`).

- [X] T005 [P] [US1] Implementar `ValidateEmbedding` e `GeminiProvider.EmbedText` (`gemini-embedding-001`, `OutputDimensionality = 768`) em `internal/llm/gemini.go`
- [X] T006 [P] [US1] Implementar `BuildSneakerEmbeddingText` e `BuildGlossaryEmbeddingText` determinísticos em `internal/vectorizer/canonical.go`
- [X] T007 [P] [US1] Adicionar testes unitários de validação `768d` (`NaN`/`Inf`/tamanho inválido/vazio) em `internal/llm/gemini_test.go` e de texto canônico em `internal/vectorizer/canonical_test.go`

**Checkpoint**: US1 pronta para validação unitária independente.

---

## Phase 4: User Story 2 - Indexação Idempotente do Glossário de Tecnologias (Priority: P1)

**Goal**: Manter base curada e versionada do glossário (`technology_glossary`) cobrindo materiais, amortecimento, aderência, conforto, peso e durabilidade, com *upsert* idempotente por chave canônica única e *skip* por `content_hash`.

**Independent Test**: Executar a sincronização do glossário duas vezes consecutivas e confirmar `0` duplicações e `0` chamadas redundantes ao `EmbeddingProvider` na segunda execução.

- [X] T008 [P] [US2] Criar base curada e versionada `CuratedGlossaryEntries()` cobrindo os 6 domínios técnicos em `internal/glossary/seed.go`
- [X] T009 [US2] Implementar `GlossaryRepository` e `MongoGlossaryRepository` (`EnsureIndexes`, `GetByKey`, `UpsertEntry`, `ListAll`, `VectorSearch`) em `internal/glossary/repository.go`
- [X] T010 [P] [US2] Adicionar testes unitários de cobertura de domínios, `content_hash` e *upsert* idempotente em `internal/glossary/service_test.go`

**Checkpoint**: US1 e US2 funcionais de forma independente.

---

## Phase 5: User Story 3 - Worker Pool, Rollback Limitado, Índices Vetoriais e CLI (Priority: P2)

**Goal**: Orquestrar sincronização do glossário e vetorização de tênis em *worker pool* concorrente com reivindicação atômica por *lease*, *rollback* limitado (`MaxRetries = 3` → `"data fully collected"` ou `"vectorization_failed"`), definições verificáveis de índices Atlas Vector Search (`cosine`, `768d`), eventos `PipelineEvent` e CLI `cmd/vectorizer/main.go`.

**Independent Test**: Executar *worker pool* concorrente sobre lote em `"data fully collected"` + itens já `"vectorized"`, simulando falhas até `MaxRetries = 3` e confirmando reivindicação única, `0` reprocessamentos idempotentes e emissão de `PipelineEvent`.

- [X] T011 [P] [US3] Implementar definições verificáveis de índices Atlas Vector Search (`idx_shoe_embedding`, `idx_glossary_embedding`) e construtor `BuildVectorSearchStage` em `internal/vectorizer/vector_index.go`
- [X] T012 [US3] Implementar `vectorizer.Service` (`SyncGlossary`, `ProcessSneaker`, `Run` worker pool concorrente, *rollback* limitado `MaxRetries = 3` e emissão de `PipelineEvent`) em `internal/vectorizer/service.go`
- [X] T013 [P] [US3] Criar testes unitários e concorrentes cobrindo aprovação (`"vectorized"`), rejeição de vetor inválido sem gravação parcial, *rollback* até `MaxRetries = 3` (`"vectorization_failed"`), idempotência do glossário e reivindicação única em `internal/vectorizer/service_test.go`
- [X] T014 [US3] Implementar entrypoint CLI/worker `cmd/vectorizer/main.go` com `godotenv`, `ConnectWithError`, `EnsureIndexes`, sincronização do glossário e `signal.NotifyContext`

**Checkpoint**: Todas as User Stories da Etapa 5 integradas e verificáveis.

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T015 Executar `go build ./...` e `go test -count=1 ./...` validando toda a suíte
- [X] T016 [P] Atualizar `docs/GAP_ANALYSIS.md` marcando a **Etapa 5 (Vetorização)** como `[Implementado]`

---

## Dependencies & Execution Order

- **Phase 1 (Setup)** → **Phase 2 (Foundational)** → bloqueia **Phases 3, 4 e 5**.
- **Phase 3 (US1)** e **Phase 4 (US2)** podem rodar em paralelo após Phase 2.
- **Phase 5 (US3)** depende de US1 (`EmbedText`, `BuildSneakerEmbeddingText`) e US2 (`GlossaryRepository`, `CuratedGlossaryEntries`).
- **Phase 6 (Polish)** depende das Phases 3–5 concluídas.

## Parallel Example: User Story 1 & User Story 2

```text
Phase 3 (US1): T005 (gemini.go) || T006 (canonical.go) -> T007 (tests)
Phase 4 (US2): T008 (seed.go) || T009 (repository.go) -> T010 (tests)
```

## Implementation Strategy

1. **MVP**: Concluir Phases 1–3 (`T001`–`T007`) garantindo embeddings `768d` validados e texto canônico determinístico.
2. **Incremental**: Adicionar Phase 4 (`T008`–`T010`) para `technology_glossary` idempotente e Phase 5 (`T011`–`T014`) para *worker pool* concorrente, *rollback* limitado e CLI.
3. **Finalização**: Validar toda a suíte Go (`T015`) e atualizar `docs/GAP_ANALYSIS.md` (`T016`).
