package collector

import (
	"context"
	"errors"
	"fmt"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/queryStorage"
	"sistemaTenis/internal/search"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const StageAgenticCollector = "agentic_collector"

// ErrQuotaPaused indica que o lote do Collector foi pausado preventivamente por erro de cota/rate-limit (429).
var ErrQuotaPaused = errors.New("lote do collector pausado por limite de cota/rate-limit (429)")

// RunResult resume os totais processados pelo worker pool do Collector.
type RunResult struct {
	Claimed   int64
	Succeeded int64
	Failed    int64
}

// Config define os parâmetros operacionais e de escalabilidade do Collector (Etapa 3).
type Config struct {
	WorkerCount        int
	FetchConcurrency   int
	MaxResultsPerQuery int
	MaxSourcesPerShoe  int
	MaxRetries         int
	LeaseTTL           time.Duration
}

// Service orquestra busca web, limpeza HTML, extração estruturada, avaliação agêntica e rollback.
type Service struct {
	shoeRepo  product.ShoeRepository
	queryRepo queryStorage.QueryRepository
	searcher  search.SearchProvider
	llm       llm.CollectorLLM
	fetcher   *PageFetcher
	emitter   queryGenerator.EventEmitter
	cfg       Config
}

// NewService cria uma instância configurada do Collector da Etapa 3.
func NewService(
	shoeRepo product.ShoeRepository,
	queryRepo queryStorage.QueryRepository,
	searcher search.SearchProvider,
	collectorLLM llm.CollectorLLM,
	fetcher *PageFetcher,
	emitter queryGenerator.EventEmitter,
	cfg Config,
) (*Service, error) {
	if shoeRepo == nil || queryRepo == nil || searcher == nil || collectorLLM == nil || fetcher == nil {
		return nil, fmt.Errorf("dependências obrigatórias do Collector não configuradas")
	}
	if emitter == nil {
		emitter = queryGenerator.LogEventEmitter{}
	}
	if cfg.WorkerCount <= 0 {
		cfg.WorkerCount = 2
	}
	if cfg.FetchConcurrency <= 0 {
		cfg.FetchConcurrency = 4
	}
	if cfg.MaxResultsPerQuery <= 0 {
		cfg.MaxResultsPerQuery = 3
	}
	if cfg.MaxSourcesPerShoe <= 0 {
		cfg.MaxSourcesPerShoe = 6
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}
	if cfg.LeaseTTL <= 0 {
		cfg.LeaseTTL = 10 * time.Minute
	}

	return &Service{
		shoeRepo:  shoeRepo,
		queryRepo: queryRepo,
		searcher:  searcher,
		llm:       collectorLLM,
		fetcher:   fetcher,
		emitter:   emitter,
		cfg:       cfg,
	}, nil
}

// Run executa um worker pool concorrente reivindicando tênis em "generated queries" até esgotar a fila,
// pausar por limite de cota (429) ou receber cancelamento via context.Context.
func (s *Service) Run(ctx context.Context) (RunResult, error) {
	if s == nil {
		return RunResult{}, fmt.Errorf("CollectorService não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	batchCtx, cancelBatch := context.WithCancel(ctx)
	defer cancelBatch()

	var claimedCount, succeededCount, failedCount atomic.Int64
	var quotaPaused atomic.Bool
	var wg sync.WaitGroup

	for i := 0; i < s.cfg.WorkerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			consecutiveClaimErrs := 0
			for {
				if batchCtx.Err() != nil || quotaPaused.Load() {
					return
				}

				sneaker, err := s.shoeRepo.ClaimNextForCollection(batchCtx, s.cfg.LeaseTTL)
				if err != nil {
					if batchCtx.Err() != nil {
						return
					}
					consecutiveClaimErrs++
					if consecutiveClaimErrs >= 3 {
						failedCount.Add(1)
						return
					}
					select {
					case <-time.After(20 * time.Millisecond):
						continue
					case <-batchCtx.Done():
						return
					}
				}
				consecutiveClaimErrs = 0
				if sneaker == nil {
					return
				}

				claimedCount.Add(1)
				if err := s.ProcessSneaker(batchCtx, *sneaker); err != nil {
					if errors.Is(err, ErrQuotaPaused) {
						quotaPaused.Store(true)
						cancelBatch()
						return
					}
					failedCount.Add(1)
					continue
				}
				succeededCount.Add(1)
			}
		}()
	}

	wg.Wait()
	return RunResult{
		Claimed:   claimedCount.Load(),
		Succeeded: succeededCount.Load(),
		Failed:    failedCount.Load(),
	}, ctx.Err()
}

// ProcessSneaker executa o ciclo completo da Etapa 3 para um tênis já reivindicado em "collecting".
func (s *Service) ProcessSneaker(ctx context.Context, sneaker models.Tenis) error {
	if ctx.Err() != nil {
		return s.releaseTransientClaim(ctx, sneaker.ID, ctx.Err())
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageAgenticCollector,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusCollecting,
		Progress:  30,
		Message:   "Buscando fontes na web...",
	})

	queries, err := s.queryRepo.FindBySneakerID(ctx, sneaker.ID, true)
	if err != nil {
		if isTransientInfraError(err) || ctx.Err() != nil {
			return s.releaseTransientClaim(ctx, sneaker.ID, err)
		}
		return s.triggerRollback(ctx, sneaker.ID, nil, fmt.Sprintf("erro ao carregar queries: %v", err))
	}
	if len(queries) == 0 {
		return s.triggerRollback(ctx, sneaker.ID, nil, "nenhuma query pendente vinculada ao tênis")
	}

	queryIDs := make([]bson.ObjectID, 0, len(queries))
	allSearchResults := make([]search.SearchResult, 0, len(queries)*s.cfg.MaxResultsPerQuery)
	var lastSearchErr error

	for _, q := range queries {
		if ctx.Err() != nil {
			return s.releaseTransientClaim(ctx, sneaker.ID, ctx.Err())
		}
		queryIDs = append(queryIDs, q.ID)
		results, err := s.searcher.Search(ctx, q.Query, s.cfg.MaxResultsPerQuery)
		if err != nil {
			if isQuotaOrRateLimitError(err) || ctx.Err() != nil {
				return s.releaseTransientClaim(ctx, sneaker.ID, err)
			}
			lastSearchErr = err
			continue
		}
		allSearchResults = append(allSearchResults, results...)
	}

	uniqueURLs := FilterAndRankURLs(allSearchResults, sneaker, s.cfg.MaxSourcesPerShoe)
	if len(uniqueURLs) == 0 {
		if lastSearchErr != nil && isTransientInfraError(lastSearchErr) {
			return s.releaseTransientClaim(ctx, sneaker.ID, lastSearchErr)
		}
		reason := "nenhuma URL válida ou inédita retornada pelo provedor de busca"
		if lastSearchErr != nil {
			reason = fmt.Sprintf("%s (último erro: %v)", reason, lastSearchErr)
		}
		return s.triggerRollback(ctx, sneaker.ID, queryIDs, reason)
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageAgenticCollector,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusCollecting,
		Progress:  40,
		Message:   "Baixando e limpando páginas...",
	})
	fetchedPages := s.fetchPagesBounded(ctx, uniqueURLs)
	if ctx.Err() != nil {
		return s.releaseTransientClaim(ctx, sneaker.ID, ctx.Err())
	}
	if len(fetchedPages) == 0 {
		return s.triggerRollback(ctx, sneaker.ID, queryIDs, "todas as fontes falharam no download ou retornaram texto vazio", uniqueURLs...)
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageAgenticCollector,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusCollecting,
		Progress:  50,
		Message:   "Extraindo e avaliando especificações via Gemini...",
	})
	sourceInputs := make([]llm.FetchedSourceInput, 0, len(fetchedPages))
	fallbackImageURL := ""
	for _, p := range fetchedPages {
		sourceInputs = append(sourceInputs, llm.FetchedSourceInput{
			URL:       p.URL,
			Title:     p.Title,
			CleanText: p.CleanText,
		})
		if fallbackImageURL == "" && p.ImageURL != "" {
			fallbackImageURL = p.ImageURL
		}
	}

	unifiedRes, err := s.llm.ExtractAndEvaluateSpecs(ctx, sneaker, sourceInputs)
	if err != nil {
		if isTransientInfraError(err) || ctx.Err() != nil {
			return s.releaseTransientClaim(ctx, sneaker.ID, err)
		}
		return s.triggerRollback(ctx, sneaker.ID, queryIDs, fmt.Sprintf("falha na extração e autoavaliação unificada: %v", err), uniqueURLs...)
	}
	if !unifiedRes.Evaluation.Approved {
		reason := strings.TrimSpace(unifiedRes.Evaluation.Reason)
		lowerReason := strings.ToLower(reason)
		isConflict := strings.Contains(lowerReason, "conflit") || strings.Contains(lowerReason, "contradit")
		if isConflict {
			if holdErr := s.shoeRepo.HoldForHumanVerification(ctx, sneaker.ID, fmt.Sprintf("conflito entre fontes na coleta: %s", reason)); holdErr != nil {
				return holdErr
			}
			metrics.Default().IncScraperItem("HUMAN_VERIFICATION", sneaker.Url)
			_ = s.queryRepo.MarkQueriesExecuted(ctx, sneaker.ID, queryIDs)
			s.emitter.Emit(queryGenerator.PipelineEvent{
				Stage:     StageAgenticCollector,
				SneakerID: sneaker.ID.Hex(),
				Status:    models.StatusHumanVerification,
				Message:   reason,
			})
			return nil
		}
		return s.triggerRollback(ctx, sneaker.ID, queryIDs, fmt.Sprintf("reprovado pelo avaliador: %s", reason), uniqueURLs...)
	}

	imageToSave := ""
	if sneaker.ImageURL == "" && fallbackImageURL != "" {
		imageToSave = fallbackImageURL
	}

	specs := &models.ExtractedSpecs{
		Dimensions:           unifiedRes.Dimensions,
		TechnicalSpecs:       unifiedRes.TechnicalSpecs,
		SourceSnippets:       unifiedRes.SourceSnippets,
		ImageURL:             imageToSave,
		EditorialDescription: unifiedRes.EditorialDescription,
		IdealFor:             unifiedRes.IdealFor,
		Modalities:           models.NormalizeModalities(unifiedRes.Modalities),
		Athletes:             unifiedRes.Athletes,
	}

	if err := s.shoeRepo.SaveExtractedSpecs(ctx, sneaker.ID, specs); err != nil {
		return err
	}
	if err := s.queryRepo.MarkQueriesExecuted(ctx, sneaker.ID, queryIDs); err != nil {
		return err
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageAgenticCollector,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusDataExtracted,
		Count:     len(fetchedPages),
		Progress:  60,
		Message:   "Especificações extraídas",
	})

	return nil
}

