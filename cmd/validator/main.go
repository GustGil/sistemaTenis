package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/validator"
	"sistemaTenis/repository"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("[VALIDATOR] aviso ao carregar .env: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := repository.ConnectWithError(ctx); err != nil {
		log.Fatalf("[VALIDATOR] falha ao conectar ao MongoDB: %v", err)
	}
	defer func() {
		if err := repository.Disconnect(); err != nil {
			log.Printf("[VALIDATOR] erro ao desconectar do MongoDB: %v", err)
		}
	}()

	db := repository.GetDatabase("SneakerDB")
	shoeRepo := product.NewMongoShoeRepository(db)
	if err := shoeRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[VALIDATOR] falha ao garantir índices em shoe: %v", err)
	}

	geminiProvider, err := llm.NewGeminiProvider(ctx, os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL"))
	if err != nil {
		log.Fatalf("[VALIDATOR] falha ao inicializar GeminiProvider: %v", err)
	}

	svc, err := validator.NewService(shoeRepo, geminiProvider, queryGenerator.LogEventEmitter{}, validator.Config{
		WorkerCount: 3,
		MaxRetries:  3,
		LeaseTTL:    10 * time.Minute,
	})
	if err != nil {
		log.Fatalf("[VALIDATOR] falha ao inicializar ValidatorService: %v", err)
	}

	res, err := svc.Run(ctx)
	if err != nil {
		log.Fatalf("[VALIDATOR] execução encerrada com erro: %v", err)
	}

	log.Printf("[VALIDATOR] claimed=%d succeeded=%d failed=%d", res.Claimed, res.Succeeded, res.Failed)
}
