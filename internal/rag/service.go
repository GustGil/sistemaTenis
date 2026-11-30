package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"strings"
	"sync"
	"time"
)

const (
	MinMessageLength    = 3
	MaxMessageLength    = 1000
	DefaultTopK         = 5
	MaxTopK             = 10
	DefaultGlossaryTopK = 4

	defaultIdempotencyTTL = 5 * time.Minute
	maxIdempotencyEntries = 256
)

type idempotencyCtxKey struct{}

// WithIdempotencyKey anexa uma chave de idempotência ao contexto da requisição.
func WithIdempotencyKey(ctx context.Context, key string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, idempotencyCtxKey{}, trimmed)
}

// IdempotencyKeyFromContext extrai a chave de idempotência do contexto, se presente.
func IdempotencyKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	val, _ := ctx.Value(idempotencyCtxKey{}).(string)
	return strings.TrimSpace(val)
}

// ErrInvalidInput indica falha de validação nos parâmetros da consulta RAG.
var ErrInvalidInput = errors.New("entrada inválida para recomendação RAG")

// RecommendInput representa os parâmetros da consulta conversacional com pré-filtros opcionais.
type RecommendInput struct {
	Message       string `json:"message"`
	Category      string `json:"category,omitempty"`
	Brand         string `json:"brand,omitempty"`
	MinPriceCents *int64 `json:"min_price_cents,omitempty"`
	MaxPriceCents *int64 `json:"max_price_cents,omitempty"`
	TopK          int    `json:"top_k,omitempty"`
}

// Validate normaliza e valida estritamente a requisição antes de chamar provedores externos.
func (in *RecommendInput) Validate() error {
	if in == nil {
		return fmt.Errorf("%w: requisição nula", ErrInvalidInput)
	}
	msg := strings.TrimSpace(in.Message)
	if len(msg) < MinMessageLength || len(msg) > MaxMessageLength {
		return fmt.Errorf("%w: mensagem deve ter entre %d e %d caracteres", ErrInvalidInput, MinMessageLength, MaxMessageLength)
	}
	in.Message = msg
	in.Category = strings.TrimSpace(in.Category)
	in.Brand = strings.TrimSpace(in.Brand)

	if in.MinPriceCents != nil && *in.MinPriceCents < 0 {
		return fmt.Errorf("%w: min_price_cents não pode ser negativo", ErrInvalidInput)
	}
	if in.MaxPriceCents != nil && *in.MaxPriceCents < 0 {
		return fmt.Errorf("%w: max_price_cents não pode ser negativo", ErrInvalidInput)
	}
	if in.MinPriceCents != nil && in.MaxPriceCents != nil && *in.MinPriceCents > *in.MaxPriceCents {
		return fmt.Errorf("%w: min_price_cents não pode ser maior que max_price_cents", ErrInvalidInput)
	}

	if in.TopK == 0 {
		in.TopK = DefaultTopK
	}
	if in.TopK < 1 || in.TopK > MaxTopK {
		return fmt.Errorf("%w: top_k deve estar entre 1 e %d", ErrInvalidInput, MaxTopK)
	}
	return nil
}

// RecommendedSneaker combina o modelo real do catálogo com a justificativa gerada pelo LLM.
type RecommendedSneaker struct {
	Sneaker       models.Tenis `json:"sneaker"`
	Justification string       `json:"justification"`
}

// GlossaryReference expõe as tecnologias do glossário usadas para fundamentar a recomendação.
type GlossaryReference struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Domain      string `json:"domain"`
	Description string `json:"description"`
}

// RecommendationResult representa a resposta completa do Chat RAG.
type RecommendationResult struct {
	Answer               string               `json:"answer"`
	Recommendations      []RecommendedSneaker `json:"recommendations"`
	GlossaryTechnologies []GlossaryReference  `json:"glossary_technologies"`
}

type cachedRecommendation struct {
	result    *RecommendationResult
	expiresAt time.Time
}

type inflightRecommendation struct {
	done   chan struct{}
	result *RecommendationResult
	err    error
}

// Service orquestra embedding da intenção, $vectorSearch em shoe + technology_glossary e síntese LLM.
type Service struct {
	shoeRepo     product.ShoeRepository
	glossaryRepo glossary.GlossaryRepository
	embedder     llm.EmbeddingProvider
	recommender  llm.RecommendationLLM

	mu       sync.Mutex
	cache    map[string]cachedRecommendation
	inflight map[string]*inflightRecommendation
	ttl      time.Duration
}

