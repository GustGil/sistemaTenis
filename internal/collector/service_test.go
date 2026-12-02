package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/search"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeSearchProvider struct {
	results []search.SearchResult
	calls   atomic.Int32
}

func (f *fakeSearchProvider) Search(_ context.Context, _ string, _ int) ([]search.SearchResult, error) {
	f.calls.Add(1)
	return f.results, nil
}

type fakeCollectorLLM struct {
	specs        *models.ExtractedSpecs
	eval         *models.EvaluationOutcome
	extractEr    error
	unifiedCalls atomic.Int32
}

func (f *fakeCollectorLLM) ExtractTechnicalSpecs(_ context.Context, _ models.Tenis, _ []string) (*models.ExtractedSpecs, error) {
	if f.extractEr != nil {
		return nil, f.extractEr
	}
	return f.specs, nil
}

func (f *fakeCollectorLLM) EvaluateExtraction(_ context.Context, _ models.Tenis, _ *models.ExtractedSpecs, _ []string) (*models.EvaluationOutcome, error) {
	return f.eval, nil
}

func (f *fakeCollectorLLM) ExtractAndEvaluateSpecs(_ context.Context, _ models.Tenis, _ []llm.FetchedSourceInput) (*models.ExtractionEvaluationResult, error) {
	f.unifiedCalls.Add(1)
	if f.extractEr != nil {
		return nil, f.extractEr
	}
	res := &models.ExtractionEvaluationResult{}
	if f.specs != nil {
		res.Dimensions = f.specs.Dimensions
		res.TechnicalSpecs = f.specs.TechnicalSpecs
		res.SourceSnippets = f.specs.SourceSnippets
	}
	if f.eval != nil {
		res.Evaluation = *f.eval
	}
	return res, nil
}

type fakeCollectorShoeRepo struct {
	mu          sync.Mutex
	sneakers    map[bson.ObjectID]*models.Tenis
	savedSpecs  map[bson.ObjectID]*models.ExtractedSpecs
	claimQueue  []bson.ObjectID
	claimCounts map[bson.ObjectID]int
}

func newFakeCollectorShoeRepo(list ...models.Tenis) *fakeCollectorShoeRepo {
	m := make(map[bson.ObjectID]*models.Tenis, len(list))
	q := make([]bson.ObjectID, 0, len(list))
	for i := range list {
		c := list[i]
		m[c.ID] = &c
		q = append(q, c.ID)
	}
	return &fakeCollectorShoeRepo{
		sneakers:    m,
		savedSpecs:  make(map[bson.ObjectID]*models.ExtractedSpecs),
		claimQueue:  q,
		claimCounts: make(map[bson.ObjectID]int),
	}
}

func (f *fakeCollectorShoeRepo) EnsureIndexes(_ context.Context) error                    { return nil }
func (f *fakeCollectorShoeRepo) UpsertBasic(_ context.Context, _ *models.Tenis) error     { return nil }
func (f *fakeCollectorShoeRepo) FindByURL(_ context.Context, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) FindByIDs(_ context.Context, _ []bson.ObjectID) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) ListFiltered(_ context.Context, _ product.SneakerFilter) ([]models.Tenis, int64, error) {
	return nil, 0, nil
}
func (f *fakeCollectorShoeRepo) ListModalitiesWithCount(_ context.Context) ([]product.ModalityCount, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) HoldForHumanVerification(_ context.Context, _ bson.ObjectID, _ string) error {
	return nil
}
func (f *fakeCollectorShoeRepo) ListHumanVerification(_ context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) ApproveHumanVerification(_ context.Context, _ bson.ObjectID, _ product.HumanVerificationPatch) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) RejectHumanVerification(_ context.Context, _ bson.ObjectID, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) ListKnownURLs(_ context.Context) (map[string]struct{}, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) Update(_ context.Context, _ bson.ObjectID, _ *models.Tenis) error {
	return nil
}
func (f *fakeCollectorShoeRepo) DeleteByID(_ context.Context, _ bson.ObjectID) error { return nil }
func (f *fakeCollectorShoeRepo) GetByID(_ context.Context, id bson.ObjectID) (*models.Tenis, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := *f.sneakers[id]
	return &c, nil
}

