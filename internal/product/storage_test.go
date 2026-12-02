package product

import (
	"context"
	"os"
	"sistemaTenis/internal/models"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoShoeRepository_InputValidation(t *testing.T) {
	repo := NewMongoShoeRepository(nil)
	ctx := context.Background()
	validID := bson.NewObjectID()

	if err := repo.EnsureIndexes(ctx); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if err := repo.UpsertBasic(ctx, nil); err == nil {
		t.Fatal("expected error for nil shoe")
	}
	if err := repo.UpsertBasic(ctx, &models.Tenis{Name: "A", Url: "https://a.test"}); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if _, err := repo.GetByID(ctx, validID); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if _, err := repo.ListKnownURLs(ctx); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if err := repo.Update(ctx, validID, &models.Tenis{Name: "A"}); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if err := repo.DeleteByID(ctx, validID); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if _, err := repo.ListModalitiesWithCount(ctx); err == nil {
		t.Fatal("expected error when db is nil")
	}
}

func TestAllowedRollbackTargets(t *testing.T) {
	if !IsValidRollbackTarget(models.StatusVectorized, models.StatusDataExtracted) {
		t.Fatal("expected vectorized -> data_extracted to be a valid rollback target")
	}
	if !IsValidRollbackTarget(models.StatusDataFullyCollected, models.StatusDataExtracted) {
		t.Fatal("expected data fully collected -> data_extracted to be valid")
	}
	if IsValidRollbackTarget(models.StatusPending, models.StatusGeneratedQueries) {
		t.Fatal("expected pending -> generated queries to be invalid")
	}
}

func openTestMongoDB(t *testing.T) *mongo.Database {
	t.Helper()
	if testing.Short() {
		t.Skip("pulando teste de integração MongoDB em modo -short")
	}
	_ = godotenv.Load("../../.env")

	uri := os.Getenv("MONGOSTRING")
	if uri == "" {
		t.Skip("MONGOSTRING não configurada; pulando teste de integração MongoDB")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Skipf("MongoDB indisponível no ambiente atual (pulando teste de integração): %v", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		t.Skipf("MongoDB inacessível no ambiente atual (pulando teste de integração): %v", err)
	}
	t.Cleanup(func() {
		_ = client.Disconnect(context.Background())
	})

	return client.Database("SneakerDB_Test")
}

func TestMongoShoeRepository_InsertIfAbsentAndCRUD(t *testing.T) {
	db := openTestMongoDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	repo := NewMongoShoeRepository(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes failed: %v", err)
	}

	id := bson.NewObjectID()
	testURL := "https://test.nike.local/t/shoe-" + id.Hex()
	shoeCol := db.Collection(SneakersCollection)
	queriesCol := db.Collection(SearchQueriesCollection)
	t.Cleanup(func() {
		_, _ = shoeCol.DeleteMany(context.Background(), bson.M{"_id": id})
		_, _ = queriesCol.DeleteMany(context.Background(), bson.M{"sneaker_id": id})
	})

	// 1. Insert inicial
	initial := &models.Tenis{
		ID:       id,
		Name:     "Nike Pegasus 41",
		Category: "Running",
		Price:    "R$ 899,90",
		Url:      testURL,
		Status:   models.StatusGeneratedQueries,
	}
	if err := repo.UpsertBasic(ctx, initial); err != nil {
		t.Fatalf("initial UpsertBasic failed: %v", err)
	}

	// 2. Reexecução idempotente (insert-if-absent): não deve sobrescrever nome, preço nem status.
	duplicate := &models.Tenis{
		Name:     "Nike Pegasus 41 Altered",
		Category: "Basketball",
		Price:    "R$ 100,00",
		Url:      testURL,
		Status:   models.StatusPending,
	}
	if err := repo.UpsertBasic(ctx, duplicate); err != nil {
		t.Fatalf("duplicate UpsertBasic failed: %v", err)
	}

	count, err := shoeCol.CountDocuments(ctx, bson.M{"url": testURL})
	if err != nil || count != 1 {
		t.Fatalf("expected exactly 1 document for URL, got count=%d err=%v", count, err)
	}

	got, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if got.Name != "Nike Pegasus 41" || got.Status != models.StatusGeneratedQueries {
		t.Fatalf("expected existing document preserved untouched, got %+v", got)
	}

	// 3. ListKnownURLs
	known, err := repo.ListKnownURLs(ctx)
	if err != nil {
		t.Fatalf("ListKnownURLs failed: %v", err)
	}
	if _, ok := known[testURL]; !ok {
		t.Fatalf("expected %s in ListKnownURLs", testURL)
	}

	// 4. Update
	if err := repo.Update(ctx, id, &models.Tenis{Name: "Nike Pegasus 41 Updated", Price: "R$ 949,90", Category: "Running"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	updated, err := repo.GetByID(ctx, id)
	if err != nil || updated.Name != "Nike Pegasus 41 Updated" {
		t.Fatalf("expected updated name, got %+v err=%v", updated, err)
	}

	// 5. DeleteByID deve remover também queries vinculadas em search_queries.
	_, err = queriesCol.InsertOne(ctx, bson.M{"_id": bson.NewObjectID(), "sneaker_id": id, "query": "pegasus 41 review"})
	if err != nil {
		t.Fatalf("failed to seed linked query: %v", err)
	}
	if err := repo.DeleteByID(ctx, id); err != nil {
		t.Fatalf("DeleteByID failed: %v", err)
	}
	if _, err := repo.GetByID(ctx, id); err == nil {
		t.Fatal("expected GetByID to fail after DeleteByID")
	}
	qCount, err := queriesCol.CountDocuments(ctx, bson.M{"sneaker_id": id})
	if err != nil || qCount != 0 {
		t.Fatalf("expected 0 orphan queries after DeleteByID, got %d err=%v", qCount, err)
	}
}
