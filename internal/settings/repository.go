package settings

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

const CollectionName = "system_settings"

// Repository define o contrato de leitura e atualização das configurações de runtime.
type Repository interface {
	EnsureIndexes(ctx context.Context) error
	GetRuntimeSettings(ctx context.Context) (models.SystemSettings, error)
	SaveRuntimeSettings(ctx context.Context, input models.SystemSettings) (models.SystemSettings, error)
}

// MongoRepository implementa Repository sobre MongoDB.
type MongoRepository struct {
	db *mongo.Database
}

// NewMongoRepository cria o repositório de configurações de runtime.
func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{db: db}
}

// EnsureIndexes garante existência do documento singleton com valores padrão caso ausente.
func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	defaults := models.DefaultSystemSettings()
	col := r.db.Collection(CollectionName)
	_, err := col.UpdateOne(
		ctx,
		bson.M{"_id": models.RuntimeGuardrailsSettingsID},
		bson.M{"$setOnInsert": defaults},
		options.UpdateOne().SetUpsert(true),
	)
	return err
}

// GetRuntimeSettings lê as configurações atuais diretamente do banco sem cache obsoleto.
func (r *MongoRepository) GetRuntimeSettings(ctx context.Context) (models.SystemSettings, error) {
	if r == nil || r.db == nil {
		return models.DefaultSystemSettings(), fmt.Errorf("repositório MongoDB não inicializado")
	}
	var doc models.SystemSettings
	err := r.db.Collection(CollectionName).FindOne(
		ctx,
		bson.M{"_id": models.RuntimeGuardrailsSettingsID},
	).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return models.DefaultSystemSettings(), nil
		}
		return models.DefaultSystemSettings(), fmt.Errorf("erro ao ler system_settings: %w", err)
	}
	if doc.SimilarityThreshold < models.MinSimilarityThreshold || doc.SimilarityThreshold > models.MaxSimilarityThreshold {
		doc.SimilarityThreshold = models.DefaultSimilarityThreshold
	}
	return doc, nil
}

// SaveRuntimeSettings valida e persiste as configurações de guardrails e priorização comercial.
func (r *MongoRepository) SaveRuntimeSettings(ctx context.Context, input models.SystemSettings) (models.SystemSettings, error) {
	if r == nil || r.db == nil {
		return models.SystemSettings{}, fmt.Errorf("repositório MongoDB não inicializado")
	}
	normalized, err := ValidateAndNormalize(input)
	if err != nil {
		return models.SystemSettings{}, err
	}

	col := r.db.Collection(CollectionName)
	_, err = col.UpdateOne(
		ctx,
		bson.M{"_id": models.RuntimeGuardrailsSettingsID},
		bson.M{"$set": normalized},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return models.SystemSettings{}, fmt.Errorf("erro ao salvar system_settings: %w", err)
	}
	return normalized, nil
}

// ValidateAndNormalize valida o limiar de similaridade e higieniza regras comerciais de marcas.
func ValidateAndNormalize(input models.SystemSettings) (models.SystemSettings, error) {
	if input.SimilarityThreshold < models.MinSimilarityThreshold || input.SimilarityThreshold > models.MaxSimilarityThreshold {
		return models.SystemSettings{}, fmt.Errorf(
			"similarity_threshold deve estar entre %.2f e %.2f",
			models.MinSimilarityThreshold,
			models.MaxSimilarityThreshold,
		)
	}

	seenBrands := make(map[string]struct{}, len(input.CommercialPriorities))
	cleanRules := make([]models.BrandPriorityRule, 0, len(input.CommercialPriorities))
	for _, rule := range input.CommercialPriorities {
		brand := strings.TrimSpace(rule.Brand)
		if brand == "" {
			continue
		}
		key := strings.ToLower(brand)
		if _, dup := seenBrands[key]; dup {
			continue
		}
		seenBrands[key] = struct{}{}

		boost := rule.BoostWeight
		if boost < 0 {
			boost = 0
		}
		if boost > 0.25 {
			boost = 0.25
		}
		cleanRules = append(cleanRules, models.BrandPriorityRule{
			Brand:       brand,
			BoostWeight: boost,
			Active:      rule.Active,
		})
	}

	return models.SystemSettings{
		ID:                   models.RuntimeGuardrailsSettingsID,
		SimilarityThreshold:  input.SimilarityThreshold,
		CommercialPriorities: cleanRules,
		UpdatedBy:            strings.TrimSpace(input.UpdatedBy),
		UpdatedAt:            time.Now().UTC(),
	}, nil
}