func (f *fakeCollectorShoeRepo) ClaimNextForCollection(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for len(f.claimQueue) > 0 {
		id := f.claimQueue[0]
		f.claimQueue = f.claimQueue[1:]
		s := f.sneakers[id]
		if s.Status == models.StatusGeneratedQueries {
			s.Status = models.StatusCollecting
			f.claimCounts[id]++
			copyS := *s
			return &copyS, nil
		}
	}
	return nil, nil
}

func (f *fakeCollectorShoeRepo) SaveExtractedSpecs(_ context.Context, sneakerID bson.ObjectID, specs *models.ExtractedSpecs) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.savedSpecs[sneakerID] = specs
	s := f.sneakers[sneakerID]
	s.Status = models.StatusDataExtracted
	s.Dimensions = &specs.Dimensions
	s.TechnicalSpecs = &specs.TechnicalSpecs
	if len(specs.SourceSnippets) > 0 {
		s.SourceSnippets = models.NormalizeSourceSnippets(specs.SourceSnippets)
	}
	if strings.TrimSpace(specs.ImageURL) != "" && strings.TrimSpace(s.ImageURL) == "" {
		s.ImageURL = strings.TrimSpace(specs.ImageURL)
	}
	return nil
}

func (f *fakeCollectorShoeRepo) ReleaseCollectionClaim(_ context.Context, sneakerID bson.ObjectID, transientReason string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.sneakers[sneakerID]
	s.Status = models.StatusGeneratedQueries
	if strings.TrimSpace(transientReason) != "" {
		s.LastCollectionError = strings.TrimSpace(transientReason)
	}
	return nil
}

func (f *fakeCollectorShoeRepo) RollbackCollection(_ context.Context, sneakerID bson.ObjectID, reason string, maxRetries int, triedURLs ...string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.sneakers[sneakerID]
	s.CollectionAttempts++
	s.LastCollectionError = reason
	for _, u := range triedURLs {
		trimmed := strings.TrimSpace(u)
		if trimmed == "" {
			continue
		}
		exists := false
		for _, prev := range s.TriedURLs {
			if prev == trimmed {
				exists = true
				break
			}
		}
		if !exists {
			s.TriedURLs = append(s.TriedURLs, trimmed)
		}
	}
	if s.CollectionAttempts >= maxRetries {
		s.Status = models.StatusCollectionFailed
	} else {
		s.Status = models.StatusGeneratedQueries
	}
	return s.Status, nil
}

func (f *fakeCollectorShoeRepo) ClaimNextForValidation(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) SaveValidatedRatings(_ context.Context, _ bson.ObjectID, _ *models.Ratings) error {
	return nil
}
func (f *fakeCollectorShoeRepo) RollbackValidation(_ context.Context, _ bson.ObjectID, _ string, _ int) (string, error) {
	return "", nil
}
func (f *fakeCollectorShoeRepo) ClaimNextForVectorization(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) SaveVectorizedEmbedding(_ context.Context, _ bson.ObjectID, _ []float32) error {
	return nil
}
func (f *fakeCollectorShoeRepo) RollbackVectorization(_ context.Context, _ bson.ObjectID, _ string, _ int) (string, error) {
	return "", nil
}
func (f *fakeCollectorShoeRepo) ListPipelineBoard(_ context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) SetPaused(_ context.Context, _ bson.ObjectID, _ bool, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) RollbackToStage(_ context.Context, _ bson.ObjectID, _ string, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorShoeRepo) VectorSearch(_ context.Context, _ []float32, _ product.SneakerFilter, _ int) ([]models.Tenis, error) {
	return nil, nil
}

type fakeCollectorQueryRepo struct {
	mu       sync.Mutex
	queries  map[bson.ObjectID][]models.SearchQuery
	executed map[bson.ObjectID]int
	archived map[bson.ObjectID]bool
}

func newFakeCollectorQueryRepo() *fakeCollectorQueryRepo {
	return &fakeCollectorQueryRepo{
		queries:  make(map[bson.ObjectID][]models.SearchQuery),
		executed: make(map[bson.ObjectID]int),
		archived: make(map[bson.ObjectID]bool),
	}
}

