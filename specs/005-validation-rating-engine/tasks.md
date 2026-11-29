---

description: "Task list for Structure Validation, Cohesion, and Rating Engine (Stage 4)"
---

# Tasks: Validação de Estrutura, Coesão e Motor de Rating (Etapa 4)

**Input**: Design documents from `specs/005-validation-rating-engine/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/data-model.md), [stage4-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/contracts/stage4-contracts.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (testes unitários determinísticos, validação `0–100`, JSON Schema e testes concorrentes de *worker pool*).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`)

---

## Phase 1: Setup (Shared Infrastructure)

- [X] T001 Criar pacotes `internal/validator/` e `cmd/validator/` conforme `plan.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

- [X] T002 Evoluir `internal/models/models.go` adicionando `StatusValidating`, `StatusDataFullyCollected`, `StatusValidationFailed`, `CohesionOutcome` e campos de tentativa (`ValidationAttempts`, `LastValidationError`, `ValidationStartedAt`) em `Tenis`
- [X] T003 [P] Definir interface `ValidatorRatingLLM` (`CheckSemanticCohesion`, `GenerateNormalizedRatings`) em `internal/llm/provider.go`
- [X] T004 Estender `ShoeRepository` e `MongoShoeRepository` com `ClaimNextForValidation`, `SaveValidatedRatings` e `RollbackValidation` em `internal/product/storage.go`

**Checkpoint**: Fundação pronta — User Stories podem iniciar.

---

## Phase 3: User Story 1 - Validação Determinística e Coesão Semântica (Priority: P1) 🎯 MVP

**Goal**: Validar estrutura (`Name != ""`, `Dimensions >= 0`, `TechnicalSpecs` não vazio) e coesão semântica via `GeminiProvider` (JSON Schema estrito).

- [X] T005 [P] [US1] Implementar `ValidateStructure(sneaker models.Tenis) error` em `internal/validator/rules.go`
- [X] T006 [P] [US1] Implementar `CheckSemanticCohesion` e `ParseCohesionResponse` em `internal/llm/gemini.go`
- [X] T007 [P] [US1] Adicionar testes unitários para `ValidateStructure` e `ParseCohesionResponse` em `internal/validator/service_test.go` e `internal/llm/gemini_test.go`

---

## Phase 4: User Story 2 - Motor de Rating Inteiro `0–100` (Priority: P1)

**Goal**: Gerar e validar ratings inteiros estritamente em `0–100` (`cushioning`, `grip`, `comfort`, `weight`, `durability`) via JSON Schema e transicionar para `"data fully collected"`.

- [X] T008 [US2] Implementar `GenerateNormalizedRatings` e `ParseRatingsResponse` (JSON Schema `TypeInteger`, `0–100` + `ratings.Validate()`) em `internal/llm/gemini.go`
- [X] T009 [P] [US2] Adicionar testes de validação de faixa `0–100` e rejeição de valores inválidos em `internal/llm/gemini_test.go`

---

## Phase 5: User Story 3 - Worker Pool, Rollback Limitado e CLI (Priority: P2)

**Goal**: Orquestrar validação + coesão + rating em *worker pool* concorrente com reivindicação atômica, *rollback* limitado (`MaxRetries = 3` → `"generated queries"` ou `"validation_failed"`), eventos `PipelineEvent` e CLI `cmd/validator/main.go`.

- [X] T010 [US3] Implementar `validator.Service` (`ProcessSneaker`, `Run` worker pool concorrente, *rollback* limitado e emissão de `PipelineEvent`) em `internal/validator/service.go`
- [X] T011 [P] [US3] Criar testes unitários e concorrentes cobrindo aprovação (`"data fully collected"`), falha determinística/semântica sem ratings parciais, *rollback* até `MaxRetries = 3` (`"validation_failed"`) e reivindicação única em `internal/validator/service_test.go`
- [X] T012 [US3] Implementar entrypoint CLI/worker `cmd/validator/main.go` com `godotenv`, `ConnectWithError`, `EnsureIndexes` e `signal.NotifyContext`

---

## Phase 6: Polish & Cross-Cutting Concerns

- [X] T013 Executar `go build ./...` e `go test -count=1 -v ./...` validando toda a suíte
- [X] T014 [P] Atualizar `docs/GAP_ANALYSIS.md` marcando a **Etapa 4 (Validação de Estrutura e Motor de Rating)** como `[Implementado]`
