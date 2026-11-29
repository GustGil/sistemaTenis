# Interface & Schema Contracts: Etapa 3 (Collector Agêntico Otimizado)

**Feature**: `004-agentic-collector` | **Date**: 2026-11-29

## 1. Resultado Estruturado do `PageFetcher` (`internal/collector/fetcher.go`)

```go
type FetchedPage struct {
	URL       string
	Title     string
	CleanText string
	ImageURL  string // Extraído de meta[property="og:image"] ou meta[name="twitter:image"]
}
```

## 2. Chamada Única de Extração + Autoavaliação (`internal/llm/provider.go`)

```go
type ExtractionEvaluationResult struct {
	Dimensions     models.Dimensions        `json:"dimensions"`
	TechnicalSpecs models.TechnicalSpecs    `json:"technical_specs"`
	SourceSnippets []models.SourceEvidence  `json:"source_snippets,omitempty"`
	Evaluation     models.EvaluationOutcome `json:"evaluation"`
}

type CollectorLLM interface {
	ExtractAndEvaluateSpecs(ctx context.Context, sneaker models.Tenis, pages []FetchedSourceInput) (*models.ExtractionEvaluationResult, error)
}
```

- `GeminiProvider.ExtractAndEvaluateSpecs` utiliza `ResponseMIMEType: "application/json"` e `ResponseSchema` único, eliminando a segunda chamada que reenviava todo o payload de textos limpos.

## 3. Contratos de Repositório Atualizados (`internal/product/storage.go`)

- `ClaimNextForCollection(ctx context.Context) (*models.Tenis, error)`:
  - `FindOneAndUpdate` atômico `"generated queries"` → `"collecting"`.
- `SaveExtractedSpecs(ctx context.Context, sneakerID bson.ObjectID, specs *models.ExtractedSpecs, snippets []models.SourceEvidence, imageURL string) error`:
  - Persiste `dimensions`, `technical_specs`, `source_snippets` (truncados a 240 chars/item) e `image_url` (se preenchido), transicionando para `"data_extracted"`.
- `ReleaseCollectionClaim(ctx context.Context, sneakerID bson.ObjectID, transientReason string) error`:
  - Reverte `"collecting"` → `"generated queries"` **sem** incrementar `collection_attempts` (usado para `429`, `5xx`, `context.Canceled`).
- `RollbackCollection(ctx context.Context, sneakerID bson.ObjectID, reason string, triedURLs []string, maxRetries int) (newStatus string, err error)`:
  - Incrementa `collection_attempts`, adiciona `triedURLs` via `$addToSet` para evitar repetição nas próximas tentativas e transiciona para `"generated queries"` (se `< maxRetries`) ou `"collection_failed"` (se `>= maxRetries`).
