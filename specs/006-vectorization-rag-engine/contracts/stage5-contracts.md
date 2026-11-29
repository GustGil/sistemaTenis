# Interface & Schema Contracts: Etapa 5 (Vetorização & Glossário)

**Feature**: `006-vectorization-rag-engine` | **Date**: 2026-11-28

## 1. Interface `EmbeddingProvider` (`internal/llm/provider.go`)

```go
const EmbeddingDimensions = 768

type EmbeddingProvider interface {
	EmbedText(ctx context.Context, text string) ([]float32, error)
}
```

- `EmbedText` DEVE validar entrada não vazia e retornar vetor validado via `ValidateEmbedding(vec)` (`len(vec) == 768` e nenhum valor `NaN` ou `Inf`).

## 2. Extensão de `ShoeRepository` (`internal/product/storage.go`)

- `ClaimNextForVectorization(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error)` (`"data fully collected"` → `"vectorizing"`).
- `SaveVectorizedEmbedding(ctx context.Context, sneakerID bson.ObjectID, embedding []float32) error` (`"vectorizing"` → `"vectorized"` após `ValidateEmbedding`).
- `RollbackVectorization(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error)` (`"data fully collected"` ou `"vectorization_failed"`).

## 3. Interface `GlossaryRepository` (`internal/glossary/repository.go`)

- `EnsureIndexes(ctx context.Context) error` (cria índice único `uniq_glossary_key` e `idx_glossary_domain`).
- `GetByKey(ctx context.Context, key string) (*models.TechnologyGlossaryEntry, error)`
- `UpsertEntry(ctx context.Context, entry *models.TechnologyGlossaryEntry) error`
- `ListAll(ctx context.Context) ([]models.TechnologyGlossaryEntry, error)`
- `VectorSearch(ctx context.Context, queryVector []float32, limit int, domain string) ([]models.TechnologyGlossaryEntry, error)`
