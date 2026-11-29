package crawler

import (
	"context"
	"fmt"
	"net/http"
	"sistemaTenis/internal/product"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const DefaultMaxPages = 300

// Config define os parâmetros de execução isolada do Crawler.
type Config struct {
	StartURL       string
	AllowedDomains []string
	MaxPages       int
	RandomDelay    time.Duration
	KnownURLs      map[string]struct{}
	IsNavLink      func(string) bool
	IsProductLink  func(string) bool
	HTTPTransport  http.RoundTripper
}

// Crawler executa descoberta de URLs de produtos sem estado global compartilhado.
type Crawler struct {
	cfg        Config
	knownURLs  map[string]struct{}
	visitedNav map[string]bool
	products   map[string]bool
	navCount   int
	mu         sync.Mutex
	ctx        context.Context
}

// NewCrawler valida a configuração e cria uma instância isolada do Crawler.
func NewCrawler(cfg Config) (*Crawler, error) {
	startURL := NormalizeURL(cfg.StartURL)
	if startURL == "" {
		return nil, fmt.Errorf("StartURL inválida ou vazia")
	}
	if len(cfg.AllowedDomains) == 0 {
		return nil, fmt.Errorf("AllowedDomains deve conter ao menos um domínio")
	}

	cleanDomains := make([]string, 0, len(cfg.AllowedDomains))
	for _, d := range cfg.AllowedDomains {
		trimmed := strings.TrimSpace(d)
		if trimmed != "" {
			cleanDomains = append(cleanDomains, trimmed)
		}
	}
	if len(cleanDomains) == 0 {
		return nil, fmt.Errorf("AllowedDomains não contém domínios válidos")
	}

	if cfg.MaxPages == 0 {
		cfg.MaxPages = DefaultMaxPages
	}
	if cfg.IsNavLink == nil {
		cfg.IsNavLink = DefaultIsNavLink
	}
	if cfg.IsProductLink == nil {
		cfg.IsProductLink = DefaultIsProduct
	}

	cfg.StartURL = startURL
	cfg.AllowedDomains = cleanDomains

	known := make(map[string]struct{}, len(cfg.KnownURLs))
	for raw := range cfg.KnownURLs {
		if norm := NormalizeURL(raw); norm != "" {
			known[norm] = struct{}{}
		}
	}

	return &Crawler{
		cfg:        cfg,
		knownURLs:  known,
		visitedNav: make(map[string]bool),
		products:   make(map[string]bool),
	}, nil
}

// Crawl executa a varredura a partir de StartURL e retorna URLs canônicas inéditas.
func (cr *Crawler) Crawl(ctx context.Context) ([]string, error) {
	if cr == nil {
		return nil, fmt.Errorf("Crawler não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	cr.mu.Lock()
	cr.ctx = ctx
	cr.visitedNav = make(map[string]bool)
	cr.products = make(map[string]bool)
	cr.navCount = 0
	cr.mu.Unlock()

	c := cr.newCollector()
	cr.visitOnce(c, cr.cfg.StartURL)
	c.Wait()

	if err := ctx.Err(); err != nil {
		return cr.sortedProducts(), err
	}

	return cr.sortedProducts(), nil
}

func (cr *Crawler) ctxErr() error {
	if cr.ctx == nil {
		return nil
	}
	return cr.ctx.Err()
}

// Init é mantido para compatibilidade retroativa até a atualização do cmd/basicCollector (T014).
func Init(startUrl string) map[string]bool {
	rawKnown := product.GetShoesByParam(&bson.M{"url": 1, "_id": 0})
	known := make(map[string]struct{}, len(rawKnown))
	for k := range rawKnown {
		if s, ok := k.(string); ok {
			known[s] = struct{}{}
		}
	}

	cr, err := NewCrawler(Config{
		StartURL:       startUrl,
		AllowedDomains: []string{"www.nike.com"},
		MaxPages:       DefaultMaxPages,
		RandomDelay:    2 * time.Second,
		KnownURLs:      known,
	})
	if err != nil {
		return map[string]bool{}
	}

	urls, _ := cr.Crawl(context.Background())
	out := make(map[string]bool, len(urls))
	for _, u := range urls {
		out[u] = true
	}
	return out
}
