package glossary

import (
	"context"
	"sistemaTenis/internal/models"
	"strings"
	"testing"
)

func TestCuratedGlossaryEntries_CoversAllDomainsAndUniqueKeys(t *testing.T) {
	entries := CuratedGlossaryEntries()
	if len(entries) == 0 {
		t.Fatal("expected non-empty curated glossary entries")
	}

	requiredDomains := map[string]bool{
		DomainMaterials:  false,
		DomainCushioning: false,
		DomainGrip:       false,
		DomainComfort:    false,
		DomainWeight:     false,
		DomainDurability: false,
	}

	seenKeys := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		key := strings.TrimSpace(entry.Key)
		if key == "" {
			t.Fatal("expected every curated glossary entry to have a non-empty canonical key")
		}
		if _, dup := seenKeys[key]; dup {
			t.Fatalf("duplicate canonical key in curated glossary: %q", key)
		}
		seenKeys[key] = struct{}{}

		if strings.TrimSpace(entry.Name) == "" || strings.TrimSpace(entry.Description) == "" {
			t.Fatalf("entry %q missing name or description", key)
		}
		if _, ok := requiredDomains[entry.Domain]; ok {
			requiredDomains[entry.Domain] = true
		}
	}

	for domain, covered := range requiredDomains {
		if !covered {
			t.Errorf("expected curated glossary to cover domain %q", domain)
		}
	}
}

func TestMongoGlossaryRepository_InputValidation(t *testing.T) {
	repo := &MongoGlossaryRepository{}
	ctx := context.Background()

	if err := repo.UpsertEntry(ctx, nil); err == nil {
		t.Fatal("expected error for uninitialized repo / nil entry")
	}
	if _, err := repo.VectorSearch(ctx, []float32{0.1, 0.2}, 5, ""); err == nil {
		t.Fatal("expected error for uninitialized repo / invalid query vector")
	}
	if err := models.ValidateEmbedding(make([]float32, models.EmbeddingDimensions)); err != nil {
		t.Fatalf("expected 768 zero floats to be structurally valid, got %v", err)
	}
}
