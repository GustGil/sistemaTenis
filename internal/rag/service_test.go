package rag

import (
	"context"
	"errors"
	"sistemaTenis/internal/audit"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeRAGShoeRepo struct {
	candidates    []models.Tenis
	boardFallback []models.Tenis
	err           error
	lastFilter    product.SneakerFilter
	lastLimit     int
	vectorCalls   atomic.Int64
	mutationCalls atomic.Int64
}

func (f *fakeRAGShoeRepo) EnsureIndexes(context.Context) error { return nil }
func (f *fakeRAGShoeRepo) UpsertBasic(context.Context, *models.Tenis) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) GetByID(context.Context, bson.ObjectID) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) FindByURL(context.Context, string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) FindByIDs(context.Context, []bson.ObjectID) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) ListFiltered(context.Context, product.SneakerFilter) ([]models.Tenis, int64, error) {
	return nil, 0, nil
}
func (f *fakeRAGShoeRepo) ListModalitiesWithCount(context.Context) ([]product.ModalityCount, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) HoldForHumanVerification(context.Context, bson.ObjectID, string) error {
	return nil
}
func (f *fakeRAGShoeRepo) ListHumanVerification(context.Context) ([]models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) ApproveHumanVerification(context.Context, bson.ObjectID, product.HumanVerificationPatch) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) RejectHumanVerification(context.Context, bson.ObjectID, string) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) ListKnownURLs(context.Context) (map[string]struct{}, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) Update(context.Context, bson.ObjectID, *models.Tenis) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) DeleteByID(context.Context, bson.ObjectID) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) ClaimNextForCollection(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) SaveExtractedSpecs(context.Context, bson.ObjectID, *models.ExtractedSpecs) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) ReleaseCollectionClaim(context.Context, bson.ObjectID, string) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) RollbackCollection(context.Context, bson.ObjectID, string, int, ...string) (string, error) {
	f.mutationCalls.Add(1)
	return "", nil
}
func (f *fakeRAGShoeRepo) ClaimNextForValidation(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) SaveValidatedRatings(context.Context, bson.ObjectID, *models.Ratings) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) RollbackValidation(context.Context, bson.ObjectID, string, int) (string, error) {
	f.mutationCalls.Add(1)
	return "", nil
}
func (f *fakeRAGShoeRepo) ClaimNextForVectorization(context.Context, time.Duration) (*models.Tenis, error) {
	return nil, nil
}
func (f *fakeRAGShoeRepo) SaveVectorizedEmbedding(context.Context, bson.ObjectID, []float32) error {
	f.mutationCalls.Add(1)
	return nil
}
func (f *fakeRAGShoeRepo) RollbackVectorization(context.Context, bson.ObjectID, string, int) (string, error) {
	f.mutationCalls.Add(1)
	return "", nil
}
func (f *fakeRAGShoeRepo) ListPipelineBoard(context.Context) ([]models.Tenis, error) {
	return f.boardFallback, nil
}
func (f *fakeRAGShoeRepo) SetPaused(context.Context, bson.ObjectID, bool, string) (*models.Tenis, error) {
	f.mutationCalls.Add(1)
	return nil, nil
}
func (f *fakeRAGShoeRepo) RollbackToStage(context.Context, bson.ObjectID, string, string) (*models.Tenis, error) {
	f.mutationCalls.Add(1)
	return nil, nil
}
func (f *fakeRAGShoeRepo) VectorSearch(_ context.Context, _ []float32, filter product.SneakerFilter, limit int) ([]models.Tenis, error) {
	f.vectorCalls.Add(1)
	f.lastFilter = filter
	f.lastLimit = limit
	if f.err != nil {
		return nil, f.err
	}
	return f.candidates, nil
}

type fakeRAGGlossaryRepo struct {
	entries []models.TechnologyGlossaryEntry
	err     error
}

func (f *fakeRAGGlossaryRepo) EnsureIndexes(context.Context) error { return nil }
func (f *fakeRAGGlossaryRepo) GetByKey(context.Context, string) (*models.TechnologyGlossaryEntry, error) {
	return nil, nil
}
func (f *fakeRAGGlossaryRepo) UpsertEntry(context.Context, *models.TechnologyGlossaryEntry) error {
	return nil
}
func (f *fakeRAGGlossaryRepo) ListAll(context.Context) ([]models.TechnologyGlossaryEntry, error) {
	return nil, nil
}
func (f *fakeRAGGlossaryRepo) VectorSearch(context.Context, []float32, int, string) ([]models.TechnologyGlossaryEntry, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.entries, nil
}

