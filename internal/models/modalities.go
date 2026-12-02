package models

import "strings"

const (
	ModalityRoadRunning  = "road_running"
	ModalityTrailRunning = "trail_running"
	ModalityBasketball   = "basketball"
	ModalityTrainingGym  = "training_gym"
	ModalityTennisCourt  = "tennis_court"
	ModalityVolleyball   = "volleyball"
	ModalityCasualDaily  = "casual_daily"
)

// ModalityDefinition descreve uma modalidade esportiva padronizada do catálogo.
type ModalityDefinition struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

// StandardModalities lista todas as modalidades padronizadas suportadas pela plataforma.
var StandardModalities = []ModalityDefinition{
	{Slug: ModalityRoadRunning, Label: "Corrida de Rua"},
	{Slug: ModalityTrailRunning, Label: "Trail Running"},
	{Slug: ModalityBasketball, Label: "Basquete"},
	{Slug: ModalityTrainingGym, Label: "Treino / Academia"},
	{Slug: ModalityTennisCourt, Label: "Tênis / Quadra"},
	{Slug: ModalityVolleyball, Label: "Vôlei"},
	{Slug: ModalityCasualDaily, Label: "Casual / Uso Diário"},
}

var modalityAliases = map[string]string{
	"road_running":        ModalityRoadRunning,
	"road running":        ModalityRoadRunning,
	"corrida de rua":      ModalityRoadRunning,
	"corrida":             ModalityRoadRunning,
	"running":             ModalityRoadRunning,
	"marathon":            ModalityRoadRunning,
	"maratona":            ModalityRoadRunning,
	"trail_running":       ModalityTrailRunning,
	"trail running":       ModalityTrailRunning,
	"trail":               ModalityTrailRunning,
	"trilha":              ModalityTrailRunning,
	"basketball":          ModalityBasketball,
	"basquete":            ModalityBasketball,
	"training_gym":        ModalityTrainingGym,
	"training / gym":      ModalityTrainingGym,
	"training":            ModalityTrainingGym,
	"treino / academia":   ModalityTrainingGym,
	"treino":              ModalityTrainingGym,
	"academia":            ModalityTrainingGym,
	"crossfit":            ModalityTrainingGym,
	"tennis_court":        ModalityTennisCourt,
	"tennis":              ModalityTennisCourt,
	"tênis / quadra":      ModalityTennisCourt,
	"tenis / quadra":      ModalityTennisCourt,
	"quadra":              ModalityTennisCourt,
	"volleyball":          ModalityVolleyball,
	"vôlei":               ModalityVolleyball,
	"volei":               ModalityVolleyball,
	"casual_daily":        ModalityCasualDaily,
	"casual / uso diário": ModalityCasualDaily,
	"casual / uso diario": ModalityCasualDaily,
	"casual":              ModalityCasualDaily,
	"uso diário":          ModalityCasualDaily,
	"uso diario":          ModalityCasualDaily,
	"lifestyle":           ModalityCasualDaily,
}

// NormalizeModality converte um nome livre ou slug para o slug canônico, retornando "" se desconhecido.
func NormalizeModality(raw string) string {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" {
		return ""
	}
	if slug, ok := modalityAliases[key]; ok {
		return slug
	}
	for _, m := range StandardModalities {
		if strings.Contains(key, m.Slug) || strings.Contains(key, strings.ToLower(m.Label)) {
			return m.Slug
		}
	}
	return ""
}

// NormalizeModalities normaliza e remove duplicatas de uma lista de modalidades.
func NormalizeModalities(rawList []string) []string {
	if len(rawList) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(rawList))
	out := make([]string, 0, len(rawList))
	for _, raw := range rawList {
		slug := NormalizeModality(raw)
		if slug == "" {
			continue
		}
		if _, dup := seen[slug]; dup {
			continue
		}
		seen[slug] = struct{}{}
		out = append(out, slug)
	}
	return out
}

