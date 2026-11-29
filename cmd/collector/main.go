package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sistemaTenis/internal/collector"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/queryStorage"
	"sistemaTenis/internal/search"
	"sistemaTenis/repository"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("[COLLECTOR] aviso ao carregar .env: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := repository.ConnectWithError(ctx); err != nil {
		log.Fatalf("[COLLECTOR] falha ao conectar ao MongoDB: %v", err)
	}
	defer func() {
		if err := repository.Disconnect(); err != nil {
			log.Printf("[COLLECTOR] erro ao desconectar do MongoDB: %v", err)
		}
	}()

	db := repository.GetDatabase("SneakerDB")
	shoeRepo := product.NewMongoShoeRepository(db)
	queryRepo := queryStorage.NewMongoRepository(db)

	if err := shoeRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[COLLECTOR] falha ao garantir índices em shoe: %v", err)
	}
	if err := queryRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[COLLECTOR] falha ao garantir índices em search_queries: %v", err)
	}

	var (
		searchProvider search.SearchProvider
		err            error
	)
	if serperKey := strings.TrimSpace(os.Getenv("SERPER_API_KEY")); serperKey != "" {
		searchProvider, err = search.NewSerperSearchProvider(serperKey, &http.Client{Timeout: 15 * time.Second})
	} else {
		searchProvider, err = search.NewGoogleCustomSearchProvider(
			os.Getenv("GOOGLE_CSE_API_KEY"),
			os.Getenv("GOOGLE_CSE_CX"),
			&http.Client{Timeout: 15 * time.Second},
		)
	}
	if err != nil {
		log.Fatalf("[COLLECTOR] falha ao inicializar SearchProvider: %v", err)
	}

	geminiProvider, err := llm.NewGeminiProvider(ctx, os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL"))
	if err != nil {
		log.Fatalf("[COLLECTOR] falha ao inicializar GeminiProvider: %v", err)
	}

	fetcher := collector.NewPageFetcher(&http.Client{Timeout: 12 * time.Second}, 12000)
	svc, err := collector.NewService(shoeRepo, queryRepo, searchProvider, geminiProvider, fetcher, queryGenerator.LogEventEmitter{}, collector.Config{
		WorkerCount:        3,
		FetchConcurrency:   4,
		MaxResultsPerQuery: 3,
		MaxSourcesPerShoe:  6,
		MaxRetries:         3,
		LeaseTTL:           10 * time.Minute,
	})
	if err != nil {
		log.Fatalf("[COLLECTOR] falha ao inicializar CollectorService: %v", err)
	}

	res, err := svc.Run(ctx)
	if err != nil {
		log.Fatalf("[COLLECTOR] execução encerrada com erro: %v", err)
	}

	log.Printf("[COLLECTOR] claimed=%d succeeded=%d failed=%d", res.Claimed, res.Succeeded, res.Failed)
}
