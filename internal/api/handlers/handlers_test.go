package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/api/middleware"
	"sistemaTenis/internal/audit"
	"sistemaTenis/internal/auth"
	"sistemaTenis/internal/care"
	"sistemaTenis/internal/discovery"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/pipeline"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/rag"
	"sistemaTenis/internal/settings"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeCatalogRepo struct {
	byID  map[bson.ObjectID]*models.Tenis
	byURL map[string]*models.Tenis
}

func newFakeCatalogRepo() *fakeCatalogRepo {
	return &fakeCatalogRepo{
		byID:  make(map[bson.ObjectID]*models.Tenis),
		byURL: make(map[string]*models.Tenis),
	}
}

func (f *fakeCatalogRepo) EnsureIndexes(_ context.Context) error { return nil }

func (f *fakeCatalogRepo) UpsertBasic(_ context.Context, shoe *models.Tenis) error {
	if _, exists := f.byURL[shoe.Url]; exists {
		return nil
	}
	copyShoe := *shoe
	f.byID[shoe.ID] = &copyShoe
	f.byURL[shoe.Url] = &copyShoe
	return nil
}

func (f *fakeCatalogRepo) GetByID(_ context.Context, id bson.ObjectID) (*models.Tenis, error) {
	s, ok := f.byID[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	copyShoe := *s
	return &copyShoe, nil
}

func (f *fakeCatalogRepo) FindByURL(_ context.Context, canonicalURL string) (*models.Tenis, error) {
	s, ok := f.byURL[canonicalURL]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	copyShoe := *s
	return &copyShoe, nil
}

func (f *fakeCatalogRepo) FindByIDs(_ context.Context, ids []bson.ObjectID) ([]models.Tenis, error) {
	out := make([]models.Tenis, 0, len(ids))
	for _, id := range ids {
		if s, ok := f.byID[id]; ok {
			out = append(out, *s)
		}
	}
	return out, nil
}

func (f *fakeCatalogRepo) ListFiltered(_ context.Context, filter product.SneakerFilter) ([]models.Tenis, int64, error) {
	var out []models.Tenis
	for _, s := range f.byID {
		if filter.Category != "" && s.Category != filter.Category {
			continue
		}
		if filter.Modality != "" {
			norm := models.NormalizeModality(filter.Modality)
			matched := false
			for _, m := range s.Modalities {
				if m == norm || m == filter.Modality {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if filter.Search != "" {
			q := strings.ToLower(strings.TrimSpace(filter.Search))
			if !strings.Contains(strings.ToLower(s.Name+" "+s.Brand+" "+s.EditorialDescription+" "+s.IdealFor), q) {
				continue
			}
		}
		if filter.MinCushioning != nil && (s.Ratings == nil || s.Ratings.Cushioning < *filter.MinCushioning) {
			continue
		}
		out = append(out, *s)
	}
	return out, int64(len(out)), nil
}

func (f *fakeCatalogRepo) ListModalitiesWithCount(_ context.Context) ([]product.ModalityCount, error) {
	counts := make(map[string]int64)
	for _, s := range f.byID {
		if s.Status != models.StatusVectorized {
			continue
		}
		for _, m := range s.Modalities {
			counts[m]++
		}
	}
	out := make([]product.ModalityCount, 0, len(models.StandardModalities))
	for _, m := range models.StandardModalities {
		out = append(out, product.ModalityCount{
			Slug:  m.Slug,
			Label: m.Label,
			Count: counts[m.Slug],
		})
	}
	return out, nil
}

func (f *fakeCatalogRepo) HoldForHumanVerification(_ context.Context, sneakerID bson.ObjectID, reason string) error {
	s, ok := f.byID[sneakerID]
	if !ok {
		return product.ErrShoeNotFound
	}
	s.Status = models.StatusHumanVerification
	s.ConflictReason = reason
	return nil
}

func (f *fakeCatalogRepo) ListHumanVerification(_ context.Context) ([]models.Tenis, error) {
	var out []models.Tenis
	for _, s := range f.byID {
		if s.Status == models.StatusHumanVerification {
			out = append(out, *s)
		}
	}
	return out, nil
}

func (f *fakeCatalogRepo) ApproveHumanVerification(_ context.Context, sneakerID bson.ObjectID, patch product.HumanVerificationPatch) (*models.Tenis, error) {
	s, ok := f.byID[sneakerID]
	if !ok || s.Status != models.StatusHumanVerification {
		return nil, product.ErrShoeNotFound
	}
	if patch.EditorialDescription != nil {
		s.EditorialDescription = *patch.EditorialDescription
	}
	if patch.IdealFor != nil {
		s.IdealFor = *patch.IdealFor
	}
	if patch.Modalities != nil {
		s.Modalities = models.NormalizeModalities(patch.Modalities)
	}
	s.ConflictReason = ""
	s.Status = models.StatusDataFullyCollected
	copyS := *s
	return &copyS, nil
}

func (f *fakeCatalogRepo) RejectHumanVerification(_ context.Context, sneakerID bson.ObjectID, reason string) (*models.Tenis, error) {
	s, ok := f.byID[sneakerID]
	if !ok || s.Status != models.StatusHumanVerification {
		return nil, product.ErrShoeNotFound
	}
	s.ConflictReason = ""
	s.LastCollectionError = reason
	s.EditorialDescription = ""
	s.IdealFor = ""
	s.Modalities = nil
	s.Athletes = nil
	s.Status = models.StatusGeneratedQueries
	copyS := *s
	return &copyS, nil
}

func (f *fakeCatalogRepo) ListKnownURLs(_ context.Context) (map[string]struct{}, error) {
	return nil, nil
}

func (f *fakeCatalogRepo) Update(_ context.Context, id bson.ObjectID, shoe *models.Tenis) error {
	existing, ok := f.byID[id]
	if !ok {
		return fmt.Errorf("not found")
	}
	existing.Name = shoe.Name
	existing.Ratings = shoe.Ratings
	return nil
}

func (f *fakeCatalogRepo) DeleteByID(_ context.Context, id bson.ObjectID) error {
	existing, ok := f.byID[id]
	if !ok {
		return fmt.Errorf("not found")
	}
	delete(f.byURL, existing.Url)
	delete(f.byID, id)
	return nil
}

func (f *fakeCatalogRepo) ClaimNextForCollection(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) SaveExtractedSpecs(_ context.Context, _ bson.ObjectID, _ *models.ExtractedSpecs) error {
	return nil
}
func (f *fakeCatalogRepo) ReleaseCollectionClaim(_ context.Context, _ bson.ObjectID, _ string) error {
	return nil
}
func (f *fakeCatalogRepo) RollbackCollection(_ context.Context, _ bson.ObjectID, _ string, _ int, _ ...string) (string, error) {
	return "", nil
}
func (f *fakeCatalogRepo) ClaimNextForValidation(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) SaveValidatedRatings(_ context.Context, _ bson.ObjectID, _ *models.Ratings) error {
	return nil
}
func (f *fakeCatalogRepo) RollbackValidation(_ context.Context, _ bson.ObjectID, _ string, _ int) (string, error) {
	return "", nil
}
func (f *fakeCatalogRepo) ClaimNextForVectorization(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) SaveVectorizedEmbedding(_ context.Context, _ bson.ObjectID, _ []float32) error {
	return nil
}
func (f *fakeCatalogRepo) RollbackVectorization(_ context.Context, _ bson.ObjectID, _ string, _ int) (string, error) {
	return "", nil
}
func (f *fakeCatalogRepo) ListPipelineBoard(_ context.Context) ([]models.Tenis, error) {
	out := make([]models.Tenis, 0, len(f.byID))
	for _, item := range f.byID {
		out = append(out, *item)
	}
	return out, nil
}
func (f *fakeCatalogRepo) SetPaused(_ context.Context, id bson.ObjectID, paused bool, reason string) (*models.Tenis, error) {
	item, ok := f.byID[id]
	if !ok {
		return nil, product.ErrShoeNotFound
	}
	item.Paused = paused
	if paused {
		now := time.Now().UTC()
		item.PausedReason = reason
		item.PausedAt = &now
	} else {
		item.PausedReason = ""
		item.PausedAt = nil
	}
	copyItem := *item
	return &copyItem, nil
}
func (f *fakeCatalogRepo) RollbackToStage(_ context.Context, id bson.ObjectID, targetStatus string, reason string) (*models.Tenis, error) {
	item, ok := f.byID[id]
	if !ok {
		return nil, product.ErrShoeNotFound
	}
	if item.Status == targetStatus {
		copyItem := *item
		return &copyItem, nil
	}
	if !product.IsValidRollbackTarget(item.Status, targetStatus) {
		return nil, fmt.Errorf("transição de rollback inválida de %q para %q", item.Status, targetStatus)
	}
	item.Status = targetStatus
	item.LastValidationError = reason
	copyItem := *item
	return &copyItem, nil
}
func (f *fakeCatalogRepo) VectorSearch(_ context.Context, _ []float32, _ product.SneakerFilter, _ int) ([]models.Tenis, error) {
	return nil, nil
}

func TestSneakerHandler_CRUDFiltersAndCompare(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeCatalogRepo()

	id1 := bson.NewObjectID()
	id2 := bson.NewObjectID()
	_ = repo.UpsertBasic(context.Background(), &models.Tenis{
		ID:       id1,
		Name:     "Nike Pegasus 41",
		Category: "Running",
		Url:      "https://nike.test/t/pegasus-41",
		Status:   models.StatusPending,
		Ratings:  &models.Ratings{Cushioning: 90, Grip: 80, Comfort: 88, Weight: 85, Durability: 82},
	})
	_ = repo.UpsertBasic(context.Background(), &models.Tenis{
		ID:       id2,
		Name:     "Nike LeBron 21",
		Category: "Basketball",
		Url:      "https://nike.test/t/lebron-21",
		Status:   models.StatusPending,
		Ratings:  &models.Ratings{Cushioning: 84, Grip: 95, Comfort: 86, Weight: 70, Durability: 90},
	})

	handler := NewSneakerHandler(repo)
	r := api.NewRouter(api.RouterConfig{
		Registrars: []api.RouteRegistrar{handler},
	})

	// 1. Filtro inválido de rating (>100) -> 400
	recBadFilter := httptest.NewRecorder()
	r.ServeHTTP(recBadFilter, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers?min_cushioning=150", nil))
	if recBadFilter.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for out-of-range rating filter, got %d", recBadFilter.Code)
	}

	// 2. Filtro válido -> 200 com 1 item
	recList := httptest.NewRecorder()
	r.ServeHTTP(recList, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers?category=Running&min_cushioning=85", nil))
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 for filtered list, got %d", recList.Code)
	}

	// 3. Comparador com menos de 2 IDs -> 400
	recBadComp := httptest.NewRecorder()
	r.ServeHTTP(recBadComp, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers/compare?ids="+id1.Hex(), nil))
	if recBadComp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for compare with <2 IDs, got %d", recBadComp.Code)
	}

	// 4. Comparador válido -> 200 com winners
	recComp := httptest.NewRecorder()
	r.ServeHTTP(recComp, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers/compare?ids="+id1.Hex()+","+id2.Hex(), nil))
	if recComp.Code != http.StatusOK {
		t.Fatalf("expected 200 for compare, got %d", recComp.Code)
	}
	var compResp struct {
		Data struct {
			Winners map[string]string `json:"winners"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recComp.Body.Bytes(), &compResp); err != nil {
		t.Fatalf("failed to decode compare response: %v", err)
	}
	if compResp.Data.Winners["cushioning"] != id1.Hex() || compResp.Data.Winners["grip"] != id2.Hex() {
		t.Fatalf("unexpected winners: %+v", compResp.Data.Winners)
	}

	// 5. POST idempotente: 201 na criação e 200 na repetição
	body := []byte(`{"name":"Nike Vomero 17","category":"Running","url":"https://nike.test/t/vomero-17/#color"}`)
	recCreate1 := httptest.NewRecorder()
	r.ServeHTTP(recCreate1, httptest.NewRequest(http.MethodPost, "/api/v1/sneakers", bytes.NewReader(body)))
	if recCreate1.Code != http.StatusCreated {
		t.Fatalf("expected 201 on first POST, got %d (%s)", recCreate1.Code, recCreate1.Body.String())
	}

	recCreate2 := httptest.NewRecorder()
	r.ServeHTTP(recCreate2, httptest.NewRequest(http.MethodPost, "/api/v1/sneakers", bytes.NewReader(body)))
	if recCreate2.Code != http.StatusOK {
		t.Fatalf("expected 200 on idempotent repeat POST, got %d", recCreate2.Code)
	}

	// 6. PUT com rating inválido -> 400; DELETE -> 200
	recBadPut := httptest.NewRecorder()
	r.ServeHTTP(recBadPut, httptest.NewRequest(http.MethodPut, "/api/v1/sneakers/"+id1.Hex(), bytes.NewReader([]byte(`{"name":"X","ratings":{"cushioning":120}}`))))
	if recBadPut.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid rating update, got %d", recBadPut.Code)
	}

	recDel := httptest.NewRecorder()
	r.ServeHTTP(recDel, httptest.NewRequest(http.MethodDelete, "/api/v1/sneakers/"+id1.Hex(), nil))
	if recDel.Code != http.StatusOK {
		t.Fatalf("expected 200 on DELETE, got %d", recDel.Code)
	}
}

func TestPipelineHandler_StartStopStatusAndSSE(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := pipeline.NewController(func(ctx context.Context, emit func(queryGenerator.PipelineEvent)) error {
		emit(queryGenerator.PipelineEvent{Stage: "query_generation", Status: "started"})
		<-ctx.Done()
		return ctx.Err()
	}, nil)

	h := NewPipelineHandler(ctrl, newFakeCatalogRepo(), nil)
	r := api.NewRouter(api.RouterConfig{
		Registrars: []api.RouteRegistrar{h},
	})

	// 1. Start idempotente
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/start", nil))
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200 on /pipeline/start, got %d", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/start", nil))
	if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), `"already_running":true`) {
		t.Fatalf("expected already_running=true on duplicate start, got %s", rec2.Body.String())
	}

	// 2. Status
	recStatus := httptest.NewRecorder()
	r.ServeHTTP(recStatus, httptest.NewRequest(http.MethodGet, "/api/v1/pipeline/status", nil))
	if recStatus.Code != http.StatusOK || !strings.Contains(recStatus.Body.String(), `"running"`) {
		t.Fatalf("expected running status, got %s", recStatus.Body.String())
	}

	// 3. SSE stream com cancelamento de contexto
	sseCtx, cancelSSE := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelSSE()
	reqSSE := httptest.NewRequest(http.MethodGet, "/api/v1/pipeline/events", nil).WithContext(sseCtx)
	recSSE := httptest.NewRecorder()
	r.ServeHTTP(recSSE, reqSSE)

	if ct := recSSE.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream Content-Type, got %q", ct)
	}
	if !strings.Contains(recSSE.Body.String(), "event: status") {
		t.Fatalf("expected initial status SSE event, got %s", recSSE.Body.String())
	}

	// 4. Stop idempotente
	recStop := httptest.NewRecorder()
	r.ServeHTTP(recStop, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/stop", nil))
	if recStop.Code != http.StatusOK {
		t.Fatalf("expected 200 on /pipeline/stop, got %d", recStop.Code)
	}
}

type fakeCareRepo struct {
	guides []models.CareGuide
}

func (f fakeCareRepo) EnsureIndexes(_ context.Context) error { return nil }
func (f fakeCareRepo) List(_ context.Context, material string) ([]models.CareGuide, error) {
	if material == "" {
		return f.guides, nil
	}
	var out []models.CareGuide
	for _, g := range f.guides {
		if g.Material == material {
			out = append(out, g)
		}
	}
	return out, nil
}

type fakePinger struct{ err error }

func (p fakePinger) Ping(_ context.Context) error { return p.err }

func TestCareAndHealthHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	careSvc := care.NewService(fakeCareRepo{
		guides: []models.CareGuide{
			{Material: "knit", Title: "Cuidados com Knit", Instructions: []string{"Lavar à mão com sabão neutro"}},
			{Material: "leather", Title: "Cuidados com Couro", Instructions: []string{"Limpar com pano úmido"}},
		},
	})
	careHandler := NewCareHandler(careSvc)
	healthOK := NewHealthHandler(fakePinger{})
	healthDown := NewHealthHandler(fakePinger{err: fmt.Errorf("db down")})

	r := api.NewRouter(api.RouterConfig{
		HealthCheck: healthOK.Check,
		Registrars:  []api.RouteRegistrar{careHandler},
	})

	recCare := httptest.NewRecorder()
	r.ServeHTTP(recCare, httptest.NewRequest(http.MethodGet, "/api/v1/care-guides?material=knit", nil))
	if recCare.Code != http.StatusOK || !strings.Contains(recCare.Body.String(), "Cuidados com Knit") {
		t.Fatalf("unexpected care-guides response: %d %s", recCare.Code, recCare.Body.String())
	}

	recHealthOK := httptest.NewRecorder()
	r.ServeHTTP(recHealthOK, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recHealthOK.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", recHealthOK.Code)
	}

	rDown := api.NewRouter(api.RouterConfig{HealthCheck: healthDown.Check})
	recHealthDown := httptest.NewRecorder()
	rDown.ServeHTTP(recHealthDown, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recHealthDown.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on degraded /health, got %d", recHealthDown.Code)
	}
}

func TestPipelineHandler_BoardPauseResumeRollbackAndRBAC(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeCatalogRepo()
	pendingID := bson.NewObjectID()
	vectorizedID := bson.NewObjectID()
	repo.byID[pendingID] = &models.Tenis{
		ID:       pendingID,
		Name:     "Nike Pegasus 41",
		Category: "Corrida",
		Url:      "https://example.com/pegasus",
		Status:   models.StatusPending,
	}
	repo.byID[vectorizedID] = &models.Tenis{
		ID:       vectorizedID,
		Name:     "Asics Novablast 4",
		Category: "Corrida",
		Url:      "https://example.com/novablast",
		Status:   models.StatusVectorized,
	}

	ctrl := pipeline.NewController(nil, nil)
	ch, unsub := ctrl.Subscribe()
	defer unsub()

	h := NewPipelineHandler(ctrl, repo, nil)
	r := api.NewRouter(api.RouterConfig{
		Registrars: []api.RouteRegistrar{h},
	})

	// 1. Listagem por estado
	recBoard := httptest.NewRecorder()
	r.ServeHTTP(recBoard, httptest.NewRequest(http.MethodGet, "/api/v1/pipeline/sneakers", nil))
	if recBoard.Code != http.StatusOK {
		t.Fatalf("expected 200 on /pipeline/sneakers, got %d", recBoard.Code)
	}
	if !strings.Contains(recBoard.Body.String(), `"pending":1`) || !strings.Contains(recBoard.Body.String(), `"vectorized":1`) {
		t.Fatalf("expected grouped counts, got %s", recBoard.Body.String())
	}

	// 2. Pausa e retomada idempotente
	recPause := httptest.NewRecorder()
	r.ServeHTTP(recPause, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/sneakers/"+pendingID.Hex()+"/pause", strings.NewReader(`{"reason":"manutenção"}`)))
	if recPause.Code != http.StatusOK || !strings.Contains(recPause.Body.String(), `"paused":true`) {
		t.Fatalf("expected paused=true, got %d %s", recPause.Code, recPause.Body.String())
	}

	recPauseDup := httptest.NewRecorder()
	r.ServeHTTP(recPauseDup, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/sneakers/"+pendingID.Hex()+"/pause", nil))
	if recPauseDup.Code != http.StatusOK || !strings.Contains(recPauseDup.Body.String(), `"paused":true`) {
		t.Fatalf("expected idempotent pause, got %d %s", recPauseDup.Code, recPauseDup.Body.String())
	}

	recResume := httptest.NewRecorder()
	r.ServeHTTP(recResume, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/sneakers/"+pendingID.Hex()+"/resume", nil))
	if recResume.Code != http.StatusOK || !strings.Contains(recResume.Body.String(), `"paused":false`) {
		t.Fatalf("expected paused=false, got %d %s", recResume.Code, recResume.Body.String())
	}

	// 3. Rollback manual válido (vectorized -> data fully collected)
	recRollback := httptest.NewRecorder()
	r.ServeHTTP(recRollback, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/sneakers/"+vectorizedID.Hex()+"/rollback", strings.NewReader(`{"target_status":"data fully collected","reason":"regerar vetor"}`)))
	if recRollback.Code != http.StatusOK || !strings.Contains(recRollback.Body.String(), `"status":"data fully collected"`) {
		t.Fatalf("expected rollback to data fully collected, got %d %s", recRollback.Code, recRollback.Body.String())
	}

	// 4. Rollback inválido a partir de pending
	recInvalid := httptest.NewRecorder()
	r.ServeHTTP(recInvalid, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/sneakers/"+pendingID.Hex()+"/rollback", strings.NewReader(`{"target_status":"generated queries"}`)))
	if recInvalid.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid rollback from pending, got %d", recInvalid.Code)
	}

	// Verifica emissão de eventos SSE
	seenPause, seenRollback := false, false
	for len(ch) > 0 {
		ev := <-ch
		if ev.Status == "paused" {
			seenPause = true
		}
		if ev.Status == "rollback:data fully collected" {
			seenRollback = true
		}
	}
	if !seenPause || !seenRollback {
		t.Fatalf("expected SSE events for pause and rollback, got pause=%v rollback=%v", seenPause, seenRollback)
	}

	// 5. Proteção RBAC admin
	rRBAC := api.NewRouter(api.RouterConfig{
		RequireAuth: func(c *gin.Context) {
			c.Set(middleware.ContextRoleKey, models.RoleUser)
			c.Next()
		},
		RequireAdmin: middleware.RequireAdmin(),
		Registrars:   []api.RouteRegistrar{h},
	})
	recForbidden := httptest.NewRecorder()
	rRBAC.ServeHTTP(recForbidden, httptest.NewRequest(http.MethodGet, "/api/v1/pipeline/sneakers", nil))
	if recForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin user, got %d", recForbidden.Code)
	}
}

type fakeChatRecommender struct {
	result         *rag.RecommendationResult
	err            error
	calls          int
	lastIdempKey   string
}

func (f *fakeChatRecommender) Recommend(ctx context.Context, _ rag.RecommendInput) (*rag.RecommendationResult, error) {
	f.calls++
	f.lastIdempKey = rag.IdempotencyKeyFromContext(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func TestChatHandler_RecommendationsAuthValidationAndErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recService := &fakeChatRecommender{
		result: &rag.RecommendationResult{
			Answer: "Recomendo o Nike Pegasus 41.",
			Recommendations: []rag.RecommendedSneaker{
				{
					Sneaker:       models.Tenis{ID: bson.NewObjectID(), Name: "Nike Pegasus 41", Category: "Corrida"},
					Justification: "Bom amortecimento e aderência.",
				},
			},
		},
	}

	h := NewChatHandler(recService)

	// 1. Sem autenticação -> 401
	rUnauth := api.NewRouter(api.RouterConfig{
		RequireAuth: func(c *gin.Context) {
			api.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "autenticação obrigatória")
			c.Abort()
		},
		Registrars: []api.RouteRegistrar{h},
	})
	rec401 := httptest.NewRecorder()
	rUnauth.ServeHTTP(rec401, httptest.NewRequest(http.MethodPost, "/api/v1/chat/recommendations", strings.NewReader(`{"message":"tênis de corrida"}`)))
	if rec401.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when unauthenticated, got %d", rec401.Code)
	}

	// 2. Autenticado como user comum -> valida entrada e retorna 200
	rAuth := api.NewRouter(api.RouterConfig{
		RequireAuth: func(c *gin.Context) {
			c.Set(middleware.ContextRoleKey, models.RoleUser)
			c.Next()
		},
		Registrars: []api.RouteRegistrar{h},
	})

	invalidPayloads := []string{
		`{}`,
		`{"message":"  "}`,
		`{"message":"tênis macio","min_price_cents":90000,"max_price_cents":50000}`,
		`{"message":"tênis macio","top_k":50}`,
	}
	for _, body := range invalidPayloads {
		rec400 := httptest.NewRecorder()
		rAuth.ServeHTTP(rec400, httptest.NewRequest(http.MethodPost, "/api/v1/chat/recommendations", strings.NewReader(body)))
		if rec400.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for payload %s, got %d (%s)", body, rec400.Code, rec400.Body.String())
		}
	}
	if recService.calls != 0 {
		t.Fatalf("expected 0 recommender calls on invalid payloads, got %d", recService.calls)
	}

	rec200 := httptest.NewRecorder()
	req200 := httptest.NewRequest(http.MethodPost, "/api/v1/chat/recommendations", strings.NewReader(`{"message":"quero um tênis leve para corrida longa","category":"Corrida","top_k":3}`))
	req200.Header.Set("Idempotency-Key", "idem-test-123")
	rAuth.ServeHTTP(rec200, req200)
	if rec200.Code != http.StatusOK || !strings.Contains(rec200.Body.String(), "Nike Pegasus 41") {
		t.Fatalf("expected 200 with recommendation, got %d %s", rec200.Code, rec200.Body.String())
	}
	if recService.lastIdempKey != "idem-test-123" || rec200.Header().Get("Idempotency-Key") != "idem-test-123" {
		t.Fatalf("expected Idempotency-Key forwarded and echoed, got ctx=%q header=%q", recService.lastIdempKey, rec200.Header().Get("Idempotency-Key"))
	}

	// 3. Falha de provedor externo -> 502
	recService.err = fmt.Errorf("gemini timeout")
	rec502 := httptest.NewRecorder()
	rAuth.ServeHTTP(rec502, httptest.NewRequest(http.MethodPost, "/api/v1/chat/recommendations", strings.NewReader(`{"message":"tênis de trilha"}`)))
	if rec502.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 on downstream provider error, got %d", rec502.Code)
	}
}

type fakeHandlerUserRepo struct {
	byEmail map[string]*models.User
	byID    map[bson.ObjectID]*models.User
}

func newFakeHandlerUserRepo() *fakeHandlerUserRepo {
	return &fakeHandlerUserRepo{
		byEmail: make(map[string]*models.User),
		byID:    make(map[bson.ObjectID]*models.User),
	}
}

func (f *fakeHandlerUserRepo) EnsureIndexes(context.Context) error { return nil }

func (f *fakeHandlerUserRepo) Create(_ context.Context, user *models.User) error {
	email := auth.NormalizeEmail(user.Email)
	if _, exists := f.byEmail[email]; exists {
		return auth.ErrEmailAlreadyExists
	}
	copyU := *user
	f.byEmail[email] = &copyU
	f.byID[user.ID] = &copyU
	return nil
}

func (f *fakeHandlerUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := f.byEmail[auth.NormalizeEmail(email)]
	if !ok {
		return nil, auth.ErrUserNotFound
	}
	copyU := *u
	return &copyU, nil
}

func (f *fakeHandlerUserRepo) FindByID(_ context.Context, id bson.ObjectID) (*models.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, auth.ErrUserNotFound
	}
	copyU := *u
	return &copyU, nil
}

func TestAuthHandler_RegisterLoginMeLogoutCookieFlagsAndRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userRepo := newFakeHandlerUserRepo()
	authSvc, err := auth.NewService(userRepo, "handler-test-jwt-secret-key", time.Hour)
	if err != nil {
		t.Fatalf("auth.NewService failed: %v", err)
	}

	authH := NewAuthHandler(authSvc, true).WithRateLimit(5, time.Minute)
	r := api.NewRouter(api.RouterConfig{
		RequireAuth:  middleware.RequireAuth(authSvc),
		RequireAdmin: middleware.RequireAdmin(),
		Registrars:   []api.RouteRegistrar{authH},
	})

	// 1. Rejeita campos desconhecidos, e-mail inválido e senha > 72 chars com 400
	badBodies := []string{
		`{"name":"Ana","email":"ana@test.com","password":"Password123","role":"admin"}`,
		`{"name":"Ana","email":"nao-eh-email","password":"Password123"}`,
		fmt.Sprintf(`{"name":"Ana","email":"ana@test.com","password":%q}`, strings.Repeat("P", 75)),
	}
	for _, body := range badBodies {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
		req.RemoteAddr = "198.51.100.1:4000"
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for body %s, got %d (%s)", body, rec.Code, rec.Body.String())
		}
	}

	// 2. Registro válido -> 201 Created e sem vazar password_hash
	reqReg := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Gustavo","email":"gustavo@test.com","password":"Password123"}`))
	reqReg.RemoteAddr = "198.51.100.2:4000"
	recReg := httptest.NewRecorder()
	r.ServeHTTP(recReg, reqReg)
	if recReg.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d (%s)", recReg.Code, recReg.Body.String())
	}
	if strings.Contains(recReg.Body.String(), "Password123") || strings.Contains(recReg.Body.String(), "password_hash") {
		t.Fatalf("password hash leaked in register response: %s", recReg.Body.String())
	}

	// 3. Registro duplicado -> 409 Conflict
	reqDup := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Gustavo","email":"GUSTAVO@test.com","password":"Password123"}`))
	reqDup.RemoteAddr = "198.51.100.2:4000"
	recDup := httptest.NewRecorder()
	r.ServeHTTP(recDup, reqDup)
	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate register, got %d", recDup.Code)
	}

	// 4. Login válido -> 200 + Cookie HttpOnly, Secure, SameSite=Lax
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"gustavo@test.com","password":"Password123"}`))
	reqLogin.RemoteAddr = "198.51.100.2:4000"
	recLogin := httptest.NewRecorder()
	r.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d (%s)", recLogin.Code, recLogin.Body.String())
	}

	var sessionCookie *http.Cookie
	for _, ck := range recLogin.Result().Cookies() {
		if ck.Name == middleware.SessionCookieName {
			sessionCookie = ck
			break
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatal("expected trainki_session cookie on login")
	}
	if !sessionCookie.HttpOnly || !sessionCookie.Secure || sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("expected HttpOnly=true Secure=true SameSite=Lax, got %+v", sessionCookie)
	}

	// 5. GET /api/v1/auth/me com cookie -> 200
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe.AddCookie(sessionCookie)
	recMe := httptest.NewRecorder()
	r.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK || !strings.Contains(recMe.Body.String(), "gustavo@test.com") {
		t.Fatalf("expected 200 on /auth/me, got %d (%s)", recMe.Code, recMe.Body.String())
	}

	// 6. POST /api/v1/auth/logout -> limpa cookie (MaxAge < 0)
	reqLogout := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	recLogout := httptest.NewRecorder()
	r.ServeHTTP(recLogout, reqLogout)
	if recLogout.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", recLogout.Code)
	}
	var clearedCookie *http.Cookie
	for _, ck := range recLogout.Result().Cookies() {
		if ck.Name == middleware.SessionCookieName {
			clearedCookie = ck
			break
		}
	}
	if clearedCookie == nil || clearedCookie.MaxAge >= 0 {
		t.Fatalf("expected cleared cookie with MaxAge < 0 on logout, got %+v", clearedCookie)
	}

	// 7. Excesso de tentativas do mesmo IP -> 429 Too Many Requests
	for i := 0; i < 6; i++ {
		reqSpam := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"gustavo@test.com","password":"wrong"}`))
		reqSpam.RemoteAddr = "203.0.113.99:9000"
		recSpam := httptest.NewRecorder()
		r.ServeHTTP(recSpam, reqSpam)
		if i == 5 && recSpam.Code != http.StatusTooManyRequests {
			t.Fatalf("expected 429 on 6th attempt from same IP, got %d", recSpam.Code)
		}
	}
}

