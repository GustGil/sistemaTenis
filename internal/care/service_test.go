package care

import (
	"context"
	"sistemaTenis/internal/models"
	"strings"
	"testing"
)

type fakeCareGuideRepo struct {
	items []models.CareGuide
}

func (f fakeCareGuideRepo) EnsureIndexes(context.Context) error { return nil }

func (f fakeCareGuideRepo) List(_ context.Context, material string) ([]models.CareGuide, error) {
	clean := strings.ToLower(strings.TrimSpace(material))
	if clean == "" {
		return f.items, nil
	}
	var out []models.CareGuide
	for _, item := range f.items {
		if strings.ToLower(item.Material) == clean {
			out = append(out, item)
		}
	}
	return out, nil
}

func TestCareServiceAndRepositoryValidation(t *testing.T) {
	nilRepo := NewMongoCareRepository(nil)
	if err := nilRepo.EnsureIndexes(context.Background()); err == nil {
		t.Fatal("expected error on nil MongoCareRepository.EnsureIndexes")
	}
	if _, err := nilRepo.List(context.Background(), "mesh"); err == nil {
		t.Fatal("expected error on nil MongoCareRepository.List")
	}

	svc := NewService(fakeCareGuideRepo{
		items: []models.CareGuide{
			{Material: "mesh", Title: "Limpeza de Mesh"},
			{Material: "suede", Title: "Limpeza de Camurça"},
		},
	})

	all, err := svc.ListGuides(context.Background(), "")
	if err != nil || len(all) != 2 {
		t.Fatalf("expected 2 guides, got len=%d err=%v", len(all), err)
	}

	meshOnly, err := svc.ListGuides(context.Background(), "  MESH ")
	if err != nil || len(meshOnly) != 1 || meshOnly[0].Material != "mesh" {
		t.Fatalf("expected 1 mesh guide, got %+v err=%v", meshOnly, err)
	}
}
