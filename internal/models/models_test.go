package models

import (
	"math"
	"strings"
	"testing"
)

func TestRatings_Validate(t *testing.T) {
	valid := Ratings{Cushioning: 90, Grip: 85, Comfort: 88, Weight: 76, Durability: 92}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid ratings, got %v", err)
	}

	zeros := Ratings{}
	if err := zeros.Validate(); err != nil {
		t.Fatalf("expected 0 boundary ratings to be valid, got %v", err)
	}

	invalidNeg := Ratings{Cushioning: -1, Grip: 50, Comfort: 50, Weight: 50, Durability: 50}
	if err := invalidNeg.Validate(); err == nil {
		t.Fatal("expected error for negative rating")
	}

	invalidHigh := Ratings{Cushioning: 50, Grip: 101, Comfort: 50, Weight: 50, Durability: 50}
	if err := invalidHigh.Validate(); err == nil {
		t.Fatal("expected error for rating > 100")
	}
}

func TestValidateEmbedding(t *testing.T) {
	vec := make([]float32, EmbeddingDimensions)
	if err := ValidateEmbedding(vec); err != nil {
		t.Fatalf("expected valid 768d vector, got %v", err)
	}

	if err := ValidateEmbedding([]float32{1, 2, 3}); err == nil {
		t.Fatal("expected error for wrong vector dimensions")
	}

	vec[0] = float32(math.NaN())
	if err := ValidateEmbedding(vec); err == nil {
		t.Fatal("expected error for NaN in vector")
	}
}

func TestNormalizeSourceSnippets(t *testing.T) {
	if got := NormalizeSourceSnippets(nil); got != nil {
		t.Fatalf("expected nil for empty input, got %+v", got)
	}

	longText := strings.Repeat("X", 300)
	input := make([]SourceEvidence, 0, 10)
	input = append(input, SourceEvidence{Field: "", Snippet: ""}) // deve ser ignorado
	for i := 0; i < 10; i++ {
		input = append(input, SourceEvidence{
			Field:     "midsole",
			SourceURL: "https://runrepeat.com/shoe",
			Snippet:   longText,
		})
	}

	normalized := NormalizeSourceSnippets(input)
	if len(normalized) != MaxSourceSnippets {
		t.Fatalf("expected capped at %d snippets, got %d", MaxSourceSnippets, len(normalized))
	}
	for _, s := range normalized {
		if len([]rune(s.Snippet)) != MaxSourceSnippetLength {
			t.Fatalf("expected snippet truncated to %d runes, got %d", MaxSourceSnippetLength, len([]rune(s.Snippet)))
		}
	}
}
