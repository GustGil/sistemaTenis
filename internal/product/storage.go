package product

import (
	"context"
	"errors"
	"fmt"
	"sistemaTenis/internal/data"
	"sistemaTenis/internal/models"
	"sistemaTenis/repository"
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

// ErrShoeNotFound indica que o tênis solicitado não existe no repositório.
var ErrShoeNotFound = errors.New("produto não encontrado")

// SneakerFilter define critérios de busca e paginação do catálogo.
type SneakerFilter struct {
	Page          int64
	Limit         int64
	Category      string
	Brand         string
	MinPriceCents *int64
	MaxPriceCents *int64
	MinCushioning *int
	MinGrip       *int
	MinComfort    *int
	MinWeight     *int
	MinDurability *int
}

// ShoeRepository define o contrato de persistência idempotente e CRUD completo para produtos.
type ShoeRepository interface {
	EnsureIndexes(ctx context.Context) error
	UpsertBasic(ctx context.Context, shoe *models.Tenis) error
	GetByID(ctx context.Context, id bson.ObjectID) (*models.Tenis, error)
	FindByURL(ctx context.Context, canonicalURL string) (*models.Tenis, error)
	FindByIDs(ctx context.Context, ids []bson.ObjectID) ([]models.Tenis, error)
	ListFiltered(ctx context.Context, filter SneakerFilter) ([]models.Tenis, int64, error)
	ListKnownURLs(ctx context.Context) (map[string]struct{}, error)
	Update(ctx context.Context, id bson.ObjectID, shoe *models.Tenis) error
	DeleteByID(ctx context.Context, id bson.ObjectID) error
	ClaimNextForCollection(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error)
	SaveExtractedSpecs(ctx context.Context, sneakerID bson.ObjectID, specs *models.ExtractedSpecs) error
	ReleaseCollectionClaim(ctx context.Context, sneakerID bson.ObjectID, transientReason string) error
	RollbackCollection(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int, triedURLs ...string) (string, error)
	ClaimNextForValidation(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error)
	SaveValidatedRatings(ctx context.Context, sneakerID bson.ObjectID, ratings *models.Ratings) error
	RollbackValidation(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error)
	ClaimNextForVectorization(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error)
	SaveVectorizedEmbedding(ctx context.Context, sneakerID bson.ObjectID, embedding []float32) error
	RollbackVectorization(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error)
	ListPipelineBoard(ctx context.Context) ([]models.Tenis, error)
	SetPaused(ctx context.Context, sneakerID bson.ObjectID, paused bool, reason string) (*models.Tenis, error)
	RollbackToStage(ctx context.Context, sneakerID bson.ObjectID, targetStatus string, reason string) (*models.Tenis, error)
	VectorSearch(ctx context.Context, queryVector []float32, filter SneakerFilter, limit int) ([]models.Tenis, error)
}

// MongoShoeRepository implementa ShoeRepository sobre MongoDB.
type MongoShoeRepository struct {
	db *mongo.Database
}

// NewMongoShoeRepository cria uma instância do repositório de produtos MongoDB.
func NewMongoShoeRepository(db *mongo.Database) *MongoShoeRepository {
	return &MongoShoeRepository{db: db}
}

// EnsureIndexes cria o índice único uniq_shoe_url ({ url: 1 }) e idx_shoe_status ({ status: 1 }) na coleção shoe.
func (r *MongoShoeRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}

	col := r.db.Collection(SneakersCollection)
	urlIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "url", Value: 1}},
		Options: options.Index().
			SetName("uniq_shoe_url").
			SetUnique(true),
	}
	statusIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "status", Value: 1}},
		Options: options.Index().SetName("idx_shoe_status"),
	}
	catalogIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "category", Value: 1},
			{Key: "brand", Value: 1},
			{Key: "price_cents", Value: 1},
		},
		Options: options.Index().SetName("idx_shoe_catalog_filter"),
	}

	if _, err := col.Indexes().CreateMany(ctx, []mongo.IndexModel{urlIndex, statusIndex, catalogIndex}); err != nil {
		return fmt.Errorf("erro ao criar índices em %s (verifique eventuais URLs duplicadas pré-existentes): %w", SneakersCollection, err)
	}

	return nil
}

