package scraper

import (
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"

	"github.com/gocolly/colly"
)

// Config define os parâmetros de execução isolada do Scraper.
type Config struct {
	AllowedDomains []string
	Parallelism    int
	RandomDelay    time.Duration
	HTTPTransport  http.RoundTripper
}

// Scraper realiza extração estruturada de páginas de produto sem acúmulo de callbacks.
type Scraper struct {
	cfg           Config
	baseCollector *colly.Collector
}

// NewScraper valida a configuração e cria uma instância isolada do Scraper.
func NewScraper(cfg Config) (*Scraper, error) {
	if len(cfg.AllowedDomains) == 0 {
		return nil, fmt.Errorf("AllowedDomains deve conter ao menos um domínio")
	}
	cleanDomains := make([]string, 0, len(cfg.AllowedDomains))
	for _, d := range cfg.AllowedDomains {
		if trimmed := strings.TrimSpace(d); trimmed != "" {
			cleanDomains = append(cleanDomains, trimmed)
		}
	}
	if len(cleanDomains) == 0 {
		return nil, fmt.Errorf("AllowedDomains não contém domínios válidos")
	}
	cfg.AllowedDomains = cleanDomains

	if cfg.Parallelism <= 0 {
		cfg.Parallelism = 2
	}

	jar, _ := cookiejar.New(nil)
	c := colly.NewCollector(
		colly.AllowedDomains(cfg.AllowedDomains...),
		colly.Async(true),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36"),
	)
	c.SetCookieJar(jar)

	if cfg.HTTPTransport != nil {
		c.WithTransport(cfg.HTTPTransport)
	}

	if cfg.RandomDelay > 0 {
		_ = c.Limit(&colly.LimitRule{
			DomainGlob:  "*",
			Parallelism: cfg.Parallelism,
			RandomDelay: cfg.RandomDelay,
		})
	}

	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Accept", "text/html,application/xhtml+xml")
		r.Headers.Set("Accept-Language", "pt-BR,pt;q=0.9,en-US;q=0.8")
		r.Headers.Set("Connection", "keep-alive")
		log.Printf("[SCRAPER][VISIT] %s", r.URL.String())
	})

	return &Scraper{
		cfg:           cfg,
		baseCollector: c,
	}, nil
}
