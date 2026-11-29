package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sistemaTenis/internal/crawler"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/scraper"
	"sistemaTenis/repository"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := repository.ConnectWithError(ctx); err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha ao conectar ao MongoDB: %v", err)
	}
	defer func() {
		if err := repository.Disconnect(); err != nil {
			log.Printf("[BASIC_COLLECTOR] erro ao desconectar do MongoDB: %v", err)
		}
	}()

	db := repository.GetDatabase("SneakerDB")
	repo := product.NewMongoShoeRepository(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha ao garantir índices em shoe: %v", err)
	}

	knownURLs, err := repo.ListKnownURLs(ctx)
	if err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha ao carregar URLs conhecidas: %v", err)
	}

	cr, err := crawler.NewCrawler(crawler.Config{
		StartURL:       "https://www.nike.com/",
		AllowedDomains: []string{"www.nike.com"},
		MaxPages:       crawler.DefaultMaxPages,
		RandomDelay:    2 * time.Second,
		KnownURLs:      knownURLs,
	})
	if err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha ao inicializar crawler: %v", err)
	}

	urls, err := cr.Crawl(ctx)
	if err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha durante crawling: %v", err)
	}

	sc, err := scraper.NewScraper(scraper.Config{
		AllowedDomains: []string{"www.nike.com"},
		Parallelism:    2,
		RandomDelay:    2 * time.Second,
	})
	if err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha ao inicializar scraper: %v", err)
	}

	res, err := sc.ScrapeAndSave(ctx, urls, repo)
	if err != nil {
		log.Fatalf("[BASIC_COLLECTOR] falha durante scraping/persistência: %v", err)
	}

	log.Printf("[BASIC_COLLECTOR] total=%d salvos=%d falhas=%d", res.Total, res.Saved, res.Failed)
}
