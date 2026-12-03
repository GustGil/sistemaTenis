package validator

import (
	"context"
	"fmt"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const StageValidationRating = "validation_rating"

// RunResult resume os totais processados pelo worker pool do Validator.
type RunResult struct {
	Claimed   int64
	Succeeded int64
	Failed    int64
}

// Config define os parâmetros operacionais da Etapa 4 (Validação & Motor de Rating).
type Config struct {
	WorkerCount int
	MaxRetries  int
	LeaseTTL    time.Duration
}

// Service orquestra validação determinística, coesão semântica, rating 0-100 e rollback limitado.
type Service struct {
	shoeRepo product.ShoeRepository
	llm      llm.ValidatorRatingLLM
	emitter  queryGenerator.EventEmitter
	cfg      Config
}

// NewService cria uma instância configurada do serviço de validação e rating da Etapa 4.
func NewService(
	shoeRepo product.ShoeRepository,
	validatorLLM llm.ValidatorRatingLLM,
	emitter queryGenerator.EventEmitter,
	cfg Config,
) (*Service, error) {
	if shoeRepo == nil || validatorLLM == nil {
		return nil, fmt.Errorf("dependências obrigatórias do Validator não configuradas")
	}
	if emitter == nil {
		emitter = queryGenerator.LogEventEmitter{}
	}
	if cfg.WorkerCount <= 0 {
		cfg.WorkerCount = 2
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}
	if cfg.LeaseTTL <= 0 {
		cfg.LeaseTTL = 10 * time.Minute
	}

	return &Service{
		shoeRepo: shoeRepo,
		llm:      validatorLLM,
		emitter:  emitter,
		cfg:      cfg,
	}, nil
}

// Run executa um worker pool concorrente reivindicando tênis em "data_extracted" até esgotar a fila
// ou receber cancelamento via context.Context.
func (s *Service) Run(ctx context.Context) (RunResult, error) {
	if s == nil {
		return RunResult{}, fmt.Errorf("ValidatorService não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var claimedCount, succeededCount, failedCount atomic.Int64
	var wg sync.WaitGroup

	for i := 0; i < s.cfg.WorkerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if ctx.Err() != nil {
					return
				}

				sneaker, err := s.shoeRepo.ClaimNextForValidation(ctx, s.cfg.LeaseTTL)
				if err != nil {
					failedCount.Add(1)
					return
				}
				if sneaker == nil {
					return
				}

				claimedCount.Add(1)
				if err := s.ProcessSneaker(ctx, *sneaker); err != nil {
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

// ProcessSneaker executa validação determinística, coesão semântica e motor de rating 0-100
// para um tênis já reivindicado atomicamente em "validating".
func (s *Service) ProcessSneaker(ctx context.Context, sneaker models.Tenis) error {
	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageValidationRating,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusValidating,
		Progress:  65,
		Message:   "Validando estrutura...",
	})

	if err := ValidateStructure(sneaker); err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("validação determinística falhou: %v", err))
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageValidationRating,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusValidating,
		Progress:  70,
		Message:   "Checando coesão semântica...",
	})
	cohesion, err := s.llm.CheckSemanticCohesion(ctx, sneaker)
	if err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("falha na checagem de coesão semântica: %v", err))
	}
	if cohesion == nil || !cohesion.Approved {
		reason := "reprovado na checagem de coesão semântica"
		if cohesion != nil && strings.TrimSpace(cohesion.Reason) != "" {
			reason = fmt.Sprintf("coesão semântica reprovada: %s", cohesion.Reason)
		}
		if shouldHoldForHumanVerification(cohesion, sneaker, s.cfg.MaxRetries) {
			return s.holdForHumanVerification(ctx, sneaker, reason)
		}
		return s.triggerRollback(ctx, sneaker.ID, reason)
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageValidationRating,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusValidating,
		Progress:  76,
		Message:   "Calculando ratings 0-100...",
	})
	ratings, err := s.llm.GenerateNormalizedRatings(ctx, sneaker)
	if err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("falha na geração de ratings: %v", err))
	}
	if ratings == nil {
		return s.triggerRollback(ctx, sneaker.ID, "ratings nulos retornados pelo provedor")
	}
	if err := ratings.Validate(); err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("ratings inválidos fora da faixa 0-100: %v", err))
	}

	if err := s.shoeRepo.SaveValidatedRatings(ctx, sneaker.ID, ratings); err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageValidationRating,
			SneakerID: sneaker.ID.Hex(),
			Status:    "error",
			Error:     err.Error(),
		})
		return err
	}
	metrics.Default().IncScraperItem("AUTO_VALIDATED", sneaker.Url)

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageValidationRating,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusDataFullyCollected,
		Progress:  82,
		Message:   "Validado e pontuado",
	})

	return nil
}

func (s *Service) triggerRollback(ctx context.Context, sneakerID bson.ObjectID, reason string) error {
	nextStatus, err := s.shoeRepo.RollbackValidation(ctx, sneakerID, reason, s.cfg.MaxRetries)
	if err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageValidationRating,
			SneakerID: sneakerID.Hex(),
			Status:    "rollback_error",
			Error:     err.Error(),
		})
		return err
	}
	if nextStatus == models.StatusValidationFailed {
		metrics.Default().IncScraperItem("REJECTED", "")
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageValidationRating,
		SneakerID: sneakerID.Hex(),
		Status:    "rollback:" + nextStatus,
		Error:     reason,
	})
	return nil
}

func shouldHoldForHumanVerification(cohesion *models.CohesionOutcome, sneaker models.Tenis, maxRetries int) bool {
	if maxRetries > 0 && sneaker.ValidationAttempts+1 >= maxRetries {
		return true
	}
	if cohesion == nil {
		return false
	}
	combined := strings.ToLower(cohesion.Reason + " " + strings.Join(cohesion.Inconsistencies, " "))
	return strings.Contains(combined, "conflit") || strings.Contains(combined, "contradit") || strings.Contains(combined, "diverg")
}

func (s *Service) holdForHumanVerification(ctx context.Context, sneaker models.Tenis, reason string) error {
	if err := s.shoeRepo.HoldForHumanVerification(ctx, sneaker.ID, reason); err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageValidationRating,
			SneakerID: sneaker.ID.Hex(),
			Status:    "error",
			Error:     err.Error(),
		})
		return err
	}
	metrics.Default().IncScraperItem("HUMAN_VERIFICATION", sneaker.Url)
	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageValidationRating,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusHumanVerification,
		Progress:  75,
		Message:   reason,
	})
	return nil
}
