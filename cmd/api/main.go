package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/api/handlers"
	"sistemaTenis/internal/api/middleware"
	"sistemaTenis/internal/audit"
	"sistemaTenis/internal/auth"
	"sistemaTenis/internal/care"
	"sistemaTenis/internal/collector"
	"sistemaTenis/internal/discovery"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/pipeline"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/queryStorage"
	"sistemaTenis/internal/rag"
	"sistemaTenis/internal/search"
	"sistemaTenis/internal/settings"
	"sistemaTenis/internal/validator"
	"sistemaTenis/internal/vectorizer"
	"sistemaTenis/repository"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

type mongoPinger struct {
	db *mongo.Database
}

func (p mongoPinger) Ping(ctx context.Context) error {
	return p.db.Client().Ping(ctx, nil)
}

type controllerEmitter struct {
	emit func(queryGenerator.PipelineEvent)
}

func (e controllerEmitter) Emit(ev queryGenerator.PipelineEvent) {
	if e.emit != nil {
		e.emit(ev)
	}
}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("[API] aviso ao carregar .env: %v", err)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := repository.ConnectWithError(rootCtx); err != nil {
		log.Fatalf("[API] falha ao conectar ao MongoDB: %v", err)
	}
	defer func() {
		if err := repository.Disconnect(); err != nil {
			log.Printf("[API] erro ao desconectar do MongoDB: %v", err)
		}
	}()

	db := repository.GetDatabase("SneakerDB")

	shoeRepo := product.NewMongoShoeRepository(db)
	queryRepo := queryStorage.NewMongoRepository(db)
	userRepo := auth.NewMongoUserRepository(db)
	careRepo := care.NewMongoCareRepository(db)
	glossaryRepo := glossary.NewMongoGlossaryRepository(db)
	settingsRepo := settings.NewMongoRepository(db)
	auditRepo := audit.NewMongoRepository(db)

	if err := ensureAllIndexes(rootCtx, shoeRepo, queryRepo, userRepo, careRepo, glossaryRepo); err != nil {
		log.Fatalf("[API] falha ao garantir índices no MongoDB: %v", err)
	}
	if err := settingsRepo.EnsureIndexes(rootCtx); err != nil {
		log.Fatalf("[API] falha ao garantir índices de configurações no MongoDB: %v", err)
	}
	if err := auditRepo.EnsureIndexes(rootCtx); err != nil {
		log.Fatalf("[API] falha ao garantir índices de auditoria no MongoDB: %v", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if strings.TrimSpace(jwtSecret) == "" {
		log.Fatalf("[API] variável JWT_SECRET obrigatória")
	}

	authService, err := auth.NewService(userRepo, jwtSecret, 24*time.Hour)
	if err != nil {
		log.Fatalf("[API] falha ao inicializar AuthService: %v", err)
	}

	bootstrapAdmin(rootCtx, userRepo)

	geminiKey := os.Getenv("GEMINI_API_KEY")
	geminiModel := os.Getenv("GEMINI_MODEL")
	var geminiProvider *llm.GeminiProvider
	if strings.TrimSpace(geminiKey) != "" {
		geminiProvider, err = llm.NewGeminiProvider(rootCtx, geminiKey, geminiModel)
		if err != nil {
			log.Printf("[API] aviso ao inicializar GeminiProvider: %v", err)
		} else {
			geminiProvider.SetEmbeddingModel(os.Getenv("GEMINI_EMBEDDING_MODEL"))
		}
	}

	var searchProvider search.SearchProvider
	if serperKey := strings.TrimSpace(os.Getenv("SERPER_API_KEY")); serperKey != "" {
		searchProvider, err = search.NewSerperSearchProvider(serperKey, &http.Client{Timeout: 15 * time.Second})
		if err != nil {
			log.Printf("[API] aviso ao inicializar SerperSearchProvider: %v", err)
		}
	} else if cseKey := strings.TrimSpace(os.Getenv("GOOGLE_CSE_API_KEY")); cseKey != "" && strings.TrimSpace(os.Getenv("GOOGLE_CSE_CX")) != "" {
		searchProvider, err = search.NewGoogleCustomSearchProvider(
			cseKey,
			os.Getenv("GOOGLE_CSE_CX"),
			&http.Client{Timeout: 15 * time.Second},
		)
		if err != nil {
			log.Printf("[API] aviso ao inicializar SearchProvider: %v", err)
		}
	}

	fetcher := collector.NewPageFetcher(&http.Client{Timeout: 12 * time.Second}, 12000)

	pipelineCtrl := pipeline.NewController(func(ctx context.Context, emit func(queryGenerator.PipelineEvent)) error {
		if geminiProvider == nil {
			return errors.New("GEMINI_API_KEY não configurada para execução do pipeline")
		}
		emitter := controllerEmitter{emit: emit}

		// Etapa 1: Se não houver nenhum tênis ativo aguardando processamento, descobre novos modelos automaticamente.
		if boardShoes, boardErr := shoeRepo.ListPipelineBoard(ctx); boardErr == nil {
			hasActive := false
			for _, s := range boardShoes {
				if !s.Paused && s.Status != models.StatusVectorized &&
					s.Status != models.StatusCollectionFailed &&
					s.Status != models.StatusValidationFailed &&
					s.Status != models.StatusVectorizationFailed {
					hasActive = true
					break
				}
			}
			if !hasActive {
				discSvc, discErr := discovery.NewService(shoeRepo, searchProvider, geminiProvider, emitter)
				if discErr == nil {
					discRes, discErr := discSvc.Discover(ctx, discovery.DefaultLimit, "")
					if discErr != nil {
						return discErr
					}
					if discRes.Discovered > 0 {
						emit(queryGenerator.PipelineEvent{
							Stage:   discovery.StageDiscovery,
							Status:  "stage_paused",
							Count:   discRes.Discovered,
							Message: "Etapa 1 (Descoberta) concluída — novos tênis prontos para inspeção.",
						})
						return nil
					}
				}
			}
		}

		// Etapa 2: Geração de Queries (pausa ao concluir a etapa se houve itens processados)
		qgSvc := queryGenerator.NewService(queryRepo, geminiProvider, emitter, 50)
		qgRes, err := qgSvc.ProcessPending(ctx)
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if qgRes.Processed > 0 || qgRes.Failed > 0 {
			emit(queryGenerator.PipelineEvent{
				Stage:   queryGenerator.StageQueryGeneration,
				Status:  "stage_paused",
				Count:   qgRes.Processed,
				Message: "Etapa 2 (Queries) concluída — pipeline pausado para inspeção.",
			})
			return nil
		}

		// Etapa 3: Collector Agêntico (pausa ao concluir a etapa se houve itens reivindicados)
		if searchProvider != nil {
			colSvc, err := collector.NewService(shoeRepo, queryRepo, searchProvider, geminiProvider, fetcher, emitter, collector.Config{
				WorkerCount:        3,
				FetchConcurrency:   4,
				MaxResultsPerQuery: 6,
				MaxSourcesPerShoe:  6,
				MaxRetries:         3,
				LeaseTTL:           10 * time.Minute,
			})
			if err != nil {
				return err
			}
			colRes, err := colSvc.Run(ctx)
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if colRes.Claimed > 0 {
				emit(queryGenerator.PipelineEvent{
					Stage:   collector.StageAgenticCollector,
					Status:  "stage_paused",
					Count:   int(colRes.Succeeded),
					Message: "Etapa 3 (Collector) concluída — pipeline pausado para inspeção.",
				})
				return nil
			}
		} else {
			emit(queryGenerator.PipelineEvent{
				Stage:  collector.StageAgenticCollector,
				Status: "skipped",
				Error:  "GOOGLE_CSE_API_KEY ou GOOGLE_CSE_CX não configuradas — Etapa 3 (Collector) não executada",
			})
		}

		// Etapa 4: Validação de Estrutura e Motor de Rating (pausa ao concluir a etapa)
		valSvc, err := validator.NewService(shoeRepo, geminiProvider, emitter, validator.Config{
			WorkerCount: 3,
			MaxRetries:  3,
			LeaseTTL:    2 * time.Minute,
		})
		if err != nil {
			return err
		}
		valRes, err := valSvc.Run(ctx)
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if valRes.Claimed > 0 {
			emit(queryGenerator.PipelineEvent{
				Stage:   validator.StageValidationRating,
				Status:  "stage_paused",
				Count:   int(valRes.Succeeded),
				Message: "Etapa 4 (Validação & Rating) concluída — pipeline pausado para inspeção.",
			})
			return nil
		}

		// Etapa 5: Vetorização e Glossário
		vecSvc, err := vectorizer.NewService(shoeRepo, glossaryRepo, geminiProvider, emitter, vectorizer.Config{
			WorkerCount: 3,
			MaxRetries:  3,
			LeaseTTL:    10 * time.Minute,
		})
		if err != nil {
			return err
		}
		if _, err := vecSvc.SyncGlossary(ctx, nil); err != nil {
			return err
		}
		vecRes, err := vecSvc.Run(ctx)
		if err == nil && vecRes.Claimed > 0 {
			emit(queryGenerator.PipelineEvent{
				Stage:   vectorizer.StageVectorization,
				Status:  "stage_paused",
				Count:   int(vecRes.Succeeded),
				Message: "Etapa 5 (Vetorização) concluída.",
			})
		}
		return err
	}, queryGenerator.LogEventEmitter{})

	cookieSecure := !strings.EqualFold(os.Getenv("COOKIE_SECURE"), "false")
	careService := care.NewService(careRepo)

	var chatRecommender handlers.ChatRecommender
	if geminiProvider != nil {
		ragSvc, err := rag.NewService(shoeRepo, glossaryRepo, geminiProvider, geminiProvider)
		if err != nil {
			log.Printf("[API] aviso ao inicializar RAG Service: %v", err)
		} else {
			ragSvc.SetSettingsRepository(settingsRepo)
			ragSvc.SetAuditRepository(auditRepo)
			ragSvc.SetQueryRewriter(geminiProvider)
			chatRecommender = ragSvc
		}
	}

	healthHandler := handlers.NewHealthHandler(mongoPinger{db: db})
	authHandler := handlers.NewAuthHandler(authService, cookieSecure)
	sneakerHandler := handlers.NewSneakerHandler(shoeRepo)
	pipelineHandler := handlers.NewPipelineHandler(pipelineCtrl, shoeRepo, queryRepo)
	if geminiProvider != nil {
		discoverySvc, err := discovery.NewService(
			shoeRepo,
			searchProvider,
			geminiProvider,
			controllerEmitter{emit: pipelineCtrl.Emit},
		)
		if err != nil {
			log.Printf("[API] aviso ao inicializar Discovery Service: %v", err)
		} else {
			pipelineHandler.SetDiscoveryService(discoverySvc)
		}
		pipelineHandler.SetVectorizationTrigger(func(vctx context.Context) {
			vecSvc, vecErr := vectorizer.NewService(shoeRepo, glossaryRepo, geminiProvider, controllerEmitter{emit: pipelineCtrl.Emit}, vectorizer.Config{
				WorkerCount: 1,
				MaxRetries:  3,
				LeaseTTL:    5 * time.Minute,
			})
			if vecErr != nil {
				return
			}
			_, _ = vecSvc.Run(vctx)
		})
	}
	careHandler := handlers.NewCareHandler(careService)
	chatHandler := handlers.NewChatHandler(chatRecommender)
	chatHandler.SetAuditRepository(auditRepo)
	adminHandler := handlers.NewAdminHandler(settingsRepo, auditRepo)

	frontendDir := strings.TrimSpace(os.Getenv("FRONTEND_DIST_DIR"))
	if frontendDir == "" {
		if _, err := os.Stat("/app/web/dist/index.html"); err == nil {
			frontendDir = "/app/web/dist"
		}
	}

	router := api.NewRouter(api.RouterConfig{
		RequireAuth:  middleware.RequireAuth(authService),
		RequireAdmin: middleware.RequireAdmin(),
		HealthCheck:  healthHandler.Check,
		FrontendDir:  frontendDir,
		Registrars: []api.RouteRegistrar{
			authHandler,
			sneakerHandler,
			pipelineHandler,
			careHandler,
			chatHandler,
			adminHandler,
		},
	})

	port := strings.TrimSpace(os.Getenv("API_PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("PORT"))
	}
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("[API] servidor escutando em :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[API] erro no servidor HTTP: %v", err)
		}
	}()

	<-rootCtx.Done()
	log.Println("[API] encerrando servidor graciosamente...")
	pipelineCtrl.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[API] erro no shutdown HTTP: %v", err)
	}
}