func (f *fakeCollectorQueryRepo) EnsureIndexes(_ context.Context) error { return nil }
func (f *fakeCollectorQueryRepo) FindPendingSneakers(_ context.Context, _ int64) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorQueryRepo) FindSneakerByID(_ context.Context, _ bson.ObjectID) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCollectorQueryRepo) ArchiveActiveBySneaker(_ context.Context, sneakerID bson.ObjectID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.archived[sneakerID] = true
	return nil
}
func (f *fakeCollectorQueryRepo) MarkQueriesExecuted(_ context.Context, sneakerID bson.ObjectID, queryIDs []bson.ObjectID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.executed[sneakerID] += len(queryIDs)
	return nil
}
func (f *fakeCollectorQueryRepo) UpsertQueries(_ context.Context, _ bson.ObjectID, _ string, _ []string) (int64, error) {
	return 0, nil
}
func (f *fakeCollectorQueryRepo) MarkSneakerGenerated(_ context.Context, _ bson.ObjectID) error {
	return nil
}
func (f *fakeCollectorQueryRepo) FindBySneakerID(_ context.Context, sneakerID bson.ObjectID, _ bool) ([]models.SearchQuery, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.queries[sneakerID], nil
}

type spyCollectorEmitter struct {
	mu     sync.Mutex
	events []queryGenerator.PipelineEvent
}

func (s *spyCollectorEmitter) Emit(e queryGenerator.PipelineEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}

func newInMemoryFetcher(fetchCount *atomic.Int32) *PageFetcher {
	client := &http.Client{
		Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			if fetchCount != nil {
				fetchCount.Add(1)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`<html><body><p>ReactX foam cushioning with waffle outsole.</p></body></html>`)),
				Request:    r,
			}, nil
		}),
	}
	return NewPageFetcher(client, 4096)
}

func TestService_ProcessSneaker_ApprovedDeduplicatesURLsAndPersists(t *testing.T) {
	id := bson.NewObjectID()
	q1, q2 := bson.NewObjectID(), bson.NewObjectID()

	shoeRepo := newFakeCollectorShoeRepo(models.Tenis{ID: id, Name: "Nike Pegasus 41", Status: models.StatusCollecting})
	queryRepo := newFakeCollectorQueryRepo()
	queryRepo.queries[id] = []models.SearchQuery{
		{ID: q1, SneakerID: id, Query: "pegasus 41 review"},
		{ID: q2, SneakerID: id, Query: "pegasus 41 cushion"},
	}

	var fetchCalls atomic.Int32
	searcher := &fakeSearchProvider{
		results: []search.SearchResult{
			{URL: "https://runrepeat.com/pegasus-41#summary"},
			{URL: "https://runrepeat.com/pegasus-41/"},
		},
	}
	llmMock := &fakeCollectorLLM{
		specs: &models.ExtractedSpecs{
			Dimensions:     models.Dimensions{FoamHeightMM: 37},
			TechnicalSpecs: models.TechnicalSpecs{CushioningTechnology: "ReactX"},
		},
		eval: &models.EvaluationOutcome{Approved: true, Reason: "Completo"},
	}
	emitter := &spyCollectorEmitter{}

	svc, err := NewService(shoeRepo, queryRepo, searcher, llmMock, newInMemoryFetcher(&fetchCalls), emitter, Config{MaxRetries: 3})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	if err := svc.ProcessSneaker(context.Background(), *shoeRepo.sneakers[id]); err != nil {
		t.Fatalf("ProcessSneaker failed: %v", err)
	}
	if fetchCalls.Load() != 1 {
		t.Fatalf("expected URL deduplication (1 fetch), got %d", fetchCalls.Load())
	}
	if shoeRepo.sneakers[id].Status != models.StatusDataExtracted {
		t.Fatalf("expected status data_extracted, got %s", shoeRepo.sneakers[id].Status)
	}
	if queryRepo.executed[id] != 2 {
		t.Fatalf("expected 2 queries marked executed, got %d", queryRepo.executed[id])
	}
}