func TestPipelineHandler_SelectiveStartWithSneakerIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeCatalogRepo()
	selectedID := bson.NewObjectID()
	otherActiveID := bson.NewObjectID()
	repo.byID[selectedID] = &models.Tenis{
		ID:     selectedID,
		Name:   "Selected Failed Shoe",
		Status: models.StatusCollectionFailed,
		Paused: true,
	}
	repo.byID[otherActiveID] = &models.Tenis{
		ID:     otherActiveID,
		Name:   "Unselected Pending Shoe",
		Status: models.StatusPending,
		Paused: false,
	}

	ctrl := pipeline.NewController(nil, nil)
	h := NewPipelineHandler(ctrl, repo, nil)
	r := api.NewRouter(api.RouterConfig{Registrars: []api.RouteRegistrar{h}})

	body := fmt.Sprintf(`{"sneaker_ids":[%q]}`, selectedID.Hex())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/start", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on selective start, got %d (%s)", rec.Code, rec.Body.String())
	}

	if repo.byID[selectedID].Paused {
		t.Fatal("expected selected sneaker to be unpaused")
	}
	if repo.byID[selectedID].Status != models.StatusGeneratedQueries {
		t.Fatalf("expected selected collection_failed sneaker recovered to generated queries, got %q", repo.byID[selectedID].Status)
	}
	if !repo.byID[otherActiveID].Paused {
		t.Fatal("expected unselected active sneaker to be paused/frozen")
	}
}