// UpsertBasic persiste o produto apenas se a URL canônica ainda não existir ($setOnInsert exclusivo),
// preservando integralmente documentos pré-existentes e seu status no pipeline.
func (r *MongoShoeRepository) UpsertBasic(ctx context.Context, shoe *models.Tenis) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if shoe == nil {
		return fmt.Errorf("produto não pode ser nil")
	}
	if strings.TrimSpace(shoe.Url) == "" {
		return fmt.Errorf("URL do produto é obrigatória")
	}
	if strings.TrimSpace(shoe.Name) == "" {
		return fmt.Errorf("nome do produto é obrigatório")
	}

	now := time.Now().UTC()
	id := shoe.ID
	if id.IsZero() {
		id = bson.NewObjectID()
	}
	status := strings.TrimSpace(shoe.Status)
	if status == "" {
		status = models.StatusPending
	}

	onInsert := bson.M{
		"_id":        id,
		"url":        shoe.Url,
		"name":       shoe.Name,
		"category":   shoe.Category,
		"price":      shoe.Price,
		"status":     status,
		"prompt":     shoe.Prompt,
		"created_at": now,
		"updated_at": now,
	}
	if strings.TrimSpace(shoe.Brand) != "" {
		onInsert["brand"] = shoe.Brand
	}
	if shoe.PriceCents > 0 {
		onInsert["price_cents"] = shoe.PriceCents
	}
	if shoe.Ratings != nil {
		onInsert["ratings"] = shoe.Ratings
	}
	if strings.TrimSpace(shoe.ImageURL) != "" {
		onInsert["image_url"] = strings.TrimSpace(shoe.ImageURL)
	}

	col := r.db.Collection(SneakersCollection)
	filter := bson.M{"url": shoe.Url}
	update := bson.M{
		"$setOnInsert": onInsert,
	}

	if _, err := col.UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true)); err != nil {
		return fmt.Errorf("erro ao persistir produto %s: %w", shoe.Url, err)
	}

	return nil
}

// ListKnownURLs retorna um conjunto com todas as URLs de produtos já cadastradas.
func (r *MongoShoeRepository) ListKnownURLs(ctx context.Context) (map[string]struct{}, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}

	col := r.db.Collection(SneakersCollection)
	opts := options.Find().SetProjection(bson.M{"url": 1, "_id": 0})
	cursor, err := col.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar URLs conhecidas: %w", err)
	}
	defer cursor.Close(ctx)

	var docs []struct {
		Url string `bson:"url"`
	}
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("erro ao decodificar URLs conhecidas: %w", err)
	}

	known := make(map[string]struct{}, len(docs))
	for _, doc := range docs {
		if strings.TrimSpace(doc.Url) != "" {
			known[doc.Url] = struct{}{}
		}
	}
	return known, nil
}

// GetByID busca um produto pelo seu ObjectID.
func (r *MongoShoeRepository) GetByID(ctx context.Context, id bson.ObjectID) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if id.IsZero() {
		return nil, fmt.Errorf("id inválido")
	}

	col := r.db.Collection(SneakersCollection)
	var shoe models.Tenis
	err := col.FindOne(ctx, bson.M{"_id": id}).Decode(&shoe)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("produto %s não encontrado", id.Hex())
		}
		return nil, fmt.Errorf("erro ao buscar produto %s: %w", id.Hex(), err)
	}

	return &shoe, nil
}

// FindByURL busca um produto pela URL canônica.
func (r *MongoShoeRepository) FindByURL(ctx context.Context, canonicalURL string) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if strings.TrimSpace(canonicalURL) == "" {
		return nil, fmt.Errorf("URL inválida")
	}

	col := r.db.Collection(SneakersCollection)
	var shoe models.Tenis
	err := col.FindOne(ctx, bson.M{"url": canonicalURL}).Decode(&shoe)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("produto não encontrado para URL")
		}
		return nil, fmt.Errorf("erro ao buscar produto por URL: %w", err)
	}
	return &shoe, nil
}

// FindByIDs retorna produtos correspondentes aos ObjectIDs fornecidos.
func (r *MongoShoeRepository) FindByIDs(ctx context.Context, ids []bson.ObjectID) ([]models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if len(ids) == 0 {
		return []models.Tenis{}, nil
	}

	col := r.db.Collection(SneakersCollection)
	cursor, err := col.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar produtos por IDs: %w", err)
	}
	defer cursor.Close(ctx)

	var sneakers []models.Tenis
	if err := cursor.All(ctx, &sneakers); err != nil {
		return nil, fmt.Errorf("erro ao decodificar produtos: %w", err)
	}
	return sneakers, nil
}

