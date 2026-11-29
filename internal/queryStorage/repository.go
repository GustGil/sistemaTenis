package queryStorage

import (
	"context"
	"fmt"
	"sistemaTenis/internal/models"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	SneakersCollection      = "shoe"
	SearchQueriesCollection = "search_queries"
)

// QueryRepository define o contrato de persistência das queries vinculadas a tênis.
type QueryRepository interface {
	EnsureIndexes(ctx context.Context) error
	FindPendingSneakers(ctx context.Context, limit int64) ([]models.Tenis, error)
	FindSneakerByID(ctx context.Context, sneakerID bson.ObjectID) (*models.Tenis, error)
	ArchiveActiveBySneaker(ctx context.Context, sneakerID bson.ObjectID) error
	MarkQueriesExecuted(ctx context.Context, sneakerID bson.ObjectID, queryIDs []bson.ObjectID) error
	UpsertQueries(ctx context.Context, sneakerID bson.ObjectID, batchID string, queries []string) (int64, error)
	MarkSneakerGenerated(ctx context.Context, sneakerID bson.ObjectID) error
	FindBySneakerID(ctx context.Context, sneakerID bson.ObjectID, onlyPending bool) ([]models.SearchQuery, error)
}

// MongoRepository implementa operações de persistência no MongoDB para search_queries e shoe.
type MongoRepository struct {
	db *mongo.Database
}

// NewMongoRepository cria uma instância do repositório MongoDB.
func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{db: db}
}

// EnsureIndexes cria os índices obrigatórios da coleção search_queries de forma idempotente.
func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}

	col := r.db.Collection(SearchQueriesCollection)

	uniqueActiveIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "sneaker_id", Value: 1},
			{Key: "normalized_query", Value: 1},
		},
		Options: options.Index().
			SetName("uniq_active_sneaker_query").
			SetUnique(true).
			SetPartialFilterExpression(bson.M{
				"status": bson.M{
					"$in": []string{
						models.QueryStatusPendingSearch,
						models.QueryStatusExecuted,
					},
				},
			}),
	}

	lookupIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "sneaker_id", Value: 1},
			{Key: "status", Value: 1},
		},
		Options: options.Index().SetName("idx_sneaker_status"),
	}

	if _, err := col.Indexes().CreateMany(ctx, []mongo.IndexModel{uniqueActiveIndex, lookupIndex}); err != nil {
		return fmt.Errorf("erro ao criar índices em %s: %w", SearchQueriesCollection, err)
	}

	return nil
}

// FindPendingSneakers busca tênis com status "pending" respeitando o limite informado.
func (r *MongoRepository) FindPendingSneakers(ctx context.Context, limit int64) ([]models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}

	col := r.db.Collection(SneakersCollection)
	opts := options.Find()
	if limit > 0 {
		opts.SetLimit(limit)
	}

	cursor, err := col.Find(ctx, bson.M{
		"status": models.StatusPending,
		"paused": bson.M{"$ne": true},
	}, opts)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar tênis pendentes: %w", err)
	}
	defer cursor.Close(ctx)

	var sneakers []models.Tenis
	if err := cursor.All(ctx, &sneakers); err != nil {
		return nil, fmt.Errorf("erro ao decodificar tênis pendentes: %w", err)
	}

	return sneakers, nil
}

// UpsertQueries persiste de forma idempotente as queries vinculadas ao sneakerID.
func (r *MongoRepository) UpsertQueries(ctx context.Context, sneakerID bson.ObjectID, batchID string, queries []string) (int64, error) {
	if r == nil || r.db == nil {
		return 0, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return 0, fmt.Errorf("sneaker_id obrigatório para armazenar queries")
	}
	if len(queries) == 0 {
		return 0, fmt.Errorf("lista de queries não pode ser vazia")
	}

	col := r.db.Collection(SearchQueriesCollection)
	now := time.Now().UTC()
	writes := make([]mongo.WriteModel, 0, len(queries))

	for _, raw := range queries {
		trimmed := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
		if trimmed == "" {
			continue
		}
		normalized := strings.ToLower(trimmed)

		filter := bson.M{
			"sneaker_id":       sneakerID,
			"normalized_query": normalized,
			"status": bson.M{
				"$in": []string{
					models.QueryStatusPendingSearch,
					models.QueryStatusExecuted,
				},
			},
		}

		update := bson.M{
			"$setOnInsert": bson.M{
				"_id":                 bson.NewObjectID(),
				"sneaker_id":          sneakerID,
				"query":               trimmed,
				"normalized_query":    normalized,
				"status":              models.QueryStatusPendingSearch,
				"generation_batch_id": batchID,
				"created_at":          now,
			},
			"$set": bson.M{
				"updated_at": now,
			},
		}

		writes = append(writes, mongo.NewUpdateOneModel().
			SetFilter(filter).
			SetUpdate(update).
			SetUpsert(true))
	}

	if len(writes) == 0 {
		return 0, fmt.Errorf("nenhuma query válida após limpeza")
	}

	res, err := col.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false))
	if err != nil {
		return 0, fmt.Errorf("erro ao persistir queries do tênis %s: %w", sneakerID.Hex(), err)
	}

	return res.UpsertedCount, nil
}