type mockDiscoveryRunner struct {
	lastLimit int
	lastTopic string
	result    discovery.Result
}

func (m *mockDiscoveryRunner) Discover(_ context.Context, limit int, topic string) (discovery.Result, error) {
	m.lastLimit = limit
	m.lastTopic = topic
	return m.result, nil
}

func TestPipelineHandlerDiscover(t *testing.T) {
	ctrl := pipeline.NewController(nil, nil)
	h := NewPipelineHandler(ctrl, nil, nil)
	mock := &mockDiscoveryRunner{
		result: discovery.Result{
			Requested:       4,
			Discovered:      1,
			SkippedExisting: 1,
			Items: []models.Tenis{
				{
					ID:       bson.NewObjectID(),
					Name:     "Asics Superblast 2",
					Brand:    "Asics",
					Category: "Running",
					Status:   models.StatusPending,
				},
			},
		},
	}
	h.SetDiscoveryService(mock)
	r := api.NewRouter(api.RouterConfig{Registrars: []api.RouteRegistrar{h}})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/discover", strings.NewReader(`{"limit":4,"topic":"Asics"}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on discover, got %d (%s)", rec.Code, rec.Body.String())
	}
	if mock.lastLimit != 4 || mock.lastTopic != "Asics" {
		t.Fatalf("unexpected discover args: limit=%d topic=%q", mock.lastLimit, mock.lastTopic)
	}
	if !strings.Contains(rec.Body.String(), "Asics Superblast 2") {
		t.Fatalf("expected discovered sneaker in response, got %s", rec.Body.String())
	}

	// Valida limite acima do máximo (20)
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/discover", strings.NewReader(`{"limit":99}`))
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for limit > 20, got %d", badRec.Code)
	}
}