// ListFiltered retorna produtos paginados aplicando filtros combinados de catálogo e ratings inteiros.
func (r *MongoShoeRepository) ListFiltered(ctx context.Context, f SneakerFilter) ([]models.Tenis, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, fmt.Errorf("repositório MongoDB não inicializado")
	}

	page := f.Page
	if page <= 0 {
		page = 1
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := bson.M{}
	if strings.TrimSpace(f.Category) != "" {
		query["category"] = strings.TrimSpace(f.Category)
	}
	if strings.TrimSpace(f.Brand) != "" {
		query["brand"] = strings.TrimSpace(f.Brand)
	}
	if f.MinPriceCents != nil || f.MaxPriceCents != nil {
		priceRange := bson.M{}
		if f.MinPriceCents != nil {
			priceRange["$gte"] = *f.MinPriceCents
		}
		if f.MaxPriceCents != nil {
			priceRange["$lte"] = *f.MaxPriceCents
		}
		query["price_cents"] = priceRange
	}
	if f.MinCushioning != nil {
		query["ratings.cushioning"] = bson.M{"$gte": *f.MinCushioning}
	}
	if f.MinGrip != nil {
		query["ratings.grip"] = bson.M{"$gte": *f.MinGrip}
	}
	if f.MinComfort != nil {
		query["ratings.comfort"] = bson.M{"$gte": *f.MinComfort}
	}
	if f.MinWeight != nil {
		query["ratings.weight"] = bson.M{"$gte": *f.MinWeight}
	}
	if f.MinDurability != nil {
		query["ratings.durability"] = bson.M{"$gte": *f.MinDurability}
	}

	col := r.db.Collection(SneakersCollection)
	total, err := col.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao contar produtos filtrados: %w", err)
	}

	opts := options.Find().
		SetSkip((page - 1) * limit).
		SetLimit(limit).
		SetSort(bson.D{{Key: "updated_at", Value: -1}, {Key: "_id", Value: -1}})

	cursor, err := col.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao listar produtos filtrados: %w", err)
	}
	defer cursor.Close(ctx)

	var sneakers []models.Tenis
	if err := cursor.All(ctx, &sneakers); err != nil {
		return nil, 0, fmt.Errorf("erro ao decodificar produtos filtrados: %w", err)
	}
	return sneakers, total, nil
}

// Update atualiza os dados de um produto existente identificado por id.
func (r *MongoShoeRepository) Update(ctx context.Context, id bson.ObjectID, shoe *models.Tenis) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if id.IsZero() {
		return fmt.Errorf("id inválido para atualização")
	}
	if shoe == nil {
		return fmt.Errorf("produto não pode ser nil")
	}
	if strings.TrimSpace(shoe.Name) == "" {
		return fmt.Errorf("nome do produto é obrigatório")
	}

	fields := bson.M{
		"name":       shoe.Name,
		"category":   shoe.Category,
		"price":      shoe.Price,
		"updated_at": time.Now().UTC(),
	}
	if strings.TrimSpace(shoe.Brand) != "" {
		fields["brand"] = shoe.Brand
	}
	if shoe.PriceCents > 0 {
		fields["price_cents"] = shoe.PriceCents
	}
	if shoe.Ratings != nil {
		fields["ratings"] = shoe.Ratings
	}
	if strings.TrimSpace(shoe.Status) != "" {
		fields["status"] = shoe.Status
	}

	col := r.db.Collection(SneakersCollection)
	res, err := col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": fields})
	if err != nil {
		return fmt.Errorf("erro ao atualizar produto %s: %w", id.Hex(), err)
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("produto %s não encontrado para atualização", id.Hex())
	}

	return nil
}

// DeleteByID remove fisicamente o produto e limpa as queries vinculadas em search_queries.
func (r *MongoShoeRepository) DeleteByID(ctx context.Context, id bson.ObjectID) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if id.IsZero() {
		return fmt.Errorf("id inválido para remoção")
	}

	col := r.db.Collection(SneakersCollection)
	res, err := col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("erro ao remover produto %s: %w", id.Hex(), err)
	}
	if res.DeletedCount == 0 {
		return fmt.Errorf("produto %s não encontrado para remoção", id.Hex())
	}

	queriesCol := r.db.Collection(SearchQueriesCollection)
	if _, err := queriesCol.DeleteMany(ctx, bson.M{"sneaker_id": id}); err != nil {
		return fmt.Errorf("produto %s removido, mas falhou ao limpar queries vinculadas: %w", id.Hex(), err)
	}

	return nil
}

