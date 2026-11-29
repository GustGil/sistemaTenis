package collector

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPageFetcher_CleansHTMLAndEnforcesLimit(t *testing.T) {
	client := &http.Client{
		Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/404" {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("not found")),
					Request:    r,
				}, nil
			}
			html := `<html><head><style>.x{color:red}</style><script>alert(1)</script></head>
				<body>
					<header>Menu Principal</header>
					<main>
						<h1>Nike Pegasus 41 Review</h1>
						<p>ReactX foam   with   dual Air Zoom units.</p>
					</main>
					<footer>Copyright</footer>
				</body></html>`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(html)),
				Request:    r,
			}, nil
		}),
	}

	fetcher := NewPageFetcher(client, 45)
	text, err := fetcher.FetchCleanText(context.Background(), "https://review.test/pegasus")
	if err != nil {
		t.Fatalf("FetchCleanText failed: %v", err)
	}
	if strings.Contains(text, "alert(1)") || strings.Contains(text, "color:red") || strings.Contains(text, "Menu Principal") {
		t.Fatalf("expected script/style/header stripped, got %q", text)
	}
	if len(text) > 45 {
		t.Fatalf("expected text truncated to <= 45 bytes, got %d", len(text))
	}
	if !strings.HasPrefix(text, "Nike Pegasus 41 Review ReactX foam") {
		t.Fatalf("unexpected cleaned text: %q", text)
	}

	if _, err := fetcher.FetchCleanText(context.Background(), "https://review.test/404"); err == nil {
		t.Fatal("expected error on 404 response")
	}
}

func TestPageFetcher_ValidatesContentTypePrioritizesSpecsAndExtractsImageURL(t *testing.T) {
	longPreamble := strings.Repeat("Introductory marketing narrative about running culture. ", 30)

	client := &http.Client{
		Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/file.pdf":
				header := make(http.Header)
				header.Set("Content-Type", "application/pdf")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader("%PDF-1.7 binary content")),
					Request:    r,
				}, nil
			case "/specs-page":
				header := make(http.Header)
				header.Set("Content-Type", "text/html; charset=utf-8")
				html := `<!doctype html><html><head>
					<title>Asics Novablast 4 Lab Review</title>
					<meta property="og:image" content="https://cdn.runrepeat.com/novablast-4.jpg" />
				</head><body>
					<aside>Related shoes sidebar noise</aside>
					<main>
						<p>` + longPreamble + `</p>
						<table class="technical-specs">
							<tr><th>Midsole</th><td>FF Blast Plus Eco</td></tr>
							<tr><th>Outsole</th><td>AHAR Lo Rubber</td></tr>
							<tr><th>Stack Height</th><td>41.5 mm</td></tr>
						</table>
					</main>
				</body></html>`
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader(html)),
					Request:    r,
				}, nil
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("not found")),
					Request:    r,
				}, nil
			}
		}),
	}

	// Limite curto (300 bytes) que normalmente cortaria a tabela no final do <main>
	fetcher := NewPageFetcher(client, 300)

	// 1. Deve rejeitar Content-Type application/pdf
	if _, err := fetcher.FetchPage(context.Background(), "https://review.test/file.pdf"); err == nil {
		t.Fatal("expected error for non-HTML Content-Type application/pdf")
	}

	// 2. Deve priorizar a tabela de especificações técnicas antes de truncar e extrair og:image + title
	page, err := fetcher.FetchPage(context.Background(), "https://review.test/specs-page")
	if err != nil {
		t.Fatalf("FetchPage failed: %v", err)
	}
	if page.Title != "Asics Novablast 4 Lab Review" {
		t.Fatalf("unexpected page Title: %q", page.Title)
	}
	if page.ImageURL != "https://cdn.runrepeat.com/novablast-4.jpg" {
		t.Fatalf("expected og:image extracted, got %q", page.ImageURL)
	}
	if strings.Contains(page.CleanText, "Related shoes sidebar noise") {
		t.Fatalf("expected <aside> stripped, got %q", page.CleanText)
	}
	if !strings.Contains(page.CleanText, "FF Blast Plus Eco") || !strings.Contains(page.CleanText, "AHAR Lo Rubber") {
		t.Fatalf("expected technical specs table prioritized before truncation, got %q", page.CleanText)
	}
	if len(page.CleanText) > 300 {
		t.Fatalf("expected CleanText <= 300 bytes, got %d", len(page.CleanText))
	}
}
