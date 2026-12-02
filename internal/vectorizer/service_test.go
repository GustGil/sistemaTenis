package vectorizer

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeVectorShoeRepo struct {
	mu            sync.Mutex
	shoes         map[bson.ObjectID]*models.Tenis
	order         []bson.ObjectID
	claimCounts   map[bson.ObjectID]int
	saveEmbedCalls atomic.Int64
}

func newFakeVectorShoeRepo(initial ...models.Tenis) *fakeVectorShoeRepo {
	repo := &fakeVectorShoeRepo{
		shoes:       make(map[bson.ObjectID]*models.Tenis),
		claimCounts: make(map[bson.ObjectID]int),
	}
	for _, s := range initial {
		copyS := s
		if copyS.ID.IsZero() {
			copyS.ID = bson.NewObjectID()
		}
		repo.shoes[copyS.ID] = &copyS
		repo.order = append(repo.order, copyS.ID)
	}
	return repo
}

func (r *fakeVectorShoeRepo) EnsureIndexes(context.Context) error          { return nil }
func (r *fakeVectorShoeRepo) UpsertBasic(context.Context, *models.Tenis) error { return nil }
func (r *fakeVectorShoeRepo) GetByID(_ context.Context, id bson.ObjectID) (*models.Tenis, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.shoes[id]
	if !ok {
		return nil, nil
	}
	copyS := *s
	return &copyS, nil
}
func (r *fakeVectorShoeRepo) FindByURL(context.Context, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) FindByIDs(context.Context, []bson.ObjectID) ([]models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) ListFiltered(context.Context, product.SneakerFilter) ([]models.Tenis, int64, error) {
	return nil, 0, nil
}
func (r *fakeVectorShoeRepo) ListModalitiesWithCount(context.Context) ([]product.ModalityCount, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) HoldForHumanVerification(context.Context, bson.ObjectID, string) error {
	return nil
}
func (r *fakeVectorShoeRepo) ListHumanVerification(context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) ApproveHumanVerification(context.Context, bson.ObjectID, product.HumanVerificationPatch) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) RejectHumanVerification(context.Context, bson.ObjectID, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) ListKnownURLs(context.Context) (map[string]struct{}, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) Update(context.Context, bson.ObjectID, *models.Tenis) error {
	return nil
}
func (r *fakeVectorShoeRepo) DeleteByID(context.Context, bson.ObjectID) error { return nil }
func (r *fakeVectorShoeRepo) ClaimNextForCollection(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) SaveExtractedSpecs(context.Context, bson.ObjectID, *models.ExtractedSpecs) error {
	return nil
}
func (r *fakeVectorShoeRepo) ReleaseCollectionClaim(context.Context, bson.ObjectID, string) error {
	return nil
}
func (r *fakeVectorShoeRepo) RollbackCollection(context.Context, bson.ObjectID, string, int, ...string) (string, error) {
	return "", nil
}
func (r *fakeVectorShoeRepo) ClaimNextForValidation(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) SaveValidatedRatings(context.Context, bson.ObjectID, *models.Ratings) error {
	return nil
}
func (r *fakeVectorShoeRepo) RollbackValidation(context.Context, bson.ObjectID, string, int) (string, error) {
	return "", nil
}

func (r *fakeVectorShoeRepo) ClaimNextForVectorization(_ context.Context, leaseTTL time.Duration) (*models.Tenis, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	expiredBefore := now.Add(-leaseTTL)
	for _, id := range r.order {
		s := r.shoes[id]
		isReady := s.Status == models.StatusDataFullyCollected
		isExpired := s.Status == models.StatusVectorizing &&
			(s.VectorizationStartedAt == nil || s.VectorizationStartedAt.Before(expiredBefore))
		if isReady || isExpired {
			s.Status = models.StatusVectorizing
			started := now
			s.VectorizationStartedAt = &started
			r.claimCounts[id]++
			copyS := *s
			return &copyS, nil
		}
	}
	return nil, nil
}

