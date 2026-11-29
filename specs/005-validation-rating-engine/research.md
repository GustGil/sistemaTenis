# Research: Validação de Estrutura, Coesão e Motor de Rating (Etapa 4)

**Feature**: `005-validation-rating-engine` | **Date**: 2026-11-28

## 1. Validação Determinística + Coesão Semântica + Rating Inteiro (`0–100`)

- **Decision**: Estruturar a Etapa 4 em três estágios sequenciais por tênis reivindicado:
  1. **Validação Determinística (`ValidateStructure`)**: verifica `Name != ""`, `Dimensions` não negativas (`>= 0`) quando presentes, e ao menos um atributo técnico preenchido em `TechnicalSpecs`.
  2. **Checagem Semântica (`CheckSemanticCohesion`)**: via interface `ValidatorRatingLLM` (implementada no `GeminiProvider` com JSON Schema estrito `{"approved": bool, "reason": string, "inconsistencies": []string}`).
  3. **Motor de Rating (`NormalizeRatings`)**: via `ValidatorRatingLLM` usando `genai.TypeInteger` com `Minimum: 0` e `Maximum: 100` para `cushioning`, `grip`, `comfort`, `weight` e `durability`, seguido de validação determinística `ratings.Validate()` antes da persistência.
- **Rationale**: Combina validação rápida sem custo de IA (determinística) com checagem semântica e normalização interpretativa em inteiros `0–100` (Constituição Princípio IV).
- **Alternatives considered**:
  - Persistir floats `0.0–10.0`: rejeitado por violar a Constituição (imprecisão de ponto flutuante em consultas MongoDB).

## 2. Reivindicação Atômica, Rollback Limitado e Worker Pool

- **Decision**:
  - `ClaimNextForValidation(ctx, leaseTTL)` usa `FindOneAndUpdate` atômico no MongoDB filtrando `status == "data_extracted"` (ou `status == "validating"` com `validation_started_at < now - leaseTTL`) e movendo para `"validating"`.
  - `SaveValidatedRatings(ctx, sneakerID, ratings)` valida `ratings.Validate()`, persiste `ratings` e move status para `"data fully collected"`.
  - `RollbackValidation(ctx, sneakerID, reason, maxRetries)` incrementa `validation_attempts`: se `< maxRetries` (padrão `3`), retorna para `"generated queries"` (para recoleta na Etapa 3); se `>= maxRetries`, marca como `"validation_failed"`.
  - *Worker pool* concorrente em `internal/validator/service.go` (`Run(ctx)`) com `WorkerCount` configurável e cancelamento gracioso via `context.Context`.
- **Rationale**: Garante idempotência (tênis `"data fully collected"` nunca são reprocessados), zero gravação parcial e escalabilidade concorrente segura.
