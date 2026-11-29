package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/vectorizer"
	"sistemaTenis/repository"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("[VECTORIZER] aviso ao carregar .env: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := repository.ConnectWithError(ctx); err != nil {
		log.Fatalf("[VECTORIZER] falha ao conectar ao MongoDB: %v", err)
	}
	defer func() {
		if err := repository.Disconnect(); err != nil {
			log.Printf("[VECTORIZER] erro ao desconectar do MongoDB: %v", err)
		}
	}()

	db := repository.GetDatabase("SneakerDB")
	shoeRepo := product.NewMongoShoeRepository(db)
	glossaryRepo := glossary.NewMongoGlossaryRepository(db)

	if err := shoeRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[VECTORIZER] falha ao garantir índices em shoe: %v", err)
	}
	if err := glossaryRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[VECTORIZER] falha ao garantir índices em technology_glossary: %v", err)
	}

	geminiProvider, err := llm.NewGeminiProvider(ctx, os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL"))
	if err != nil {
		log.Fatalf("[VECTORIZER] falha ao inicializar GeminiProvider: %v", err)
	}
	geminiProvider.SetEmbeddingModel(os.Getenv("GEMINI_EMBEDDING_MODEL"))

	svc, err := vectorizer.NewService(shoeRepo, glossaryRepo, geminiProvider, queryGenerator.LogEventEmitter{}, vectorizer.Config{
		WorkerCount: 3,
		MaxRetries:  3,
		LeaseTTL:    10 * time.Minute,
	})
	if err != nil {
		log.Fatalf("[VECTORIZER] falha ao inicializar VectorizerService: %v", err)
	}

	glossaryRes, err := svc.SyncGlossary(ctx, nil)
	if err != nil {
		log.Fatalf("[VECTORIZER] falha na sincronização do glossário: %v", err)
	}
	log.Printf("[VECTORIZER] glossary total=%d upserted=%d skipped=%d", glossaryRes.Total, glossaryRes.Upserted, glossaryRes.Skipped)

	runRes, err := svc.Run(ctx)
	if err != nil {
		log.Fatalf("[VECTORIZER] execução encerrada com erro: %v", err)
	}

	log.Printf("[VECTORIZER] claimed=%d succeeded=%d failed=%d", runRes.Claimed, runRes.Succeeded, runRes.Failed)
}