// NewService cria uma instância do serviço RAG da Seção 3.4.
func NewService(
	shoeRepo product.ShoeRepository,
	glossaryRepo glossary.GlossaryRepository,
	embedder llm.EmbeddingProvider,
	recommender llm.RecommendationLLM,
) (*Service, error) {
	if shoeRepo == nil || glossaryRepo == nil || embedder == nil || recommender == nil {
		return nil, fmt.Errorf("dependências obrigatórias do serviço RAG não configuradas")
	}
	return &Service{
		shoeRepo:     shoeRepo,
		glossaryRepo: glossaryRepo,
		embedder:     embedder,
		recommender:  recommender,
		cache:        make(map[string]cachedRecommendation),
		inflight:     make(map[string]*inflightRecommendation),
		ttl:          defaultIdempotencyTTL,
	}, nil
}

// Recommend executa a recomendação RAG de forma idempotente e somente leitura sobre o catálogo.
func (s *Service) Recommend(ctx context.Context, input RecommendInput) (*RecommendationResult, error) {
	if s == nil {
		return nil, fmt.Errorf("serviço RAG não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}

	cacheKey := buildIdempotencyCacheKey(IdempotencyKeyFromContext(ctx), input)
	if cached := s.getCached(cacheKey); cached != nil {
		return cached, nil
	}

	s.mu.Lock()
	if flight, ok := s.inflight[cacheKey]; ok {
		s.mu.Unlock()
		select {
		case <-flight.done:
			if flight.err != nil {
				return nil, flight.err
			}
			return cloneRecommendationResult(flight.result), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	flight := &inflightRecommendation{done: make(chan struct{})}
	s.inflight[cacheKey] = flight
	s.mu.Unlock()

	result, err := s.executeRecommend(ctx, input)
	if err == nil && result != nil && len(result.Recommendations) > 0 {
		s.putCached(cacheKey, result)
	}

	flight.result = result
	flight.err = err
	close(flight.done)

	s.mu.Lock()
	delete(s.inflight, cacheKey)
	s.mu.Unlock()

	if err != nil {
		return nil, err
	}
	return cloneRecommendationResult(result), nil
}

func (s *Service) executeRecommend(ctx context.Context, input RecommendInput) (*RecommendationResult, error) {
	queryVec, err := s.embedder.EmbedText(ctx, input.Message)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar embedding da consulta: %w", err)
	}
	if err := models.ValidateEmbedding(queryVec); err != nil {
		return nil, fmt.Errorf("vetor de consulta inválido: %w", err)
	}

	filter := product.SneakerFilter{
		Category:      input.Category,
		Brand:         input.Brand,
		MinPriceCents: input.MinPriceCents,
		MaxPriceCents: input.MaxPriceCents,
	}

	candidates, err := s.retrieveCandidates(ctx, queryVec, filter, input.TopK)
	if err != nil {
		return nil, fmt.Errorf("erro na busca de tênis recomendados: %w", err)
	}

	glossaryEntries, glossaryErr := s.glossaryRepo.VectorSearch(ctx, queryVec, DefaultGlossaryTopK, "")
	if glossaryErr != nil {
		// Fallback resiliente: continua com os candidatos reais caso apenas o glossário falhe.
		glossaryEntries = nil
	}

	glossaryRefs := make([]GlossaryReference, 0, len(glossaryEntries))
	for _, g := range glossaryEntries {
		glossaryRefs = append(glossaryRefs, GlossaryReference{
			Key:         g.Key,
			Name:        g.Name,
			Domain:      g.Domain,
			Description: g.Description,
		})
	}

	if len(candidates) == 0 {
		return &RecommendationResult{
			Answer:               "Não encontrei tênis compatíveis cadastrados no catálogo no momento.",
			Recommendations:      []RecommendedSneaker{},
			GlossaryTechnologies: glossaryRefs,
		}, nil
	}

	synthesis, err := s.recommender.RecommendSneakers(ctx, input.Message, candidates, glossaryEntries)
	if err != nil || synthesis == nil {
		limit := len(candidates)
		if input.TopK > 0 && input.TopK < limit {
			limit = input.TopK
		}
		fallbackRecs := make([]RecommendedSneaker, 0, limit)
		for _, c := range candidates[:limit] {
			fallbackRecs = append(fallbackRecs, RecommendedSneaker{
				Sneaker:       c,
				Justification: buildFallbackJustification(c),
			})
		}
		return &RecommendationResult{
			Answer:               fmt.Sprintf("Encontrei %d modelo(s) compatível(is) no catálogo para \"%s\" (síntese automática direta enquanto o modelo de IA está sob alta demanda).", len(fallbackRecs), input.Message),
			Recommendations:      fallbackRecs,
			GlossaryTechnologies: glossaryRefs,
		}, nil
	}

	candidateByID := make(map[string]models.Tenis, len(candidates))
	candidateByName := make(map[string]models.Tenis, len(candidates))
	for _, c := range candidates {
		candidateByID[strings.ToLower(c.ID.Hex())] = c
		if nameKey := strings.ToLower(strings.TrimSpace(c.Name)); nameKey != "" {
			if _, exists := candidateByName[nameKey]; !exists {
				candidateByName[nameKey] = c
			}
		}
	}

	seenIDs := make(map[string]struct{}, len(candidates))
	finalRecs := make([]RecommendedSneaker, 0, len(synthesis.Recommendations))
	for _, rec := range synthesis.Recommendations {
		normID := normalizeCandidateID(rec.SneakerID)
		if normID == "" {
			continue
		}
		sneaker, exists := candidateByID[normID]
		if !exists {
			sneaker, exists = candidateByName[strings.ToLower(strings.TrimSpace(rec.SneakerID))]
		}
		if !exists {
			// Bloqueia qualquer ID alucinado que não esteja nos candidatos recuperados.
			continue
		}
		canonicalID := strings.ToLower(sneaker.ID.Hex())
		if _, dup := seenIDs[canonicalID]; dup {
			continue
		}
		seenIDs[canonicalID] = struct{}{}
		finalRecs = append(finalRecs, RecommendedSneaker{
			Sneaker:       sneaker,
			Justification: strings.TrimSpace(rec.Justification),
		})
	}

	// Fallback determinístico: se o catálogo retornou candidatos reais mas o LLM não referenciou IDs válidos,
	// garante a exibição dos modelos recuperados via $vectorSearch sem alucinar dados.
	if len(finalRecs) == 0 {
		limit := len(candidates)
		if input.TopK > 0 && input.TopK < limit {
			limit = input.TopK
		}
		for _, c := range candidates[:limit] {
			finalRecs = append(finalRecs, RecommendedSneaker{
				Sneaker:       c,
				Justification: buildFallbackJustification(c),
			})
		}
	}

	return &RecommendationResult{
		Answer:               strings.TrimSpace(synthesis.Answer),
		Recommendations:      finalRecs,
		GlossaryTechnologies: glossaryRefs,
	}, nil
}

func normalizeCandidateID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, `objectid("`) && strings.HasSuffix(lower, `")`) {
		s = s[len(`objectid("`) : len(s)-2]
	} else if strings.HasPrefix(lower, `objectid('`) && strings.HasSuffix(lower, `')`) {
		s = s[len(`objectid('`) : len(s)-2]
	}
	s = strings.Trim(s, `"'`)
	return strings.ToLower(strings.TrimSpace(s))
}

func buildFallbackJustification(s models.Tenis) string {
	parts := make([]string, 0, 3)
	if brand := strings.TrimSpace(s.Brand); brand != "" {
		if cat := strings.TrimSpace(s.Category); cat != "" {
			parts = append(parts, fmt.Sprintf("%s (%s)", brand, cat))
		} else {
			parts = append(parts, brand)
		}
	} else if cat := strings.TrimSpace(s.Category); cat != "" {
		parts = append(parts, cat)
	}
	if s.Ratings != nil {
		parts = append(parts, fmt.Sprintf(
			"Amortecimento %d/100, Aderência %d/100, Conforto %d/100",
			s.Ratings.Cushioning, s.Ratings.Grip, s.Ratings.Comfort,
		))
	}
	if len(parts) == 0 {
		return "Modelo compatível recuperado do catálogo vetorizado."
	}
	return "Modelo compatível recuperado via busca vetorial: " + strings.Join(parts, " · ") + "."
}

func buildIdempotencyCacheKey(explicitKey string, in RecommendInput) string {
	type canonicalInput struct {
		Message       string `json:"message"`
		Category      string `json:"category,omitempty"`
		Brand         string `json:"brand,omitempty"`
		MinPriceCents *int64 `json:"min_price_cents,omitempty"`
		MaxPriceCents *int64 `json:"max_price_cents,omitempty"`
		TopK          int    `json:"top_k"`
	}
	payload, _ := json.Marshal(canonicalInput{
		Message:       strings.Join(strings.Fields(strings.ToLower(in.Message)), " "),
		Category:      strings.ToLower(strings.TrimSpace(in.Category)),
		Brand:         strings.ToLower(strings.TrimSpace(in.Brand)),
		MinPriceCents: in.MinPriceCents,
		MaxPriceCents: in.MaxPriceCents,
		TopK:          in.TopK,
	})
	sum := sha256.Sum256(payload)
	inputHash := hex.EncodeToString(sum[:])
	if explicitKey != "" {
		return explicitKey + ":" + inputHash
	}
	return inputHash
}

func (s *Service) getCached(key string) *RecommendationResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.cache[key]
	if !ok {
		return nil
	}
	if time.Now().After(entry.expiresAt) {
		delete(s.cache, key)
		return nil
	}
	return cloneRecommendationResult(entry.result)
}

