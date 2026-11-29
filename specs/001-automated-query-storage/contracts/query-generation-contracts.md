# Interface & Schema Contracts: Armazenamento Automatizado de Queries

**Feature**: `001-automated-query-storage` | **Date**: 2026-11-28

## 1. Interface Go `LLMProvider` (`internal/llm/provider.go`)

Desacopla a geração de queries de qualquer SDK específico (Constituição Princípio III).

```go
package llm

import (
	"context"
	"sistemaTenis/internal/models"
)

// QueryGeneratorProvider define o contrato de geração estruturada de queries via LLM.
type LLMProvider interface {
	GenerateSearchQueries(ctx context.Context, sneaker models.Tenis) ([]string, error)
}
```

### Regras de Contrato
- `GenerateSearchQueries` DEVE respeitar o cancelamento/timeout de `ctx`.
- A implementação concreta (Google Gemini) DEVE configurar *Structured Outputs* com o JSON Schema abaixo.
- Retorno vazio (`len == 0`) ou erro de schema DEVE retornar erro explícito, nunca lista parcial.

## 2. JSON Schema de Structured Output (Gemini)

```json
{
  "type": "object",
  "properties": {
    "queries": {
      "type": "array",
      "description": "Lista de consultas de pesquisa técnica sobre o tênis",
      "minItems": 1,
      "items": {
        "type": "string",
        "minLength": 3
      }
    }
  },
  "required": ["queries"],
  "additionalProperties": false
}
```

## 3. Contrato do Repositório de Queries (`internal/queryStorage/repository.go`)

```go
package queryStorage

import (
	"context"
	"sistemaTenis/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type QueryRepository interface {
	EnsureIndexes(ctx context.Context) error
	FindPendingSneakers(ctx context.Context, limit int64) ([]models.Tenis, error)
	ArchiveActiveBySneaker(ctx context.Context, sneakerID bson.ObjectID) error
	UpsertQueries(ctx context.Context, sneakerID bson.ObjectID, batchID string, queries []string) (int64, error)
	MarkSneakerGenerated(ctx context.Context, sneakerID bson.ObjectID) error
	FindBySneakerID(ctx context.Context, sneakerID bson.ObjectID, onlyPending bool) ([]models.SearchQuery, error)
}
```

## 4. Contrato de Eventos Estruturados (`internal/queryGenerator/events.go`)

Emite eventos estruturados compatíveis com logs e futuro streaming SSE (Constituição Princípio V):

```go
type PipelineEvent struct {
	Timestamp string `json:"timestamp"`
	Stage     string `json:"stage"`      // "query_generation"
	SneakerID string `json:"sneaker_id"`
	Status    string `json:"status"`     // "started" | "generated queries" | "failed" | "skipped"
	BatchID   string `json:"batch_id"`
	Count     int    `json:"count,omitempty"`
	Error     string `json:"error,omitempty"`
}
```