func TestService_ProcessSneaker_RollbackAndMaxRetriesExhaustion(t *testing.T) {
	id := bson.NewObjectID()
	q1 := bson.NewObjectID()

	shoeRepo := newFakeCollectorShoeRepo(models.Tenis{
		ID:                 id,
		Name:               "Nike Test",
		Status:             models.StatusCollecting,
		CollectionAttempts: 2, // próxima falha atinge MaxRetries=3
	})
	queryRepo := newFakeCollectorQueryRepo()
	queryRepo.queries[id] = []models.SearchQuery{{ID: q1, SneakerID: id, Query: "nike test"}}

	searcher := &fakeSearchProvider{results: []search.SearchResult{{URL: "https://review.test/1"}}}
	llmMock := &fakeCollectorLLM{
		specs: &models.ExtractedSpecs{TechnicalSpecs: models.TechnicalSpecs{CushioningTechnology: "Foam"}},
		eval:  &models.EvaluationOutcome{Approved: false, Reason: "Faltam dimensões"},
	}
	emitter := &spyCollectorEmitter{}

	svc, err := NewService(shoeRepo, queryRepo, searcher, llmMock, newInMemoryFetcher(nil), emitter, Config{MaxRetries: 3})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	if err := svc.ProcessSneaker(context.Background(), *shoeRepo.sneakers[id]); err != nil {
		t.Fatalf("ProcessSneaker failed: %v", err)
	}
	if len(shoeRepo.savedSpecs) != 0 {
		t.Fatal("no partial specs should be saved on rollback")
	}
	if !queryRepo.archived[id] {
		t.Fatal("expected active queries archived on rollback")
	}
	if shoeRepo.sneakers[id].Status != models.StatusCollectionFailed {
		t.Fatalf("expected collection_failed on MaxRetries=3, got %s", shoeRepo.sneakers[id].Status)
	}
}

func TestService_Run_ConcurrentWorkerPoolClaimsEachSneakerOnce(t *testing.T) {
	id1, id2, id3 := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	shoeRepo := newFakeCollectorShoeRepo(
		models.Tenis{ID: id1, Name: "Shoe 1", Status: models.StatusGeneratedQueries},
		models.Tenis{ID: id2, Name: "Shoe 2", Status: models.StatusGeneratedQueries},
		models.Tenis{ID: id3, Name: "Shoe 3", Status: models.StatusGeneratedQueries},
	)
	queryRepo := newFakeCollectorQueryRepo()
	for _, id := range []bson.ObjectID{id1, id2, id3} {
		queryRepo.queries[id] = []models.SearchQuery{{ID: bson.NewObjectID(), SneakerID: id, Query: "review"}}
	}

	searcher := &fakeSearchProvider{results: []search.SearchResult{{URL: "https://review.test/a"}}}
	llmMock := &fakeCollectorLLM{
		specs: &models.ExtractedSpecs{TechnicalSpecs: models.TechnicalSpecs{CushioningTechnology: "ZoomX"}},
		eval:  &models.EvaluationOutcome{Approved: true, Reason: "OK"},
	}

	svc, err := NewService(shoeRepo, queryRepo, searcher, llmMock, newInMemoryFetcher(nil), &spyCollectorEmitter{}, Config{
		WorkerCount:      4,
		FetchConcurrency: 2,
		MaxRetries:       3,
	})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	res, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.Claimed != 3 || res.Succeeded != 3 || res.Failed != 0 {
		t.Fatalf("unexpected RunResult: %+v", res)
	}
	for _, id := range []bson.ObjectID{id1, id2, id3} {
		if shoeRepo.claimCounts[id] != 1 {
			t.Fatalf("expected sneaker %s claimed exactly once, got %d", id.Hex(), shoeRepo.claimCounts[id])
		}
		if shoeRepo.sneakers[id].Status != models.StatusDataExtracted {
			t.Fatalf("expected sneaker %s in data_extracted, got %s", id.Hex(), shoeRepo.sneakers[id].Status)
		}
	}
}

func TestService_Run_RespectsContextCancellation(t *testing.T) {
	id := bson.NewObjectID()
	shoeRepo := newFakeCollectorShoeRepo(models.Tenis{ID: id, Name: "Shoe 1", Status: models.StatusGeneratedQueries})
	svc, err := NewService(shoeRepo, newFakeCollectorQueryRepo(), &fakeSearchProvider{}, &fakeCollectorLLM{}, newInMemoryFetcher(nil), &spyCollectorEmitter{}, Config{WorkerCount: 2})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res, err := svc.Run(ctx)
	if err == nil {
		t.Fatal("expected context.Canceled error")
	}
	if res.Claimed != 0 {
		t.Fatalf("expected 0 claimed on pre-canceled context, got %d", res.Claimed)
	}
}