func (r *fakeVectorShoeRepo) SaveVectorizedEmbedding(_ context.Context, sneakerID bson.ObjectID, embedding []float32) error {
	r.saveEmbedCalls.Add(1)
	if err := models.ValidateEmbedding(embedding); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.shoes[sneakerID]
	if !ok {
		return fmt.Errorf("tênis não encontrado")
	}
	if s.Status != models.StatusVectorizing {
		return fmt.Errorf("tênis não está em vectorizing")
	}
	copied := append([]float32(nil), embedding...)
	s.Embedding = copied
	s.Status = models.StatusVectorized
	s.LastVectorizationError = ""
	s.VectorizationStartedAt = nil
	s.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *fakeVectorShoeRepo) RollbackVectorization(_ context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.shoes[sneakerID]
	if !ok {
		return "", fmt.Errorf("tênis não encontrado")
	}
	s.VectorizationAttempts++
	s.LastVectorizationError = reason
	s.VectorizationStartedAt = nil
	nextStatus := models.StatusDataFullyCollected
	if s.VectorizationAttempts >= maxRetries {
		nextStatus = models.StatusVectorizationFailed
	}
	s.Status = nextStatus
	return nextStatus, nil
}
func (r *fakeVectorShoeRepo) ListPipelineBoard(context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) SetPaused(context.Context, bson.ObjectID, bool, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) RollbackToStage(context.Context, bson.ObjectID, string, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeVectorShoeRepo) VectorSearch(context.Context, []float32, product.SneakerFilter, int) ([]models.Tenis, error) {
	return nil, nil
}

type fakeGlossaryRepo struct {
	mu      sync.Mutex
	entries map[string]*models.TechnologyGlossaryEntry
}

func newFakeGlossaryRepo() *fakeGlossaryRepo {
	return &fakeGlossaryRepo{
		entries: make(map[string]*models.TechnologyGlossaryEntry),
	}
}

func (r *fakeGlossaryRepo) EnsureIndexes(context.Context) error { return nil }
func (r *fakeGlossaryRepo) GetByKey(_ context.Context, key string) (*models.TechnologyGlossaryEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entries[key]
	if !ok {
		return nil, nil
	}
	copyE := *e
	return &copyE, nil
}
func (r *fakeGlossaryRepo) UpsertEntry(_ context.Context, entry *models.TechnologyGlossaryEntry) error {
	if err := models.ValidateEmbedding(entry.Embedding); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	copyE := *entry
	copyE.Embedding = append([]float32(nil), entry.Embedding...)
	r.entries[entry.Key] = &copyE
	return nil
}
func (r *fakeGlossaryRepo) ListAll(context.Context) ([]models.TechnologyGlossaryEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]models.TechnologyGlossaryEntry, 0, len(r.entries))
	for _, e := range r.entries {
		out = append(out, *e)
	}
	return out, nil
}
func (r *fakeGlossaryRepo) VectorSearch(context.Context, []float32, int, string) ([]models.TechnologyGlossaryEntry, error) {
	return nil, nil
}

type fakeEmbedder struct {
	fn    func(ctx context.Context, text string) ([]float32, error)
	calls atomic.Int64
}

func (f *fakeEmbedder) EmbedText(ctx context.Context, text string) ([]float32, error) {
	f.calls.Add(1)
	if f.fn != nil {
		return f.fn(ctx, text)
	}
	vec := make([]float32, models.EmbeddingDimensions)
	for i := range vec {
		vec[i] = 0.01
	}
	return vec, nil
}

type recordingEmitter struct {
	mu     sync.Mutex
	events []queryGenerator.PipelineEvent
}

func (e *recordingEmitter) Emit(ev queryGenerator.PipelineEvent) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.events = append(e.events, ev)
}

func (e *recordingEmitter) snapshot() []queryGenerator.PipelineEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]queryGenerator.PipelineEvent, len(e.events))
	copy(out, e.events)
	return out
}

func validCollectedSneaker(name string) models.Tenis {
	return models.Tenis{
		ID:       bson.NewObjectID(),
		Name:     name,
		Brand:    "Nike",
		Category: "Corrida",
		Status:   models.StatusDataFullyCollected,
		TechnicalSpecs: &models.TechnicalSpecs{
			CushioningTechnology: "ReactX + Air Zoom",
			OutsolePattern:       "waffle",
			MaterialsByPart: models.MaterialsByPart{
				Upper:   "Engineered Mesh",
				Midsole: "ReactX Foam",
			},
		},
		Ratings: &models.Ratings{
			Cushioning: 88,
			Grip:       84,
			Comfort:    90,
			Weight:     79,
			Durability: 85,
		},
	}
}