type fakeEmbedder struct {
	vec   []float32
	err   error
	calls atomic.Int64
}

func (f *fakeEmbedder) EmbedText(context.Context, string) ([]float32, error) {
	f.calls.Add(1)
	if f.err != nil {
		return nil, f.err
	}
	if f.vec != nil {
		return f.vec, nil
	}
	v := make([]float32, models.EmbeddingDimensions)
	for i := range v {
		v[i] = 0.02
	}
	return v, nil
}

type fakeRecommender struct {
	synthesis *models.RecommendationSynthesis
	err       error
	calls     atomic.Int64
}

func (f *fakeRecommender) RecommendSneakers(context.Context, string, []models.Tenis, []models.TechnologyGlossaryEntry) (*models.RecommendationSynthesis, error) {
	f.calls.Add(1)
	if f.err != nil {
		return nil, f.err
	}
	return f.synthesis, nil
}

func TestRecommendInput_Validate(t *testing.T) {
	minP := int64(50000)
	maxP := int64(30000)

	cases := []struct {
		name    string
		in      RecommendInput
		wantErr bool
	}{
		{name: "empty message", in: RecommendInput{Message: "   "}, wantErr: true},
		{name: "too short message", in: RecommendInput{Message: "oi"}, wantErr: true},
		{name: "inverted price range", in: RecommendInput{Message: "tênis macio", MinPriceCents: &minP, MaxPriceCents: &maxP}, wantErr: true},
		{name: "top_k above max", in: RecommendInput{Message: "tênis macio", TopK: 25}, wantErr: true},
		{name: "valid defaults top_k", in: RecommendInput{Message: "quero tênis leve para corrida"}, wantErr: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.in.Validate()
			if tc.wantErr && !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected valid input, got %v", err)
			}
		})
	}
}

func TestService_Recommend_SuccessAntiHallucinationAndIdempotent(t *testing.T) {
	id1 := bson.NewObjectID()
	id2 := bson.NewObjectID()
	hallucinatedID := bson.NewObjectID()

	shoeRepo := &fakeRAGShoeRepo{
		candidates: []models.Tenis{
			{ID: id1, Name: "Nike Pegasus 41", Brand: "Nike", Category: "Corrida", PriceCents: 89900, Status: models.StatusVectorized},
			{ID: id2, Name: "Asics Novablast 4", Brand: "Asics", Category: "Corrida", PriceCents: 99900, Status: models.StatusVectorized},
		},
	}
	glossaryRepo := &fakeRAGGlossaryRepo{
		entries: []models.TechnologyGlossaryEntry{
			{Key: "cushioning-pebax", Name: "Pebax", Domain: "cushioning", Description: "Retorno de energia"},
		},
	}
	embedder := &fakeEmbedder{}
	recommender := &fakeRecommender{
		synthesis: &models.RecommendationSynthesis{
			Answer: "Recomendo o Nike Pegasus 41 pela combinação de maciez e aderência.",
			Recommendations: []models.RecommendationItem{
				{SneakerID: id1.Hex(), Justification: "Ótimo equilíbrio para corrida diária."},
				{SneakerID: hallucinatedID.Hex(), Justification: "ID inventado que deve ser descartado."},
				{SneakerID: id1.Hex(), Justification: "Duplicado que deve ser deduplicado."},
			},
		},
	}

	svc, err := NewService(shoeRepo, glossaryRepo, embedder, recommender)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	minP := int64(40000)
	maxP := int64(120000)
	input := RecommendInput{
		Message:       "quero um tênis leve e macio para corrida longa",
		Category:      "Corrida",
		Brand:         "Nike",
		MinPriceCents: &minP,
		MaxPriceCents: &maxP,
		TopK:          3,
	}

	res1, err := svc.Recommend(context.Background(), input)
	if err != nil {
		t.Fatalf("Recommend failed: %v", err)
	}
	res2, err := svc.Recommend(context.Background(), input)
	if err != nil {
		t.Fatalf("second Recommend failed: %v", err)
	}

	if res1.Answer != res2.Answer || len(res1.Recommendations) != 1 {
		t.Fatalf("expected deterministic 1 valid recommendation, got %+v", res1)
	}
	if recommender.calls.Load() != 1 {
		t.Fatalf("expected idempotent cache to avoid duplicate LLM calls (want 1, got %d)", recommender.calls.Load())
	}
	if res1.Recommendations[0].Sneaker.ID != id1 {
		t.Fatalf("expected hydrated sneaker %s, got %s", id1.Hex(), res1.Recommendations[0].Sneaker.ID.Hex())
	}
	if shoeRepo.lastFilter.Category != "Corrida" || shoeRepo.lastFilter.Brand != "Nike" || shoeRepo.lastLimit != 3 {
		t.Fatalf("expected pre-filters forwarded to VectorSearch, got %+v limit=%d", shoeRepo.lastFilter, shoeRepo.lastLimit)
	}
	if shoeRepo.mutationCalls.Load() != 0 {
		t.Fatalf("expected 0 catalog mutations, got %d", shoeRepo.mutationCalls.Load())
	}
}

