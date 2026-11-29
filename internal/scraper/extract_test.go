package scraper

import (
	"context"
	"net/http"
	"testing"
)

func TestExtractProductImageURL_PriorityAndFallback(t *testing.T) {
	mux := http.NewServeMux()

	// 1. Página com og:image e twitter:image -> deve priorizar og:image
	mux.HandleFunc("/t/shoe-og", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html><head>
			<meta property="og:image" content="https://images.nike.com/is/image/pegasus-41-og.jpg" />
			<meta name="twitter:image" content="https://images.nike.com/is/image/pegasus-41-twitter.jpg" />
		</head><body>
			<h1 class="product-title">Nike Pegasus 41</h1>
			<div data-testid="product_subtitle">Tênis de Corrida</div>
			<div data-testid="currentPrice-container">R$ 899,90</div>
		</body></html>`))
	})

	// 2. Página sem og:image mas com twitter:image -> deve usar twitter:image
	mux.HandleFunc("/t/shoe-twitter", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html><head>
			<meta name="twitter:image" content="https://images.nike.com/is/image/vomero-17-twitter.jpg" />
		</head><body>
			<h1 class="product-title">Nike Vomero 17</h1>
			<div data-testid="product_subtitle">Corrida</div>
			<div data-testid="currentPrice-container">R$ 1.199,90</div>
		</body></html>`))
	})

	// 3. Página sem meta tags e sem imagem https válida -> não deve falhar o scrape, ImageURL fica vazio
	mux.HandleFunc("/t/shoe-no-img", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!doctype html><html><head>
			<meta property="og:image" content="http://insecure.example.com/shoe.jpg" />
		</head><body>
			<h1 class="product-title">Nike Invincible 3</h1>
			<div data-testid="product_subtitle">Corrida</div>
			<div data-testid="currentPrice-container">R$ 1.499,90</div>
		</body></html>`))
	})

	s, err := NewScraper(Config{
		AllowedDomains: []string{"test.nike.local"},
		HTTPTransport:  handlerRoundTripper{handler: mux},
	})
	if err != nil {
		t.Fatalf("NewScraper failed: %v", err)
	}

	shoeOG, err := s.ScrapeProduct(context.Background(), "https://test.nike.local/t/shoe-og")
	if err != nil {
		t.Fatalf("ScrapeProduct(shoe-og) failed: %v", err)
	}
	if shoeOG.ImageURL != "https://images.nike.com/is/image/pegasus-41-og.jpg" {
		t.Fatalf("expected og:image priority, got %q", shoeOG.ImageURL)
	}

	shoeTw, err := s.ScrapeProduct(context.Background(), "https://test.nike.local/t/shoe-twitter")
	if err != nil {
		t.Fatalf("ScrapeProduct(shoe-twitter) failed: %v", err)
	}
	if shoeTw.ImageURL != "https://images.nike.com/is/image/vomero-17-twitter.jpg" {
		t.Fatalf("expected twitter:image fallback, got %q", shoeTw.ImageURL)
	}

	shoeNoImg, err := s.ScrapeProduct(context.Background(), "https://test.nike.local/t/shoe-no-img")
	if err != nil {
		t.Fatalf("ScrapeProduct(shoe-no-img) should not fail when image is missing: %v", err)
	}
	if shoeNoImg.ImageURL != "" {
		t.Fatalf("expected empty ImageURL for non-HTTPS image, got %q", shoeNoImg.ImageURL)
	}
}