func (s *Service) releaseTransientClaim(ctx context.Context, sneakerID bson.ObjectID, cause error) error {
	reason := "falha transiente de infraestrutura"
	if cause != nil {
		reason = cause.Error()
	}

	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = s.shoeRepo.ReleaseCollectionClaim(cleanupCtx, sneakerID, reason)

	if isQuotaOrRateLimitError(cause) {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageAgenticCollector,
			SneakerID: sneakerID.Hex(),
			Status:    "collector_quota_paused",
			Error:     reason,
			Message:   "Limite de cota/rate-limit (429) detectado: tênis devolvido para generated queries sem perder tentativas e lote pausado.",
		})
		return fmt.Errorf("%w: %v", ErrQuotaPaused, cause)
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageAgenticCollector,
		SneakerID: sneakerID.Hex(),
		Status:    "collector_transient_released",
		Error:     reason,
		Message:   "Tênis devolvido para generated queries após falha transiente sem incrementar tentativas.",
	})
	return cause
}

func isQuotaOrRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "429") ||
		strings.Contains(lower, "resource_exhausted") ||
		strings.Contains(lower, "quota") ||
		strings.Contains(lower, "rate limit") ||
		strings.Contains(lower, "too many requests")
}

func isTransientInfraError(err error) bool {
	if err == nil {
		return false
	}
	if isQuotaOrRateLimitError(err) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	lower := strings.ToLower(err.Error())
	for _, token := range []string{
		"status 500", "status 502", "status 503", "status 504",
		"503 service unavailable", "502 bad gateway", "504 gateway timeout",
		"connection reset", "connection refused", "timeout", "temporary failure",
		"context canceled", "context deadline exceeded",
	} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func (s *Service) triggerRollback(ctx context.Context, sneakerID bson.ObjectID, _ []bson.ObjectID, reason string, triedURLs ...string) error {
	nextStatus, err := s.shoeRepo.RollbackCollection(ctx, sneakerID, reason, s.cfg.MaxRetries, triedURLs...)
	if err != nil {
		return err
	}
	if nextStatus == models.StatusCollectionFailed {
		_ = s.queryRepo.ArchiveActiveBySneaker(ctx, sneakerID)
		metrics.Default().IncScraperItem("REJECTED", "")
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageAgenticCollector,
		SneakerID: sneakerID.Hex(),
		Status:    "rollback:" + nextStatus,
		Error:     reason,
	})
	return nil
}

func (s *Service) fetchPagesBounded(ctx context.Context, urls []string) []FetchedPage {
	sem := make(chan struct{}, s.cfg.FetchConcurrency)
	var wg sync.WaitGroup
	ordered := make([]*FetchedPage, len(urls))

	for idx, u := range urls {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(i int, targetURL string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			fetchStart := time.Now()
			page, err := s.fetcher.FetchPage(ctx, targetURL)
			metrics.Default().ObserveScraperDuration(targetURL, time.Since(fetchStart))
			if err != nil || page == nil {
				if err != nil {
					metrics.Default().IncScraperError(targetURL, classifyFetchError(err))
				}
				return
			}
			ordered[i] = page
		}(idx, u)
	}
	wg.Wait()

	pages := make([]FetchedPage, 0, len(urls))
	for _, p := range ordered {
		if p != nil {
			pages = append(pages, *p)
		}
	}
	return pages
}

func classifyFetchError(err error) string {
	if err == nil {
		return "unknown"
	}
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(strings.ToLower(err.Error()), "timeout") {
		return "timeout"
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "status") || strings.Contains(lower, "http") {
		return "http_error"
	}
	return "fetch_error"
}