type stubAuditRepo struct {
	audit.Repository
	lastTurnID   bson.ObjectID
	lastFeedback string
}

func (s *stubAuditRepo) RecordFeedback(_ context.Context, turnID bson.ObjectID, _ bson.ObjectID, feedback string) (*models.ChatTurn, error) {
	s.lastTurnID = turnID
	s.lastFeedback = feedback
	return &models.ChatTurn{ID: turnID, Feedback: feedback}, nil
}

func TestChatFeedbackHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	turnID := bson.NewObjectID()
	userID := bson.NewObjectID()

	h := NewChatHandler(nil)
	auditStub := &stubAuditRepo{}
	h.SetAuditRepository(auditStub)

	r := gin.New()
	protected := r.Group("/api/v1", func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, userID.Hex())
		c.Set(middleware.ContextRoleKey, models.RoleUser)
		c.Next()
	})
	h.RegisterRoutes(nil, protected, nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/turns/"+turnID.Hex()+"/feedback", strings.NewReader(`{"feedback":"useful"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on feedback, got %d (%s)", rec.Code, rec.Body.String())
	}
	if auditStub.lastFeedback != models.FeedbackUseful || auditStub.lastTurnID != turnID {
		t.Fatalf("unexpected feedback recorded: %q / %s", auditStub.lastFeedback, auditStub.lastTurnID.Hex())
	}

	badRec := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/chat/turns/"+turnID.Hex()+"/feedback", strings.NewReader(`{"feedback":"invalid"}`))
	badReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid feedback, got %d", badRec.Code)
	}
}

