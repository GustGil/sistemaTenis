package glossary

import (
	"context"
	"errors"
	"fmt"
	"sistemaTenis/internal/models"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	CollectionName     = "technology_glossary"
	VectorIndexName    = "idx_glossary_embedding"
	DefaultSearchLimit = 5
)

// GlossaryRepository define o contrato de persistência idempotente e busca vetorial do glossário.
type GlossaryRepository interface {
	EnsureIndexes(ctx context.Context) error
	GetByKey(ctx context.Context, key string) (*models.TechnologyGlossaryEntry, error)
	UpsertEntry(ctx context.Context, entry *models.TechnologyGlossaryEntry) error
	ListAll(ctx context.Context) ([]models.TechnologyGlossaryEntry, error)
	VectorSearch(ctx context.Context, queryVector []float32, limit int, domain string) ([]models.TechnologyGlossaryEntry, error)
}

// MongoGlossaryRepository implementa GlossaryRepository sobre MongoDB.
type MongoGlossaryRepository struct {
	db *mongo.Database
}

// NewMongoGlossaryRepository cria uma instância do repositório do glossário de tecnologias.
func NewMongoGlossaryRepository(db *mongo.Database) *MongoGlossaryRepository {
	return &MongoGlossaryRepository{db: db}
}

// EnsureIndexes cria os índices únicos e de domínio na coleção technology_glossary.
func (r *MongoGlossaryRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}

	coll := r.db.Collection(CollectionName)
	idxModels := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "key", Value: 1}},
			Options: options.Index().SetName("uniq_glossary_key").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "domain", Value: 1}},
			Options: options.Index().SetName("idx_glossary_domain"),
		},
	}

	if _, err := coll.Indexes().CreateMany(ctx, idxModels); err != nil {
		return fmt.Errorf("erro ao criar índices em %s: %w", CollectionName, err)
	}
	return nil
}

// GetByKey busca uma entrada do glossário pela sua chave canônica única.
func (r *MongoGlossaryRepository) GetByKey(ctx context.Context, key string) (*models.TechnologyGlossaryEntry, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return nil, fmt.Errorf("chave do glossário não pode ser vazia")
	}

	var entry models.TechnologyGlossaryEntry
	err := r.db.Collection(CollectionName).FindOne(ctx, bson.M{"key": trimmed}).Decode(&entry)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("erro ao buscar entrada %q no glossário: %w", trimmed, err)
	}
	return &entry, nil
}

// UpsertEntry persiste ou atualiza de forma idempotente uma entrada do glossário pela chave canônica.
func (r *MongoGlossaryRepository) UpsertEntry(ctx context.Context, entry *models.TechnologyGlossaryEntry) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if entry == nil {
		return fmt.Errorf("entrada do glossário não pode ser nil")
	}
	key := strings.TrimSpace(entry.Key)
	if key == "" || strings.TrimSpace(entry.Name) == "" || strings.TrimSpace(entry.Description) == "" {
		return fmt.Errorf("key, name e description são obrigatórios no glossário")
	}
	if err := models.ValidateEmbedding(entry.Embedding); err != nil {
		return err
	}

	now := time.Now().UTC()
	entry.Key = key
	entry.UpdatedAt = now

	update := bson.M{
		"$set": bson.M{
			"key":          key,
			"name":         strings.TrimSpace(entry.Name),
			"domain":       strings.TrimSpace(entry.Domain),
			"description":  strings.TrimSpace(entry.Description),
			"content_hash": strings.TrimSpace(entry.ContentHash),
			"embedding":    entry.Embedding,
			"updated_at":   now,
		},
		"$setOnInsert": bson.M{
			"_id": bson.NewObjectID(),
		},
	}
	opts := options.UpdateOne().SetUpsert(true)
	if _, err := r.db.Collection(CollectionName).UpdateOne(ctx, bson.M{"key": key}, update, opts); err != nil {
		return fmt.Errorf("erro ao realizar upsert da entrada %q no glossário: %w", key, err)
	}
	return nil
}

// ListAll retorna todas as entradas cadastradas no glossário ordenadas por chave canônica.
func (r *MongoGlossaryRepository) ListAll(ctx context.Context) ([]models.TechnologyGlossaryEntry, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}

	opts := options.Find().SetSort(bson.D{{Key: "key", Value: 1}})
	cursor, err := r.db.Collection(CollectionName).Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar entradas do glossário: %w", err)
	}
	defer cursor.Close(ctx)

	var entries []models.TechnologyGlossaryEntry
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, fmt.Errorf("erro ao decodificar entradas do glossário: %w", err)
	}
	return entries, nil
}

// VectorSearch executa agregação $vectorSearch sobre technology_glossary no MongoDB Atlas.
func (r *MongoGlossaryRepository) VectorSearch(ctx context.Context, queryVector []float32, limit int, domain string) ([]models.TechnologyGlossaryEntry, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if err := models.ValidateEmbedding(queryVector); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = DefaultSearchLimit
	}

	vectorStage := bson.M{
		"index":         VectorIndexName,
		"path":          "embedding",
		"queryVector":   queryVector,
		"numCandidates": limit * 10,
		"limit":         limit,
	}
	if trimmedDomain := strings.TrimSpace(domain); trimmedDomain != "" {
		vectorStage["filter"] = bson.M{"domain": trimmedDomain}
	}

	pipeline := mongo.Pipeline{
		{{Key: "$vectorSearch", Value: vectorStage}},
	}
	cursor, err := r.db.Collection(CollectionName).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("erro na busca vetorial do glossário: %w", err)
	}
	defer cursor.Close(ctx)

	var entries []models.TechnologyGlossaryEntry
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resultados vetoriais do glossário: %w", err)
	}
	return entries, nil
}
