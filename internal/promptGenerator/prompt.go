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
- Modalidade(s) esportiva(s) recomendada(s), perfil de uso ("ideal para") e atletas profissionais ou conhecidos que usam o modelo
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

// BuildExtractionPrompt retorna as instruções de sistema para extração técnica e editorial enriquecida.
func BuildExtractionPrompt() string {
	return `Você é um engenheiro especialista e auditor técnico de calçados esportivos.
Em UMA ÚNICA análise das fontes fornecidas:
1. Extraia os atributos técnicos estruturados do tênis (dimensions em milímetros; technical_specs com cushioning_technology, outsole_pattern e materials_by_part para upper, midsole, outsole, lining). Use 0 ou string vazia APENAS para campos não mencionados nas fontes. Nunca invente dados.
2. Extraia campos editoriais e de posicionamento quando sustentados pelas fontes:
   - editorial_description: resumo técnico editorial conciso (2 a 4 frases) sobre proposta, sensação e destaque do modelo.
   - ideal_for: frase direta descrevendo para qual tipo de atleta/uso o tênis é ideal ("Tênis ideal para...").
   - modalities: lista com 1 a 3 slugs canônicos entre ["road_running","trail_running","basketball","training_gym","tennis_court","volleyball","casual_daily"].
   - athletes: até 4 atletas reais citados nas fontes usando o modelo (name, sport, note, photo_url opcional). Nunca invente atletas.
3. Extraia até 8 evidências textuais curtas em source_snippets (field, source_url, snippet com no máximo 240 caracteres copiados ou resumidos fielmente da fonte correspondente).
4. Avalie a extração em evaluation (approved, reason, missing_fields):
   - APROVE (approved=true) se as fontes comprovarem pelo menos: cushioning_technology, ao menos 2 materiais principais (entre upper, midsole ou outsole) e no mínimo 1 evidência factual em source_snippets fiel ao texto, sem contradições.
   - Campos complementares (dimensions em mm como length_mm/width_mm/height_mm/foam_height_mm, outsole_pattern, lining, editorial_description, ideal_for, modalities e athletes) devem ser preenchidos quando constarem nas fontes, mas sua omissão pelo fabricante NÃO deve causar reprovação.
   - REPROVE (approved=false) apenas se faltar cushioning_technology, se houver menos de 2 materiais principais comprovados ou se os textos não pertencerem ao modelo pesquisado.`
}