// ClaimNextForCollection reivindica atomicamente o próximo tênis elegível para a Etapa 3
// (em "generated queries" ou preso em "collecting" com lease expirado).
func (r *MongoShoeRepository) ClaimNextForCollection(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if leaseTTL <= 0 {
		leaseTTL = 10 * time.Minute
	}

	now := time.Now().UTC()
	staleBefore := now.Add(-leaseTTL)
	filter := bson.M{
		"paused": bson.M{"$ne": true},
		"$or": []bson.M{
			{"status": models.StatusGeneratedQueries},
			{
				"status":                models.StatusCollecting,
				"collection_started_at": bson.M{"$lt": staleBefore},
			},
		},
	}
	update := bson.M{
		"$set": bson.M{
			"status":                models.StatusCollecting,
			"collection_started_at": now,
			"updated_at":            now,
		},
	}
	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After).
		SetSort(bson.D{{Key: "updated_at", Value: 1}})

	var claimed models.Tenis
	err := r.db.Collection(SneakersCollection).FindOneAndUpdate(ctx, filter, update, opts).Decode(&claimed)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("erro ao reivindicar tênis para coleta: %w", err)
	}
	return &claimed, nil
}

// SaveExtractedSpecs persiste dimensions, technical_specs, source_snippets (até 8 itens com snippet <= 240 chars)
// e image_url (apenas se preenchido e sem sobrescrever imagem já existente da Etapa 1), movendo o tênis para "data_extracted".
func (r *MongoShoeRepository) SaveExtractedSpecs(ctx context.Context, sneakerID bson.ObjectID, specs *models.ExtractedSpecs) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() || specs == nil {
		return fmt.Errorf("sneaker_id e specs são obrigatórios")
	}

	now := time.Now().UTC()
	setFields := bson.M{
		"dimensions":            specs.Dimensions,
		"technical_specs":       specs.TechnicalSpecs,
		"status":                models.StatusDataExtracted,
		"last_collection_error": "",
		"updated_at":            now,
	}
	if normalizedSnippets := models.NormalizeSourceSnippets(specs.SourceSnippets); len(normalizedSnippets) > 0 {
		setFields["source_snippets"] = normalizedSnippets
	}
	if candidateImg := strings.TrimSpace(specs.ImageURL); candidateImg != "" {
		existing, err := r.GetByID(ctx, sneakerID)
		if err == nil && strings.TrimSpace(existing.ImageURL) == "" {
			setFields["image_url"] = candidateImg
		}
	}

	res, err := r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID, "status": models.StatusCollecting},
		bson.M{
			"$set": setFields,
			"$unset": bson.M{
				"collection_started_at": "",
			},
		},
	)
	if err != nil {
		return fmt.Errorf("erro ao salvar especificações extraídas do tênis %s: %w", sneakerID.Hex(), err)
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("tênis %s não encontrado em status %q", sneakerID.Hex(), models.StatusCollecting)
	}
	return nil
}

// ReleaseCollectionClaim libera um tênis de "collecting" de volta para "generated queries"
// em caso de erro transiente (429, 5xx, timeout ou context.Canceled) sem incrementar collection_attempts.
func (r *MongoShoeRepository) ReleaseCollectionClaim(ctx context.Context, sneakerID bson.ObjectID, transientReason string) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return fmt.Errorf("sneaker_id inválido para liberação de claim")
	}

	now := time.Now().UTC()
	setFields := bson.M{
		"status":     models.StatusGeneratedQueries,
		"updated_at": now,
	}
	if trimmed := strings.TrimSpace(transientReason); trimmed != "" {
		setFields["last_collection_error"] = trimmed
	}

	_, err := r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID, "status": models.StatusCollecting},
		bson.M{
			"$set": setFields,
			"$unset": bson.M{
				"collection_started_at": "",
			},
		},
	)
	if err != nil {
		return fmt.Errorf("erro ao liberar claim de coleta do tênis %s: %w", sneakerID.Hex(), err)
	}
	return nil
}

