package search

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGoogleCustomSearchProvider_Search(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Query().Get("q") == "error" {
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Body:       io.NopCloser(strings.NewReader("quota exceeded")),
					Request:    r,
				}, nil
			}
			body := `{"items":[{"title":"RunRepeat Review","link":"https://runrepeat.com/nike-pegasus-41","snippet":"Great cushion"}]}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    r,
			}, nil
		}),
	}

	provider, err := NewGoogleCustomSearchProvider("api-key", "cx-id", client)
	if err != nil {
		t.Fatalf("NewGoogleCustomSearchProvider failed: %v", err)
	}

	results, err := provider.Search(context.Background(), "Nike Pegasus 41 review", 5)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 1 || results[0].URL != "https://runrepeat.com/nike-pegasus-41" {
		t.Fatalf("unexpected search results: %+v", results)
	}

	if _, err := provider.Search(context.Background(), "   ", 5); err == nil {
		t.Fatal("expected error for empty query")
	}

	if _, err := provider.Search(context.Background(), "error", 5); err == nil {
		t.Fatal("expected error on 429 response")
	}
}