func TestSneakerModalitiesSearchAndExtendedCompare(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeCatalogRepo()

	id1 := bson.NewObjectID()
	id2 := bson.NewObjectID()
	id3 := bson.NewObjectID()
	idDraft := bson.NewObjectID()

	repo.byID[id1] = &models.Tenis{
		ID:         id1,
		Name:       "Nike Pegasus 41",
		Brand:      "Nike",
		Category:   "Corrida",
		Price:      "R$ 899,90",
		Status:     models.StatusVectorized,
		Modalities: []string{models.ModalityRoadRunning},
		IdealFor:   "Corridas diárias no asfalto",
		Ratings:    &models.Ratings{Cushioning: 88, Grip: 82, Comfort: 90, Weight: 80, Durability: 86},
	}
	repo.byID[id2] = &models.Tenis{
		ID:         id2,
		Name:       "ASICS Novablast 4",
		Brand:      "ASICS",
		Category:   "Corrida",
		Price:      "R$ 999,90",
		Status:     models.StatusVectorized,
		Modalities: []string{models.ModalityRoadRunning},
		IdealFor:   "Treinos de rodagem e longões",
		Ratings:    &models.Ratings{Cushioning: 94, Grip: 80, Comfort: 92, Weight: 85, Durability: 84},
	}
	repo.byID[id3] = &models.Tenis{
		ID:         id3,
		Name:       "HOKA Clifton 9",
		Brand:      "HOKA",
		Category:   "Corrida",
		Price:      "R$ 1.099,90",
		Status:     models.StatusVectorized,
		Modalities: []string{models.ModalityRoadRunning},
		Ratings:    &models.Ratings{Cushioning: 92, Grip: 78, Comfort: 91, Weight: 82, Durability: 80},
	}
	// Não vetorizado não deve contar em /modalities.
	repo.byID[idDraft] = &models.Tenis{
		ID:         idDraft,
		Name:       "Draft Trail",
		Status:     models.StatusHumanVerification,
		Modalities: []string{models.ModalityTrailRunning},
	}

	h := NewSneakerHandler(repo)
	r := gin.New()
	pub := r.Group("/api/v1")
	adm := r.Group("/api/v1")
	h.RegisterRoutes(pub, pub, adm)

	// 1. GET /api/v1/sneakers/modalities
	modRec := httptest.NewRecorder()
	r.ServeHTTP(modRec, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers/modalities", nil))
	if modRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on modalities, got %d: %s", modRec.Code, modRec.Body.String())
	}
	var modResp struct {
		Data []product.ModalityCount `json:"data"`
	}
	if err := json.Unmarshal(modRec.Body.Bytes(), &modResp); err != nil {
		t.Fatalf("unmarshal modalities failed: %v", err)
	}
	var roadCount, trailCount int64
	for _, m := range modResp.Data {
		if m.Slug == models.ModalityRoadRunning {
			roadCount = m.Count
		}
		if m.Slug == models.ModalityTrailRunning {
			trailCount = m.Count
		}
	}
	if roadCount != 3 || trailCount != 0 {
		t.Fatalf("expected road_running=3 and trail_running=0, got road=%d trail=%d", roadCount, trailCount)
	}

	// 2. GET /api/v1/sneakers?modality=road_running&search=Pegasus
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers?modality=road_running&search=Pegasus", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on filtered list, got %d", listRec.Code)
	}
	var listResp struct {
		Data []models.Tenis `json:"data"`
	}
	_ = json.Unmarshal(listRec.Body.Bytes(), &listResp)
	if len(listResp.Data) != 1 || listResp.Data[0].ID != id1 {
		t.Fatalf("expected only Pegasus 41, got %+v", listResp.Data)
	}

	// 3. POST /api/v1/sneakers/compare
	cmpBody := fmt.Sprintf(`{"ids":[%q,%q]}`, id1.Hex(), id2.Hex())
	cmpRec := httptest.NewRecorder()
	cmpReq := httptest.NewRequest(http.MethodPost, "/api/v1/sneakers/compare", strings.NewReader(cmpBody))
	cmpReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(cmpRec, cmpReq)
	if cmpRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on POST compare, got %d: %s", cmpRec.Code, cmpRec.Body.String())
	}
	var cmpResp struct {
		Data struct {
			OverallWinnerID  string            `json:"overall_winner_id"`
			AttributeWinners map[string]string `json:"attribute_winners"`
			SuggestedPairs   []struct {
				ID string `json:"id"`
			} `json:"suggested_pairs"`
		} `json:"data"`
	}
	if err := json.Unmarshal(cmpRec.Body.Bytes(), &cmpResp); err != nil {
		t.Fatalf("unmarshal compare failed: %v", err)
	}
	if cmpResp.Data.OverallWinnerID != id2.Hex() {
		t.Fatalf("expected Novablast 4 (%s) as overall winner, got %s", id2.Hex(), cmpResp.Data.OverallWinnerID)
	}
	if cmpResp.Data.AttributeWinners["grip"] != id1.Hex() || cmpResp.Data.AttributeWinners["cushioning"] != id2.Hex() {
		t.Fatalf("unexpected attribute winners: %+v", cmpResp.Data.AttributeWinners)
	}
	if len(cmpResp.Data.SuggestedPairs) == 0 || cmpResp.Data.SuggestedPairs[0].ID != id3.Hex() {
		t.Fatalf("expected HOKA Clifton 9 (%s) as suggested pair, got %+v", id3.Hex(), cmpResp.Data.SuggestedPairs)
	}
}

func TestPipelineHumanVerificationEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeCatalogRepo()

	idApprove := bson.NewObjectID()
	idReject := bson.NewObjectID()
	repo.byID[idApprove] = &models.Tenis{
		ID:             idApprove,
		Name:           "Nike Vaporfly 3",
		Status:         models.StatusHumanVerification,
		ConflictReason: "Conflito de drop entre fontes",
	}
	repo.byID[idReject] = &models.Tenis{
		ID:                   idReject,
		Name:                 "Saucony Endorphin Pro 4",
		Status:               models.StatusHumanVerification,
		ConflictReason:       "Dados incompletos de entressola",
		EditorialDescription: "Descrição antiga",
	}

	ctrl := pipeline.NewController(func(context.Context, func(queryGenerator.PipelineEvent)) error { return nil }, nil)
	h := NewPipelineHandler(ctrl, repo, nil)
	r := gin.New()
	adm := r.Group("/api/v1")
	h.RegisterRoutes(nil, nil, adm)

	// 1. GET /api/v1/pipeline/human-verification
	listRec := httptest.NewRecorder()
	r.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/v1/pipeline/human-verification", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on list human-verification, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Data []models.Tenis `json:"data"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal human-verification failed: %v", err)
	}
	if len(listResp.Data) != 2 {
		t.Fatalf("expected 2 items in HUMAN_VERIFICATION, got %d", len(listResp.Data))
	}

	// 2. POST /api/v1/pipeline/human-verification/:id/approve with manual edit
	appRec := httptest.NewRecorder()
	appBody := `{"editorial_description":"Tênis de placa de carbono revisado","ideal_for":"Provas de 10k a maratona","modalities":["road_running"]}`
	appReq := httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/human-verification/"+idApprove.Hex()+"/approve", strings.NewReader(appBody))
	appReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(appRec, appReq)
	if appRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on approve, got %d: %s", appRec.Code, appRec.Body.String())
	}
	approved := repo.byID[idApprove]
	if approved.Status != models.StatusDataFullyCollected || approved.ConflictReason != "" {
		t.Fatalf("expected approved item to advance to data fully collected without conflict_reason, got status=%q reason=%q", approved.Status, approved.ConflictReason)
	}
	if approved.IdealFor != "Provas de 10k a maratona" {
		t.Fatalf("expected manual ideal_for edit applied, got %q", approved.IdealFor)
	}

	// 3. POST /api/v1/pipeline/human-verification/:id/reject
	rejRec := httptest.NewRecorder()
	rejReq := httptest.NewRequest(http.MethodPost, "/api/v1/pipeline/human-verification/"+idReject.Hex()+"/reject", strings.NewReader(`{"reason":"Fontes incorretas"}`))
	rejReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rejRec, rejReq)
	if rejRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on reject, got %d: %s", rejRec.Code, rejRec.Body.String())
	}
	rejected := repo.byID[idReject]
	if rejected.Status != models.StatusGeneratedQueries || rejected.EditorialDescription != "" {
		t.Fatalf("expected rejected item to return to generated queries and clear extraction, got status=%q desc=%q", rejected.Status, rejected.EditorialDescription)
	}
}

