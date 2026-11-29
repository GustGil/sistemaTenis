package crawler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type handlerRoundTripper struct {
	handler http.Handler
}

func (h handlerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}

func TestNormalizeURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"  HTTPS://www.Nike.com/t/pegasus-41-shoe/#section ", "https://www.nike.com/t/pegasus-41-shoe"},
		{"https://www.nike.com/t/pegasus-41-shoe/", "https://www.nike.com/t/pegasus-41-shoe"},
		{"https://www.nike.com/", "https://www.nike.com/"},
		{"not-a-url", ""},
		{"   ", ""},
	}

	for _, tc := range cases {
		if got := NormalizeURL(tc.in); got != tc.want {
			t.Errorf("NormalizeURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCrawler_CrawlNormalizesDeduplicatesAndSkipsKnown(t *testing.T) {
	baseURL := "https://test.nike.local"
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/w/running":
			_, _ = fmt.Fprintf(w, `<html><body>
				<a href="/w/basketball">Basketball</a>
				<a href="/t/new-shoe-1/#color1">Shoe 1 frag</a>
				<a href="/t/new-shoe-1/">Shoe 1 dup</a>
				<a href="/t/known-shoe/">Known Shoe</a>
				<a href="https://other-domain.example/t/external-shoe">External</a>
			</body></html>`)
		case "/w/basketball":
			_, _ = fmt.Fprintf(w, `<html><body>
				<a href="/t/new-shoe-2">Shoe 2</a>
			</body></html>`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	knownURL := NormalizeURL(baseURL + "/t/known-shoe/")
	cr, err := NewCrawler(Config{
		StartURL:       baseURL + "/w/running",
		AllowedDomains: []string{"test.nike.local"},
		MaxPages:       10,
		HTTPTransport:  handlerRoundTripper{handler: mux},
		KnownURLs: map[string]struct{}{
			knownURL: {},
		},
	})
	if err != nil {
		t.Fatalf("NewCrawler failed: %v", err)
	}

	got, err := cr.Crawl(context.Background())
	if err != nil {
		t.Fatalf("Crawl failed: %v", err)
	}

	want1 := baseURL + "/t/new-shoe-1"
	want2 := baseURL + "/t/new-shoe-2"
	if len(got) != 2 || got[0] != want1 || got[1] != want2 {
		t.Fatalf("expected [%s, %s], got %v", want1, want2, got)
	}
}

func TestCrawler_RespectsMaxPagesAndIsolatesRuns(t *testing.T) {
	baseURL := "https://test.nike.local"
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/w/start":
			_, _ = fmt.Fprint(w, `<html><body><a href="/w/page2">P2</a><a href="/t/shoe-a">A</a></body></html>`)
		case "/w/page2":
			_, _ = fmt.Fprint(w, `<html><body><a href="/t/shoe-b">B</a></body></html>`)
		case "/w/isolated":
			_, _ = fmt.Fprint(w, `<html><body><a href="/t/shoe-c">C</a></body></html>`)
		}
	})

	// Execução 1: MaxPages=1 visita apenas /w/start, não alcança /w/page2.
	cr1, err := NewCrawler(Config{
		StartURL:       baseURL + "/w/start",
		AllowedDomains: []string{"test.nike.local"},
		MaxPages:       1,
		HTTPTransport:  handlerRoundTripper{handler: mux},
	})
	if err != nil {
		t.Fatalf("NewCrawler 1 failed: %v", err)
	}
	got1, err := cr1.Crawl(context.Background())
	if err != nil {
		t.Fatalf("Crawl 1 failed: %v", err)
	}
	if len(got1) != 1 || !strings.HasSuffix(got1[0], "/t/shoe-a") {
		t.Fatalf("expected only shoe-a with MaxPages=1, got %v", got1)
	}

	// Execução 2: instância independente não herda contadores nem resultados da Execução 1.
	cr2, err := NewCrawler(Config{
		StartURL:       baseURL + "/w/isolated",
		AllowedDomains: []string{"test.nike.local"},
		MaxPages:       5,
		HTTPTransport:  handlerRoundTripper{handler: mux},
	})
	if err != nil {
		t.Fatalf("NewCrawler 2 failed: %v", err)
	}
	got2, err := cr2.Crawl(context.Background())
	if err != nil {
		t.Fatalf("Crawl 2 failed: %v", err)
	}
	if len(got2) != 1 || !strings.HasSuffix(got2[0], "/t/shoe-c") {
		t.Fatalf("expected only shoe-c in isolated run 2, got %v", got2)
	}
}