// RollbackCollection incrementa collection_attempts, adiciona triedURLs em tried_urls via $addToSet
// e decide entre "generated queries" (se < maxRetries) ou "collection_failed" (se >= maxRetries).
func (r *MongoShoeRepository) RollbackCollection(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int, triedURLs ...string) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return "", fmt.Errorf("sneaker_id inválido para rollback")
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}

	sneaker, err := r.GetByID(ctx, sneakerID)
	if err != nil {
		return "", err
	}

	nextAttempts := sneaker.CollectionAttempts + 1
	nextStatus := models.StatusGeneratedQueries
	if nextAttempts >= maxRetries {
		nextStatus = models.StatusCollectionFailed
	}

	cleanURLs := make([]string, 0, len(triedURLs))
	for _, u := range triedURLs {
		if trimmed := strings.TrimSpace(u); trimmed != "" {
			cleanURLs = append(cleanURLs, trimmed)
		}
	}

	now := time.Now().UTC()
	updateDoc := bson.M{
		"$set": bson.M{
			"status":                nextStatus,
			"collection_attempts":   nextAttempts,
			"last_collection_error": reason,
			"updated_at":            now,
		},
		"$unset": bson.M{
			"collection_started_at": "",
		},
	}
	if len(cleanURLs) > 0 {
		updateDoc["$addToSet"] = bson.M{
			"tried_urls": bson.M{"$each": cleanURLs},
		}
	}

	_, err = r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID},
		updateDoc,
	)
	if err != nil {
		return "", fmt.Errorf("erro ao executar rollback do tênis %s: %w", sneakerID.Hex(), err)
	}
	return nextStatus, nil
}

// ClaimNextForValidation reivindica atomicamente o próximo tênis elegível para a Etapa 4
// (em "data_extracted" ou preso em "validating" com lease expirado).
func (r *MongoShoeRepository) ClaimNextForValidation(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if leaseTTL <= 0 {
		leaseTTL = 10 * time.Minute
	}

	now := time.Now().UTC()
	staleBefore := now.Add(-leaseTTL)
	filter := bson.M{
		"paused": bson.M{"$ne": true},
		"$or": []bson.M{
			{"status": models.StatusDataExtracted},
			{
				"status":                models.StatusValidating,
				"validation_started_at": bson.M{"$lt": staleBefore},
			},
		},
	}
	update := bson.M{
		"$set": bson.M{
			"status":                models.StatusValidating,
			"validation_started_at": now,
			"updated_at":            now,
		},
	}
	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After).
		SetSort(bson.D{{Key: "updated_at", Value: 1}})

	var claimed models.Tenis
	err := r.db.Collection(SneakersCollection).FindOneAndUpdate(ctx, filter, update, opts).Decode(&claimed)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("erro ao reivindicar tênis para validação: %w", err)
	}
	return &claimed, nil
}

// SaveValidatedRatings valida os ratings (0-100), persiste e move o tênis para "data fully collected".
func (r *MongoShoeRepository) SaveValidatedRatings(ctx context.Context, sneakerID bson.ObjectID, ratings *models.Ratings) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() || ratings == nil {
		return fmt.Errorf("sneaker_id e ratings são obrigatórios")
	}
	if err := ratings.Validate(); err != nil {
		return err
	}

	now := time.Now().UTC()
	res, err := r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID, "status": models.StatusValidating},
		bson.M{
			"$set": bson.M{
				"ratings":               ratings,
				"status":                models.StatusDataFullyCollected,
				"last_validation_error": "",
				"updated_at":            now,
			},
		},
	)
	if err != nil {
		return fmt.Errorf("erro ao salvar ratings validados do tênis %s: %w", sneakerID.Hex(), err)
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("tênis %s não encontrado em status %q", sneakerID.Hex(), models.StatusValidating)
	}
	return nil
}