func (s *Service) putCached(key string, res *RecommendationResult) {
	if res == nil {
		return
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cache) >= maxIdempotencyEntries {
		for k, v := range s.cache {
			if now.After(v.expiresAt) {
				delete(s.cache, k)
			}
		}
		if len(s.cache) >= maxIdempotencyEntries {
			for k := range s.cache {
				delete(s.cache, k)
				break
			}
		}
	}

	s.cache[key] = cachedRecommendation{
		result:    cloneRecommendationResult(res),
		expiresAt: now.Add(s.ttl),
	}
}

func cloneRecommendationResult(in *RecommendationResult) *RecommendationResult {
	if in == nil {
		return nil
	}
	recs := make([]RecommendedSneaker, len(in.Recommendations))
	copy(recs, in.Recommendations)
	gloss := make([]GlossaryReference, len(in.GlossaryTechnologies))
	copy(gloss, in.GlossaryTechnologies)
	return &RecommendationResult{
		Answer:               in.Answer,
		Recommendations:      recs,
		GlossaryTechnologies: gloss,
	}
}

func (s *Service) retrieveCandidates(ctx context.Context, queryVec []float32, filter product.SneakerFilter, limit int) ([]models.Tenis, error) {
	if limit <= 0 {
		limit = DefaultTopK
	}

	candidates, vectorErr := s.shoeRepo.VectorSearch(ctx, queryVec, filter, limit)
	if vectorErr == nil && len(candidates) > 0 {
		return candidates, nil
	}

	// Fallback 1: busca paginada com os mesmos filtros (funciona mesmo sem índice Atlas Vector Search).
	filterWithPage := filter
	filterWithPage.Page = 1
	filterWithPage.Limit = int64(limit)
	if filtered, _, listErr := s.shoeRepo.ListFiltered(ctx, filterWithPage); listErr == nil && len(filtered) > 0 {
		return filtered, nil
	}

	// Fallback 2: relaxa filtros restritivos caso nenhum item tenha batido exatamente.
	if filter.Category != "" || filter.Brand != "" || filter.MinPriceCents != nil || filter.MaxPriceCents != nil {
		if relaxed, _, listErr := s.shoeRepo.ListFiltered(ctx, product.SneakerFilter{
			Page:  1,
			Limit: int64(limit),
		}); listErr == nil && len(relaxed) > 0 {
			return relaxed, nil
		}
	}

	// Fallback 3: aproveita modelos já cadastrados no pipeline mesmo que ainda não estejam vetorizados.
	if board, boardErr := s.shoeRepo.ListPipelineBoard(ctx); boardErr == nil && len(board) > 0 {
		selected := selectBestBoardCandidates(board, filter, limit)
		if len(selected) > 0 {
			return selected, nil
		}
	}

	if vectorErr != nil {
		return nil, vectorErr
	}
	return []models.Tenis{}, nil
}

