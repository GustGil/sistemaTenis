package queryGenerator

import (
	"context"
	"fmt"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/queryStorage"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// BatchResult resume os resultados de uma execução em lote de ProcessPending.
type BatchResult struct {
	BatchID   string
	Total     int
	Processed int
	Failed    int
}

// Service orquestra a geração automatizada e o armazenamento vinculado de queries.
type Service struct {
	repo       queryStorage.QueryRepository
	llm        llm.LLMProvider
	emitter    EventEmitter
	batchLimit int64
}

// NewService cria uma instância do orquestrador da Etapa 2.
func NewService(repo queryStorage.QueryRepository, llmProvider llm.LLMProvider, emitter EventEmitter, batchLimit int64) *Service {
	if emitter == nil {
		emitter = LogEventEmitter{}
	}
	return &Service{
		repo:       repo,
		llm:        llmProvider,
		emitter:    emitter,
		batchLimit: batchLimit,
	}
}

// ProcessPending busca tênis em status "pending", gera queries via LLMProvider e persiste em search_queries.
func (s *Service) ProcessPending(ctx context.Context) (BatchResult, error) {
	if s == nil || s.repo == nil || s.llm == nil {
		return BatchResult{}, fmt.Errorf("serviço queryGenerator não configurado corretamente")
	}

	batchID := fmt.Sprintf("batch-%d", time.Now().UTC().UnixNano())
	sneakers, err := s.repo.FindPendingSneakers(ctx, s.batchLimit)
	if err != nil {
		return BatchResult{BatchID: batchID}, fmt.Errorf("erro ao listar tênis pendentes: %w", err)
	}

	result := BatchResult{
		BatchID: batchID,
		Total:   len(sneakers),
	}

	for _, sneaker := range sneakers {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		if sneaker.Paused {
			continue
		}
		if err := s.processSingle(ctx, batchID, sneaker); err != nil {
			result.Failed++
			s.emitter.Emit(PipelineEvent{
				Stage:     StageQueryGeneration,
				SneakerID: sneaker.ID.Hex(),
				Status:    "failed",
				BatchID:   batchID,
				Error:     err.Error(),
			})
			continue
		}
		result.Processed++
	}

	return result, nil
}

// RegenerateForSneaker gera novas queries para um tênis específico, arquivando as ativas anteriores
// somente após a validação bem-sucedida da nova geração.
func (s *Service) RegenerateForSneaker(ctx context.Context, sneakerID bson.ObjectID) error {
	if s == nil || s.repo == nil || s.llm == nil {
		return fmt.Errorf("serviço queryGenerator não configurado corretamente")
	}
	if sneakerID.IsZero() {
		return fmt.Errorf("sneaker_id inválido para regeneração")
	}

	sneaker, err := s.repo.FindSneakerByID(ctx, sneakerID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(sneaker.Name) == "" {
		return fmt.Errorf("tênis %s sem nome válido", sneakerID.Hex())
	}

	batchID := fmt.Sprintf("regen-%d", time.Now().UTC().UnixNano())
	s.emitter.Emit(PipelineEvent{
		Stage:     StageQueryGeneration,
		SneakerID: sneakerID.Hex(),
		Status:    "started",
		BatchID:   batchID,
	})

	rawQueries, err := s.llm.GenerateSearchQueries(ctx, *sneaker)
	if err != nil {
		s.emitter.Emit(PipelineEvent{
			Stage:     StageQueryGeneration,
			SneakerID: sneakerID.Hex(),
			Status:    "failed",
			BatchID:   batchID,
			Error:     err.Error(),
		})
		return err
	}

	cleanQueries := NormalizeAndDeduplicate(rawQueries)
	if len(cleanQueries) == 0 {
		err := fmt.Errorf("nenhuma query válida gerada na regeneração do tênis %s", sneakerID.Hex())
		s.emitter.Emit(PipelineEvent{
			Stage:     StageQueryGeneration,
			SneakerID: sneakerID.Hex(),
			Status:    "failed",
			BatchID:   batchID,
			Error:     err.Error(),
		})
		return err
	}

	if err := s.repo.ArchiveActiveBySneaker(ctx, sneakerID); err != nil {
		return err
	}

	if _, err := s.repo.UpsertQueries(ctx, sneakerID, batchID, cleanQueries); err != nil {
		return err
	}

	if sneaker.Status == models.StatusPending {
		if err := s.repo.MarkSneakerGenerated(ctx, sneakerID); err != nil {
			return err
		}
	}

	s.emitter.Emit(PipelineEvent{
		Stage:     StageQueryGeneration,
		SneakerID: sneakerID.Hex(),
		Status:    models.StatusGeneratedQueries,
		BatchID:   batchID,
		Count:     len(cleanQueries),
	})

	return nil
}

// GetQueriesBySneaker recupera as queries armazenadas para um tênis específico.
func (s *Service) GetQueriesBySneaker(ctx context.Context, sneakerID bson.ObjectID, onlyPending bool) ([]models.SearchQuery, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("serviço queryGenerator não configurado corretamente")
	}
	if sneakerID.IsZero() {
		return nil, fmt.Errorf("sneaker_id inválido para consulta")
	}
	return s.repo.FindBySneakerID(ctx, sneakerID, onlyPending)
}

func (s *Service) processSingle(ctx context.Context, batchID string, sneaker models.Tenis) error {
	if sneaker.ID.IsZero() {
		return fmt.Errorf("tênis sem identificador válido")
	}
	if strings.TrimSpace(sneaker.Name) == "" {
		return fmt.Errorf("tênis %s sem nome válido", sneaker.ID.Hex())
	}

	s.emitter.Emit(PipelineEvent{
		Stage:     StageQueryGeneration,
		SneakerID: sneaker.ID.Hex(),
		Status:    "started",
		BatchID:   batchID,
		Progress:  15,
		Message:   "Gerando queries via Gemini...",
	})

	rawQueries, err := s.llm.GenerateSearchQueries(ctx, sneaker)
	if err != nil {
		return err
	}

	cleanQueries := NormalizeAndDeduplicate(rawQueries)
	if len(cleanQueries) == 0 {
		return fmt.Errorf("nenhuma query válida gerada para o tênis %s", sneaker.ID.Hex())
	}

	if _, err := s.repo.UpsertQueries(ctx, sneaker.ID, batchID, cleanQueries); err != nil {
		return err
	}

	if err := s.repo.MarkSneakerGenerated(ctx, sneaker.ID); err != nil {
		return err
	}

	s.emitter.Emit(PipelineEvent{
		Stage:     StageQueryGeneration,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusGeneratedQueries,
		BatchID:   batchID,
		Count:     len(cleanQueries),
		Progress:  25,
		Message:   "Queries geradas",
	})

	return nil
}

// NormalizeAndDeduplicate remove entradas vazias, colapsa espaços internos e deduplica
// preservando a primeira ocorrência (comparação case-insensitive).
func NormalizeAndDeduplicate(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))

	for _, item := range raw {
		trimmed := strings.Join(strings.Fields(strings.TrimSpace(item)), " ")
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
	}

	return out
}
