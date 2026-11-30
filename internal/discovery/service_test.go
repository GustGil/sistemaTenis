package discovery

import (
	"context"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/search"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type stubSearchProvider struct {
	results []search.SearchResult
}

func (s *stubSearchProvider) Search(_ context.Context, _ string, _ int) ([]search.SearchResult, error) {
	return s.results, nil
}

type stubDiscoveryLLM struct {
	candidates []llm.DiscoveredSneakerCandidate
	lastTopic  string
}

func (s *stubDiscoveryLLM) DiscoverNewSneakers(_ context.Context, _ int, _ []string, _ []string, topic string) ([]llm.DiscoveredSneakerCandidate, error) {
	s.lastTopic = topic
	return s.candidates, nil
}

type stubShoeRepo struct {
	product.ShoeRepository
	existing []models.Tenis
	upserted []*models.Tenis
}

func (r *stubShoeRepo) ListPipelineBoard(_ context.Context) ([]models.Tenis, error) {
	return r.existing, nil
}

func (r *stubShoeRepo) UpsertBasic(_ context.Context, shoe *models.Tenis) error {
	if shoe.ID.IsZero() {
		shoe.ID = bson.NewObjectID()
	}
	r.upserted = append(r.upserted, shoe)
	r.existing = append(r.existing, *shoe)
	return nil
}

func (r *stubShoeRepo) FindByURL(_ context.Context, canonicalURL string) (*models.Tenis, error) {
	for i := range r.existing {
		if r.existing[i].Url == canonicalURL {
			return &r.existing[i], nil
		}
	}
	return nil, product.ErrShoeNotFound
}

func TestDiscoverRespectsLimitAndSkipsExisting(t *testing.T) {
	repo := &stubShoeRepo{
		existing: []models.Tenis{
			{
				ID:     bson.NewObjectID(),
				Name:   "Nike Pegasus 41",
				Url:    "https://www.nike.com/pegasus-41",
				Status: models.StatusVectorized,
			},
		},
	}

	llmMock := &stubDiscoveryLLM{
		candidates: []llm.DiscoveredSneakerCandidate{
			{Name: "Nike Pegasus 41", Brand: "Nike", Category: "Running", URL: "https://www.nike.com/pegasus-41"},
			{Name: "Asics Novablast 5", Brand: "Asics", Category: "Running", Price: "R$ 999,90"},
			{Name: "Hoka Clifton 9", Brand: "Hoka", Category: "Running", URL: "https://www.hoka.com/clifton-9"},
			{Name: "Saucony Endorphin Speed 4", Brand: "Saucony", Category: "Running"},
		},
	}

	svc, err := NewService(
		repo,
		&stubSearchProvider{results: []search.SearchResult{{Title: "Best Running Shoes", URL: "https://runrepeat.com", Snippet: "Novablast 5 and Clifton 9"}}},
		llmMock,
		nil,
	)
	if err != nil {
		t.Fatalf("NewService erro: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := svc.Discover(ctx, 2, "rodagem")
	if err != nil {
		t.Fatalf("Discover erro: %v", err)
	}

	if res.Requested != 2 {
		t.Fatalf("esperado Requested=2, obtido %d", res.Requested)
	}
	if res.Discovered != 2 {
		t.Fatalf("esperado Discovered=2, obtido %d", res.Discovered)
	}
	if res.SkippedExisting != 1 {
		t.Fatalf("esperado SkippedExisting=1, obtido %d", res.SkippedExisting)
	}
	if len(repo.upserted) != 2 {
		t.Fatalf("esperado 2 inserções no repo, obtido %d", len(repo.upserted))
	}
	if repo.upserted[0].Status != models.StatusPending {
		t.Fatalf("esperado status pending, obtido %s", repo.upserted[0].Status)
	}
	if llmMock.lastTopic != "rodagem" {
		t.Fatalf("esperado topic='rodagem', obtido %q", llmMock.lastTopic)
	}
}
