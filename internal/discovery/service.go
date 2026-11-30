package discovery

import (
	"context"
	"fmt"
	"regexp"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/search"
	"strings"
)

const (
	StageDiscovery   = "discovery"
	DefaultLimit     = 5
	MaxDiscoveryLimit = 20
)

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

// Result resume a execução da etapa de descoberta de novos tênis.
type Result struct {
	Requested       int            `json:"requested"`
	Discovered      int            `json:"discovered"`
	SkippedExisting int            `json:"skipped_existing"`
	Items           []models.Tenis `json:"items"`
}

// Service orquestra a busca e cadastro de novos tênis inéditos na Etapa 01 (status pending).
type Service struct {
	shoeRepo       product.ShoeRepository
	searchProvider search.SearchProvider
	llmProvider    llm.DiscoveryLLM
	emitter        queryGenerator.EventEmitter
}

// NewService cria o serviço de descoberta de novos tênis.
func NewService(
	shoeRepo product.ShoeRepository,
	searchProvider search.SearchProvider,
	llmProvider llm.DiscoveryLLM,
	emitter queryGenerator.EventEmitter,
) (*Service, error) {
	if shoeRepo == nil {
		return nil, fmt.Errorf("ShoeRepository é obrigatório")
	}
	if llmProvider == nil {
		return nil, fmt.Errorf("DiscoveryLLM é obrigatório")
	}
	if emitter == nil {
		emitter = queryGenerator.LogEventEmitter{}
	}
	return &Service{
		shoeRepo:       shoeRepo,
		searchProvider: searchProvider,
		llmProvider:    llmProvider,
		emitter:        emitter,
	}, nil
}

// Discover busca novos modelos de tênis ainda não presentes no catálogo e os salva em status pending.
func (s *Service) Discover(ctx context.Context, limit int, topic string) (Result, error) {
	if s == nil {
		return Result{}, fmt.Errorf("serviço de descoberta não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxDiscoveryLimit {
		limit = MaxDiscoveryLimit
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:   StageDiscovery,
		Status:  "running",
		Message: fmt.Sprintf("Buscando até %d novos tênis para o catálogo...", limit),
	})

	existingShoes, err := s.shoeRepo.ListPipelineBoard(ctx)
	if err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:  StageDiscovery,
			Status: "failed",
			Error:  err.Error(),
		})
		return Result{}, fmt.Errorf("falha ao listar catálogo atual: %w", err)
	}

	knownNames := make(map[string]struct{}, len(existingShoes))
	knownURLs := make(map[string]struct{}, len(existingShoes))
	existingList := make([]string, 0, len(existingShoes))
	for _, shoe := range existingShoes {
		if norm := normalizeName(shoe.Name); norm != "" {
			knownNames[norm] = struct{}{}
			existingList = append(existingList, shoe.Name)
		}
		if u := strings.TrimSpace(strings.ToLower(shoe.Url)); u != "" {
			knownURLs[u] = struct{}{}
		}
	}

	webSnippets := s.collectWebSnippets(ctx, topic, limit)

	requestCount := limit + 3
	if requestCount > MaxDiscoveryLimit+5 {
		requestCount = MaxDiscoveryLimit + 5
	}
	candidates, err := s.llmProvider.DiscoverNewSneakers(ctx, requestCount, existingList, webSnippets, topic)
	if err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:  StageDiscovery,
			Status: "failed",
			Error:  err.Error(),
		})
		return Result{}, err
	}

	res := Result{
		Requested: limit,
		Items:     make([]models.Tenis, 0, limit),
	}

	for _, cand := range candidates {
		if len(res.Items) >= limit {
			break
		}
		name := strings.TrimSpace(cand.Name)
		if name == "" {
			continue
		}
		normName := normalizeName(name)
		if _, exists := knownNames[normName]; exists {
			res.SkippedExisting++
			continue
		}

		canonicalURL := resolveCandidateURL(cand.URL, cand.Brand, name)
		lowerURL := strings.ToLower(canonicalURL)
		if _, exists := knownURLs[lowerURL]; exists {
			res.SkippedExisting++
			continue
		}

		shoe := models.Tenis{
			Name:     name,
			Brand:    strings.TrimSpace(cand.Brand),
			Category: strings.TrimSpace(cand.Category),
			Price:    strings.TrimSpace(cand.Price),
			Url:      canonicalURL,
			Status:   models.StatusPending,
		}
		if shoe.Category == "" {
			shoe.Category = "Running"
		}

		if err := s.shoeRepo.UpsertBasic(ctx, &shoe); err != nil {
			continue
		}

		persisted, err := s.shoeRepo.FindByURL(ctx, canonicalURL)
		if err == nil && persisted != nil {
			shoe = *persisted
		}

		knownNames[normName] = struct{}{}
		knownURLs[lowerURL] = struct{}{}
		res.Items = append(res.Items, shoe)
	}

	res.Discovered = len(res.Items)
	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:   StageDiscovery,
		Status:  "completed",
		Count:   res.Discovered,
		Message: fmt.Sprintf("Descoberta concluída: %d novo(s) tênis adicionado(s) à Etapa 01.", res.Discovered),
	})

	return res, nil
}

func (s *Service) collectWebSnippets(ctx context.Context, topic string, limit int) []string {
	if s.searchProvider == nil {
		return nil
	}

	query := "best running shoes 2025 2026 review specs"
	if trimmed := strings.TrimSpace(topic); trimmed != "" {
		query = fmt.Sprintf("best %s running shoes review specs", trimmed)
	}

	maxResults := 8
	if limit > 8 {
		maxResults = 10
	}

	results, err := s.searchProvider.Search(ctx, query, maxResults)
	if err != nil {
		return nil
	}

	snippets := make([]string, 0, len(results))
	for _, r := range results {
		line := strings.TrimSpace(fmt.Sprintf("%s (%s) — %s", r.Title, r.URL, r.Snippet))
		if line != "" {
			snippets = append(snippets, line)
		}
	}
	return snippets
}

func normalizeName(name string) string {
	cleaned := strings.ToLower(strings.TrimSpace(name))
	return strings.Trim(nonAlnumRegex.ReplaceAllString(cleaned, " "), " ")
}

func resolveCandidateURL(rawURL, brand, name string) string {
	trimmed := strings.TrimSpace(rawURL)
	if strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "http://") {
		return trimmed
	}
	slug := strings.Trim(nonAlnumRegex.ReplaceAllString(strings.ToLower(brand+" "+name), "-"), "-")
	if slug == "" {
		slug = "sneaker"
	}
	return "https://trainki.catalog/models/" + slug
}
