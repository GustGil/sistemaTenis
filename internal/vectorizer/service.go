package vectorizer

import (
	"context"
	"fmt"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sync"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const StageVectorization = "vectorization"

// RunResult resume os totais processados pelo worker pool de vetorização.
type RunResult struct {
	Claimed   int64
	Succeeded int64
	Failed    int64
}

// GlossarySyncResult resume os totais da sincronização idempotente do glossário.
type GlossarySyncResult struct {
	Total    int
	Upserted int
	Skipped  int
}

// Config define os parâmetros operacionais e de escalabilidade da Etapa 5.
type Config struct {
	WorkerCount int
	MaxRetries  int
	LeaseTTL    time.Duration
}

// Service orquestra a sincronização do glossário e a vetorização concorrente de tênis.
type Service struct {
	shoeRepo     product.ShoeRepository
	glossaryRepo glossary.GlossaryRepository
	embedder     llm.EmbeddingProvider
	emitter      queryGenerator.EventEmitter
	cfg          Config
}

// NewService cria uma instância configurada do serviço de vetorização da Etapa 5.
func NewService(
	shoeRepo product.ShoeRepository,
	glossaryRepo glossary.GlossaryRepository,
	embedder llm.EmbeddingProvider,
	emitter queryGenerator.EventEmitter,
	cfg Config,
) (*Service, error) {
	if shoeRepo == nil || glossaryRepo == nil || embedder == nil {
		return nil, fmt.Errorf("dependências obrigatórias do Vectorizer não configuradas")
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
		shoeRepo:     shoeRepo,
		glossaryRepo: glossaryRepo,
		embedder:     embedder,
		emitter:      emitter,
		cfg:          cfg,
	}, nil
}

// SyncGlossary sincroniza e vetoriza de forma idempotente as entradas do glossário de tecnologias,
// evitando chamadas redundantes ao provedor de embeddings quando o content_hash não mudou.
func (s *Service) SyncGlossary(ctx context.Context, entries []models.TechnologyGlossaryEntry) (GlossarySyncResult, error) {
	if s == nil {
		return GlossarySyncResult{}, fmt.Errorf("VectorizerService não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if len(entries) == 0 {
		entries = glossary.CuratedGlossaryEntries()
	}

	res := GlossarySyncResult{Total: len(entries)}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}

		text, err := BuildGlossaryEmbeddingText(entry)
		if err != nil {
			return res, err
		}
		hash := ComputeContentHash(text)

		existing, err := s.glossaryRepo.GetByKey(ctx, entry.Key)
		if err != nil {
			return res, err
		}
		if existing != nil && existing.ContentHash == hash && models.ValidateEmbedding(existing.Embedding) == nil {
			res.Skipped++
			continue
		}

		vec, err := s.embedder.EmbedText(ctx, text)
		if err != nil {
			return res, fmt.Errorf("erro ao gerar embedding para glossário %q: %w", entry.Key, err)
		}
		if err := models.ValidateEmbedding(vec); err != nil {
			return res, fmt.Errorf("embedding inválido para glossário %q: %w", entry.Key, err)
		}

		entry.ContentHash = hash
		entry.Embedding = vec
		if err := s.glossaryRepo.UpsertEntry(ctx, &entry); err != nil {
			return res, err
		}

		res.Upserted++
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageVectorization,
			SneakerID: "glossary:" + entry.Key,
			Status:    "glossary_upserted",
		})
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:  StageVectorization,
		Status: "glossary_synced",
		Count:  res.Upserted,
	})

	return res, nil
}

// Run executa um worker pool concorrente reivindicando tênis em "data fully collected" até esgotar
// a fila ou receber cancelamento via context.Context.
func (s *Service) Run(ctx context.Context) (RunResult, error) {
	if s == nil {
		return RunResult{}, fmt.Errorf("VectorizerService não inicializado")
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

				sneaker, err := s.shoeRepo.ClaimNextForVectorization(ctx, s.cfg.LeaseTTL)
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

// ProcessSneaker gera o texto canônico, obtém e valida o embedding de 768 dimensões e transiciona
// atomicamente o tênis para "vectorized", acionando rollback controlado em caso de falha.
func (s *Service) ProcessSneaker(ctx context.Context, sneaker models.Tenis) error {
	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageVectorization,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusVectorizing,
		Progress:  90,
		Message:   "Gerando embedding 768d...",
	})

	text, err := BuildSneakerEmbeddingText(sneaker)
	if err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("falha ao construir texto canônico: %v", err))
	}

	vec, err := s.embedder.EmbedText(ctx, text)
	if err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("falha ao gerar embedding: %v", err))
	}
	if err := models.ValidateEmbedding(vec); err != nil {
		return s.triggerRollback(ctx, sneaker.ID, fmt.Sprintf("embedding inválido: %v", err))
	}

	if err := s.shoeRepo.SaveVectorizedEmbedding(ctx, sneaker.ID, vec); err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageVectorization,
			SneakerID: sneaker.ID.Hex(),
			Status:    "error",
			Error:     err.Error(),
		})
		return err
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageVectorization,
		SneakerID: sneaker.ID.Hex(),
		Status:    models.StatusVectorized,
		Progress:  100,
		Message:   "Vetorizado e pronto",
	})

	return nil
}

func (s *Service) triggerRollback(ctx context.Context, sneakerID bson.ObjectID, reason string) error {
	nextStatus, err := s.shoeRepo.RollbackVectorization(ctx, sneakerID, reason, s.cfg.MaxRetries)
	if err != nil {
		s.emitter.Emit(queryGenerator.PipelineEvent{
			Stage:     StageVectorization,
			SneakerID: sneakerID.Hex(),
			Status:    "rollback_error",
			Error:     err.Error(),
		})
		return err
	}

	s.emitter.Emit(queryGenerator.PipelineEvent{
		Stage:     StageVectorization,
		SneakerID: sneakerID.Hex(),
		Status:    "rollback:" + nextStatus,
		Error:     reason,
	})
	return nil
}
