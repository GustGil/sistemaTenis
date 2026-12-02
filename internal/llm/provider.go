package llm

import (
	"context"
	"sistemaTenis/internal/models"
)

// LLMProvider define o contrato de geração estruturada de queries via LLM.
type LLMProvider interface {
	GenerateSearchQueries(ctx context.Context, sneaker models.Tenis) ([]string, error)
}

// FetchedSourceInput representa uma fonte web limpa enviada para extração e autoavaliação unificada na Etapa 3.
type FetchedSourceInput struct {
	URL       string `json:"url"`
	Title     string `json:"title,omitempty"`
	CleanText string `json:"clean_text"`
}

// CollectorLLM define o contrato de extração técnica estruturada e autoavaliação agêntica da Etapa 3.
type CollectorLLM interface {
	ExtractTechnicalSpecs(ctx context.Context, sneaker models.Tenis, cleanTexts []string) (*models.ExtractedSpecs, error)
	EvaluateExtraction(ctx context.Context, sneaker models.Tenis, specs *models.ExtractedSpecs, cleanTexts []string) (*models.EvaluationOutcome, error)
	ExtractAndEvaluateSpecs(ctx context.Context, sneaker models.Tenis, pages []FetchedSourceInput) (*models.ExtractionEvaluationResult, error)
}

// EmbeddingDimensions define a dimensionalidade padrão dos vetores semânticos (Atlas Vector Search).
const EmbeddingDimensions = models.EmbeddingDimensions

// ValidatorRatingLLM define o contrato de checagem semântica e normalização de ratings (0-100) da Etapa 4.
type ValidatorRatingLLM interface {
	CheckSemanticCohesion(ctx context.Context, sneaker models.Tenis) (*models.CohesionOutcome, error)
	GenerateNormalizedRatings(ctx context.Context, sneaker models.Tenis) (*models.Ratings, error)
}

// EmbeddingProvider define o contrato desacoplado de geração de embeddings (768 dimensões) da Etapa 5.
type EmbeddingProvider interface {
	EmbedText(ctx context.Context, text string) ([]float32, error)
}

// RecommendationLLM define o contrato de síntese fundamentada para o Chat RAG da Seção 3.4.
type RecommendationLLM interface {
	RecommendSneakers(ctx context.Context, query string, candidates []models.Tenis, glossary []models.TechnologyGlossaryEntry) (*models.RecommendationSynthesis, error)
}

// QueryRewriteResult representa o resultado estruturado da reescrita de query e detecção de necessidade de qualificação.
type QueryRewriteResult struct {
	RewrittenQuery         string   `json:"rewritten_query"`
	NeedsQualification     bool     `json:"needs_qualification"`
	QualificationQuestions []string `json:"qualification_questions,omitempty"`
	Modality               string   `json:"modality,omitempty"`
	Brand                  string   `json:"brand,omitempty"`
	MaxPriceCents          *int64   `json:"max_price_cents,omitempty"`
	MaxDropMM              *float64 `json:"max_drop_mm,omitempty"`
	MaxWeightG             *float64 `json:"max_weight_g,omitempty"`
	Tokens                 models.TurnTokens `json:"tokens,omitempty"`
}

// QueryRewriterLLM define o contrato opcional para reescrita de query multi-turno e qualificação inicial.
type QueryRewriterLLM interface {
	RewriteAndExtractQuery(ctx context.Context, message string, history []string, canQualify bool) (*QueryRewriteResult, error)
}

// DiscoveredSneakerCandidate representa um novo modelo de tênis sugerido na etapa de descoberta.
type DiscoveredSneakerCandidate struct {
	Name     string `json:"name"`
	Brand    string `json:"brand"`
	Category string `json:"category"`
	Price    string `json:"price,omitempty"`
	URL      string `json:"url,omitempty"`
}

// DiscoveryLLM define o contrato para descoberta estruturada de novos tênis de corrida.
type DiscoveryLLM interface {
	DiscoverNewSneakers(ctx context.Context, limit int, existingNames []string, webSnippets []string, topic string) ([]DiscoveredSneakerCandidate, error)
}