// RollbackValidation incrementa validation_attempts e retorna para "generated queries" (< maxRetries) ou "validation_failed".
func (r *MongoShoeRepository) RollbackValidation(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return "", fmt.Errorf("sneaker_id inválido para rollback")
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}

	sneaker, err := r.GetByID(ctx, sneakerID)
	if err != nil {
		return "", err
	}

	nextAttempts := sneaker.ValidationAttempts + 1
	nextStatus := models.StatusGeneratedQueries
	if nextAttempts >= maxRetries {
		nextStatus = models.StatusValidationFailed
	}

	now := time.Now().UTC()
	_, err = r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID},
		bson.M{
			"$set": bson.M{
				"status":                nextStatus,
				"validation_attempts":   nextAttempts,
				"last_validation_error": reason,
				"updated_at":            now,
			},
			"$unset": bson.M{
				"validation_started_at": "",
			},
		},
	)
	if err != nil {
		return "", fmt.Errorf("erro ao executar rollback da validação do tênis %s: %w", sneakerID.Hex(), err)
	}
	return nextStatus, nil
}

// ClaimNextForVectorization reivindica atomicamente o próximo tênis elegível para a Etapa 5
// (em "data fully collected" ou preso em "vectorizing" com lease expirado).
func (r *MongoShoeRepository) ClaimNextForVectorization(ctx context.Context, leaseTTL time.Duration) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if leaseTTL <= 0 {
		leaseTTL = 10 * time.Minute
	}

	now := time.Now().UTC()
	staleBefore := now.Add(-leaseTTL)
	filter := bson.M{
		"paused": bson.M{"$ne": true},
		"$or": []bson.M{
			{"status": models.StatusDataFullyCollected},
			{
				"status":                   models.StatusVectorizing,
				"vectorization_started_at": bson.M{"$lt": staleBefore},
			},
		},
	}
	update := bson.M{
		"$set": bson.M{
			"status":                   models.StatusVectorizing,
			"vectorization_started_at": now,
			"updated_at":               now,
		},
	}
	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After).
		SetSort(bson.D{{Key: "updated_at", Value: 1}})

	var claimed models.Tenis
	err := r.db.Collection(SneakersCollection).FindOneAndUpdate(ctx, filter, update, opts).Decode(&claimed)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, fmt.Errorf("erro ao reivindicar tênis para vetorização: %w", err)
	}
	return &claimed, nil
}

// SaveVectorizedEmbedding valida o vetor (768d finitas), persiste e move o tênis para "vectorized".
func (r *MongoShoeRepository) SaveVectorizedEmbedding(ctx context.Context, sneakerID bson.ObjectID, embedding []float32) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return fmt.Errorf("sneaker_id inválido para salvar embedding")
	}
	if err := models.ValidateEmbedding(embedding); err != nil {
		return err
	}

	now := time.Now().UTC()
	res, err := r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID, "status": models.StatusVectorizing},
		bson.M{
			"$set": bson.M{
				"embedding":                embedding,
				"status":                   models.StatusVectorized,
				"last_vectorization_error": "",
				"updated_at":               now,
			},
			"$unset": bson.M{
				"vectorization_started_at": "",
			},
		},
	)
	if err != nil {
		return fmt.Errorf("erro ao salvar embedding do tênis %s: %w", sneakerID.Hex(), err)
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("tênis %s não encontrado em status %q", sneakerID.Hex(), models.StatusVectorizing)
	}
	return nil
}

// RollbackVectorization incrementa vectorization_attempts e retorna para "data fully collected" (< maxRetries) ou "vectorization_failed".
func (r *MongoShoeRepository) RollbackVectorization(ctx context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error) {
	if r == nil || r.db == nil {
		return "", fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return "", fmt.Errorf("sneaker_id inválido para rollback")
	}
	if maxRetries <= 0 {
		maxRetries = 3
	}

	sneaker, err := r.GetByID(ctx, sneakerID)
	if err != nil {
		return "", err
	}

	nextAttempts := sneaker.VectorizationAttempts + 1
	nextStatus := models.StatusDataFullyCollected
	if nextAttempts >= maxRetries {
		nextStatus = models.StatusVectorizationFailed
	}

	now := time.Now().UTC()
	_, err = r.db.Collection(SneakersCollection).UpdateOne(
		ctx,
		bson.M{"_id": sneakerID},
		bson.M{
			"$set": bson.M{
				"status":                   nextStatus,
				"vectorization_attempts":   nextAttempts,
				"last_vectorization_error": reason,
				"updated_at":               now,
			},
			"$unset": bson.M{
				"vectorization_started_at": "",
			},
		},
	)
	if err != nil {
		return "", fmt.Errorf("erro ao executar rollback da vetorização do tênis %s: %w", sneakerID.Hex(), err)
	}
	return nextStatus, nil
}