// MarkSneakerGenerated atualiza atomicamente o status do tênis de "pending" para "generated queries".
func (r *MongoRepository) MarkSneakerGenerated(ctx context.Context, sneakerID bson.ObjectID) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return fmt.Errorf("sneaker_id inválido para transição de status")
	}

	col := r.db.Collection(SneakersCollection)
	filter := bson.M{
		"_id":    sneakerID,
		"status": models.StatusPending,
	}
	update := bson.M{
		"$set": bson.M{
			"status":     models.StatusGeneratedQueries,
			"updated_at": time.Now().UTC(),
		},
	}

	res, err := col.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("erro ao atualizar status do tênis %s: %w", sneakerID.Hex(), err)
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("tênis %s não encontrado em status %q", sneakerID.Hex(), models.StatusPending)
	}

	return nil
}

// FindSneakerByID busca um tênis pelo seu ObjectID na coleção shoe.
func (r *MongoRepository) FindSneakerByID(ctx context.Context, sneakerID bson.ObjectID) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return nil, fmt.Errorf("sneaker_id inválido")
	}

	col := r.db.Collection(SneakersCollection)
	var sneaker models.Tenis
	if err := col.FindOne(ctx, bson.M{"_id": sneakerID}).Decode(&sneaker); err != nil {
		return nil, fmt.Errorf("erro ao buscar tênis %s: %w", sneakerID.Hex(), err)
	}
	return &sneaker, nil
}

// ArchiveActiveBySneaker marca queries ativas (pending_search/executed) do tênis como archived.
func (r *MongoRepository) ArchiveActiveBySneaker(ctx context.Context, sneakerID bson.ObjectID) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return fmt.Errorf("sneaker_id obrigatório para arquivar queries")
	}

	col := r.db.Collection(SearchQueriesCollection)
	filter := bson.M{
		"sneaker_id": sneakerID,
		"status": bson.M{
			"$in": []string{
				models.QueryStatusPendingSearch,
				models.QueryStatusExecuted,
			},
		},
	}
	update := bson.M{
		"$set": bson.M{
			"status":     models.QueryStatusArchived,
			"updated_at": time.Now().UTC(),
		},
	}

	if _, err := col.UpdateMany(ctx, filter, update); err != nil {
		return fmt.Errorf("erro ao arquivar queries do tênis %s: %w", sneakerID.Hex(), err)
	}

	return nil
}

// FindBySneakerID recupera todas as queries vinculadas ao sneakerID, ordenadas por created_at.
// Quando onlyPending é true, retorna apenas queries em status "pending_search".
func (r *MongoRepository) FindBySneakerID(ctx context.Context, sneakerID bson.ObjectID, onlyPending bool) ([]models.SearchQuery, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return nil, fmt.Errorf("sneaker_id inválido para consulta")
	}

	col := r.db.Collection(SearchQueriesCollection)
	filter := bson.M{"sneaker_id": sneakerID}
	if onlyPending {
		filter["status"] = models.QueryStatusPendingSearch
	}

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})
	cursor, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar queries do tênis %s: %w", sneakerID.Hex(), err)
	}
	defer cursor.Close(ctx)

	var queries []models.SearchQuery
	if err := cursor.All(ctx, &queries); err != nil {
		return nil, fmt.Errorf("erro ao decodificar queries do tênis %s: %w", sneakerID.Hex(), err)
	}

	return queries, nil
}

// MarkQueriesExecuted marca as queries especificadas de um tênis como executed de forma idempotente.
func (r *MongoRepository) MarkQueriesExecuted(ctx context.Context, sneakerID bson.ObjectID, queryIDs []bson.ObjectID) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return fmt.Errorf("sneaker_id inválido")
	}
	if len(queryIDs) == 0 {
		return nil
	}

	col := r.db.Collection(SearchQueriesCollection)
	filter := bson.M{
		"_id":        bson.M{"$in": queryIDs},
		"sneaker_id": sneakerID,
		"status":     models.QueryStatusPendingSearch,
	}
	update := bson.M{
		"$set": bson.M{
			"status":     models.QueryStatusExecuted,
			"updated_at": time.Now().UTC(),
		},
	}

	if _, err := col.UpdateMany(ctx, filter, update); err != nil {
		return fmt.Errorf("erro ao marcar queries como executadas para %s: %w", sneakerID.Hex(), err)
	}
	return nil
}
