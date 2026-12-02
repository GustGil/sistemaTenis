package models

import (
	"fmt"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	// Statuses do ciclo de vida do tênis (coleção shoe).
	StatusPending            = "pending"
	StatusGeneratedQueries   = "generated queries"
	StatusCollecting         = "collecting"
	StatusDataExtracted      = "data_extracted"
	StatusCollectionFailed   = "collection_failed"
	StatusValidating          = "validating"
	StatusDataFullyCollected  = "data fully collected"
	StatusValidationFailed    = "validation_failed"
	StatusHumanVerification   = "HUMAN_VERIFICATION"
	StatusVectorizing         = "vectorizing"
	StatusVectorized          = "vectorized"
	StatusVectorizationFailed = "vectorization_failed"

	// EmbeddingDimensions define a dimensionalidade obrigatória dos vetores no Atlas Vector Search.
	EmbeddingDimensions = 768

	// Limites de armazenamento enxuto para source_snippets (Etapa 3).
	MaxSourceSnippets      = 8
	MaxSourceSnippetLength = 240

	// Statuses do ciclo de vida da query de busca (coleção search_queries).
	QueryStatusPendingSearch = "pending_search"
	QueryStatusExecuted      = "executed"
	QueryStatusArchived      = "archived"

	// Papéis de usuário (RBAC).
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Ratings armazena pontuações normalizadas exclusivamente como inteiros (0-100).
type Ratings struct {
	Cushioning   int `bson:"cushioning" json:"cushioning"`
	Grip         int `bson:"grip" json:"grip"`
	Comfort      int `bson:"comfort" json:"comfort"`
	Weight       int `bson:"weight" json:"weight"`
	Durability   int `bson:"durability" json:"durability"`
	Stability    int `bson:"stability,omitempty" json:"stability,omitempty"`
	EnergyReturn int `bson:"energy_return,omitempty" json:"energy_return,omitempty"`
}

// Validate garante que todos os ratings estejam no intervalo [0, 100].
func (r Ratings) Validate() error {
	checks := []struct {
		name string
		val  int
	}{
		{"cushioning", r.Cushioning},
		{"grip", r.Grip},
		{"comfort", r.Comfort},
		{"weight", r.Weight},
		{"durability", r.Durability},
		{"stability", r.Stability},
		{"energy_return", r.EnergyReturn},
	}
	for _, c := range checks {
		if c.val < 0 || c.val > 100 {
			return fmt.Errorf("rating %s deve estar entre 0 e 100 (recebido %d)", c.name, c.val)
		}
	}
	return nil
}

// Dimensions armazena as dimensões físicas extraídas do calçado em milímetros.
type Dimensions struct {
	LengthMM     float64 `bson:"length_mm,omitempty" json:"length_mm,omitempty"`
	WidthMM      float64 `bson:"width_mm,omitempty" json:"width_mm,omitempty"`
	HeightMM     float64 `bson:"height_mm,omitempty" json:"height_mm,omitempty"`
	FoamHeightMM float64 `bson:"foam_height_mm,omitempty" json:"foam_height_mm,omitempty"`
}

// MaterialsByPart descreve os materiais de cada componente do tênis.
type MaterialsByPart struct {
	Upper   string `bson:"upper,omitempty" json:"upper,omitempty"`
	Midsole string `bson:"midsole,omitempty" json:"midsole,omitempty"`
	Outsole string `bson:"outsole,omitempty" json:"outsole,omitempty"`
	Lining  string `bson:"lining,omitempty" json:"lining,omitempty"`
}

// TechnicalSpecs agrupa as especificações técnicas extraídas na Etapa 3.
type TechnicalSpecs struct {
	CushioningTechnology string          `bson:"cushioning_technology,omitempty" json:"cushioning_technology,omitempty"`
	OutsolePattern       string          `bson:"outsole_pattern,omitempty" json:"outsole_pattern,omitempty"`
	MaterialsByPart      MaterialsByPart `bson:"materials_by_part,omitempty" json:"materials_by_part,omitempty"`
}

// SourceEvidence armazena um trecho textual curto (máx. 240 caracteres) e a URL da fonte que comprova um atributo extraído.
type SourceEvidence struct {
	Field     string `bson:"field" json:"field"`
	SourceURL string `bson:"source_url" json:"source_url"`
	Snippet   string `bson:"snippet" json:"snippet"`
}

// NormalizeSourceSnippets higieniza, trunca cada snippet em até 240 caracteres e limita a lista a no máximo 8 evidências.
func NormalizeSourceSnippets(snippets []SourceEvidence) []SourceEvidence {
	if len(snippets) == 0 {
		return nil
	}
	out := make([]SourceEvidence, 0, len(snippets))
	for _, item := range snippets {
		runes := []rune(item.Snippet)
		if len(runes) > MaxSourceSnippetLength {
			item.Snippet = string(runes[:MaxSourceSnippetLength])
		}
		if item.Field == "" && item.Snippet == "" {
			continue
		}
		out = append(out, item)
		if len(out) >= MaxSourceSnippets {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// AthleteRef representa um atleta de alto nível associado ao modelo de tênis.
type AthleteRef struct {
	AthleteName     string `bson:"athlete_name" json:"athlete_name"`
	SportOrCategory string `bson:"sport_or_category" json:"sport_or_category"`
	PhotoURL        string `bson:"photo_url,omitempty" json:"photo_url,omitempty"`
}

// ExtractedSpecs representa o resultado estruturado da extração técnica pelo LLM.
type ExtractedSpecs struct {
	Dimensions           Dimensions       `json:"dimensions"`
	TechnicalSpecs       TechnicalSpecs   `json:"technical_specs"`
	SourceSnippets       []SourceEvidence `json:"source_snippets,omitempty"`
	ImageURL             string           `json:"image_url,omitempty"`
	EditorialDescription string           `json:"editorial_description,omitempty"`
	IdealFor             string           `json:"ideal_for,omitempty"`
	Modalities           []string         `json:"modalities,omitempty"`
	Athletes             []AthleteRef     `json:"athletes,omitempty"`
}

// EvaluationOutcome representa a decisão estruturada do avaliador agêntico.
type EvaluationOutcome struct {
	Approved      bool     `json:"approved"`
	Reason        string   `json:"reason"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// ExtractionEvaluationResult unifica especificações extraídas, evidências curtas e autoavaliação agêntica em 1 única chamada LLM.
type ExtractionEvaluationResult struct {
	Dimensions           Dimensions        `json:"dimensions"`
	TechnicalSpecs       TechnicalSpecs    `json:"technical_specs"`
	SourceSnippets       []SourceEvidence  `json:"source_snippets,omitempty"`
	EditorialDescription string            `json:"editorial_description,omitempty"`
	IdealFor             string            `json:"ideal_for,omitempty"`
	Modalities           []string          `json:"modalities,omitempty"`
	Athletes             []AthleteRef      `json:"athletes,omitempty"`
	Evaluation           EvaluationOutcome `json:"evaluation"`
}

// CohesionOutcome representa o resultado estruturado da checagem de coesão semântica na Etapa 4.
type CohesionOutcome struct {
	Approved        bool     `json:"approved"`
	Reason          string   `json:"reason"`
	Inconsistencies []string `json:"inconsistencies,omitempty"`
}

type Tenis struct {
	ID                  bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name                string          `bson:"name" json:"name"`
	Brand               string          `bson:"brand,omitempty" json:"brand,omitempty"`
	Price               string          `bson:"price" json:"price"`
	PriceCents          int64           `bson:"price_cents,omitempty" json:"price_cents,omitempty"`
	Category               string           `bson:"category" json:"category"`
	Modalities             []string         `bson:"modalities,omitempty" json:"modalities,omitempty"`
	EditorialDescription   string           `bson:"editorial_description,omitempty" json:"editorial_description,omitempty"`
	IdealFor               string           `bson:"ideal_for,omitempty" json:"ideal_for,omitempty"`
	Athletes               []AthleteRef     `bson:"athletes,omitempty" json:"athletes,omitempty"`
	ConflictReason         string           `bson:"conflict_reason,omitempty" json:"conflict_reason,omitempty"`
	Url                    string           `bson:"url" json:"url"`
	ImageURL               string           `bson:"image_url,omitempty" json:"image_url,omitempty"`
	Status                 string           `bson:"status" json:"status"`
	Prompt                 string           `bson:"prompt,omitempty" json:"-"`
	Ratings                *Ratings         `bson:"ratings,omitempty" json:"ratings,omitempty"`
	Dimensions             *Dimensions      `bson:"dimensions,omitempty" json:"dimensions,omitempty"`
	TechnicalSpecs         *TechnicalSpecs  `bson:"technical_specs,omitempty" json:"technical_specs,omitempty"`
	SourceSnippets         []SourceEvidence `bson:"source_snippets,omitempty" json:"source_snippets,omitempty"`
	TriedURLs              []string         `bson:"tried_urls,omitempty" json:"tried_urls,omitempty"`
	CollectionAttempts     int              `bson:"collection_attempts,omitempty" json:"collection_attempts,omitempty"`
	LastCollectionError string          `bson:"last_collection_error,omitempty" json:"last_collection_error,omitempty"`
	CollectionStartedAt *time.Time      `bson:"collection_started_at,omitempty" json:"collection_started_at,omitempty"`
	ValidationAttempts     int             `bson:"validation_attempts,omitempty" json:"validation_attempts,omitempty"`
	LastValidationError    string          `bson:"last_validation_error,omitempty" json:"last_validation_error,omitempty"`
	ValidationStartedAt    *time.Time      `bson:"validation_started_at,omitempty" json:"validation_started_at,omitempty"`
	Embedding              []float32       `bson:"embedding,omitempty" json:"-"`
	VectorizationAttempts  int             `bson:"vectorization_attempts,omitempty" json:"vectorization_attempts,omitempty"`
	LastVectorizationError string          `bson:"last_vectorization_error,omitempty" json:"last_vectorization_error,omitempty"`
	VectorizationStartedAt *time.Time      `bson:"vectorization_started_at,omitempty" json:"vectorization_started_at,omitempty"`
	Paused                 bool            `bson:"paused,omitempty" json:"paused,omitempty"`
	PausedReason           string          `bson:"paused_reason,omitempty" json:"paused_reason,omitempty"`
	PausedAt               *time.Time      `bson:"paused_at,omitempty" json:"paused_at,omitempty"`
	CreatedAt              time.Time       `bson:"created_at,omitempty" json:"created_at,omitempty"`
	UpdatedAt              time.Time       `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
}

// TechnologyGlossaryEntry representa uma entrada curada e vetorizada na coleção technology_glossary.
type TechnologyGlossaryEntry struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Key         string        `bson:"key" json:"key"`
	Name        string        `bson:"name" json:"name"`
	Domain      string        `bson:"domain" json:"domain"`
	Description string        `bson:"description" json:"description"`
	ContentHash string        `bson:"content_hash" json:"content_hash"`
	Embedding   []float32     `bson:"embedding" json:"-"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
}

// ValidateEmbedding garante que o vetor possui exatamente 768 dimensões finitas.
func ValidateEmbedding(vec []float32) error {
	if len(vec) != EmbeddingDimensions {
		return fmt.Errorf("embedding deve possuir exatamente %d dimensões (recebido %d)", EmbeddingDimensions, len(vec))
	}
	for i, v := range vec {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return fmt.Errorf("embedding contém valor não finito no índice %d", i)
		}
	}
	return nil
}

// RecommendationItem representa um tênis recomendado com justificativa técnica.
type RecommendationItem struct {
	SneakerID     string `json:"sneaker_id"`
	Justification string `json:"justification"`
}

// RecommendationSynthesis representa a resposta estruturada do LLM para o Chat RAG.
type RecommendationSynthesis struct {
	Answer          string               `json:"answer"`
	Recommendations []RecommendationItem `json:"recommendations"`
}

// SearchQuery representa uma consulta de busca gerada por IA e vinculada a um tênis.
type SearchQuery struct {
	ID                bson.ObjectID `bson:"_id,omitempty" json:"id"`
	SneakerID         bson.ObjectID `bson:"sneaker_id" json:"sneaker_id"`
	Query             string        `bson:"query" json:"query"`
	NormalizedQuery   string        `bson:"normalized_query" json:"normalized_query"`
	Status            string        `bson:"status" json:"status"`
	GenerationBatchID string        `bson:"generation_batch_id" json:"generation_batch_id"`
	CreatedAt         time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time     `bson:"updated_at" json:"updated_at"`
}

// User representa uma conta autenticável na plataforma.
type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string        `bson:"name" json:"name"`
	Email        string        `bson:"email" json:"email"`
	PasswordHash string        `bson:"password_hash" json:"-"`
	Role         string        `bson:"role" json:"role"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

// CareGuide representa um guia estruturado de cuidados segmentado por material.
type CareGuide struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Material     string        `bson:"material" json:"material"`
	Title        string        `bson:"title" json:"title"`
	Instructions []string      `bson:"instructions" json:"instructions"`
	Warnings     []string      `bson:"warnings,omitempty" json:"warnings,omitempty"`
	VideoURLs    []string      `bson:"video_urls,omitempty" json:"video_urls,omitempty"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

type CrushionTech struct {
	ID       int
	Name     string
	Category []string
}
