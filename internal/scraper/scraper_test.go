package scraper

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type handlerRoundTripper struct {
	handler http.Handler
}

func (h handlerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}

type fakeShoeRepo struct {
	saved    []*models.Tenis
	failURLs map[string]error
}

func (f *fakeShoeRepo) EnsureIndexes(_ context.Context) error { return nil }
func (f *fakeShoeRepo) UpsertBasic(_ context.Context, shoe *models.Tenis) error {
	if err, ok := f.failURLs[shoe.Url]; ok {
		return err
	}
	f.saved = append(f.saved, shoe)
	return nil
}
func (f *fakeShoeRepo) GetByID(_ context.Context, _ bson.ObjectID) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) FindByURL(_ context.Context, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) FindByIDs(_ context.Context, _ []bson.ObjectID) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) ListFiltered(_ context.Context, _ product.SneakerFilter) ([]models.Tenis, int64, error) {
	return nil, 0, nil
}
func (f *fakeShoeRepo) ListModalitiesWithCount(_ context.Context) ([]product.ModalityCount, error) {
	return nil, nil
}
func (f *fakeShoeRepo) HoldForHumanVerification(_ context.Context, _ bson.ObjectID, _ string) error {
	return nil
}
func (f *fakeShoeRepo) ListHumanVerification(_ context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) ApproveHumanVerification(_ context.Context, _ bson.ObjectID, _ product.HumanVerificationPatch) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) RejectHumanVerification(_ context.Context, _ bson.ObjectID, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) ListKnownURLs(_ context.Context) (map[string]struct{}, error) {
	return nil, nil
}
func (f *fakeShoeRepo) Update(_ context.Context, _ bson.ObjectID, _ *models.Tenis) error {
	return nil
}
func (f *fakeShoeRepo) DeleteByID(_ context.Context, _ bson.ObjectID) error { return nil }
func (f *fakeShoeRepo) ClaimNextForCollection(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) SaveExtractedSpecs(_ context.Context, _ bson.ObjectID, _ *models.ExtractedSpecs) error {
	return nil
}
func (f *fakeShoeRepo) ReleaseCollectionClaim(_ context.Context, _ bson.ObjectID, _ string) error {
	return nil
}
func (f *fakeShoeRepo) RollbackCollection(_ context.Context, _ bson.ObjectID, _ string, _ int, _ ...string) (string, error) {
	return "", nil
}
func (f *fakeShoeRepo) ClaimNextForValidation(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) SaveValidatedRatings(_ context.Context, _ bson.ObjectID, _ *models.Ratings) error {
	return nil
}
func (f *fakeShoeRepo) RollbackValidation(_ context.Context, _ bson.ObjectID, _ string, _ int) (string, error) {
	return "", nil
}
func (f *fakeShoeRepo) ClaimNextForVectorization(_ context.Context, _ time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) SaveVectorizedEmbedding(_ context.Context, _ bson.ObjectID, _ []float32) error {
	return nil
}
func (f *fakeShoeRepo) RollbackVectorization(_ context.Context, _ bson.ObjectID, _ string, _ int) (string, error) {
	return "", nil
}
func (f *fakeShoeRepo) ListPipelineBoard(_ context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) SetPaused(_ context.Context, _ bson.ObjectID, _ bool, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) RollbackToStage(_ context.Context, _ bson.ObjectID, _ string, _ string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeShoeRepo) VectorSearch(_ context.Context, _ []float32, _ product.SneakerFilter, _ int) ([]models.Tenis, error) {
	return nil, nil
}

func TestScraper_ScrapeProduct_NoCallbackLeakageBetweenURLs(t *testing.T) {
	baseURL := "https://test.nike.local"
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/t/pegasus-41-shoe":
			_, _ = fmt.Fprint(w, `<html><body>
				<h1 class="product-title">Nike Pegasus 41</h1>
				<div data-testid="currentPrice-container">R$ 899,90</div>
				<div data-testid="product_subtitle">Men's Running Shoes</div>
			</body></html>`)
		case "/t/lebron-21-shoe":
			_, _ = fmt.Fprint(w, `<html><body>
				<h1 class="product-title">Nike LeBron 21</h1>
				<div data-testid="currentPrice-container">R$ 1.299,90</div>
				<div data-testid="product_subtitle">Basketball Shoes</div>
			</body></html>`)
		case "/t/missing-name-shoe":
			_, _ = fmt.Fprint(w, `<html><body>
				<div data-testid="currentPrice-container">R$ 500,00</div>
			</body></html>`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	sc, err := NewScraper(Config{
		AllowedDomains: []string{"test.nike.local"},
		HTTPTransport:  handlerRoundTripper{handler: mux},
	})
	if err != nil {
		t.Fatalf("NewScraper failed: %v", err)
	}

	s1, err := sc.ScrapeProduct(context.Background(), baseURL+"/t/pegasus-41-shoe")
	if err != nil {
		t.Fatalf("ScrapeProduct 1 failed: %v", err)
	}
	if s1.Name != "Nike Pegasus 41" || s1.Category != "Running" || s1.Price != "R$ 899,90" || s1.Status != models.StatusPending {
		t.Fatalf("unexpected shoe 1: %+v", s1)
	}

	s2, err := sc.ScrapeProduct(context.Background(), baseURL+"/t/lebron-21-shoe")
	if err != nil {
		t.Fatalf("ScrapeProduct 2 failed: %v", err)
	}
	if s2.Name != "Nike LeBron 21" || s2.Category != "Basketball" || s2.Price != "R$ 1.299,90" || s2.Status != models.StatusPending {
		t.Fatalf("unexpected shoe 2 (possible callback leakage): %+v", s2)
	}

	if _, err := sc.ScrapeProduct(context.Background(), baseURL+"/t/missing-name-shoe"); err == nil {
		t.Fatal("expected error when product name is missing")
	}
}

func TestScraper_ScrapeAndSave_IsolatesFailures(t *testing.T) {
	baseURL := "https://test.nike.local"
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/t/ok-shoe":
			_, _ = fmt.Fprint(w, `<html><body>
				<h1 class="product-title">Nike Vomero 17</h1>
				<div data-testid="currentPrice-container">R$ 999,90</div>
				<div data-testid="product_subtitle">Running</div>
			</body></html>`)
		case "/t/missing-name-shoe":
			_, _ = fmt.Fprint(w, `<html><body><div>sem titulo</div></body></html>`)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	sc, err := NewScraper(Config{
		AllowedDomains: []string{"test.nike.local"},
		HTTPTransport:  handlerRoundTripper{handler: mux},
	})
	if err != nil {
		t.Fatalf("NewScraper failed: %v", err)
	}

	repo := &fakeShoeRepo{}
	urls := []string{
		baseURL + "/t/error-500-shoe",
		baseURL + "/t/missing-name-shoe",
		baseURL + "/t/ok-shoe",
	}

	res, err := sc.ScrapeAndSave(context.Background(), urls, repo)
	if err != nil {
		t.Fatalf("ScrapeAndSave should isolate per-URL failures, got %v", err)
	}
	if res.Total != 3 || res.Saved != 1 || res.Failed != 2 {
		t.Fatalf("unexpected ScrapeResult: %+v", res)
	}
	if len(repo.saved) != 1 || repo.saved[0].Name != "Nike Vomero 17" {
		t.Fatalf("expected 1 valid saved shoe, got %+v", repo.saved)
	}
}