func TestService_ProcessSneaker_SingleUnifiedLLMCallPersistsSnippetsImageFallbackAndRotatesTriedURLs(t *testing.T) {
	id := bson.NewObjectID()
	q1 := bson.NewObjectID()

	shoeRepo := newFakeCollectorShoeRepo(models.Tenis{
		ID:     id,
		Name:   "Nike Pegasus 41",
		Status: models.StatusCollecting,
	})
	queryRepo := newFakeCollectorQueryRepo()
	queryRepo.queries[id] = []models.SearchQuery{{ID: q1, SneakerID: id, Query: "nike pegasus 41 review"}}

	searcher := &fakeSearchProvider{
		results: []search.SearchResult{
			{Title: "RunRepeat Pegasus 41", URL: "https://runrepeat.com/nike-pegasus-41"},
			{Title: "Nike Pegasus 41 Oficial", URL: "https://www.nike.com/t/pegasus-41"},
		},
	}

	var fetchedURLs []string
	var fetchMu sync.Mutex
	client := &http.Client{
		Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			fetchMu.Lock()
			fetchedURLs = append(fetchedURLs, r.URL.String())
			fetchMu.Unlock()
			header := make(http.Header)
			header.Set("Content-Type", "text/html")
			html := `<html><head><title>Review</title><meta property="og:image" content="https://cdn.test/` + r.URL.Host + `.jpg" /></head>
				<body><main><p>ReactX midsole with engineered mesh upper and waffle rubber outsole.</p></main></body></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader(html)),
				Request:    r,
			}, nil
		}),
	}
	fetcher := NewPageFetcher(client, 4096)

	// 1ª Tentativa (MaxSourcesPerShoe = 1): reprova qualidade -> deve gravar tried_urls e manter status "generated queries"
	llmMock := &fakeCollectorLLM{
		specs: &models.ExtractedSpecs{
			TechnicalSpecs: models.TechnicalSpecs{CushioningTechnology: "ReactX"},
		},
		eval: &models.EvaluationOutcome{Approved: false, Reason: "Faltam materiais na fonte 1"},
	}

	svc, err := NewService(shoeRepo, queryRepo, searcher, llmMock, fetcher, &spyCollectorEmitter{}, Config{
		MaxSourcesPerShoe: 1,
		MaxRetries:        3,
	})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	if err := svc.ProcessSneaker(context.Background(), *shoeRepo.sneakers[id]); err != nil {
		t.Fatalf("attempt 1 ProcessSneaker failed: %v", err)
	}
	if llmMock.unifiedCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 unified LLM call on attempt 1, got %d", llmMock.unifiedCalls.Load())
	}
	if shoeRepo.sneakers[id].Status != models.StatusGeneratedQueries {
		t.Fatalf("expected rollback to stay in %q (not pending), got %q", models.StatusGeneratedQueries, shoeRepo.sneakers[id].Status)
	}
	if len(shoeRepo.sneakers[id].TriedURLs) != 1 || shoeRepo.sneakers[id].TriedURLs[0] != "https://runrepeat.com/nike-pegasus-41" {
		t.Fatalf("expected first URL recorded in TriedURLs, got %v", shoeRepo.sneakers[id].TriedURLs)
	}

	// 2ª Tentativa: deve pular a URL em TriedURLs (runrepeat.com) e baixar a próxima URL ranqueada (nike.com), aprovando e salvando snippets + image_url fallback
	shoeRepo.sneakers[id].Status = models.StatusCollecting
	llmMock.specs = &models.ExtractedSpecs{
		Dimensions: models.Dimensions{FoamHeightMM: 37},
		TechnicalSpecs: models.TechnicalSpecs{
			CushioningTechnology: "ReactX + Air Zoom",
			MaterialsByPart: models.MaterialsByPart{
				Upper:   "Engineered Mesh",
				Midsole: "ReactX Foam",
				Outsole: "Waffle Rubber",
			},
		},
		SourceSnippets: []models.SourceEvidence{
			{Field: "midsole", SourceURL: "https://www.nike.com/t/pegasus-41", Snippet: "ReactX foam midsole reduces carbon footprint and increases energy return."},
		},
	}
	llmMock.eval = &models.EvaluationOutcome{Approved: true, Reason: "Dados completos na 2ª fonte"}

	if err := svc.ProcessSneaker(context.Background(), *shoeRepo.sneakers[id]); err != nil {
		t.Fatalf("attempt 2 ProcessSneaker failed: %v", err)
	}
	if llmMock.unifiedCalls.Load() != 2 {
		t.Fatalf("expected 2 total unified LLM calls across 2 attempts (1 per attempt), got %d", llmMock.unifiedCalls.Load())
	}
	if len(fetchedURLs) != 2 || fetchedURLs[1] != "https://www.nike.com/t/pegasus-41" {
		t.Fatalf("expected attempt 2 to rotate away from tried URL and fetch nike.com, got %v", fetchedURLs)
	}
	if shoeRepo.sneakers[id].Status != models.StatusDataExtracted {
		t.Fatalf("expected status data_extracted after attempt 2, got %s", shoeRepo.sneakers[id].Status)
	}
	if len(shoeRepo.sneakers[id].SourceSnippets) != 1 || shoeRepo.sneakers[id].SourceSnippets[0].Field != "midsole" {
		t.Fatalf("expected SourceSnippets persisted on sneaker, got %+v", shoeRepo.sneakers[id].SourceSnippets)
	}
	if shoeRepo.sneakers[id].ImageURL != "https://cdn.test/www.nike.com.jpg" {
		t.Fatalf("expected fallback ImageURL populated from fetched page when Stage 1 image was empty, got %q", shoeRepo.sneakers[id].ImageURL)
	}
}

func TestService_SearchesAllPendingQueriesAndRanksBestSourcesAcrossQueries(t *testing.T) {
	id := bson.NewObjectID()
	shoeRepo := newFakeCollectorShoeRepo(models.Tenis{ID: id, Name: "Nike Pegasus 41", Status: models.StatusCollecting})
	queryRepo := newFakeCollectorQueryRepo()

	// 4 queries: as 2 primeiras só retornam varejo genérico (4 URLs > MaxSourcesPerShoe=2),
	// enquanto as queries 3 e 4 trazem RunRepeat (Tier 1) e Nike Oficial (Tier 2).
	for i := 1; i <= 4; i++ {
		queryRepo.queries[id] = append(queryRepo.queries[id], models.SearchQuery{
			ID:        bson.NewObjectID(),
			SneakerID: id,
			Query:     fmt.Sprintf("query-%d", i),
		})
	}

	searcher := &fakeSearchProvider{
		results: []search.SearchResult{
			{Title: "Blog 1", URL: "https://blog1.test/pegasus"},
			{Title: "Blog 2", URL: "https://blog2.test/pegasus"},
			{Title: "RunRepeat Lab Review Nike Pegasus 41", URL: "https://runrepeat.com/nike-pegasus-41"},
		},
	}

	llmMock := &fakeCollectorLLM{
		specs: &models.ExtractedSpecs{
			TechnicalSpecs: models.TechnicalSpecs{CushioningTechnology: "ReactX"},
		},
		eval: &models.EvaluationOutcome{Approved: true, Reason: "OK"},
	}

	svc, err := NewService(shoeRepo, queryRepo, searcher, llmMock, newInMemoryFetcher(nil), &spyCollectorEmitter{}, Config{
		MaxResultsPerQuery: 3,
		MaxSourcesPerShoe:  2,
		MaxRetries:         3,
	})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	if err := svc.ProcessSneaker(context.Background(), *shoeRepo.sneakers[id]); err != nil {
		t.Fatalf("ProcessSneaker failed: %v", err)
	}

	// Deve ter consultado todas as 4 queries (sem break prematuro na 1ª/2ª query)
	if searcher.calls.Load() != 4 {
		t.Fatalf("expected all 4 pending queries searched before cutting to MaxSourcesPerShoe, got %d calls", searcher.calls.Load())
	}
}

func TestService_Transient429AndCanceledContext_ReleaseClaimWithoutIncrementingAttempts(t *testing.T) {
	id1, id2 := bson.NewObjectID(), bson.NewObjectID()
	shoeRepo := newFakeCollectorShoeRepo(
		models.Tenis{ID: id1, Name: "Shoe Quota 429", Status: models.StatusGeneratedQueries, CollectionAttempts: 1},
		models.Tenis{ID: id2, Name: "Shoe Should Not Be Claimed After Pause", Status: models.StatusGeneratedQueries, CollectionAttempts: 0},
	)
	queryRepo := newFakeCollectorQueryRepo()
	queryRepo.queries[id1] = []models.SearchQuery{{ID: bson.NewObjectID(), SneakerID: id1, Query: "q1"}}
	queryRepo.queries[id2] = []models.SearchQuery{{ID: bson.NewObjectID(), SneakerID: id2, Query: "q2"}}

	searcher := &fakeSearchProvider{results: []search.SearchResult{{URL: "https://runrepeat.com/shoe-1"}}}
	llmMock := &fakeCollectorLLM{
		extractEr: fmt.Errorf("Error 429, Status: RESOURCE_EXHAUSTED, quota exceeded"),
	}
	emitter := &spyCollectorEmitter{}

	svc, err := NewService(shoeRepo, queryRepo, searcher, llmMock, newInMemoryFetcher(nil), emitter, Config{
		WorkerCount: 1,
		MaxRetries:  3,
	})
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	res, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("Run should stop gracefully on quota pause, got err: %v", err)
	}
	if res.Claimed != 1 {
		t.Fatalf("expected batch to pause after 1st sneaker hit 429, got Claimed=%d", res.Claimed)
	}
	if shoeRepo.sneakers[id1].Status != models.StatusGeneratedQueries {
		t.Fatalf("expected sneaker released back to %q on 429, got %q", models.StatusGeneratedQueries, shoeRepo.sneakers[id1].Status)
	}
	if shoeRepo.sneakers[id1].CollectionAttempts != 1 {
		t.Fatalf("expected CollectionAttempts unchanged (1) on 429 error, got %d", shoeRepo.sneakers[id1].CollectionAttempts)
	}
	if queryRepo.archived[id1] {
		t.Fatal("queries must NOT be archived on transient 429 error")
	}

	foundQuotaEvent := false
	for _, ev := range emitter.events {
		if ev.Status == "collector_quota_paused" {
			foundQuotaEvent = true
			break
		}
	}
	if !foundQuotaEvent {
		t.Fatalf("expected SSE event with status collector_quota_paused, got %+v", emitter.events)
	}

	// Teste direto de cancelamento de contexto durante ProcessSneaker:
	idCancel := bson.NewObjectID()
	cancelRepo := newFakeCollectorShoeRepo(models.Tenis{ID: idCancel, Name: "Canceled Shoe", Status: models.StatusCollecting, CollectionAttempts: 0})
	cancelQueryRepo := newFakeCollectorQueryRepo()
	cancelQueryRepo.queries[idCancel] = []models.SearchQuery{{ID: bson.NewObjectID(), SneakerID: idCancel, Query: "q"}}
	cancelLLM := &fakeCollectorLLM{extractEr: context.Canceled}

	cancelSvc, _ := NewService(cancelRepo, cancelQueryRepo, searcher, cancelLLM, newInMemoryFetcher(nil), &spyCollectorEmitter{}, Config{MaxRetries: 3})
	err = cancelSvc.ProcessSneaker(context.Background(), *cancelRepo.sneakers[idCancel])
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled returned, got %v", err)
	}
	if cancelRepo.sneakers[idCancel].Status != models.StatusGeneratedQueries {
		t.Fatalf("expected canceled sneaker released to %q, got %q", models.StatusGeneratedQueries, cancelRepo.sneakers[idCancel].Status)
	}
	if cancelRepo.sneakers[idCancel].CollectionAttempts != 0 {
		t.Fatalf("expected CollectionAttempts=0 after context.Canceled, got %d", cancelRepo.sneakers[idCancel].CollectionAttempts)
	}
}
