# API & Service Contracts: Chat RAG (Seção 3.4)

**Feature**: `008-rag-recommendation-chat` | **Date**: 2026-11-28

## 1. Interface `RecommendationLLM` (`internal/llm/provider.go`)

```go
type RecommendationLLM interface {
	RecommendSneakers(
		ctx context.Context,
		query string,
		candidates []models.Tenis,
		glossary []models.TechnologyGlossaryEntry,
	) (*models.RecommendationSynthesis, error)
}
```

## 2. Extensão de `ShoeRepository` (`internal/product/storage.go`)

- `VectorSearch(ctx context.Context, queryVector []float32, filter SneakerFilter, limit int) ([]models.Tenis, error)`

## 3. Endpoint HTTP (`POST /api/v1/chat/recommendations`)
- **Autenticação**: `RequireAuth` (cookie JWT `HttpOnly`, acessível a `user` e `admin`).
- **Request Body (JSON)**:
  ```json
  {
    "message": "quero um tênis leve e macio para corrida longa no molhado",
    "category": "Corrida",
    "brand": "Nike",
    "min_price_cents": 40000,
    "max_price_cents": 120000,
    "top_k": 5
  }
  ```
- **200 OK**:
  ```json
  {
    "data": {
      "answer": "...",
      "recommendations": [
        {
          "sneaker": { "id": "...", "name": "...", "brand": "...", "category": "...", "price_cents": 89900, "ratings": { ... } },
          "justification": "..."
        }
      ],
      "glossary_technologies": [
        { "key": "...", "name": "...", "domain": "...", "description": "..." }
      ]
    }
  }
  ```
- **400 Bad Request**: `message` vazia/curta/longa, `min_price_cents > max_price_cents`, `top_k` inválido.
- **401 Unauthorized**: cookie JWT ausente ou inválido.