type fakeSettingsRepo struct {
	cfg models.SystemSettings
}

func (f *fakeSettingsRepo) EnsureIndexes(context.Context) error { return nil }
func (f *fakeSettingsRepo) GetRuntimeSettings(context.Context) (models.SystemSettings, error) {
	return f.cfg, nil
}
func (f *fakeSettingsRepo) SaveRuntimeSettings(_ context.Context, input models.SystemSettings) (models.SystemSettings, error) {
	norm, err := settings.ValidateAndNormalize(input)
	if err != nil {
		return models.SystemSettings{}, err
	}
	f.cfg = norm
	return norm, nil
}

type fakeAdminAuditRepo struct {
	audit.Repository
	sessions []models.ChatSession
	turns    map[bson.ObjectID][]models.ChatTurn
}

func (f *fakeAdminAuditRepo) ListSessions(_ context.Context, filter string, _, _ int64) ([]models.ChatSession, int64, error) {
	var out []models.ChatSession
	for _, s := range f.sessions {
		switch filter {
		case audit.FilterPositive:
			if s.LastFeedback == models.FeedbackUseful {
				out = append(out, s)
			}
		case audit.FilterNegative:
			if s.LastFeedback == models.FeedbackNotUseful {
				out = append(out, s)
			}
		case audit.FilterNone:
			if s.LastFeedback == "" {
				out = append(out, s)
			}
		case audit.FilterAttention:
			if s.RequiresAttention {
				out = append(out, s)
			}
		case audit.FilterGuardrail:
			if s.HasGuardrailTrigger {
				out = append(out, s)
			}
		default:
			out = append(out, s)
		}
	}
	return out, int64(len(out)), nil
}

func (f *fakeAdminAuditRepo) GetSessionDetail(_ context.Context, sessionID bson.ObjectID) (*audit.SessionDetail, error) {
	for _, s := range f.sessions {
		if s.ID == sessionID {
			return &audit.SessionDetail{Session: s, Turns: f.turns[sessionID]}, nil
		}
	}
	return nil, audit.ErrSessionNotFound
}

type stubDiagRecommender struct{}

func (s *stubDiagRecommender) Recommend(_ context.Context, input rag.RecommendInput) (*rag.RecommendationResult, error) {
	return &rag.RecommendationResult{
		SessionID:       bson.NewObjectID().Hex(),
		TurnID:          bson.NewObjectID().Hex(),
		Answer:          "Recomendação teste",
		Recommendations: []rag.RecommendedSneaker{},
		RAGDiagnostics: &rag.RAGDiagnostics{
			RewrittenQuery:      input.Message,
			SimilarityThreshold: 0.72,
			Chunks: []models.RetrievedChunk{
				{SneakerName: "Nike Pegasus 41", SimilarityScore: 0.89, Excerpt: "Amortecimento ReactX"},
			},
			Latency:             models.TurnLatency{VectorSearchMS: 12, LLMGenerationMS: 120, TotalMS: 140},
		},
	}, nil
}

