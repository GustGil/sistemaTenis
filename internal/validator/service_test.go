package validator

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestValidateStructure(t *testing.T) {
	tests := []struct {
		name    string
		sneaker models.Tenis
		wantErr bool
	}{
		{
			name: "valid sneaker with all dimensions and specs",
			sneaker: models.Tenis{
				Name: "Nike Pegasus 41",
				Dimensions: &models.Dimensions{
					LengthMM:     285,
					WidthMM:      102,
					HeightMM:     115,
					FoamHeightMM: 37,
				},
				TechnicalSpecs: &models.TechnicalSpecs{
					CushioningTechnology: "ReactX + Air Zoom",
					OutsolePattern:       "waffle",
					MaterialsByPart: models.MaterialsByPart{
						Upper:   "Engineered Mesh",
						Midsole: "ReactX Foam",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "valid sneaker with zero dimensions and at least one technical attribute",
			sneaker: models.Tenis{
				Name:       "Asics Novablast 4",
				Dimensions: &models.Dimensions{},
				TechnicalSpecs: &models.TechnicalSpecs{
					MaterialsByPart: models.MaterialsByPart{
						Midsole: "FF Blast Plus Eco",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "valid sneaker with nil dimensions and valid technical specs",
			sneaker: models.Tenis{
				Name: "Brooks Ghost 16",
				TechnicalSpecs: &models.TechnicalSpecs{
					CushioningTechnology: "DNA Loft v3",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid empty name",
			sneaker: models.Tenis{
				Name: "   ",
				TechnicalSpecs: &models.TechnicalSpecs{
					CushioningTechnology: "ZoomX",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid negative dimension",
			sneaker: models.Tenis{
				Name: "Nike Vaporfly 3",
				Dimensions: &models.Dimensions{
					LengthMM:     280,
					FoamHeightMM: -5,
				},
				TechnicalSpecs: &models.TechnicalSpecs{
					CushioningTechnology: "ZoomX",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid NaN dimension",
			sneaker: models.Tenis{
				Name: "Nike Vaporfly 3",
				Dimensions: &models.Dimensions{
					WidthMM: math.NaN(),
				},
				TechnicalSpecs: &models.TechnicalSpecs{
					CushioningTechnology: "ZoomX",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid nil technical specs",
			sneaker: models.Tenis{
				Name: "Adidas Ultraboost",
			},
			wantErr: true,
		},
		{
			name: "invalid empty technical specs",
			sneaker: models.Tenis{
				Name:           "Adidas Ultraboost",
				TechnicalSpecs: &models.TechnicalSpecs{},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateStructure(tc.sneaker)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for case %q, got nil", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no error for case %q, got %v", tc.name, err)
			}
		})
	}
}

type fakeValidatorShoeRepo struct {
	mu           sync.Mutex
	shoes        map[bson.ObjectID]*models.Tenis
	order        []bson.ObjectID
	claimCounts  map[bson.ObjectID]int
	saveRatingsN atomic.Int64
}

func newFakeValidatorShoeRepo(initial ...models.Tenis) *fakeValidatorShoeRepo {
	repo := &fakeValidatorShoeRepo{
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

func (r *fakeValidatorShoeRepo) EnsureIndexes(context.Context) error { return nil }
func (r *fakeValidatorShoeRepo) UpsertBasic(context.Context, *models.Tenis) error {
	return nil
}
func (r *fakeValidatorShoeRepo) GetByID(_ context.Context, id bson.ObjectID) (*models.Tenis, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.shoes[id]
	if !ok {
		return nil, nil
	}
	copyS := *s
	return &copyS, nil
}
func (r *fakeValidatorShoeRepo) FindByURL(context.Context, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) FindByIDs(context.Context, []bson.ObjectID) ([]models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) ListFiltered(context.Context, product.SneakerFilter) ([]models.Tenis, int64, error) {
	return nil, 0, nil
}
func (r *fakeValidatorShoeRepo) ListModalitiesWithCount(context.Context) ([]product.ModalityCount, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) HoldForHumanVerification(_ context.Context, sneakerID bson.ObjectID, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.shoes[sneakerID]; ok {
		s.Status = models.StatusHumanVerification
		s.ConflictReason = reason
	}
	return nil
}
func (r *fakeValidatorShoeRepo) ListHumanVerification(context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) ApproveHumanVerification(context.Context, bson.ObjectID, product.HumanVerificationPatch) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) RejectHumanVerification(context.Context, bson.ObjectID, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) ListKnownURLs(context.Context) (map[string]struct{}, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) Update(context.Context, bson.ObjectID, *models.Tenis) error {
	return nil
}
func (r *fakeValidatorShoeRepo) DeleteByID(context.Context, bson.ObjectID) error { return nil }
func (r *fakeValidatorShoeRepo) ClaimNextForCollection(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) SaveExtractedSpecs(context.Context, bson.ObjectID, *models.ExtractedSpecs) error {
	return nil
}
func (r *fakeValidatorShoeRepo) ReleaseCollectionClaim(context.Context, bson.ObjectID, string) error {
	return nil
}
func (r *fakeValidatorShoeRepo) RollbackCollection(context.Context, bson.ObjectID, string, int, ...string) (string, error) {
	return "", nil
}

func (r *fakeValidatorShoeRepo) ClaimNextForValidation(_ context.Context, leaseTTL time.Duration) (*models.Tenis, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	expiredBefore := now.Add(-leaseTTL)
	for _, id := range r.order {
		s := r.shoes[id]
		isReady := s.Status == models.StatusDataExtracted
		isExpiredValidating := s.Status == models.StatusValidating &&
			(s.ValidationStartedAt == nil || s.ValidationStartedAt.Before(expiredBefore))
		if isReady || isExpiredValidating {
			s.Status = models.StatusValidating
			started := now
			s.ValidationStartedAt = &started
			r.claimCounts[id]++
			copyS := *s
			return &copyS, nil
		}
	}
	return nil, nil
}

func (r *fakeValidatorShoeRepo) SaveValidatedRatings(_ context.Context, sneakerID bson.ObjectID, ratings *models.Ratings) error {
	r.saveRatingsN.Add(1)
	if ratings == nil {
		return fmt.Errorf("ratings não podem ser nil")
	}
	if err := ratings.Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.shoes[sneakerID]
	if !ok {
		return fmt.Errorf("tênis não encontrado")
	}
	if s.Status != models.StatusValidating {
		return fmt.Errorf("tênis não está em validating")
	}
	copyR := *ratings
	s.Ratings = &copyR
	s.Status = models.StatusDataFullyCollected
	s.LastValidationError = ""
	s.ValidationStartedAt = nil
	return nil
}

func (r *fakeValidatorShoeRepo) RollbackValidation(_ context.Context, sneakerID bson.ObjectID, reason string, maxRetries int) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.shoes[sneakerID]
	if !ok {
		return "", fmt.Errorf("tênis não encontrado")
	}
	s.ValidationAttempts++
	s.LastValidationError = reason
	s.ValidationStartedAt = nil
	nextStatus := models.StatusGeneratedQueries
	if s.ValidationAttempts >= maxRetries {
		nextStatus = models.StatusValidationFailed
	}
	s.Status = nextStatus
	return nextStatus, nil
}

func (r *fakeValidatorShoeRepo) ClaimNextForVectorization(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) SaveVectorizedEmbedding(context.Context, bson.ObjectID, []float32) error {
	return nil
}
func (r *fakeValidatorShoeRepo) RollbackVectorization(context.Context, bson.ObjectID, string, int) (string, error) {
	return "", nil
}
func (r *fakeValidatorShoeRepo) ListPipelineBoard(context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) SetPaused(context.Context, bson.ObjectID, bool, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) RollbackToStage(context.Context, bson.ObjectID, string, string) (*models.Tenis, error) {
	return nil, nil
}
func (r *fakeValidatorShoeRepo) VectorSearch(context.Context, []float32, product.SneakerFilter, int) ([]models.Tenis, error) {
	return nil, nil
}

type fakeValidatorLLM struct {
	cohesionFn func(ctx context.Context, sneaker models.Tenis) (*models.CohesionOutcome, error)
	ratingsFn  func(ctx context.Context, sneaker models.Tenis) (*models.Ratings, error)

	cohesionCalls atomic.Int64
	ratingsCalls  atomic.Int64
}

func (f *fakeValidatorLLM) CheckSemanticCohesion(ctx context.Context, sneaker models.Tenis) (*models.CohesionOutcome, error) {
	f.cohesionCalls.Add(1)
	if f.cohesionFn != nil {
		return f.cohesionFn(ctx, sneaker)
	}
	return &models.CohesionOutcome{Approved: true, Reason: "Coesão válida"}, nil
}

func (f *fakeValidatorLLM) GenerateNormalizedRatings(ctx context.Context, sneaker models.Tenis) (*models.Ratings, error) {
	f.ratingsCalls.Add(1)
	if f.ratingsFn != nil {
		return f.ratingsFn(ctx, sneaker)
	}
	return &models.Ratings{
		Cushioning: 86,
		Grip:       84,
		Comfort:    88,
		Weight:     80,
		Durability: 82,
	}, nil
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

func validExtractedSneaker(name string) models.Tenis {
	return models.Tenis{
		ID:       bson.NewObjectID(),
		Name:     name,
		Category: "Corrida",
		Status:   models.StatusDataExtracted,
		Dimensions: &models.Dimensions{
			LengthMM:     285,
			WidthMM:      102,
			HeightMM:     115,
			FoamHeightMM: 37,
		},
		TechnicalSpecs: &models.TechnicalSpecs{
			CushioningTechnology: "ReactX + Air Zoom",
			OutsolePattern:       "waffle",
			MaterialsByPart: models.MaterialsByPart{
				Upper:   "Engineered Mesh",
				Midsole: "ReactX Foam",
			},
		},
	}
}

func TestService_ProcessSneaker_Success(t *testing.T) {
	sneaker := validExtractedSneaker("Nike Pegasus 41")
	repo := newFakeValidatorShoeRepo(sneaker)
	llmMock := &fakeValidatorLLM{}
	emitter := &recordingEmitter{}

	svc, err := NewService(repo, llmMock, emitter, Config{WorkerCount: 1, MaxRetries: 3, LeaseTTL: time.Minute})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	claimed, err := repo.ClaimNextForValidation(context.Background(), time.Minute)
	if err != nil || claimed == nil {
		t.Fatalf("ClaimNextForValidation failed: claimed=%v err=%v", claimed, err)
	}

	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("ProcessSneaker failed: %v", err)
	}

	stored, _ := repo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusDataFullyCollected {
		t.Fatalf("expected status %q, got %q", models.StatusDataFullyCollected, stored.Status)
	}
	if stored.Ratings == nil || stored.Ratings.Validate() != nil {
		t.Fatalf("expected valid 0-100 ratings, got %+v", stored.Ratings)
	}

	events := emitter.snapshot()
	if len(events) < 2 {
		t.Fatalf("expected at least 2 events (validating + data fully collected), got %d: %+v", len(events), events)
	}
	if events[0].Status != models.StatusValidating || events[len(events)-1].Status != models.StatusDataFullyCollected {
		t.Fatalf("unexpected event statuses: %+v", events)
	}
}

func TestService_ProcessSneaker_DeterministicFailureNoPartialRatings(t *testing.T) {
	sneaker := validExtractedSneaker("Nike Invincible")
	sneaker.Dimensions.FoamHeightMM = -10
	repo := newFakeValidatorShoeRepo(sneaker)
	llmMock := &fakeValidatorLLM{}
	emitter := &recordingEmitter{}

	svc, err := NewService(repo, llmMock, emitter, Config{MaxRetries: 3})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	claimed, _ := repo.ClaimNextForValidation(context.Background(), time.Minute)
	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("expected controlled rollback without error, got %v", err)
	}

	if llmMock.cohesionCalls.Load() != 0 || llmMock.ratingsCalls.Load() != 0 {
		t.Fatalf("expected 0 LLM calls on deterministic failure, got cohesion=%d ratings=%d",
			llmMock.cohesionCalls.Load(), llmMock.ratingsCalls.Load())
	}
	if repo.saveRatingsN.Load() != 0 {
		t.Fatalf("expected 0 SaveValidatedRatings calls, got %d", repo.saveRatingsN.Load())
	}

	stored, _ := repo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusGeneratedQueries || stored.Ratings != nil {
		t.Fatalf("expected rollback to %q with nil ratings, got status=%q ratings=%+v",
			models.StatusGeneratedQueries, stored.Status, stored.Ratings)
	}
}

func TestService_ProcessSneaker_SemanticCohesionRejectedNoPartialRatings(t *testing.T) {
	sneaker := validExtractedSneaker("Asics Gel-Nimbus 26")
	repo := newFakeValidatorShoeRepo(sneaker)
	llmMock := &fakeValidatorLLM{
		cohesionFn: func(context.Context, models.Tenis) (*models.CohesionOutcome, error) {
			return &models.CohesionOutcome{
				Approved:        false,
				Reason:          "Especificação inconsistente com modelo de corrida",
				Inconsistencies: []string{"solado incompatível"},
			}, nil
		},
	}
	emitter := &recordingEmitter{}

	svc, _ := NewService(repo, llmMock, emitter, Config{MaxRetries: 3})
	claimed, _ := repo.ClaimNextForValidation(context.Background(), time.Minute)

	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("expected controlled rollback, got %v", err)
	}

	if llmMock.ratingsCalls.Load() != 0 || repo.saveRatingsN.Load() != 0 {
		t.Fatalf("expected no rating generation or persistence after cohesion failure")
	}

	stored, _ := repo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusGeneratedQueries || stored.Ratings != nil {
		t.Fatalf("expected rollback to %q without ratings, got status=%q ratings=%+v",
			models.StatusGeneratedQueries, stored.Status, stored.Ratings)
	}
}

func TestService_ProcessSneaker_InvalidRatingsRejectedNoPartialRatings(t *testing.T) {
	sneaker := validExtractedSneaker("Saucony Endorphin Speed 4")
	repo := newFakeValidatorShoeRepo(sneaker)
	llmMock := &fakeValidatorLLM{
		ratingsFn: func(context.Context, models.Tenis) (*models.Ratings, error) {
			return &models.Ratings{
				Cushioning: 95,
				Grip:       105, // fora da faixa 0-100
				Comfort:    90,
				Weight:     88,
				Durability: 84,
			}, nil
		},
	}
	emitter := &recordingEmitter{}

	svc, _ := NewService(repo, llmMock, emitter, Config{MaxRetries: 3})
	claimed, _ := repo.ClaimNextForValidation(context.Background(), time.Minute)

	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("expected controlled rollback, got %v", err)
	}

	if repo.saveRatingsN.Load() != 0 {
		t.Fatalf("expected 0 SaveValidatedRatings calls for out-of-range ratings")
	}

	stored, _ := repo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusGeneratedQueries || stored.Ratings != nil {
		t.Fatalf("expected rollback without partial ratings, got status=%q ratings=%+v",
			stored.Status, stored.Ratings)
	}
}

func TestService_ProcessSneaker_RollbackMaxRetries(t *testing.T) {
	sneaker := validExtractedSneaker("Hoka Clifton 9")
	repo := newFakeValidatorShoeRepo(sneaker)
	llmMock := &fakeValidatorLLM{
		ratingsFn: func(context.Context, models.Tenis) (*models.Ratings, error) {
			return nil, errors.New("erro transitório do provedor")
		},
	}
	emitter := &recordingEmitter{}

	svc, _ := NewService(repo, llmMock, emitter, Config{MaxRetries: 3})

	for attempt := 1; attempt <= 3; attempt++ {
		repo.mu.Lock()
		repo.shoes[sneaker.ID].Status = models.StatusDataExtracted
		repo.mu.Unlock()

		claimed, err := repo.ClaimNextForValidation(context.Background(), time.Minute)
		if err != nil || claimed == nil {
			t.Fatalf("attempt %d: ClaimNextForValidation failed: %v", attempt, err)
		}
		if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
			t.Fatalf("attempt %d: ProcessSneaker failed: %v", attempt, err)
		}

		stored, _ := repo.GetByID(context.Background(), sneaker.ID)
		wantStatus := models.StatusGeneratedQueries
		if attempt == 3 {
			wantStatus = models.StatusValidationFailed
		}
		if stored.Status != wantStatus {
			t.Fatalf("attempt %d: expected status %q, got %q", attempt, wantStatus, stored.Status)
		}
		if stored.ValidationAttempts != attempt {
			t.Fatalf("attempt %d: expected ValidationAttempts=%d, got %d", attempt, attempt, stored.ValidationAttempts)
		}
	}
}

func TestService_Run_ConcurrentUniqueClaimAndIdempotency(t *testing.T) {
	const totalReady = 12
	shoes := make([]models.Tenis, 0, totalReady+2)
	readyIDs := make([]bson.ObjectID, 0, totalReady)

	for i := 0; i < totalReady; i++ {
		s := validExtractedSneaker(fmt.Sprintf("Sneaker-%02d", i))
		shoes = append(shoes, s)
		readyIDs = append(readyIDs, s.ID)
	}

	alreadyDone1 := validExtractedSneaker("Already-Done-1")
	alreadyDone1.Status = models.StatusDataFullyCollected
	alreadyDone1.Ratings = &models.Ratings{Cushioning: 90, Grip: 90, Comfort: 90, Weight: 90, Durability: 90}

	alreadyDone2 := validExtractedSneaker("Already-Done-2")
	alreadyDone2.Status = models.StatusDataFullyCollected
	alreadyDone2.Ratings = &models.Ratings{Cushioning: 75, Grip: 75, Comfort: 75, Weight: 75, Durability: 75}

	shoes = append(shoes, alreadyDone1, alreadyDone2)

	repo := newFakeValidatorShoeRepo(shoes...)
	llmMock := &fakeValidatorLLM{}
	emitter := &recordingEmitter{}

	svc, err := NewService(repo, llmMock, emitter, Config{
		WorkerCount: 4,
		MaxRetries:  3,
		LeaseTTL:    time.Minute,
	})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	res, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Claimed != totalReady || res.Succeeded != totalReady || res.Failed != 0 {
		t.Fatalf("unexpected RunResult: %+v", res)
	}

	for _, id := range readyIDs {
		if repo.claimCounts[id] != 1 {
			t.Errorf("expected sneaker %s to be claimed exactly once, got %d", id.Hex(), repo.claimCounts[id])
		}
		stored, _ := repo.GetByID(context.Background(), id)
		if stored.Status != models.StatusDataFullyCollected {
			t.Errorf("expected sneaker %s to reach %q, got %q", id.Hex(), models.StatusDataFullyCollected, stored.Status)
		}
	}

	for _, doneID := range []bson.ObjectID{alreadyDone1.ID, alreadyDone2.ID} {
		if repo.claimCounts[doneID] != 0 {
			t.Errorf("expected already completed sneaker %s not to be claimed, got %d", doneID.Hex(), repo.claimCounts[doneID])
		}
	}

	// Reexecução idempotente sobre catálogo sem pendências não deve reivindicar nenhum registro.
	secondRun, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("second Run failed: %v", err)
	}
	if secondRun.Claimed != 0 || secondRun.Succeeded != 0 || secondRun.Failed != 0 {
		t.Fatalf("expected 0 reprocessings on idempotent rerun, got %+v", secondRun)
	}
}

func TestService_ProcessSneaker_RetainsInHumanVerificationOnConflict(t *testing.T) {
	sneaker := validExtractedSneaker("Nike Alphafly 3")
	repo := newFakeValidatorShoeRepo(sneaker)
	llmMock := &fakeValidatorLLM{
		cohesionFn: func(context.Context, models.Tenis) (*models.CohesionOutcome, error) {
			return &models.CohesionOutcome{
				Approved:        false,
				Reason:          "Conflito entre fontes sobre tecnologia ZoomX e drop",
				Inconsistencies: []string{"conflito de altura de entressola entre review A e site oficial"},
			}, nil
		},
	}
	emitter := &recordingEmitter{}

	svc, _ := NewService(repo, llmMock, emitter, Config{MaxRetries: 3})
	claimed, _ := repo.ClaimNextForValidation(context.Background(), time.Minute)

	if err := svc.ProcessSneaker(context.Background(), *claimed); err != nil {
		t.Fatalf("expected controlled retention in HUMAN_VERIFICATION, got %v", err)
	}

	if llmMock.ratingsCalls.Load() != 0 || repo.saveRatingsN.Load() != 0 {
		t.Fatalf("expected no rating generation or persistence on conflict")
	}

	stored, _ := repo.GetByID(context.Background(), sneaker.ID)
	if stored.Status != models.StatusHumanVerification {
		t.Fatalf("expected status %q, got %q", models.StatusHumanVerification, stored.Status)
	}
	if stored.ConflictReason == "" {
		t.Fatal("expected non-empty conflict_reason when retained in HUMAN_VERIFICATION")
	}

	mRec := httptest.NewRecorder()
	metrics.Default().Handler().ServeHTTP(mRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(mRec.Body.String(), `trainki_scraper_items_total{source="unknown",status="HUMAN_VERIFICATION"}`) {
		t.Fatalf("expected HUMAN_VERIFICATION scraper metric incremented, got:\n%s", mRec.Body.String())
	}
}
