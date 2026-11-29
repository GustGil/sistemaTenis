package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultSerperEndpoint = "https://google.serper.dev/search"

// SerperSearchProvider implementa SearchProvider usando a API do Serper.dev (Google SERP).
type SerperSearchProvider struct {
	apiKey     string
	endpoint   string
	httpClient *http.Client
}

type serperRequest struct {
	Query string `json:"q"`
	Num   int    `json:"num,omitempty"`
}

type serperResponse struct {
	Organic []struct {
		Title   string `json:"title"`
		Link    string `json:"link"`
		Snippet string `json:"snippet"`
	} `json:"organic"`
}

// NewSerperSearchProvider cria um provedor de busca configurado com a chave SERPER_API_KEY.
func NewSerperSearchProvider(apiKey string, client *http.Client) (*SerperSearchProvider, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("SERPER_API_KEY não configurada")
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &SerperSearchProvider{
		apiKey:     strings.TrimSpace(apiKey),
		endpoint:   defaultSerperEndpoint,
		httpClient: client,
	}, nil
}

// Search executa uma consulta no Serper.dev retornando resultados web estruturados.
func (s *SerperSearchProvider) Search(ctx context.Context, query string, maxResults int) ([]SearchResult, error) {
	if s == nil || s.httpClient == nil {
		return nil, fmt.Errorf("SerperSearchProvider não inicializado")
	}
	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		return nil, fmt.Errorf("query de busca não pode ser vazia")
	}
	if maxResults <= 0 || maxResults > 10 {
		maxResults = 6
	}

	bodyBytes, err := json.Marshal(serperRequest{
		Query: cleanQuery,
		Num:   maxResults,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar requisição Serper: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição Serper: %w", err)
	}
	req.Header.Set("X-API-KEY", s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro HTTP na busca Serper: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodySnippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("Serper retornou status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodySnippet)))
	}

	var payload serperResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resposta do Serper: %w", err)
	}

	results := make([]SearchResult, 0, len(payload.Organic))
	for _, item := range payload.Organic {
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
