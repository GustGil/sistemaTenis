package care

import (
	"context"
	"fmt"
	"sistemaTenis/internal/models"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const CareGuidesCollection = "care_guides"

// CareGuideRepository define o contrato de leitura de guias de cuidado por material.
type CareGuideRepository interface {
	EnsureIndexes(ctx context.Context) error
	List(ctx context.Context, material string) ([]models.CareGuide, error)
}

// MongoCareRepository implementa CareGuideRepository sobre MongoDB.
type MongoCareRepository struct {
	db *mongo.Database
}

// NewMongoCareRepository cria uma instância do repositório de guias de cuidado.
func NewMongoCareRepository(db *mongo.Database) *MongoCareRepository {
	return &MongoCareRepository{db: db}
}

// EnsureIndexes cria o índice único uniq_care_material na coleção care_guides.
func (r *MongoCareRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório de care_guides não inicializado")
	}

	col := r.db.Collection(CareGuidesCollection)
	idx := mongo.IndexModel{
		Keys:    bson.D{{Key: "material", Value: 1}},
		Options: options.Index().SetName("uniq_care_material").SetUnique(true),
	}
	if _, err := col.Indexes().CreateOne(ctx, idx); err != nil {
		return fmt.Errorf("erro ao criar índice em %s: %w", CareGuidesCollection, err)
	}
	return nil
}

// List retorna guias de cuidado filtrando opcionalmente por material normalizado.
func (r *MongoCareRepository) List(ctx context.Context, material string) ([]models.CareGuide, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório de care_guides não inicializado")
	}

	filter := bson.M{}
	if clean := strings.ToLower(strings.TrimSpace(material)); clean != "" {
		filter["material"] = clean
	}

	col := r.db.Collection(CareGuidesCollection)
	opts := options.Find().SetSort(bson.D{{Key: "material", Value: 1}})
	cursor, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar guias de cuidado: %w", err)
	}
	defer cursor.Close(ctx)

	var guides []models.CareGuide
	if err := cursor.All(ctx, &guides); err != nil {
		return nil, fmt.Errorf("erro ao decodificar guias de cuidado: %w", err)
	}
	return guides, nil
}
