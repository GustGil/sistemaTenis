package queryGenerator

import (
	"context"
	"fmt"
	"sistemaTenis/internal/models"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeLLMProvider struct {
	queriesByID map[bson.ObjectID][]string
	errByID     map[bson.ObjectID]error
}

func (f *fakeLLMProvider) GenerateSearchQueries(_ context.Context, sneaker models.Tenis) ([]string, error) {
	if err, ok := f.errByID[sneaker.ID]; ok {
		return nil, err
	}
	return f.queriesByID[sneaker.ID], nil
}

type fakeQueryRepo struct {
	sneakers       map[bson.ObjectID]models.Tenis
	pending        []models.Tenis
	upserted       map[bson.ObjectID][]string
	markedGen      map[bson.ObjectID]bool
	archivedCalled map[bson.ObjectID]bool
}

func newFakeQueryRepo(pending []models.Tenis) *fakeQueryRepo {
	byID := make(map[bson.ObjectID]models.Tenis, len(pending))
	for _, s := range pending {
		byID[s.ID] = s
	}
	return &fakeQueryRepo{
		sneakers:       byID,
		pending:        pending,
		upserted:       make(map[bson.ObjectID][]string),
		markedGen:      make(map[bson.ObjectID]bool),
		archivedCalled: make(map[bson.ObjectID]bool),
	}
}

func (f *fakeQueryRepo) EnsureIndexes(_ context.Context) error { return nil }

func (f *fakeQueryRepo) FindPendingSneakers(_ context.Context, _ int64) ([]models.Tenis, error) {
	return f.pending, nil
}

func (f *fakeQueryRepo) FindSneakerByID(_ context.Context, sneakerID bson.ObjectID) (*models.Tenis, error) {
	s, ok := f.sneakers[sneakerID]
	if !ok {
		return nil, fmt.Errorf("tênis não encontrado")
	}
	return &s, nil
}

func (f *fakeQueryRepo) ArchiveActiveBySneaker(_ context.Context, sneakerID bson.ObjectID) error {
	f.archivedCalled[sneakerID] = true
	return nil
}

func (f *fakeQueryRepo) MarkQueriesExecuted(_ context.Context, _ bson.ObjectID, _ []bson.ObjectID) error {
	return nil
}

func (f *fakeQueryRepo) UpsertQueries(_ context.Context, sneakerID bson.ObjectID, _ string, queries []string) (int64, error) {
	f.upserted[sneakerID] = append(f.upserted[sneakerID], queries...)
	return int64(len(queries)), nil
}

func (f *fakeQueryRepo) MarkSneakerGenerated(_ context.Context, sneakerID bson.ObjectID) error {
	f.markedGen[sneakerID] = true
	return nil
}

func (f *fakeQueryRepo) FindBySneakerID(_ context.Context, sneakerID bson.ObjectID, onlyPending bool) ([]models.SearchQuery, error) {
	var out []models.SearchQuery
	for _, q := range f.upserted[sneakerID] {
		if onlyPending && f.archivedCalled[sneakerID] {
			continue
		}
		out = append(out, models.SearchQuery{
			SneakerID: sneakerID,
			Query:     q,
			Status:    models.QueryStatusPendingSearch,
		})
	}
	return out, nil
}

type spyEmitter struct {
	events []PipelineEvent
}

func (s *spyEmitter) Emit(event PipelineEvent) {
	s.events = append(s.events, event)
}

func TestProcessPending_LinksQueriesAndAdvancesStatus(t *testing.T) {
	id1 := bson.NewObjectID()
	id2 := bson.NewObjectID()

	repo := newFakeQueryRepo([]models.Tenis{
		{ID: id1, Name: "Nike Pegasus 41", Category: "Running", Status: models.StatusPending},
		{ID: id2, Name: "Nike LeBron 21", Category: "Basketball", Status: models.StatusPending},
	})
	llm := &fakeLLMProvider{
		queriesByID: map[bson.ObjectID][]string{
			id1: {"Nike Pegasus 41 review", "Nike Pegasus 41 cushioning"},
			id2: {"Nike LeBron 21 traction", "Nike LeBron 21 WearTesters"},
		},
	}
	emitter := &spyEmitter{}

	svc := NewService(repo, llm, emitter, 10)
	res, err := svc.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if res.Total != 2 || res.Processed != 2 || res.Failed != 0 {
		t.Fatalf("unexpected batch result: %+v", res)
	}
	if len(repo.upserted[id1]) != 2 || len(repo.upserted[id2]) != 2 {
		t.Fatalf("expected 2 queries per sneaker, got id1=%d id2=%d", len(repo.upserted[id1]), len(repo.upserted[id2]))
	}
	if !repo.markedGen[id1] || !repo.markedGen[id2] {
		t.Fatalf("expected both sneakers marked as generated queries")
	}
	if len(emitter.events) != 4 {
		t.Fatalf("expected 4 pipeline events (started + generated per sneaker), got %d", len(emitter.events))
	}
}

func TestProcessPending_EmptyQueue(t *testing.T) {
	repo := newFakeQueryRepo(nil)
	llm := &fakeLLMProvider{}
	emitter := &spyEmitter{}

	svc := NewService(repo, llm, emitter, 10)
	res, err := svc.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("expected nil error on empty queue, got %v", err)
	}
	if res.Total != 0 || res.Processed != 0 || res.Failed != 0 {
		t.Fatalf("expected zero counts, got %+v", res)
	}
	if len(emitter.events) != 0 {
		t.Fatalf("expected 0 events, got %d", len(emitter.events))
	}
}

