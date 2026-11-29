package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/queryStorage"
	"sistemaTenis/repository"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("[SEARCH_AGENT] aviso ao carregar .env: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repository.Connect()
	defer func() {
		if err := repository.Disconnect(); err != nil {
			log.Printf("[SEARCH_AGENT] erro ao desconectar do MongoDB: %v", err)
		}
	}()

	db := repository.GetDatabase("SneakerDB")
	repo := queryStorage.NewMongoRepository(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[SEARCH_AGENT] falha ao garantir índices no MongoDB: %v", err)
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	geminiModel := os.Getenv("GEMINI_MODEL")
	llmProvider, err := llm.NewGeminiProvider(ctx, apiKey, geminiModel)
	if err != nil {
		log.Fatalf("[SEARCH_AGENT] falha ao inicializar GeminiProvider: %v", err)
	}

	service := queryGenerator.NewService(repo, llmProvider, queryGenerator.LogEventEmitter{}, 50)
	res, err := service.ProcessPending(ctx)
	if err != nil {
		log.Fatalf("[SEARCH_AGENT] execução encerrada com erro: %v", err)
	}

	log.Printf("[SEARCH_AGENT] lote=%s total=%d processados=%d falhas=%d", res.BatchID, res.Total, res.Processed, res.Failed)
}
