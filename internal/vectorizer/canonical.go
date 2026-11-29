package vectorizer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sistemaTenis/internal/models"
	"strings"
)

// BuildSneakerEmbeddingText constrói uma representação textual canônica e determinística
// dos dados consolidados do tênis para geração de embedding semântico (768 dimensões).
func BuildSneakerEmbeddingText(sneaker models.Tenis) (string, error) {
	name := strings.TrimSpace(sneaker.Name)
	if name == "" {
		return "", fmt.Errorf("nome do tênis é obrigatório para construir texto canônico")
	}

	parts := []string{fmt.Sprintf("Tênis: %s", name)}
	if brand := strings.TrimSpace(sneaker.Brand); brand != "" {
		parts = append(parts, fmt.Sprintf("Marca: %s", brand))
	}
	if category := strings.TrimSpace(sneaker.Category); category != "" {
		parts = append(parts, fmt.Sprintf("Categoria: %s", category))
	}

	if sneaker.TechnicalSpecs != nil {
		specs := sneaker.TechnicalSpecs
		if tech := strings.TrimSpace(specs.CushioningTechnology); tech != "" {
			parts = append(parts, fmt.Sprintf("Tecnologia de amortecimento: %s", tech))
		}
		if pattern := strings.TrimSpace(specs.OutsolePattern); pattern != "" {
			parts = append(parts, fmt.Sprintf("Padrão do solado: %s", pattern))
		}
		if upper := strings.TrimSpace(specs.MaterialsByPart.Upper); upper != "" {
			parts = append(parts, fmt.Sprintf("Material do cabedal: %s", upper))
		}
		if midsole := strings.TrimSpace(specs.MaterialsByPart.Midsole); midsole != "" {
			parts = append(parts, fmt.Sprintf("Material da entressola: %s", midsole))
		}
		if outsole := strings.TrimSpace(specs.MaterialsByPart.Outsole); outsole != "" {
			parts = append(parts, fmt.Sprintf("Material do solado: %s", outsole))
		}
		if lining := strings.TrimSpace(specs.MaterialsByPart.Lining); lining != "" {
			parts = append(parts, fmt.Sprintf("Material do forro: %s", lining))
		}
	}

	if sneaker.Dimensions != nil {
		var dimParts []string
		if sneaker.Dimensions.LengthMM > 0 {
			dimParts = append(dimParts, fmt.Sprintf("comprimento %.1fmm", sneaker.Dimensions.LengthMM))
		}
		if sneaker.Dimensions.WidthMM > 0 {
			dimParts = append(dimParts, fmt.Sprintf("largura %.1fmm", sneaker.Dimensions.WidthMM))
		}
		if sneaker.Dimensions.HeightMM > 0 {
			dimParts = append(dimParts, fmt.Sprintf("altura %.1fmm", sneaker.Dimensions.HeightMM))
		}
		if sneaker.Dimensions.FoamHeightMM > 0 {
			dimParts = append(dimParts, fmt.Sprintf("altura de espuma %.1fmm", sneaker.Dimensions.FoamHeightMM))
		}
		if len(dimParts) > 0 {
			parts = append(parts, fmt.Sprintf("Dimensões: %s", strings.Join(dimParts, ", ")))
		}
	}

	if sneaker.Ratings != nil {
		parts = append(parts, fmt.Sprintf(
			"Ratings (0-100): amortecimento %d, aderência %d, conforto %d, leveza %d, durabilidade %d",
			sneaker.Ratings.Cushioning,
			sneaker.Ratings.Grip,
			sneaker.Ratings.Comfort,
			sneaker.Ratings.Weight,
			sneaker.Ratings.Durability,
		))
	}

	return strings.Join(parts, "\n"), nil
}

// BuildGlossaryEmbeddingText constrói o texto canônico determinístico de uma entrada do glossário.
func BuildGlossaryEmbeddingText(entry models.TechnologyGlossaryEntry) (string, error) {
	name := strings.TrimSpace(entry.Name)
	desc := strings.TrimSpace(entry.Description)
	if name == "" || desc == "" {
		return "", fmt.Errorf("nome e descrição são obrigatórios para entrada do glossário")
	}

	domain := strings.TrimSpace(entry.Domain)
	if domain == "" {
		return fmt.Sprintf("Tecnologia: %s\nDescrição: %s", name, desc), nil
	}
	return fmt.Sprintf("Domínio: %s\nTecnologia: %s\nDescrição: %s", domain, name, desc), nil
}

// ComputeContentHash gera um hash SHA-256 determinístico para detecção idempotente de alterações.
func ComputeContentHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