func TestService_Recommend_ZeroCandidatesSkipsLLMAndResilientGlossary(t *testing.T) {
	shoeRepo := &fakeRAGShoeRepo{candidates: nil}
	glossaryRepo := &fakeRAGGlossaryRepo{err: errors.New("glossary indisponível")}
	embedder := &fakeEmbedder{}
	recommender := &fakeRecommender{}

	svc, _ := NewService(shoeRepo, glossaryRepo, embedder, recommender)
	res, err := svc.Recommend(context.Background(), RecommendInput{Message: "tênis de trilha impermeável"})
	if err != nil {
		t.Fatalf("expected graceful empty result, got %v", err)
	}
	if len(res.Recommendations) != 0 || recommender.calls.Load() != 0 {
		t.Fatalf("expected 0 recommendations and 0 LLM calls, got recs=%d llmCalls=%d",
			len(res.Recommendations), recommender.calls.Load())
	}

	// Erro de embedding / vetor inválido deve falhar sem chamar VectorSearch
	embedder.vec = []float32{0.1, 0.2}
	if _, err := svc.Recommend(context.Background(), RecommendInput{Message: "tênis de corrida"}); err == nil {
		t.Fatal("expected error for invalid 768d query vector")
	}
	if shoeRepo.vectorCalls.Load() != 1 {
		t.Fatalf("expected VectorSearch not to be called for invalid vector, got %d", shoeRepo.vectorCalls.Load())
	}
}

