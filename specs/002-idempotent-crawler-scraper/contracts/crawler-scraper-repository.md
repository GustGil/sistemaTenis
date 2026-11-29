# Interface Contracts: Crawler, Scraper e Repositório de Produtos

**Feature**: `002-idempotent-crawler-scraper` | **Date**: 2026-11-28

## 1. Contrato do Crawler (`internal/crawler/service.go`)

```go
type Config struct {
	StartURL       string
	AllowedDomains []string
	MaxPages       int
	KnownURLs      map[string]struct{}
	IsNavLink      func(string) bool
	IsProductLink  func(string) bool
}

type Crawler struct { /* estado isolado por instância */ }

func NewCrawler(cfg Config) (*Crawler, error)
func (c *Crawler) Crawl(ctx context.Context) ([]string, error)
```

- `NewCrawler` valida `StartURL` e `AllowedDomains` não vazios.
- `Crawl` retorna lista deduplicada e ordenada/determinística de URLs canônicas inéditas (excluindo `KnownURLs`), sem estado global compartilhado.

## 2. Contrato do Scraper (`internal/scraper/service.go`)

```go
type Config struct {
	AllowedDomains []string
	Parallelism    int
	RandomDelay    time.Duration
}

type ScrapeResult struct {
	Total   int
	Saved   int
	Failed  int
}

type Scraper struct { /* collector template isolado */ }

func NewScraper(cfg Config) (*Scraper, error)
func (s *Scraper) ScrapeProduct(ctx context.Context, rawURL string) (*models.Tenis, error)
func (s *Scraper) ScrapeAndSave(ctx context.Context, urls []string, repo product.ShoeRepository) (ScrapeResult, error)
```

- Cada chamada a `ScrapeProduct` usa um clone isolado do collector (`c.Clone()`), descartando HTML bruto imediatamente após extração e validando `Name != ""` e `Url != ""`.
- `ScrapeAndSave` isola falhas por URL e persiste itens válidos via `repo.UpsertBasic(ctx, shoe)`.

## 3. Contrato do Repositório de Produtos (`internal/product/storage.go`)

```go
type ShoeRepository interface {
	EnsureIndexes(ctx context.Context) error
	UpsertBasic(ctx context.Context, shoe *models.Tenis) error
	GetByID(ctx context.Context, id bson.ObjectID) (*models.Tenis, error)
	ListKnownURLs(ctx context.Context) (map[string]struct{}, error)
	Update(ctx context.Context, id bson.ObjectID, shoe *models.Tenis) error
	DeleteByID(ctx context.Context, id bson.ObjectID) error
}
```

- Todos os métodos validam parâmetros (`id.IsZero()`, `shoe == nil`, `shoe.Url == ""`, `shoe.Name == ""`) e retornam erros explícitos com contexto.
- `UpsertBasic` usa `$setOnInsert` exclusivo: se a URL canônica já existir, preserva integralmente o documento existente sem sobrescrever campos.
- `Update` e `DeleteByID` retornam erro explícito quando `MatchedCount == 0` / `DeletedCount == 0`.
- `DeleteByID` remove fisicamente o documento em `shoe` e remove as queries vinculadas em `search_queries` pelo `sneaker_id` para evitar registros órfãos.
