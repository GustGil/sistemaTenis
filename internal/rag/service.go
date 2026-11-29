package rag

import (
	"context"
	"errors"
	"fmt"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"strings"
)

const (
	MinMessageLength    = 3
	MaxMessageLength    = 1000
	DefaultTopK         = 5
	MaxTopK             = 10
	DefaultGlossaryTopK = 4
)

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

// Service orquestra embedding da intenção, $vectorSearch em shoe + technology_glossary e síntese LLM.
type Service struct {
	shoeRepo     product.ShoeRepository
	glossaryRepo glossary.GlossaryRepository
	embedder     llm.EmbeddingProvider
	recommender  llm.RecommendationLLM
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

	candidates, err := s.shoeRepo.VectorSearch(ctx, queryVec, filter, input.TopK)
	if err != nil {
		return nil, fmt.Errorf("erro na busca vetorial de tênis: %w", err)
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
			Answer:               "Não encontrei tênis vetorizados compatíveis com os critérios informados no momento.",
			Recommendations:      []RecommendedSneaker{},
			GlossaryTechnologies: glossaryRefs,
		}, nil
	}

	synthesis, err := s.recommender.RecommendSneakers(ctx, input.Message, candidates, glossaryEntries)
	if err != nil {
		return nil, fmt.Errorf("erro ao sintetizar recomendação: %w", err)
	}
	if synthesis == nil {
		return nil, fmt.Errorf("síntese nula retornada pelo provedor LLM")
	}

	candidateByID := make(map[string]models.Tenis, len(candidates))
	for _, c := range candidates {
		candidateByID[c.ID.Hex()] = c
	}

	seenIDs := make(map[string]struct{}, len(synthesis.Recommendations))
	finalRecs := make([]RecommendedSneaker, 0, len(synthesis.Recommendations))
	for _, rec := range synthesis.Recommendations {
		id := strings.TrimSpace(rec.SneakerID)
		if _, dup := seenIDs[id]; dup {
			continue
		}
		sneaker, exists := candidateByID[id]
		if !exists {
			// Bloqueia qualquer ID alucinado que não esteja nos candidatos recuperados.
			continue
		}
		seenIDs[id] = struct{}{}
		finalRecs = append(finalRecs, RecommendedSneaker{
			Sneaker:       sneaker,
			Justification: strings.TrimSpace(rec.Justification),
		})
	}

	return &RecommendationResult{
		Answer:               strings.TrimSpace(synthesis.Answer),
		Recommendations:      finalRecs,
		GlossaryTechnologies: glossaryRefs,
	}, nil
}