func TestBuildVectorSearchStage_AndDefaultDefinitions(t *testing.T) {
	defs := DefaultVectorIndexDefinitions()
	if len(defs) != 2 {
		t.Fatalf("expected 2 vector index definitions, got %d", len(defs))
	}
	for _, d := range defs {
		if d.Fields[0].NumDimensions != models.EmbeddingDimensions || d.Fields[0].Similarity != VectorSimilarityCosine {
			t.Fatalf("unexpected vector index definition %+v", d)
		}
	}

	validVec := make([]float32, models.EmbeddingDimensions)
	stage, err := BuildVectorSearchStage(ShoeVectorIndexName, validVec, 5, bson.M{"status": models.StatusVectorized})
	if err != nil {
		t.Fatalf("expected valid vector search stage, got %v", err)
	}
	if len(stage) != 1 || stage[0].Key != "$vectorSearch" {
		t.Fatalf("unexpected stage: %+v", stage)
	}

	if _, err := BuildVectorSearchStage(ShoeVectorIndexName, []float32{0.1}, 5, nil); err == nil {
		t.Fatal("expected error for invalid queryVector dimensions")
	}
}

func TestService_SyncGlossary_IdempotentSkip(t *testing.T) {
	shoeRepo := newFakeVectorShoeRepo()
	glossaryRepo := newFakeGlossaryRepo()
	embedder := &fakeEmbedder{}
	emitter := &recordingEmitter{}

	svc, err := NewService(shoeRepo, glossaryRepo, embedder, emitter, Config{})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	curated := glossary.CuratedGlossaryEntries()
	first, err := svc.SyncGlossary(context.Background(), nil)
	if err != nil {
		t.Fatalf("first SyncGlossary failed: %v", err)
	}
	if first.Total != len(curated) || first.Upserted != len(curated) || first.Skipped != 0 {
		t.Fatalf("unexpected first sync result: %+v", first)
	}

	callsAfterFirst := embedder.calls.Load()
	second, err := svc.SyncGlossary(context.Background(), nil)
	if err != nil {
		t.Fatalf("second SyncGlossary failed: %v", err)
	}
	if second.Total != len(curated) || second.Upserted != 0 || second.Skipped != len(curated) {
		t.Fatalf("expected all entries skipped on idempotent rerun, got %+v", second)
	}
	if embedder.calls.Load() != callsAfterFirst {
		t.Fatalf("expected 0 new EmbedText calls on idempotent rerun, got %d -> %d", callsAfterFirst, embedder.calls.Load())
	}
}

func TestService_ProcessSneaker_Success(t *testing.T) {
	sneaker := validCollectedSneaker("Nike Pegasus 41")
	shoeRepo := newFakeVectorShoeRepo(sneaker)
	glossaryRepo := newFakeGlossaryRepo()
	embedder := &fakeEmbedder{}
	emitter := &recordingEmitter{}

	svc, _ := NewService(shoeRepo, glossaryRepo, embedder, emitter, Config{})
	claimed, _ := shoeRepo.ClaimNextForVectorization(context.Background(), time.Minute)

	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("ProcessSneaker failed: %v", err)
	}

	stored, _ := shoeRepo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusVectorized {
		t.Fatalf("expected status %q, got %q", models.StatusVectorized, stored.Status)
	}
	if err := models.ValidateEmbedding(stored.Embedding); err != nil {
		t.Fatalf("expected valid 768d embedding stored, got %v", err)
	}

	events := emitter.snapshot()
	if len(events) != 2 || events[0].Status != models.StatusVectorizing || events[1].Status != models.StatusVectorized {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestService_ProcessSneaker_InvalidEmbeddingNoPartialWrite(t *testing.T) {
	sneaker := validCollectedSneaker("Asics Novablast 4")
	shoeRepo := newFakeVectorShoeRepo(sneaker)
	glossaryRepo := newFakeGlossaryRepo()
	embedder := &fakeEmbedder{
		fn: func(context.Context, string) ([]float32, error) {
			vec := make([]float32, models.EmbeddingDimensions)
			vec[0] = float32(math.NaN())
			return vec, nil
		},
	}
	emitter := &recordingEmitter{}

	svc, _ := NewService(shoeRepo, glossaryRepo, embedder, emitter, Config{MaxRetries: 3})
	claimed, _ := shoeRepo.ClaimNextForVectorization(context.Background(), time.Minute)

	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("expected controlled rollback, got %v", err)
	}
	if shoeRepo.saveEmbedCalls.Load() != 0 {
		t.Fatalf("expected 0 SaveVectorizedEmbedding calls on invalid vector")
	}

	stored, _ := shoeRepo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusDataFullyCollected || len(stored.Embedding) != 0 {
		t.Fatalf("expected rollback without partial embedding, got status=%q len=%d", stored.Status, len(stored.Embedding))
	}
}

