package settings

import (
	"sistemaTenis/internal/models"
	"testing"
)

func TestValidateAndNormalize(t *testing.T) {
	if _, err := ValidateAndNormalize(models.SystemSettings{SimilarityThreshold: 0.10}); err == nil {
		t.Fatal("expected error for threshold < 0.30")
	}
	if _, err := ValidateAndNormalize(models.SystemSettings{SimilarityThreshold: 0.99}); err == nil {
		t.Fatal("expected error for threshold > 0.95")
	}

	got, err := ValidateAndNormalize(models.SystemSettings{
		SimilarityThreshold: 0.82,
		CommercialPriorities: []models.BrandPriorityRule{
			{Brand: " Asics ", BoostWeight: 0.08, Active: true},
			{Brand: "asics", BoostWeight: 0.20, Active: false},
			{Brand: "Nike", BoostWeight: 0.90, Active: true},
		},
		UpdatedBy: " admin@trainki.com ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != models.RuntimeGuardrailsSettingsID {
		t.Fatalf("expected singleton ID, got %q", got.ID)
	}
	if len(got.CommercialPriorities) != 2 {
		t.Fatalf("expected deduplicated 2 brand rules, got %d", len(got.CommercialPriorities))
	}
	if got.CommercialPriorities[1].BoostWeight != 0.25 {
		t.Fatalf("expected boost capped at 0.25, got %v", got.CommercialPriorities[1].BoostWeight)
	}
	if got.UpdatedBy != "admin@trainki.com" {
		t.Fatalf("expected trimmed updated_by, got %q", got.UpdatedBy)
	}
}
