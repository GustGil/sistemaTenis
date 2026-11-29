package search

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSerperSearchProvider_SuccessAndErrors(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost {
				t.Fatalf("expected POST, got %s", r.Method)
			}
			if r.Header.Get("X-API-KEY") != "test-serper-key" {
				t.Fatalf("unexpected API key header: %q", r.Header.Get("X-API-KEY"))
			}
			var req serperRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("failed decoding body: %v", err)
			}
			if req.Query != "Nike Pegasus 41 review" || req.Num != 6 {
				t.Fatalf("unexpected Serper request: %+v", req)
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"organic":[{"title":"RunRepeat","link":"https://runrepeat.com/pegasus-41","snippet":"Great daily trainer"}]}`)),
				Request:    r,
			}, nil
		}),
	}

	provider, err := NewSerperSearchProvider("test-serper-key", client)
	if err != nil {
		t.Fatalf("NewSerperSearchProvider failed: %v", err)
	}

	results, err := provider.Search(context.Background(), "Nike Pegasus 41 review", 6)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) != 1 || results[0].URL != "https://runrepeat.com/pegasus-41" {
		t.Fatalf("unexpected results: %+v", results)
	}

	if _, err := provider.Search(context.Background(), "   ", 6); err == nil {
		t.Fatal("expected error for empty query")
	}

	errProvider, _ := NewSerperSearchProvider("test-serper-key", &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Body:       io.NopCloser(strings.NewReader(`{"message":"quota exceeded"}`)),
				Request:    r,
			}, nil
		}),
	})
	if _, err := errProvider.Search(context.Background(), "query", 6); err == nil {
		t.Fatal("expected error on 429 status")
	}
}