func TestService_ProcessSneaker_RollbackMaxRetries(t *testing.T) {
	sneaker := validCollectedSneaker("Hoka Clifton 9")
	shoeRepo := newFakeVectorShoeRepo(sneaker)
	glossaryRepo := newFakeGlossaryRepo()
	embedder := &fakeEmbedder{
		fn: func(context.Context, string) ([]float32, error) {
			return nil, errors.New("erro transitório de embeddings")
		},
	}

	svc, _ := NewService(shoeRepo, glossaryRepo, embedder, &recordingEmitter{}, Config{MaxRetries: 3})

	for attempt := 1; attempt <= 3; attempt++ {
		claimed, _ := shoeRepo.ClaimNextForVectorization(context.Background(), time.Minute)
		if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
			t.Fatalf("attempt %d: ProcessSneaker failed: %v", attempt, err)
		}

		stored, _ := shoeRepo.GetByID(context.Background(), sneaker.ID)
		want := models.StatusDataFullyCollected
		if attempt == 3 {
			want = models.StatusVectorizationFailed
		}
		if stored.Status != want || stored.VectorizationAttempts != attempt {
			t.Fatalf("attempt %d: expected status=%q attempts=%d, got status=%q attempts=%d",
				attempt, want, attempt, stored.Status, stored.VectorizationAttempts)
		}
	}
}

func TestService_Run_ConcurrentUniqueClaimAndIdempotency(t *testing.T) {
	const totalReady = 12
	shoes := make([]models.Tenis, 0, totalReady+2)
	readyIDs := make([]bson.ObjectID, 0, totalReady)
	for i := 0; i < totalReady; i++ {
		s := validCollectedSneaker(fmt.Sprintf("Sneaker-%02d", i))
		shoes = append(shoes, s)
		readyIDs = append(readyIDs, s.ID)
	}

	alreadyDone1 := validCollectedSneaker("Already-Vectorized-1")
	alreadyDone1.Status = models.StatusVectorized
	alreadyDone1.Embedding = make([]float32, models.EmbeddingDimensions)

	alreadyDone2 := validCollectedSneaker("Already-Vectorized-2")
	alreadyDone2.Status = models.StatusVectorized
	alreadyDone2.Embedding = make([]float32, models.EmbeddingDimensions)

	shoes = append(shoes, alreadyDone1, alreadyDone2)

	shoeRepo := newFakeVectorShoeRepo(shoes...)
	glossaryRepo := newFakeGlossaryRepo()
	embedder := &fakeEmbedder{}
	emitter := &recordingEmitter{}

	svc, _ := NewService(shoeRepo, glossaryRepo, embedder, emitter, Config{
		WorkerCount: 4,
		MaxRetries:  3,
		LeaseTTL:    time.Minute,
	})

	res, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Claimed != totalReady || res.Succeeded != totalReady || res.Failed != 0 {
		t.Fatalf("unexpected RunResult: %+v", res)
	}

	for _, id := range readyIDs {
		if shoeRepo.claimCounts[id] != 1 {
			t.Errorf("expected sneaker %s to be claimed once, got %d", id.Hex(), shoeRepo.claimCounts[id])
		}
		stored, _ := shoeRepo.GetByID(context.Background(), id)
		if stored.Status != models.StatusVectorized {
			t.Errorf("expected sneaker %s to be %q, got %q", id.Hex(), models.StatusVectorized, stored.Status)
		}
	}

	for _, doneID := range []bson.ObjectID{alreadyDone1.ID, alreadyDone2.ID} {
		if shoeRepo.claimCounts[doneID] != 0 {
			t.Errorf("expected already vectorized sneaker %s not to be claimed, got %d", doneID.Hex(), shoeRepo.claimCounts[doneID])
		}
	}

	secondRun, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("second Run failed: %v", err)
	}
	if secondRun.Claimed != 0 || secondRun.Succeeded != 0 || secondRun.Failed != 0 {
		t.Fatalf("expected 0 reprocessings on idempotent rerun, got %+v", secondRun)
	}
}