// AllowedRollbackTargets retorna os estados anteriores válidos para rollback manual de um tênis.
func AllowedRollbackTargets(currentStatus string) []string {
	switch currentStatus {
	case models.StatusVectorized, models.StatusVectorizing, models.StatusVectorizationFailed:
		return []string{models.StatusDataFullyCollected, models.StatusDataExtracted, models.StatusGeneratedQueries, models.StatusPending}
	case models.StatusDataFullyCollected, models.StatusValidationFailed, models.StatusValidating:
		return []string{models.StatusDataExtracted, models.StatusGeneratedQueries, models.StatusPending}
	case models.StatusDataExtracted, models.StatusCollecting, models.StatusCollectionFailed:
		return []string{models.StatusGeneratedQueries, models.StatusPending}
	case models.StatusGeneratedQueries:
		return []string{models.StatusPending}
	default:
		return nil
	}
}

// IsValidRollbackTarget verifica se targetStatus é um destino válido de rollback a partir de currentStatus.
func IsValidRollbackTarget(currentStatus, targetStatus string) bool {
	for _, allowed := range AllowedRollbackTargets(currentStatus) {
		if allowed == targetStatus {
			return true
		}
	}
	return false
}

// ListPipelineBoard retorna os tênis do catálogo ordenados por atualização para exibição nas tabelas do dashboard.
func (r *MongoShoeRepository) ListPipelineBoard(ctx context.Context) ([]models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "updated_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetProjection(bson.M{"embedding": 0})

	cursor, err := r.db.Collection(SneakersCollection).Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar tênis do painel de pipeline: %w", err)
	}
	defer cursor.Close(ctx)

	var items []models.Tenis
	if err := cursor.All(ctx, &items); err != nil {
		return nil, fmt.Errorf("erro ao decodificar tênis do painel de pipeline: %w", err)
	}
	if items == nil {
		items = []models.Tenis{}
	}
	return items, nil
}

// SetPaused pausa ou retoma o processamento individual de um tênis de forma idempotente.
func (r *MongoShoeRepository) SetPaused(ctx context.Context, sneakerID bson.ObjectID, paused bool, reason string) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return nil, fmt.Errorf("sneaker_id inválido para pausa/retomada")
	}

	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"paused":     paused,
			"updated_at": now,
		},
	}
	if paused {
		update["$set"].(bson.M)["paused_reason"] = strings.TrimSpace(reason)
		update["$set"].(bson.M)["paused_at"] = now
	} else {
		update["$unset"] = bson.M{
			"paused_reason": "",
			"paused_at":     "",
		}
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated models.Tenis
	err := r.db.Collection(SneakersCollection).FindOneAndUpdate(ctx, bson.M{"_id": sneakerID}, update, opts).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrShoeNotFound
		}
		return nil, fmt.Errorf("erro ao atualizar estado de pausa do tênis %s: %w", sneakerID.Hex(), err)
	}
	return &updated, nil
}

