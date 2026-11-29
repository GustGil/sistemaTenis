package scraper

import (
	"context"
	"fmt"
	"net/url"
	"sistemaTenis/internal/crawler"
	"sistemaTenis/internal/data"
	"sistemaTenis/internal/models"
	"strings"

	"github.com/gocolly/colly"
)

// NormalizeHTTPSImageURL valida e normaliza uma URL de imagem, aceitando apenas esquema https://.
func NormalizeHTTPSImageURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "//") {
		trimmed = "https:" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" {
		return ""
	}
	return parsed.String()
}

// ScrapeProduct extrai os atributos básicos de uma única URL usando um clone isolado do collector,
// valida os campos obrigatórios e descarta o HTML bruto imediatamente após a extração.
func (s *Scraper) ScrapeProduct(ctx context.Context, rawURL string) (*models.Tenis, error) {
	if s == nil || s.baseCollector == nil {
		return nil, fmt.Errorf("Scraper não inicializado")
	}
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}

	canonicalURL := crawler.NormalizeURL(rawURL)
	if canonicalURL == "" {
		return nil, fmt.Errorf("URL de produto inválida: %q", rawURL)
	}

	shoe := models.Tenis{
		Url:    canonicalURL,
		Status: models.StatusPending,
	}

	var (
		scrapeErr   error
		ogImage     string
		twitterImg  string
		fallbackImg string
	)
	c := s.baseCollector.Clone()

	c.OnError(func(r *colly.Response, err error) {
		status := 0
		if r != nil {
			status = r.StatusCode
		}
		scrapeErr = fmt.Errorf("erro HTTP %d ao extrair %s: %w", status, canonicalURL, err)
	})

	c.OnHTML(`[data-testid="currentPrice-container"]`, func(e *colly.HTMLElement) {
		shoe.Price = strings.TrimSpace(e.Text)
	})

	c.OnHTML(".product-title", func(e *colly.HTMLElement) {
		shoe.Name = strings.TrimSpace(e.Text)
	})

	c.OnHTML(`[data-testid="product_subtitle"]`, func(e *colly.HTMLElement) {
		if category := data.CleanCategory(e.Text); category != "" {
			shoe.Category = category
		}
	})

	c.OnHTML(`meta[property="og:image"], meta[name="og:image"]`, func(e *colly.HTMLElement) {
		if ogImage == "" {
			ogImage = NormalizeHTTPSImageURL(e.Attr("content"))
		}
	})

	c.OnHTML(`meta[name="twitter:image"], meta[property="twitter:image"]`, func(e *colly.HTMLElement) {
		if twitterImg == "" {
			twitterImg = NormalizeHTTPSImageURL(e.Attr("content"))
		}
	})

	c.OnHTML(`[data-testid="hero-image"] img, .product-image img`, func(e *colly.HTMLElement) {
		if fallbackImg == "" {
			fallbackImg = NormalizeHTTPSImageURL(e.Attr("src"))
		}
	})

	if err := c.Visit(canonicalURL); err != nil {
		return nil, fmt.Errorf("falha ao visitar %s: %w", canonicalURL, err)
	}
	c.Wait()

	if scrapeErr != nil {
		return nil, scrapeErr
	}
	if shoe.Name == "" {
		return nil, fmt.Errorf("nome do produto ausente em %s", canonicalURL)
	}

	switch {
	case ogImage != "":
		shoe.ImageURL = ogImage
	case twitterImg != "":
		shoe.ImageURL = twitterImg
	case fallbackImg != "":
		shoe.ImageURL = fallbackImg
	}

	return &shoe, nil
}
