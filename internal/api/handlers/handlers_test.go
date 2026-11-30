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
	"sistemaTenis/internal/auth"
	"sistemaTenis/internal/care"
	"sistemaTenis/internal/discovery"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/pipeline"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/rag"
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
		if filter.MinCushioning != nil && (s.Ratings == nil || s.Ratings.Cushioning < *filter.MinCushioning) {
			continue
		}
		out = append(out, *s)
	}
	return out, int64(len(out)), nil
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