// RollbackToStage reverte manualmente um tênis para um estado anterior válido de forma idempotente,
// limpando artefatos das etapas posteriores descartadas.
func (r *MongoShoeRepository) RollbackToStage(ctx context.Context, sneakerID bson.ObjectID, targetStatus string, reason string) (*models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if sneakerID.IsZero() {
		return nil, fmt.Errorf("sneaker_id inválido para rollback")
	}

	sneaker, err := r.GetByID(ctx, sneakerID)
	if err != nil {
		return nil, err
	}

	// Idempotência: se o tênis já estiver no targetStatus, retorna sem erro.
	if sneaker.Status == targetStatus {
		return sneaker, nil
	}
	if !IsValidRollbackTarget(sneaker.Status, targetStatus) {
		return nil, fmt.Errorf("transição de rollback inválida de %q para %q", sneaker.Status, targetStatus)
	}

	now := time.Now().UTC()
	setFields := bson.M{
		"status":     targetStatus,
		"updated_at": now,
	}
	unsetFields := bson.M{
		"collection_started_at":    "",
		"validation_started_at":    "",
		"vectorization_started_at": "",
	}

	switch targetStatus {
	case models.StatusDataFullyCollected:
		unsetFields["embedding"] = ""
		setFields["vectorization_attempts"] = 0
		setFields["last_vectorization_error"] = strings.TrimSpace(reason)
	case models.StatusDataExtracted:
		unsetFields["embedding"] = ""
		unsetFields["ratings"] = ""
		setFields["validation_attempts"] = 0
		setFields["vectorization_attempts"] = 0
		setFields["last_validation_error"] = strings.TrimSpace(reason)
		setFields["last_vectorization_error"] = ""
	case models.StatusGeneratedQueries:
		unsetFields["embedding"] = ""
		unsetFields["ratings"] = ""
		unsetFields["dimensions"] = ""
		unsetFields["technical_specs"] = ""
		unsetFields["source_snippets"] = ""
		unsetFields["tried_urls"] = ""
		setFields["validation_attempts"] = 0
		setFields["vectorization_attempts"] = 0
		setFields["last_validation_error"] = strings.TrimSpace(reason)
		setFields["last_vectorization_error"] = ""
	case models.StatusPending:
		unsetFields["embedding"] = ""
		unsetFields["ratings"] = ""
		unsetFields["dimensions"] = ""
		unsetFields["technical_specs"] = ""
		unsetFields["source_snippets"] = ""
		unsetFields["tried_urls"] = ""
		setFields["collection_attempts"] = 0
		setFields["validation_attempts"] = 0
		setFields["vectorization_attempts"] = 0
		setFields["last_collection_error"] = strings.TrimSpace(reason)
		setFields["last_validation_error"] = ""
		setFields["last_vectorization_error"] = ""
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated models.Tenis
	err = r.db.Collection(SneakersCollection).FindOneAndUpdate(
		ctx,
		bson.M{"_id": sneakerID},
		bson.M{"$set": setFields, "$unset": unsetFields},
		opts,
	).Decode(&updated)
	if err != nil {
		return nil, fmt.Errorf("erro ao executar rollback manual do tênis %s: %w", sneakerID.Hex(), err)
	}
	return &updated, nil
}

// VectorSearch executa busca semântica $vectorSearch sobre tênis "vectorized" no índice idx_shoe_embedding,
// aplicando pré-filtros opcionais de categoria, marca e faixa de preço em centavos.
func (r *MongoShoeRepository) VectorSearch(ctx context.Context, queryVector []float32, filter SneakerFilter, limit int) ([]models.Tenis, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if err := models.ValidateEmbedding(queryVector); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 5
	}

	preFilter := bson.M{
		"status": models.StatusVectorized,
	}
	if cat := strings.TrimSpace(filter.Category); cat != "" {
		preFilter["category"] = cat
	}
	if brand := strings.TrimSpace(filter.Brand); brand != "" {
		preFilter["brand"] = brand
	}
	if filter.MinPriceCents != nil || filter.MaxPriceCents != nil {
		priceRange := bson.M{}
		if filter.MinPriceCents != nil {
			priceRange["$gte"] = *filter.MinPriceCents
		}
		if filter.MaxPriceCents != nil {
			priceRange["$lte"] = *filter.MaxPriceCents
		}
		preFilter["price_cents"] = priceRange
	}

	pipeline := mongo.Pipeline{
		{{
			Key: "$vectorSearch",
			Value: bson.M{
				"index":         "idx_shoe_embedding",
				"path":          "embedding",
				"queryVector":   queryVector,
				"numCandidates": limit * 10,
				"limit":         limit,
				"filter":        preFilter,
			},
		}},
		{{
			Key:   "$project",
			Value: bson.M{"embedding": 0},
		}},
	}

	cursor, err := r.db.Collection(SneakersCollection).Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("erro na busca vetorial de tênis: %w", err)
	}
	defer cursor.Close(ctx)

	var results []models.Tenis
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("erro ao decodificar resultados vetoriais de tênis: %w", err)
	}
	if results == nil {
		results = []models.Tenis{}
	}
	return results, nil
}

// SaveBasic é mantido para compatibilidade retroativa com fluxos legados.
func SaveBasic(shoe *models.Tenis) {
	repository.InsertAny("SneakerDB", SneakersCollection, shoe)
}

// GetShoesByParam é mantido para compatibilidade retroativa com fluxos legados.
func GetShoesByParam(param *bson.M) map[any]struct{} {
	resp := repository.ProjectionAny("SneakerDB", SneakersCollection, param)
	return data.BsonToMap(resp, "url")
}
