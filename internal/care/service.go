package care

import (
	"context"
	"sistemaTenis/internal/models"
)

// Service encapsula as regras de consulta dos guias de cuidado.
type Service struct {
	repo CareGuideRepository
}

// NewService cria uma instância do serviço de guias de cuidado.
func NewService(repo CareGuideRepository) *Service {
	return &Service{repo: repo}
}

// ListGuides retorna os guias de cuidado com filtro opcional por material.
func (s *Service) ListGuides(ctx context.Context, material string) ([]models.CareGuide, error) {
	return s.repo.List(ctx, material)
}
