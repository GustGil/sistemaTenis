package glossary

import "sistemaTenis/internal/models"

const (
	DomainMaterials  = "materials"
	DomainCushioning = "cushioning"
	DomainGrip       = "grip"
	DomainComfort    = "comfort"
	DomainWeight     = "weight"
	DomainDurability = "durability"
)

// CuratedGlossaryEntries retorna a base curada e versionada do glossário de tecnologias
// cobrindo materiais, amortecimento, aderência (grip), conforto, peso e durabilidade.
func CuratedGlossaryEntries() []models.TechnologyGlossaryEntry {
	return []models.TechnologyGlossaryEntry{
		{
			Key:         "materials-engineered-mesh",
			Name:        "Engineered Mesh",
			Domain:      DomainMaterials,
			Description: "Malha técnica projetada com zonas variáveis de trama para combinar ventilação, suporte estrutural e flexibilidade no cabedal.",
		},
		{
			Key:         "materials-carbon-fiber-plate",
			Name:        "Placa de Fibra de Carbono",
			Domain:      DomainMaterials,
			Description: "Lâmina rígida inserida na entressola para aumentar a rigidez longitudinal, estabilidade em alta velocidade e propulsão na passada.",
		},
		{
			Key:         "cushioning-pebax-superfoam",
			Name:        "Superespuma Pebax (ZoomX / FF Turbo)",
			Domain:      DomainCushioning,
			Description: "Entressola de poliamida elastomérica ultraleve com altíssimo retorno de energia e absorção de impacto para corridas longas e provas.",
		},
		{
			Key:         "cushioning-nitrogen-eva",
			Name:        "EVA Infundido com Nitrogênio",
			Domain:      DomainCushioning,
			Description: "Espuma de EVA expandida com nitrogênio supercrítico que oferece maciez responsiva, estabilidade e consistência térmica.",
		},
		{
			Key:         "grip-continental-wet-rubber",
			Name:        "Borracha de Alta Aderência (Piso Molhado)",
			Domain:      DomainGrip,
			Description: "Composto de borracha de alto coeficiente de atrito combinado a sulcos multidirecionais para tração segura em asfalto seco ou molhado.",
		},
		{
			Key:         "grip-trail-lugs-vibram",
			Name:        "Solado com Travas Multidirecionais (Trail)",
			Domain:      DomainGrip,
			Description: "Cravos profundos em borracha aderente projetados para frenagem e tração em terra, lama, cascalho e rochas molhadas.",
		},
		{
			Key:         "comfort-plush-collar-gusseted-tongue",
			Name:        "Colarinho Acolchoado e Língua Integrada",
			Domain:      DomainComfort,
			Description: "Construção interna anatômica com espuma de memória no calcanhar e língua presa às laterais para reduzir atrito, pontos de pressão e deslizamento.",
		},
		{
			Key:         "comfort-wide-toebox-fit",
			Name:        "Antepe Anatômico Amplo",
			Domain:      DomainComfort,
			Description: "Modelagem com maior espaço na região dos dedos para acomodar expansão natural do pé em treinos prolongados e pés largos.",
		},
		{
			Key:         "weight-ultralight-racing",
			Name:        "Construção Ultraleve de Competição",
			Domain:      DomainWeight,
			Description: "Redução máxima de massa no cabedal e na borracha exposta do solado para minimizar gasto energético em ritmo forte e maratonas.",
		},
		{
			Key:         "weight-daily-trainer-balance",
			Name:        "Equilíbrio Peso-Proteção para Treino Diário",
			Domain:      DomainWeight,
			Description: "Estrutura intermediária que equilibra leveza suficiente para rodagens ágeis com volume de espuma protetor para uso frequente.",
		},
		{
			Key:         "durability-high-abrasion-carbon-rubber",
			Name:        "Borracha de Carbono de Alta Abrasão",
			Domain:      DomainDurability,
			Description: "Reforço de borracha densa aplicado nas zonas de maior impacto do calcanhar e antepé para prolongar a vida útil do solado em alta quilometragem.",
		},
		{
			Key:         "durability-reinforced-ripstop-upper",
			Name:        "Cabedal Ripstop Reforçado",
			Domain:      DomainDurability,
			Description: "Tecido tramado em grade resistente a rasgos e deformações, ideal para treinos intensos, academia e trilhas exigentes.",
		},
	}
}
