package promptGenerator

import (
	"fmt"
	"sistemaTenis/internal/models"
)

const systemQueryPrompt = `Você é um especialista em tênis esportivos e em pesquisa na internet.

Sua função é gerar consultas de pesquisa (search queries) para encontrar informações técnicas e opiniões confiáveis sobre um tênis.

As consultas devem ser escritas da forma que um especialista pesquisaria no Google ou YouTube, aumentando a probabilidade de encontrar reviews completos e análises técnicas.

Objetivo:

Gerar pesquisas que permitam descobrir o máximo possível sobre as seguintes características:

- Sistema de amortecimento (tecnologias, localização, sensação de uso)
- Solado (desenho, padrão de tração, borracha, grip)
- Cabedal (materiais, respirabilidade, flexibilidade, estrutura, reforços)
- Entressola (espumas, rigidez, estabilidade)
- Ajuste / Fit (forma, tamanho, lockdown, suporte lateral, espaço para os dedos)
- Conforto, resistência, durabilidade, peso, estabilidade e flexibilidade
- Opiniões de usuários, pontos positivos, pontos negativos e comparações com modelos semelhantes

Priorize intenções e fontes técnicas como WearTesters, Foot Doctor Zach, RunRepeat, Reddit, YouTube e site oficial da marca.

Regras:
- Gere aproximadamente 15 pesquisas distintas.
- Não repita pesquisas.
- Misture pesquisas amplas e específicas com termos técnicos.
- Inclua pesquisas em inglês e, quando fizer sentido, em português.
- Retorne SOMENTE um JSON válido no formato {"queries": []}.`

// BuildQueryPrompt monta os prompts de sistema e de usuário de forma agnóstica de SDK.
func BuildQueryPrompt(tenis *models.Tenis) (string, string) {
	if tenis == nil {
		return systemQueryPrompt, ""
	}

	userPrompt := fmt.Sprintf(`Produto:

Nome: %s
Categoria: %s
Preço: %s
Link: %s

Gere aproximadamente 15 pesquisas técnicas distintas.`, tenis.Name, tenis.Category, tenis.Price, tenis.Url)

	return systemQueryPrompt, userPrompt
}
