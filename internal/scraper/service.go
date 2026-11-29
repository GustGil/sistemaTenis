package scraper

import (
	"context"
	"fmt"
	"log"
	"sistemaTenis/internal/product"
	"time"
)

// ScrapeResult resume os resultados de extração e persistência de um lote de URLs.
type ScrapeResult struct {
	Total  int
	Saved  int
	Failed int
}

// ScrapeAndSave extrai os dados de cada URL e persiste de forma idempotente no repositório,
// isolando falhas individuais sem interromper o lote.
func (s *Scraper) ScrapeAndSave(ctx context.Context, urls []string, repo product.ShoeRepository) (ScrapeResult, error) {
	if s == nil {
		return ScrapeResult{}, fmt.Errorf("Scraper não inicializado")
	}
	if repo == nil {
		return ScrapeResult{}, fmt.Errorf("ShoeRepository não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	res := ScrapeResult{Total: len(urls)}
	for _, u := range urls {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}

		shoe, err := s.ScrapeProduct(ctx, u)
		if err != nil {
			res.Failed++
			log.Printf("[SCRAPER][ERROR] url=%s err=%v", u, err)
			continue
		}

		if err := repo.UpsertBasic(ctx, shoe); err != nil {
			res.Failed++
			log.Printf("[SCRAPER][PERSIST_ERROR] url=%s err=%v", shoe.Url, err)
			continue
		}

		res.Saved++
		log.Printf("[SCRAPER][SAVED] name=%q category=%q price=%q url=%s", shoe.Name, shoe.Category, shoe.Price, shoe.Url)
	}

	return res, nil
}

// Init é mantido para compatibilidade retroativa até a atualização do cmd/basicCollector (T014).
func Init(productLink map[string]bool, allowedDomains string) {
	sc, err := NewScraper(Config{
		AllowedDomains: []string{allowedDomains},
		Parallelism:    2,
		RandomDelay:    2 * time.Second,
	})
	if err != nil {
		log.Printf("[SCRAPER][INIT_ERROR] %v", err)
		return
	}

	for link := range productLink {
		shoe, err := sc.ScrapeProduct(context.Background(), link)
		if err != nil {
			log.Printf("[SCRAPER][ERROR] url=%s err=%v", link, err)
			continue
		}
		fmt.Printf("nome: %s - %s - %s - %s \n", shoe.Name, shoe.Price, shoe.Category, shoe.Url)
		product.SaveBasic(shoe)
	}
}