func TestAdminSettingsAndChatAuditsRBACAndContracts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sRepo := &fakeSettingsRepo{cfg: models.DefaultSystemSettings()}
	sessID1 := bson.NewObjectID()
	sessID2 := bson.NewObjectID()
	aRepo := &fakeAdminAuditRepo{
		sessions: []models.ChatSession{
			{ID: sessID1, UserEmail: "a@test.com", LastFeedback: models.FeedbackNotUseful, RequiresAttention: true, HasGuardrailTrigger: true},
			{ID: sessID2, UserEmail: "b@test.com", LastFeedback: models.FeedbackUseful},
		},
		turns: map[bson.ObjectID][]models.ChatTurn{
			sessID1: {{ID: bson.NewObjectID(), SessionID: sessID1, UserMessage: "Oi", AssistantAnswer: "Olá"}},
		},
	}

	adminH := NewAdminHandler(sRepo, aRepo)
	chatH := NewChatHandler(&stubDiagRecommender{})

	router := api.NewRouter(api.RouterConfig{
		RequireAuth: func(c *gin.Context) {
			role := c.GetHeader("X-Test-Role")
			if role == "" {
				role = models.RoleUser
			}
			c.Set(middleware.ContextUserIDKey, bson.NewObjectID().Hex())
			c.Set(middleware.ContextEmailKey, "tester@test.com")
			c.Set(middleware.ContextRoleKey, role)
			c.Next()
		},
		RequireAdmin: middleware.RequireAdmin(),
		Registrars:   []api.RouteRegistrar{adminH, chatH},
	})

	// 1. Non-admin gets 403 on all /admin endpoints
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/settings"},
		{http.MethodPut, "/api/v1/admin/settings"},
		{http.MethodGet, "/api/v1/admin/chat-audits"},
		{http.MethodGet, "/api/v1/admin/chat-audits/" + sessID1.Hex()},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"similarity_threshold":0.8}`))
		req.Header.Set("X-Test-Role", models.RoleUser)
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for non-admin on %s %s, got %d", tc.method, tc.path, rec.Code)
		}
	}

	// 2. Admin GET & PUT /api/v1/admin/settings
	putRec := httptest.NewRecorder()
	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", strings.NewReader(`{"similarity_threshold":0.82,"commercial_priorities":[{"brand":"Nike","boost_weight":0.2,"active":true}]}`))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("X-Test-Role", models.RoleAdmin)
	router.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT settings, got %d: %s", putRec.Code, putRec.Body.String())
	}
	if sRepo.cfg.SimilarityThreshold != 0.82 || len(sRepo.cfg.CommercialPriorities) != 1 {
		t.Fatalf("expected updated settings persisted, got %+v", sRepo.cfg)
	}

	// 3. Admin GET /api/v1/admin/chat-audits across the 5 filters + detail
	for _, f := range []string{audit.FilterPositive, audit.FilterNegative, audit.FilterNone, audit.FilterAttention, audit.FilterGuardrail} {
		audRec := httptest.NewRecorder()
		audReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/chat-audits?filter="+f, nil)
		audReq.Header.Set("X-Test-Role", models.RoleAdmin)
		router.ServeHTTP(audRec, audReq)
		if audRec.Code != http.StatusOK {
			t.Fatalf("expected 200 on chat-audits filter=%s, got %d", f, audRec.Code)
		}
	}
	detRec := httptest.NewRecorder()
	detReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/chat-audits/"+sessID1.Hex(), nil)
	detReq.Header.Set("X-Test-Role", models.RoleAdmin)
	router.ServeHTTP(detRec, detReq)
	if detRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on chat-audit detail, got %d", detRec.Code)
	}

	// 4. rag_diagnostics visibility: visible for admin, stripped for regular user
	chatBody := `{"message":"Quero um tênis de corrida"}`
	userChatRec := httptest.NewRecorder()
	userChatReq := httptest.NewRequest(http.MethodPost, "/api/v1/chat/recommendations", strings.NewReader(chatBody))
	userChatReq.Header.Set("Content-Type", "application/json")
	userChatReq.Header.Set("X-Test-Role", models.RoleUser)
	router.ServeHTTP(userChatRec, userChatReq)
	var userChatResp struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(userChatRec.Body.Bytes(), &userChatResp)
	if _, hasDiag := userChatResp.Data["rag_diagnostics"]; hasDiag {
		t.Fatalf("expected rag_diagnostics stripped for non-admin user, got %+v", userChatResp.Data["rag_diagnostics"])
	}

	adminChatRec := httptest.NewRecorder()
	adminChatReq := httptest.NewRequest(http.MethodPost, "/api/v1/chat/recommendations", strings.NewReader(chatBody))
	adminChatReq.Header.Set("Content-Type", "application/json")
	adminChatReq.Header.Set("X-Test-Role", models.RoleAdmin)
	router.ServeHTTP(adminChatRec, adminChatReq)
	var adminChatResp struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(adminChatRec.Body.Bytes(), &adminChatResp)
	if adminChatResp.Data["rag_diagnostics"] == nil {
		t.Fatal("expected rag_diagnostics populated for admin user")
	}
}

func TestMetricsEndpointAndChatFeedbackInstrumentation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("METRICS_BASIC_AUTH_USER", "prometheus")
	t.Setenv("METRICS_BASIC_AUTH_PASS", "prom-secret")

	turnID := bson.NewObjectID()
	auditStub := &stubAuditRepo{}
	chatH := NewChatHandler(nil)
	chatH.SetAuditRepository(auditStub)

	router := api.NewRouter(api.RouterConfig{
		MetricsRegistry: metrics.Default(),
		RequireAuth: func(c *gin.Context) {
			c.Set(middleware.ContextUserIDKey, bson.NewObjectID().Hex())
			c.Set(middleware.ContextRoleKey, models.RoleUser)
			c.Next()
		},
		Registrars: []api.RouteRegistrar{chatH},
	})

	// 1. Unauthenticated /metrics -> 401
	unauthRec := httptest.NewRecorder()
	router.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without basic auth, got %d", unauthRec.Code)
	}

	// 2. Trigger feedback endpoint
	fbRec := httptest.NewRecorder()
	fbReq := httptest.NewRequest(http.MethodPost, "/api/v1/chat/turns/"+turnID.Hex()+"/feedback", strings.NewReader(`{"feedback":"useful"}`))
	fbReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(fbRec, fbReq)
	if fbRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on feedback, got %d", fbRec.Code)
	}

	// 3. Authenticated /metrics -> 200 with HTTP + feedback metrics
	authRec := httptest.NewRecorder()
	authReq := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	authReq.SetBasicAuth("prometheus", "prom-secret")
	router.ServeHTTP(authRec, authReq)
	if authRec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid basic auth, got %d", authRec.Code)
	}
	body := authRec.Body.String()
	if !strings.Contains(body, `trainki_http_requests_total{method="POST",route="/api/v1/chat/turns/:turnId/feedback",status_code="200"}`) {
		t.Fatalf("expected HTTP template metric in /metrics output")
	}
	if !strings.Contains(body, `trainki_chat_feedback_total{feedback="POSITIVE"}`) {
		t.Fatalf("expected POSITIVE chat feedback metric in /metrics output")
	}
}

func TestModalitySearchMetricsIncrement(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("METRICS_BASIC_AUTH_USER", "prometheus")
	t.Setenv("METRICS_BASIC_AUTH_PASS", "prom-secret")

	repo := newFakeCatalogRepo()
	h := NewSneakerHandler(repo)
	router := api.NewRouter(api.RouterConfig{
		MetricsRegistry: metrics.Default(),
		Registrars:      []api.RouteRegistrar{h},
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/sneakers?modality=road_running", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on modality list, got %d", rec.Code)
	}

	mRec := httptest.NewRecorder()
	mReq := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	mReq.SetBasicAuth("prometheus", "prom-secret")
	router.ServeHTTP(mRec, mReq)
	if !strings.Contains(mRec.Body.String(), `trainki_modality_searches_total{modality="road_running"}`) {
		t.Fatal("expected trainki_modality_searches_total{modality=\"road_running\"} in /metrics")
	}
}

func TestAdminObservabilityEndpointRBAC(t *testing.T) {
	gin.SetMode(gin.TestMode)
	adminH := NewAdminHandler(nil, nil)

	router := api.NewRouter(api.RouterConfig{
		MetricsRegistry: metrics.Default(),
		RequireAuth: func(c *gin.Context) {
			role := c.GetHeader("X-Test-Role")
			if role == "" {
				role = models.RoleUser
			}
			c.Set(middleware.ContextUserIDKey, bson.NewObjectID().Hex())
			c.Set(middleware.ContextRoleKey, role)
			c.Next()
		},
		RequireAdmin: middleware.RequireAdmin(),
		Registrars:   []api.RouteRegistrar{adminH},
	})

	userRec := httptest.NewRecorder()
	userReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/observability", nil)
	userReq.Header.Set("X-Test-Role", models.RoleUser)
	router.ServeHTTP(userRec, userReq)
	if userRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin on /admin/observability, got %d", userRec.Code)
	}

	adminRec := httptest.NewRecorder()
	adminReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/observability", nil)
	adminReq.Header.Set("X-Test-Role", models.RoleAdmin)
	router.ServeHTTP(adminRec, adminReq)
	if adminRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin on /admin/observability, got %d: %s", adminRec.Code, adminRec.Body.String())
	}
	if !strings.Contains(adminRec.Body.String(), `"finops"`) || !strings.Contains(adminRec.Body.String(), `"alerts"`) {
		t.Fatalf("expected finops and alerts in observability response, got %s", adminRec.Body.String())
	}
}