func ensureAllIndexes(
	ctx context.Context,
	shoeRepo *product.MongoShoeRepository,
	queryRepo *queryStorage.MongoRepository,
	userRepo *auth.MongoUserRepository,
	careRepo *care.MongoCareRepository,
	glossaryRepo *glossary.MongoGlossaryRepository,
) error {
	if err := shoeRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := queryRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := userRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	if err := careRepo.EnsureIndexes(ctx); err != nil {
		return err
	}
	return glossaryRepo.EnsureIndexes(ctx)
}

func bootstrapAdmin(ctx context.Context, userRepo auth.UserRepository) {
	email := auth.NormalizeEmail(os.Getenv("ADMIN_EMAIL"))
	pass := os.Getenv("ADMIN_PASSWORD")
	if email == "" || len(pass) < 8 {
		return
	}
	if _, err := userRepo.FindByEmail(ctx, email); err == nil {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[API] erro ao gerar hash do admin bootstrap: %v", err)
		return
	}

	now := time.Now().UTC()
	admin := &models.User{
		ID:           bson.NewObjectID(),
		Name:         "Admin",
		Email:        email,
		PasswordHash: string(hash),
		Role:         models.RoleAdmin,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := userRepo.Create(ctx, admin); err != nil && !errors.Is(err, auth.ErrEmailAlreadyExists) {
		log.Printf("[API] aviso no bootstrap admin: %v", err)
	}
}
