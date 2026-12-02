package vectorizer

import (
	"fmt"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	ShoeVectorIndexName     = "idx_shoe_embedding"
	GlossaryVectorIndexName = glossary.VectorIndexName
	VectorSimilarityCosine  = "cosine"
)

// VectorIndexField descreve um campo vetorial ou de filtro em um índice Atlas Vector Search.
type VectorIndexField struct {
	Type          string `json:"type"`
	Path          string `json:"path"`
	NumDimensions int    `json:"numDimensions,omitempty"`
	Similarity    string `json:"similarity,omitempty"`
}

// VectorIndexDefinition especifica os metadados verificáveis de um índice vetorial no MongoDB Atlas.
type VectorIndexDefinition struct {
	Collection string             `json:"collection"`
	IndexName  string             `json:"indexName"`
	Type       string             `json:"type"`
	Fields     []VectorIndexField `json:"fields"`
}

// DefaultVectorIndexDefinitions retorna as definições oficiais (cosine, 768 dimensões)
// para as coleções shoe e technology_glossary.
func DefaultVectorIndexDefinitions() []VectorIndexDefinition {
	return []VectorIndexDefinition{
		{
			Collection: product.SneakersCollection,
			IndexName:  ShoeVectorIndexName,
			Type:       "vectorSearch",
			Fields: []VectorIndexField{
				{
					Type:          "vector",
					Path:          "embedding",
					NumDimensions: models.EmbeddingDimensions,
					Similarity:    VectorSimilarityCosine,
				},
				{Type: "filter", Path: "status"},
				{Type: "filter", Path: "category"},
				{Type: "filter", Path: "modalities"},
				{Type: "filter", Path: "brand"},
				{Type: "filter", Path: "price_cents"},
			},
		},
		{
			Collection: glossary.CollectionName,
			IndexName:  GlossaryVectorIndexName,
			Type:       "vectorSearch",
			Fields: []VectorIndexField{
				{
					Type:          "vector",
					Path:          "embedding",
					NumDimensions: models.EmbeddingDimensions,
					Similarity:    VectorSimilarityCosine,
				},
				{Type: "filter", Path: "domain"},
			},
		},
	}
}

// BuildVectorSearchStage constrói um estágio de agregação $vectorSearch validando
// o nome do índice e a dimensionalidade (768d finitas) do vetor de consulta.
func BuildVectorSearchStage(indexName string, queryVector []float32, limit int, filter bson.M) (bson.D, error) {
	trimmed := strings.TrimSpace(indexName)
	if trimmed == "" {
		return nil, fmt.Errorf("nome do índice vetorial é obrigatório")
	}
	if err := models.ValidateEmbedding(queryVector); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 5
	}

	stage := bson.M{
		"index":         trimmed,
		"path":          "embedding",
		"queryVector":   queryVector,
		"numCandidates": limit * 10,
		"limit":         limit,
	}
	if len(filter) > 0 {
		stage["filter"] = filter
	}

	return bson.D{{Key: "$vectorSearch", Value: stage}}, nil
}
