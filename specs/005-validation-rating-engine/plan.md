# Implementation Plan: Validação de Estrutura, Coesão e Motor de Rating (Etapa 4)

**Branch**: `005-validation-rating-engine` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/spec.md)

**Input**: Feature specification from `/specs/005-validation-rating-engine/spec.md`

## Summary

Implementar a Etapa 4 do PRD combinando validação determinística de estrutura (`ValidateStructure`), checagem de coesão semântica e motor de rating com normalização interpretativa estrita para inteiros `0–100` via `GeminiProvider` (*Structured Outputs* JSON Schema), orquestrados por um *worker pool* concorrente com reivindicação atômica (`"data_extracted"` → `"validating"` → `"data fully collected"`), *rollback* limitado (`MaxRetries = 3` → `"generated queries"` ou `"validation_failed"`) e eventos estruturados `PipelineEvent`.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `google.golang.org/genai` (JSON Schema com `TypeInteger` 0–100), `go.mongodb.org/mongo-driver/v2`, `github.com/joho/godotenv`  
**Storage**: MongoDB (`SneakerDB`, coleção `shoe`)  
**Testing**: `go test` com mocks de `ValidatorRatingLLM` e `ShoeRepository`  
**Target Platform**: Worker/CLI (`cmd/validator`)  
**Constraints**: Ratings exclusivamente inteiros `0–100`, reivindicação atômica, zero ratings parciais em *rollback*, limite `MaxRetries = 3`

## Constitution Check

- **I. Qualidade de Código**: **PASS** — Pacote coeso `internal/validator`, funções puras de validação determinística e tratamento explícito de erros.
- **II. Idempotência e Confiabilidade**: **PASS** — `ClaimNextForValidation` atômico, *Structured Outputs* JSON Schema e *rollback* controlado.
- **III. Desacoplamento de Provedores**: **PASS** — Interface `ValidatorRatingLLM`.
- **IV. Precisão de Dados**: **PASS** — Ratings inteiros `0–100` validados por schema + `Ratings.Validate()`.
- **V. Observabilidade**: **PASS** — Emissão de `PipelineEvent` para validação, aprovação e *rollbacks*.
- **VI. Compatibilidade e Migrações**: **PASS** — Campos aditivos opcionais em `Tenis`; plano de rollback em [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/data-model.md).

## Project Structure

```text
cmd/
└── validator/
    └── main.go                      # CLI/worker da Etapa 4 com graceful shutdown

internal/
├── models/
│   └── models.go                    # Adiciona CohesionOutcome, constantes Etapa 4 e campos de tentativa em Tenis
├── llm/
│   ├── provider.go                  # Adiciona interface ValidatorRatingLLM
│   ├── gemini.go                    # Implementa CheckSemanticCohesion e GenerateNormalizedRatings (0-100 int)
│   └── gemini_test.go               # Testes de parsing e validação 0-100
├── product/
│   └── storage.go                   # Adiciona ClaimNextForValidation, SaveValidatedRatings, RollbackValidation
└── validator/
    ├── rules.go                     # ValidateStructure (determinística)
    ├── service.go                   # Worker pool concorrente, coesão, rating e rollback limitado
    └── service_test.go              # Testes unitários e concorrentes
```
