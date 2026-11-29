package validator

import (
	"fmt"
	"math"
	"sistemaTenis/internal/models"
	"strings"
)

// ValidateStructure executa a validação determinística de estrutura e limites
// antes de qualquer chamada de LLM ou atribuição de ratings na Etapa 4.
func ValidateStructure(sneaker models.Tenis) error {
	if strings.TrimSpace(sneaker.Name) == "" {
		return fmt.Errorf("nome do tênis é obrigatório")
	}

	if sneaker.Dimensions != nil {
		dims := []struct {
			name string
			val  float64
		}{
			{"length_mm", sneaker.Dimensions.LengthMM},
			{"width_mm", sneaker.Dimensions.WidthMM},
			{"height_mm", sneaker.Dimensions.HeightMM},
			{"foam_height_mm", sneaker.Dimensions.FoamHeightMM},
		}
		for _, d := range dims {
			if math.IsNaN(d.val) || math.IsInf(d.val, 0) || d.val < 0 {
				return fmt.Errorf("dimensão %s inválida: %.2f (deve ser >= 0)", d.name, d.val)
			}
		}
	}

	if sneaker.TechnicalSpecs == nil {
		return fmt.Errorf("technical_specs é obrigatório")
	}

	specs := sneaker.TechnicalSpecs
	hasRelevantAttr := strings.TrimSpace(specs.CushioningTechnology) != "" ||
		strings.TrimSpace(specs.OutsolePattern) != "" ||
		strings.TrimSpace(specs.MaterialsByPart.Upper) != "" ||
		strings.TrimSpace(specs.MaterialsByPart.Midsole) != "" ||
		strings.TrimSpace(specs.MaterialsByPart.Outsole) != "" ||
		strings.TrimSpace(specs.MaterialsByPart.Lining) != ""

	if !hasRelevantAttr {
		return fmt.Errorf("technical_specs não possui nenhum atributo técnico relevante preenchido")
	}

	return nil
}