func selectBestBoardCandidates(board []models.Tenis, filter product.SneakerFilter, limit int) []models.Tenis {
	statusRank := func(status string) int {
		switch status {
		case models.StatusVectorized:
			return 5
		case models.StatusDataFullyCollected:
			return 4
		case models.StatusDataExtracted:
			return 3
		case models.StatusGeneratedQueries:
			return 2
		case models.StatusPending:
			return 1
		default:
			return 0
		}
	}

	matchesFilter := func(s models.Tenis) bool {
		if brand := strings.TrimSpace(strings.ToLower(filter.Brand)); brand != "" {
			if !strings.Contains(strings.ToLower(s.Brand), brand) && !strings.Contains(strings.ToLower(s.Name), brand) {
				return false
			}
		}
		if cat := strings.TrimSpace(strings.ToLower(filter.Category)); cat != "" {
			if !strings.Contains(strings.ToLower(s.Category), cat) {
				return false
			}
		}
		if filter.MaxPriceCents != nil && s.PriceCents > 0 && s.PriceCents > *filter.MaxPriceCents {
			return false
		}
		if filter.MinPriceCents != nil && s.PriceCents > 0 && s.PriceCents < *filter.MinPriceCents {
			return false
		}
		return true
	}

	ranked := make([]models.Tenis, 0, len(board))
	for _, s := range board {
		if matchesFilter(s) {
			ranked = append(ranked, s)
		}
	}
	if len(ranked) == 0 {
		ranked = append(ranked, board...)
	}

	// Ordenação simples por estágio mais completo no pipeline.
	for i := 0; i < len(ranked); i++ {
		for j := i + 1; j < len(ranked); j++ {
			if statusRank(ranked[j].Status) > statusRank(ranked[i].Status) {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}

	if len(ranked) > limit {
		return ranked[:limit]
	}
	return ranked
}
