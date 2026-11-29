package search

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultGoogleCSEEndpoint = "https://www.googleapis.com/customsearch/v1"

// GoogleCustomSearchProvider implementa SearchProvider usando Google Custom Search JSON API.
type GoogleCustomSearchProvider struct {
	apiKey     string
	cx         string
	endpoint   string
	httpClient *http.Client
}

type googleCSEResponse struct {
	Items []struct {
		Title   string `json:"title"`
		Link    string `json:"link"`
		Snippet string `json:"snippet"`
	} `json:"items"`
}

// NewGoogleCustomSearchProvider cria um provedor de busca configurado com API key e Search Engine ID (cx).
func NewGoogleCustomSearchProvider(apiKey, cx string, client *http.Client) (*GoogleCustomSearchProvider, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("GOOGLE_CSE_API_KEY não configurada")
	}
	if strings.TrimSpace(cx) == "" {
		return nil, fmt.Errorf("GOOGLE_CSE_CX não configurado")
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	return &GoogleCustomSearchProvider{
		apiKey:     strings.TrimSpace(apiKey),
		cx:         strings.TrimSpace(cx),
		endpoint:   defaultGoogleCSEEndpoint,
		httpClient: client,
	}, nil
}

// Search executa uma consulta web no Google Custom Search retornando resultados estruturados.
func (g *GoogleCustomSearchProvider) Search(ctx context.Context, query string, maxResults int) ([]SearchResult, error) {
	if g == nil || g.httpClient == nil {
		return nil, fmt.Errorf("GoogleCustomSearchProvider não inicializado")
	}
	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		return nil, fmt.Errorf("query de busca não pode ser vazia")
	}
	if maxResults <= 0 || maxResults > 10 {
		maxResults = 5
	}

	u, err := url.Parse(g.endpoint)
	if err != nil {
		return nil, fmt.Errorf("endpoint inválido: %w", err)
	}
	q := u.Query()
	q.Set("key", g.apiKey)
	q.Set("cx", g.cx)
	q.Set("q", cleanQuery)
	q.Set("num", strconv.Itoa(maxResults))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição de busca: %w", err)
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro HTTP na busca: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodySnippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("Google Custom Search retornou status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodySnippet)))
	}

	var payload googleCSEResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta do Google Custom Search: %w", err)
	}

	results := make([]SearchResult, 0, len(payload.Items))
	for _, item := range payload.Items {
		if strings.TrimSpace(item.Link) == "" {
			continue
		}
		results = append(results, SearchResult{
			Title:   strings.TrimSpace(item.Title),
			URL:     strings.TrimSpace(item.Link),
			Snippet: strings.TrimSpace(item.Snippet),
		})
	}
	return results, nil
}
