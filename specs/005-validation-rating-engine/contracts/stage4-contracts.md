# Interface & Schema Contracts: Etapa 4 (Validação & Motor de Rating)

**Feature**: `005-validation-rating-engine` | **Date**: 2026-11-28

## 1. Interface `ValidatorRatingLLM` (`internal/llm/provider.go`)

```go
type ValidatorRatingLLM interface {
	CheckSemanticCohesion(ctx context.Context, sneaker models.Tenis) (*models.CohesionOutcome, error)
	GenerateNormalizedRatings(ctx context.Context, sneaker models.Tenis) (*models.Ratings, error)
}
```

- `GenerateNormalizedRatings` DEVE usar JSON Schema com `TypeInteger`, `Minimum: 0`, `Maximum: 100` para os 5 atributos (`cushioning`, `grip`, `comfort`, `weight`, `durability`) e validar via `ratings.Validate()`.

## 2. Extensão de `ShoeRepository` (`internal/product/storage.go`)

- `ClaimNextForValidation(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error)` (`"data_extracted"` → `"validating"`).
- `SaveValidatedRatings(ctx context.Context, sneakerID bson.ObjectID, ratings *models.Ratings) error` (`"validating"` → `"data fully collected"`).
- `RollbackValidation(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error)` (`"generated queries"` ou `"validation_failed"`).
