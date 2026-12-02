package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	RuntimeGuardrailsSettingsID = "runtime_guardrails"
	DefaultSimilarityThreshold  = 0.70
	MinSimilarityThreshold      = 0.30
	MaxSimilarityThreshold      = 0.95

	FeedbackUseful    = "useful"
	FeedbackNotUseful = "not_useful"
)

// BrandPriorityRule define uma regra comercial ativa de priorização de marca no desempate.
type BrandPriorityRule struct {
	Brand       string  `bson:"brand" json:"brand"`
	BoostWeight float64 `bson:"boost_weight" json:"boost_weight"`
	Active      bool    `bson:"active" json:"active"`
}

// SystemSettings armazena as configurações dinâmicas de runtime lidas pelo motor RAG sem redeploy.
type SystemSettings struct {
	ID                   string              `bson:"_id" json:"id"`
	SimilarityThreshold  float64             `bson:"similarity_threshold" json:"similarity_threshold"`
	CommercialPriorities []BrandPriorityRule `bson:"commercial_priorities,omitempty" json:"commercial_priorities,omitempty"`
	UpdatedBy            string              `bson:"updated_by,omitempty" json:"updated_by,omitempty"`
	UpdatedAt            time.Time           `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

// DefaultSystemSettings retorna a configuração padrão de guardrails.
func DefaultSystemSettings() SystemSettings {
	return SystemSettings{
		ID:                   RuntimeGuardrailsSettingsID,
		SimilarityThreshold:  DefaultSimilarityThreshold,
		CommercialPriorities: []BrandPriorityRule{},
		UpdatedAt:            time.Now().UTC(),
	}
}

// ChatSession representa uma sessão de conversa autenticada no /chat para auditoria e contexto multi-turno.
type ChatSession struct {
	ID                  bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID              bson.ObjectID `bson:"user_id" json:"user_id"`
	UserEmail           string        `bson:"user_email,omitempty" json:"user_email,omitempty"`
	QualificationUsed   bool          `bson:"qualification_used" json:"qualification_used"`
	LastFeedback        string        `bson:"last_feedback,omitempty" json:"last_feedback,omitempty"`
	HasGuardrailTrigger bool          `bson:"has_guardrail_trigger" json:"has_guardrail_trigger"`
	RequiresAttention   bool          `bson:"requires_attention" json:"requires_attention"`
	TurnCount           int           `bson:"turn_count" json:"turn_count"`
	TotalTokens         int           `bson:"total_tokens" json:"total_tokens"`
	AvgLatencyMS        int64         `bson:"avg_latency_ms" json:"avg_latency_ms"`
	CreatedAt           time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt           time.Time     `bson:"updated_at" json:"updated_at"`
}

// TurnSourceLink representa uma fonte clicável exibida ao usuário na resposta do chat.
type TurnSourceLink struct {
	Title string `bson:"title" json:"title"`
	URL   string `bson:"url" json:"url"`
}

// TurnRecommendation registra um modelo recomendado dentro de um turno do chat.
type TurnRecommendation struct {
	SneakerID     string           `bson:"sneaker_id" json:"sneaker_id"`
	Name          string           `bson:"name" json:"name"`
	AdherencePct  int              `bson:"adherence_pct" json:"adherence_pct"`
	Justification string           `bson:"justification" json:"justification"`
	Sources       []TurnSourceLink `bson:"sources,omitempty" json:"sources,omitempty"`
}

// RetrievedChunk registra um trecho vetorial recuperado e seu score de similaridade.
type RetrievedChunk struct {
	SneakerID       string  `bson:"sneaker_id" json:"sneaker_id"`
	SneakerName     string  `bson:"sneaker_name" json:"sneaker_name"`
	SimilarityScore float64 `bson:"similarity_score" json:"similarity_score"`
	Excerpt         string  `bson:"excerpt" json:"excerpt"`
}

// TurnLatency detalha os tempos de resposta em milissegundos.
type TurnLatency struct {
	VectorSearchMS  int64 `bson:"vector_search_ms" json:"vector_search_ms"`
	LLMGenerationMS int64 `bson:"llm_generation_ms" json:"llm_generation_ms"`
	TotalMS         int64 `bson:"total_ms" json:"total_ms"`
}

// TurnTokens registra o consumo de tokens de entrada e saída de um turno.
type TurnTokens struct {
	InputTokens  int `bson:"input_tokens" json:"input_tokens"`
	OutputTokens int `bson:"output_tokens" json:"output_tokens"`
	TotalTokens  int `bson:"total_tokens" json:"total_tokens"`
}

// ChatTurn representa uma interação completa (pergunta + fluxo RAG + resposta + feedback) na sessão.
type ChatTurn struct {
	ID                     bson.ObjectID        `bson:"_id,omitempty" json:"id"`
	SessionID              bson.ObjectID        `bson:"session_id" json:"session_id"`
	UserMessage            string               `bson:"user_message" json:"user_message"`
	RewrittenQuery         string               `bson:"rewritten_query,omitempty" json:"rewritten_query,omitempty"`
	ExtractedFilters       map[string]any       `bson:"extracted_filters,omitempty" json:"extracted_filters,omitempty"`
	IsQualification        bool                 `bson:"is_qualification" json:"is_qualification"`
	QualificationQuestions []string             `bson:"qualification_questions,omitempty" json:"qualification_questions,omitempty"`
	AssistantAnswer        string               `bson:"assistant_answer" json:"assistant_answer"`
	Recommendations        []TurnRecommendation `bson:"recommendations,omitempty" json:"recommendations,omitempty"`
	RetrievedChunks        []RetrievedChunk     `bson:"retrieved_chunks,omitempty" json:"retrieved_chunks,omitempty"`
	GuardrailTriggered     bool                 `bson:"guardrail_triggered" json:"guardrail_triggered"`
	SimilarityThreshold    float64              `bson:"similarity_threshold,omitempty" json:"similarity_threshold,omitempty"`
	LatencyMS              TurnLatency          `bson:"latency_ms" json:"latency_ms"`
	Tokens                 TurnTokens           `bson:"tokens" json:"tokens"`
	Feedback               string               `bson:"feedback,omitempty" json:"feedback,omitempty"`
	FeedbackAt             *time.Time           `bson:"feedback_at,omitempty" json:"feedback_at,omitempty"`
	CreatedAt              time.Time            `bson:"created_at" json:"created_at"`
}