func TestService_Recommend_NormalizesIDsAndFallbacksWhenLLMOmittedRecs(t *testing.T) {
	id1 := bson.NewObjectID()
	id2 := bson.NewObjectID()

	shoeRepo := &fakeRAGShoeRepo{
		candidates: []models.Tenis{
			{
				ID:       id1,
				Name:     "Nike Pegasus 41",
				Brand:    "Nike",
				Category: "Corrida",
				Status:   models.StatusVectorized,
				Ratings:  &models.Ratings{Cushioning: 88, Grip: 82, Comfort: 86, Weight: 78, Durability: 85},
			},
			{
				ID:       id2,
				Name:     "Asics Novablast 4",
				Brand:    "Asics",
				Category: "Corrida",
				Status:   models.StatusVectorized,
			},
		},
	}
	glossaryRepo := &fakeRAGGlossaryRepo{}
	embedder := &fakeEmbedder{}

	t.Run("normalizes wrapped uppercase ObjectID", func(t *testing.T) {
		recommender := &fakeRecommender{
			synthesis: &models.RecommendationSynthesis{
				Answer: "Nike Pegasus 41 recomendado.",
				Recommendations: []models.RecommendationItem{
					{SneakerID: `ObjectID("` + strings.ToUpper(id1.Hex()) + `")`, Justification: "Ótimo amortecimento."},
				},
			},
		}
		svc, err := NewService(shoeRepo, glossaryRepo, embedder, recommender)
		if err != nil {
			t.Fatalf("NewService failed: %v", err)
		}
		ctx := WithIdempotencyKey(context.Background(), "key-wrapped-id")
		res, err := svc.Recommend(ctx, RecommendInput{Message: "tênis macio para asfalto"})
		if err != nil {
			t.Fatalf("Recommend failed: %v", err)
		}
		if len(res.Recommendations) != 1 || res.Recommendations[0].Sneaker.ID != id1 {
			t.Fatalf("expected normalized ObjectID match, got %+v", res.Recommendations)
		}
	})

	t.Run("falls back to vector candidates when LLM returns empty recommendations", func(t *testing.T) {
		recommender := &fakeRecommender{
			synthesis: &models.RecommendationSynthesis{
				Answer:          "Análise geral dos modelos disponíveis.",
				Recommendations: []models.RecommendationItem{},
			},
		}
		svc, err := NewService(shoeRepo, glossaryRepo, embedder, recommender)
		if err != nil {
			t.Fatalf("NewService failed: %v", err)
		}
		ctx := WithIdempotencyKey(context.Background(), "key-fallback")
		res1, err := svc.Recommend(ctx, RecommendInput{Message: "tênis de corrida diário", TopK: 2})
		if err != nil {
			t.Fatalf("Recommend failed: %v", err)
		}
		res2, err := svc.Recommend(ctx, RecommendInput{Message: "tênis de corrida diário", TopK: 2})
		if err != nil {
			t.Fatalf("idempotent retry failed: %v", err)
		}
		if len(res1.Recommendations) != 2 {
			t.Fatalf("expected 2 fallback recommendations, got %d", len(res1.Recommendations))
		}
		if res1.Recommendations[0].Sneaker.ID != id1 || res1.Recommendations[1].Sneaker.ID != id2 {
			t.Fatalf("unexpected fallback order: %+v", res1.Recommendations)
		}
		if recommender.calls.Load() != 1 || len(res2.Recommendations) != 2 {
			t.Fatalf("expected 1 LLM call across idempotent retries, got %d", recommender.calls.Load())
		}
	})

	t.Run("falls back to pipeline board when vector search returns empty", func(t *testing.T) {
		fallbackID := bson.NewObjectID()
		boardRepo := &fakeRAGShoeRepo{
			candidates: nil,
			boardFallback: []models.Tenis{
				{
					ID:       fallbackID,
					Name:     "Asics Novablast 5",
					Brand:    "Asics",
					Category: "Running",
					Status:   models.StatusDataFullyCollected,
				},
			},
		}
		recommender := &fakeRecommender{
			synthesis: &models.RecommendationSynthesis{
				Answer: "Asics Novablast 5 é excelente para rodagem longa e macia no asfalto.",
				Recommendations: []models.RecommendationItem{
					{SneakerID: fallbackID.Hex(), Justification: "Espuma macia e responsiva."},
				},
			},
		}
		svc, err := NewService(boardRepo, glossaryRepo, embedder, recommender)
		if err != nil {
			t.Fatalf("NewService failed: %v", err)
		}
		res, err := svc.Recommend(context.Background(), RecommendInput{
			Message: "Quero um tênis leve e macio para corrida longa no asfalto",
			TopK:    5,
		})
		if err != nil {
			t.Fatalf("Recommend failed: %v", err)
		}
		if len(res.Recommendations) != 1 || res.Recommendations[0].Sneaker.ID != fallbackID {
			t.Fatalf("expected fallback recommendation, got %+v", res.Recommendations)
		}
	})

	t.Run("falls back deterministically when LLM synthesis returns 503", func(t *testing.T) {
		recommender := &fakeRecommender{
			err: errors.New("Error 503, Status: UNAVAILABLE"),
		}
		svc, err := NewService(shoeRepo, glossaryRepo, embedder, recommender)
		if err != nil {
			t.Fatalf("NewService failed: %v", err)
		}
		res, err := svc.Recommend(context.Background(), RecommendInput{
			Message: "Quero um tênis macio",
			TopK:    2,
		})
		if err != nil {
			t.Fatalf("expected fallback without error, got %v", err)
		}
		if len(res.Recommendations) != 2 {
			t.Fatalf("expected 2 fallback recommendations, got %d", len(res.Recommendations))
		}
	})
}

type fakeSettingsRepo struct {
	cfg models.SystemSettings
}

func (f *fakeSettingsRepo) EnsureIndexes(context.Context) error { return nil }
func (f *fakeSettingsRepo) GetRuntimeSettings(context.Context) (models.SystemSettings, error) {
	return f.cfg, nil
}
func (f *fakeSettingsRepo) SaveRuntimeSettings(_ context.Context, in models.SystemSettings) (models.SystemSettings, error) {
	f.cfg = in
	return in, nil
}

