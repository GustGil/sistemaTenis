package queryStorage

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

func TestMongoRepository_InputValidation(t *testing.T) {
	repo := NewMongoRepository(nil)
	ctx := context.Background()

	if err := repo.EnsureIndexes(ctx); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if _, err := repo.UpsertQueries(ctx, bson.NewObjectID(), "b1", []string{"q1"}); err == nil {
		t.Fatal("expected error when db is nil")
	}
	if err := repo.ArchiveActiveBySneaker(ctx, bson.NewObjectID()); err == nil {
		t.Fatal("expected error when db is nil")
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

	db := client.Database("SneakerDB_Test")
	return db
}

func TestMongoRepository_IdempotentUpsertAndArchive(t *testing.T) {
	db := openTestMongoDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	repo := NewMongoRepository(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes failed: %v", err)
	}

	sneakerID := bson.NewObjectID()
	col := db.Collection(SearchQueriesCollection)
	t.Cleanup(func() {
		_, _ = col.DeleteMany(context.Background(), bson.M{"sneaker_id": sneakerID})
	})

	queries := []string{"Nike Pegasus 41 review", "  nike   pegasus 41  REVIEW "}
	inserted1, err := repo.UpsertQueries(ctx, sneakerID, "batch-1", queries)
	if err != nil {
		t.Fatalf("first UpsertQueries failed: %v", err)
	}
	if inserted1 != 1 {
		t.Fatalf("expected 1 inserted document after normalization, got %d", inserted1)
	}

	// Reexecução idempotente com a mesma query não deve inserir duplicata.
	inserted2, err := repo.UpsertQueries(ctx, sneakerID, "batch-2", []string{"Nike Pegasus 41 review"})
	if err != nil {
		t.Fatalf("second UpsertQueries failed: %v", err)
	}
	if inserted2 != 0 {
		t.Fatalf("expected 0 new insertions on idempotent rerun, got %d", inserted2)
	}

	// Arquivamento deve permitir nova inserção ativa mantendo o histórico arquivado.
	if err := repo.ArchiveActiveBySneaker(ctx, sneakerID); err != nil {
		t.Fatalf("ArchiveActiveBySneaker failed: %v", err)
	}

	inserted3, err := repo.UpsertQueries(ctx, sneakerID, "batch-3", []string{"Nike Pegasus 41 review"})
	if err != nil {
		t.Fatalf("UpsertQueries after archive failed: %v", err)
	}
	if inserted3 != 1 {
		t.Fatalf("expected 1 new active insertion after archive, got %d", inserted3)
	}

	archivedCount, err := col.CountDocuments(ctx, bson.M{"sneaker_id": sneakerID, "status": models.QueryStatusArchived})
	if err != nil {
		t.Fatalf("CountDocuments archived failed: %v", err)
	}
	if archivedCount != 1 {
		t.Fatalf("expected 1 archived query, got %d", archivedCount)
	}
}

func TestMongoRepository_FindBySneakerID(t *testing.T) {
	db := openTestMongoDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	repo := NewMongoRepository(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes failed: %v", err)
	}

	sneakerA := bson.NewObjectID()
	sneakerB := bson.NewObjectID()
	col := db.Collection(SearchQueriesCollection)
	t.Cleanup(func() {
		_, _ = col.DeleteMany(context.Background(), bson.M{"sneaker_id": bson.M{"$in": []bson.ObjectID{sneakerA, sneakerB}}})
	})

	if _, err := repo.UpsertQueries(ctx, sneakerA, "b-a1", []string{"Sneaker A review"}); err != nil {
		t.Fatalf("UpsertQueries A1 failed: %v", err)
	}
	if err := repo.ArchiveActiveBySneaker(ctx, sneakerA); err != nil {
		t.Fatalf("ArchiveActiveBySneaker A failed: %v", err)
	}
	if _, err := repo.UpsertQueries(ctx, sneakerA, "b-a2", []string{"Sneaker A traction"}); err != nil {
		t.Fatalf("UpsertQueries A2 failed: %v", err)
	}
	if _, err := repo.UpsertQueries(ctx, sneakerB, "b-b1", []string{"Sneaker B review"}); err != nil {
		t.Fatalf("UpsertQueries B failed: %v", err)
	}

	allA, err := repo.FindBySneakerID(ctx, sneakerA, false)
	if err != nil {
		t.Fatalf("FindBySneakerID(all) failed: %v", err)
	}
	if len(allA) != 2 {
		t.Fatalf("expected 2 queries for sneakerA (1 archived + 1 pending_search), got %d", len(allA))
	}

	pendingA, err := repo.FindBySneakerID(ctx, sneakerA, true)
	if err != nil {
		t.Fatalf("FindBySneakerID(onlyPending) failed: %v", err)
	}
	if len(pendingA) != 1 || pendingA[0].Query != "Sneaker A traction" || pendingA[0].SneakerID != sneakerA {
		t.Fatalf("unexpected pending queries for sneakerA: %+v", pendingA)
	}
}
