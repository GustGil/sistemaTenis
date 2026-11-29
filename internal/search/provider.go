package search

import "context"

// SearchResult representa um resultado web retornado por um SearchProvider.
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

// SearchProvider abstrai o provedor de buscas web usado pelo Collector na Etapa 3.
type SearchProvider interface {
	Search(ctx context.Context, query string, maxResults int) ([]SearchResult, error)
}