type fakeQueryRewriter struct {
	res *llm.QueryRewriteResult
}

func (f *fakeQueryRewriter) RewriteAndExtractQuery(context.Context, string, []string, bool) (*llm.QueryRewriteResult, error) {
	return f.res, nil
}

func TestService_QualificationDynamicCardinalityAndCommercialTieBreak(t *testing.T) {
	id1 := bson.NewObjectID()
	id2 := bson.NewObjectID()
	id3 := bson.NewObjectID()

	shoeRepo := &fakeRAGShoeRepo{
		candidates: []models.Tenis{
			{ID: id1, Name: "Nike Alpha", Brand: "Nike", Modalities: []string{models.ModalityRoadRunning}, Status: models.StatusVectorized},
			{ID: id2, Name: "Asics Beta", Brand: "Asics", Modalities: []string{models.ModalityRoadRunning}, Status: models.StatusVectorized},
			{ID: id3, Name: "Hoka Gamma", Brand: "Hoka", Modalities: []string{models.ModalityRoadRunning}, Status: models.StatusVectorized},
		},
	}
	glossaryRepo := &fakeRAGGlossaryRepo{}
	embedder := &fakeEmbedder{vec: make([]float32, models.EmbeddingDimensions)}

	t.Run("triggers qualification on vague request when enabled", func(t *testing.T) {
		svc, _ := NewService(shoeRepo, glossaryRepo, embedder, &fakeRecommender{})
		svc.SetQueryRewriter(&fakeQueryRewriter{
			res: &llm.QueryRewriteResult{
				RewrittenQuery:         "tenis esportivo",
				NeedsQualification:     true,
				QualificationQuestions: []string{"Qual modalidade?", "Qual orçamento?"},
			},
		})
		res, err := svc.Recommend(context.Background(), RecommendInput{Message: "quero um tenis", TopK: 5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.IsQualification || len(res.QualificationQuestions) != 2 {
			t.Fatalf("expected 2 qualification questions, got %+v", res)
		}
	})

	t.Run("high adherence >= 90% returns exactly 1 sneaker and commercial tie-break preserves technical %", func(t *testing.T) {
		recommender := &fakeRecommender{
			synthesis: &models.RecommendationSynthesis{
				Answer: "Excelente opção.",
				Recommendations: []models.RecommendationItem{
					{SneakerID: id1.Hex(), Justification: "Match 1"},
					{SneakerID: id2.Hex(), Justification: "Match 2"},
				},
			},
		}
		svc, _ := NewService(shoeRepo, glossaryRepo, embedder, recommender)
		svc.SetSettingsRepository(&fakeSettingsRepo{
			cfg: models.SystemSettings{
				SimilarityThreshold: 0.70,
				CommercialPriorities: []models.BrandPriorityRule{
					{Brand: "Asics", BoostWeight: 0.15, Active: true},
				},
			},
		})
		res, err := svc.Recommend(context.Background(), RecommendInput{
			Message:           "Asics Beta road running corrida de rua",
			Modality:          models.ModalityRoadRunning,
			SkipQualification: true,
			TopK:              5,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Recommendations) != 1 {
			t.Fatalf("expected dynamic cardinality 1 for >=90%% adherence, got %d", len(res.Recommendations))
		}
		if res.Recommendations[0].Sneaker.ID != id2 {
			t.Fatalf("expected Asics Beta promoted first by tie-break/match, got %s", res.Recommendations[0].Sneaker.Name)
		}
		if res.Recommendations[0].AdherencePct < 90 {
			t.Fatalf("expected adherence >= 90, got %d", res.Recommendations[0].AdherencePct)
		}
	})

	t.Run("guardrail triggers when threshold exceeds all candidates", func(t *testing.T) {
		svc, _ := NewService(shoeRepo, glossaryRepo, embedder, &fakeRecommender{})
		svc.SetSettingsRepository(&fakeSettingsRepo{
			cfg: models.SystemSettings{SimilarityThreshold: 0.99},
		})
		res, err := svc.Recommend(context.Background(), RecommendInput{
			Message:           "corrida de rua leve",
			SkipQualification: true,
			TopK:              5,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Recommendations) != 0 {
			t.Fatalf("expected 0 recommendations under 0.99 guardrail, got %d", len(res.Recommendations))
		}
	})

	_ = audit.FilterAll
}