func TestNormalizeAndDeduplicate(t *testing.T) {
	input := []string{
		"  Nike   Pegasus 41 review ",
		"",
		"   ",
		"nike pegasus 41 review",
		"Nike Pegasus 41 cushioning",
		"NIKE PEGASUS 41 CUSHIONING",
	}

	got := NormalizeAndDeduplicate(input)
	if len(got) != 2 {
		t.Fatalf("expected 2 unique normalized queries, got %d (%v)", len(got), got)
	}
	if got[0] != "Nike Pegasus 41 review" || got[1] != "Nike Pegasus 41 cushioning" {
		t.Fatalf("unexpected normalized output: %v", got)
	}
}

func TestRegenerateForSneaker_ArchivesBeforeUpsert(t *testing.T) {
	id := bson.NewObjectID()
	repo := newFakeQueryRepo(nil)
	repo.sneakers[id] = models.Tenis{
		ID:     id,
		Name:   "Nike Vomero 17",
		Status: models.StatusGeneratedQueries,
	}

	llm := &fakeLLMProvider{
		queriesByID: map[bson.ObjectID][]string{
			id: {"Nike Vomero 17 review", "  nike vomero 17 review ", "Nike Vomero 17 RunRepeat"},
		},
	}
	emitter := &spyEmitter{}
	svc := NewService(repo, llm, emitter, 10)

	if err := svc.RegenerateForSneaker(context.Background(), id); err != nil {
		t.Fatalf("RegenerateForSneaker failed: %v", err)
	}
	if !repo.archivedCalled[id] {
		t.Fatal("expected ArchiveActiveBySneaker to be called")
	}
	if len(repo.upserted[id]) != 2 {
		t.Fatalf("expected 2 deduplicated queries upserted, got %d", len(repo.upserted[id]))
	}
}

func TestRegenerateForSneaker_DoesNotArchiveOnLLMFailure(t *testing.T) {
	id := bson.NewObjectID()
	repo := newFakeQueryRepo(nil)
	repo.sneakers[id] = models.Tenis{
		ID:     id,
		Name:   "Nike Vomero 17",
		Status: models.StatusGeneratedQueries,
	}
	llm := &fakeLLMProvider{
		errByID: map[bson.ObjectID]error{
			id: fmt.Errorf("gemini timeout"),
		},
	}
	svc := NewService(repo, llm, &spyEmitter{}, 10)

	if err := svc.RegenerateForSneaker(context.Background(), id); err == nil {
		t.Fatal("expected error when LLM fails")
	}
	if repo.archivedCalled[id] {
		t.Fatal("ArchiveActiveBySneaker must NOT be called when LLM fails")
	}
	if len(repo.upserted[id]) != 0 {
		t.Fatal("no queries should be upserted when LLM fails")
	}
}

func TestGetQueriesBySneaker(t *testing.T) {
	id := bson.NewObjectID()
	repo := newFakeQueryRepo(nil)
	repo.upserted[id] = []string{"Nike Pegasus 41 review"}

	svc := NewService(repo, &fakeLLMProvider{}, &spyEmitter{}, 10)
	got, err := svc.GetQueriesBySneaker(context.Background(), id, true)
	if err != nil {
		t.Fatalf("GetQueriesBySneaker failed: %v", err)
	}
	if len(got) != 1 || got[0].SneakerID != id {
		t.Fatalf("unexpected queries: %+v", got)
	}

	if _, err := svc.GetQueriesBySneaker(context.Background(), bson.ObjectID{}, false); err == nil {
		t.Fatal("expected error for zero sneaker_id")
	}
}

func TestProcessPending_IsolatesFailuresAndEmitsErrorEvent(t *testing.T) {
	failID := bson.NewObjectID()
	emptyNameID := bson.NewObjectID()
	emptyRespID := bson.NewObjectID()
	okID := bson.NewObjectID()

	repo := newFakeQueryRepo([]models.Tenis{
		{ID: failID, Name: "Nike Fail", Status: models.StatusPending},
		{ID: emptyNameID, Name: "   ", Status: models.StatusPending},
		{ID: emptyRespID, Name: "Nike EmptyResp", Status: models.StatusPending},
		{ID: okID, Name: "Nike Pegasus 41", Category: "Running", Status: models.StatusPending},
	})
	llm := &fakeLLMProvider{
		errByID: map[bson.ObjectID]error{
			failID: fmt.Errorf("provider 503"),
		},
		queriesByID: map[bson.ObjectID][]string{
			emptyRespID: {"   ", ""},
			okID:        {"Nike Pegasus 41 review"},
		},
	}
	emitter := &spyEmitter{}

	svc := NewService(repo, llm, emitter, 10)
	res, err := svc.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("batch should not fail when individual items fail, got %v", err)
	}
	if res.Total != 4 || res.Processed != 1 || res.Failed != 3 {
		t.Fatalf("unexpected batch counts: %+v", res)
	}

	for _, id := range []bson.ObjectID{failID, emptyNameID, emptyRespID} {
		if len(repo.upserted[id]) != 0 {
			t.Fatalf("expected 0 upserted queries for failed sneaker %s", id.Hex())
		}
		if repo.markedGen[id] {
			t.Fatalf("failed sneaker %s must remain pending", id.Hex())
		}
	}

	if !repo.markedGen[okID] || len(repo.upserted[okID]) != 1 {
		t.Fatalf("valid sneaker %s should still succeed in the same batch", okID.Hex())
	}

	failedEvents := 0
	for _, ev := range emitter.events {
		if ev.Status == "failed" && ev.Error != "" {
			failedEvents++
		}
	}
	if failedEvents != 3 {
		t.Fatalf("expected 3 failed PipelineEvents with error message, got %d", failedEvents)
	}
}
