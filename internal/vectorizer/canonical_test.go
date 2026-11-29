package vectorizer

import (
	"sistemaTenis/internal/models"
	"strings"
	"testing"
)

func TestBuildSneakerEmbeddingText_DeterministicAndOmitsEmpty(t *testing.T) {
	sneaker := models.Tenis{
		Name:     "Nike Pegasus 41",
		Brand:    "Nike",
		Category: "Corrida",
		Dimensions: &models.Dimensions{
			LengthMM:     285,
			FoamHeightMM: 37,
		},
		TechnicalSpecs: &models.TechnicalSpecs{
			CushioningTechnology: "ReactX + Air Zoom",
			OutsolePattern:       "waffle",
			MaterialsByPart: models.MaterialsByPart{
				Upper:   "Engineered Mesh",
				Midsole: "ReactX Foam",
			},
		},
		Ratings: &models.Ratings{
			Cushioning: 88,
			Grip:       84,
			Comfort:    90,
			Weight:     79,
			Durability: 85,
		},
	}

	first, err := BuildSneakerEmbeddingText(sneaker)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	second, err := BuildSneakerEmbeddingText(sneaker)
	if err != nil {
		t.Fatalf("expected no error on second call, got %v", err)
	}
	if first != second {
		t.Fatalf("expected deterministic output, got:\n%s\nvs\n%s", first, second)
	}
	if !strings.Contains(first, "ReactX + Air Zoom") || !strings.Contains(first, "amortecimento 88") {
		t.Fatalf("expected specs and ratings in canonical text, got:\n%s", first)
	}
	if strings.Contains(first, "forro") {
		t.Fatalf("expected empty lining to be omitted, got:\n%s", first)
	}

	if _, err := BuildSneakerEmbeddingText(models.Tenis{Name: "  "}); err == nil {
		t.Fatal("expected error for empty sneaker name")
	}
}

func TestBuildGlossaryEmbeddingText_AndHash(t *testing.T) {
	entry := models.TechnologyGlossaryEntry{
		Key:         "cushioning-zoomx",
		Name:        "Nike ZoomX",
		Domain:      "cushioning",
		Description: "Espuma Pebax ultraleve com alto retorno de energia.",
	}
	text, err := BuildGlossaryEmbeddingText(entry)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(text, "cushioning") || !strings.Contains(text, "Nike ZoomX") {
		t.Fatalf("unexpected glossary text: %q", text)
	}
	if ComputeContentHash(text) != ComputeContentHash(text) {
		t.Fatal("expected deterministic content hash")
	}
	if _, err := BuildGlossaryEmbeddingText(models.TechnologyGlossaryEntry{Name: "X"}); err == nil {
		t.Fatal("expected error when description is empty")
	}
}
