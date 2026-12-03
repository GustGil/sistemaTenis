package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/promptGenerator"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/genai"
)

const (
	DefaultGeminiModel         = "gemini-3.1-pro-preview"
	DefaultFallbackGeminiModel = "gemini-2.5-flash"
	DefaultEmbeddingModel      = "gemini-embedding-001"
	DefaultMaxRPM              = 14
)

// GeminiProvider implementa LLMProvider usando o SDK oficial do Google Gemini
// com Structured Outputs obrigatórios (JSON Schema).
type GeminiProvider struct {
	client         *genai.Client
	model          string
	embeddingModel string
	rpmMu          sync.Mutex
	minInterval    time.Duration
	nextAllowed    time.Time
}

type queryResponsePayload struct {
	Queries []string `json:"queries"`
}

// NewGeminiProvider cria um provedor Gemini autenticado via apiKey.
func NewGeminiProvider(ctx context.Context, apiKey, model string) (*GeminiProvider, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY não configurada")
	}
	if strings.TrimSpace(model) == "" {
		model = DefaultGeminiModel
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao inicializar cliente Gemini: %w", err)
	}

	p := &GeminiProvider{
		client:         client,
		model:          model,
		embeddingModel: DefaultEmbeddingModel,
		minInterval:    time.Minute / DefaultMaxRPM,
	}
	if rawRPM := strings.TrimSpace(os.Getenv("GEMINI_RPM")); rawRPM != "" {
		if rpm, err := strconv.Atoi(rawRPM); err == nil {
			p.SetMaxRPM(rpm)
		}
	}
	return p, nil
}

// SetMaxRPM configura o limite de requisições por minuto (<= 0 desativa o limitador).
func (g *GeminiProvider) SetMaxRPM(rpm int) {
	if g == nil {
		return
	}
	g.rpmMu.Lock()
	defer g.rpmMu.Unlock()
	if rpm <= 0 {
		g.minInterval = 0
		return
	}
	g.minInterval = time.Minute / time.Duration(rpm)
}

// SetEmbeddingModel permite configurar o modelo de embeddings utilizado por EmbedText.
func (g *GeminiProvider) SetEmbeddingModel(model string) {
	if g == nil {
		return
	}
	if trimmed := strings.TrimSpace(model); trimmed != "" {
		g.embeddingModel = trimmed
	}
}

// GenerateSearchQueries solicita ao Gemini uma lista estruturada de queries de pesquisa para o tênis.
func (g *GeminiProvider) GenerateSearchQueries(ctx context.Context, sneaker models.Tenis) ([]string, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}

	sysPrompt, userPrompt := promptGenerator.BuildQueryPrompt(&sneaker)
	minItems := int64(1)
	minLen := int64(3)

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"queries": {
					Type:        genai.TypeArray,
					Description: "Lista de consultas de pesquisa técnica sobre o tênis",
					MinItems:    &minItems,
					Items: &genai.Schema{
						Type:      genai.TypeString,
						MinLength: &minLen,
					},
				},
			},
			Required: []string{"queries"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na chamada ao Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini")
	}

	return ParseQueriesResponse(resp.Text())
}

// ParseQueriesResponse valida e extrai a lista de queries do JSON retornado pelo LLM.
func ParseQueriesResponse(rawJSON string) ([]string, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia do LLM")
	}

	var payload queryResponsePayload
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return nil, fmt.Errorf("falha ao decodificar JSON estruturado de queries: %w", err)
	}
	if len(payload.Queries) == 0 {
		return nil, fmt.Errorf("lista de queries retornada pelo LLM está vazia")
	}

	return payload.Queries, nil
}

// ExtractTechnicalSpecs extrai dimensions e technical_specs do texto limpo das fontes usando JSON Schema estrito.
func (g *GeminiProvider) ExtractTechnicalSpecs(ctx context.Context, sneaker models.Tenis, cleanTexts []string) (*models.ExtractedSpecs, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}
	if len(cleanTexts) == 0 {
		return nil, fmt.Errorf("nenhum texto limpo fornecido para extração")
	}

	sysPrompt := `Você é um engenheiro especialista em calçados esportivos.
Extraia EXCLUSIVAMENTE com base nos textos fornecidos as dimensões e especificações técnicas do tênis.
Se uma medida numérica não estiver presente nos textos, use 0. Não invente dados.`

	userPrompt := fmt.Sprintf("Tênis: %s (%s)\n\nFontes:\n%s",
		sneaker.Name, sneaker.Category, strings.Join(cleanTexts, "\n---\n"))

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"dimensions": {
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"length_mm":      {Type: genai.TypeNumber},
						"width_mm":       {Type: genai.TypeNumber},
						"height_mm":      {Type: genai.TypeNumber},
						"foam_height_mm": {Type: genai.TypeNumber},
					},
				},
				"technical_specs": {
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"cushioning_technology": {Type: genai.TypeString},
						"outsole_pattern":       {Type: genai.TypeString},
						"materials_by_part": {
							Type: genai.TypeObject,
							Properties: map[string]*genai.Schema{
								"upper":   {Type: genai.TypeString},
								"midsole": {Type: genai.TypeString},
								"outsole": {Type: genai.TypeString},
								"lining":  {Type: genai.TypeString},
							},
						},
					},
					Required: []string{"cushioning_technology", "outsole_pattern", "materials_by_part"},
				},
			},
			Required: []string{"dimensions", "technical_specs"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na extração técnica via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini na extração")
	}

	return ParseExtractedSpecsResponse(resp.Text())
}

// ParseExtractedSpecsResponse valida e decodifica o JSON de especificações técnicas extraídas.
func ParseExtractedSpecsResponse(rawJSON string) (*models.ExtractedSpecs, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia na extração técnica")
	}

	var specs models.ExtractedSpecs
	if err := json.Unmarshal([]byte(trimmed), &specs); err != nil {
		return nil, fmt.Errorf("falha ao decodificar ExtractedSpecs: %w", err)
	}
	if strings.TrimSpace(specs.TechnicalSpecs.CushioningTechnology) == "" &&
		strings.TrimSpace(specs.TechnicalSpecs.MaterialsByPart.Upper) == "" &&
		strings.TrimSpace(specs.TechnicalSpecs.MaterialsByPart.Midsole) == "" {
		return nil, fmt.Errorf("extração técnica vazia sem atributos relevantes")
	}

	return &specs, nil
}

// EvaluateExtraction executa a autoavaliação agêntica comparando os atributos extraídos com as fontes.
func (g *GeminiProvider) EvaluateExtraction(ctx context.Context, sneaker models.Tenis, specs *models.ExtractedSpecs, cleanTexts []string) (*models.EvaluationOutcome, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}
	if specs == nil {
		return nil, fmt.Errorf("specs não podem ser nil na avaliação")
	}

	specsJSON, err := json.Marshal(specs)
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar specs para avaliação: %w", err)
	}

	sysPrompt := `Você é um auditor técnico rigoroso de dados de calçados esportivos.
Compare os dados estruturados extraídos com os textos das fontes.
Aprove (approved=true) somente se os dados forem consistentes com as fontes e contiverem informações técnicas úteis.
Se houver alucinações, contradições ou lacunas críticas, reprove (approved=false) explicando o motivo em reason e listando missing_fields.`

	userPrompt := fmt.Sprintf("Tênis: %s (%s)\n\nDados Extraídos:\n%s\n\nFontes:\n%s",
		sneaker.Name, sneaker.Category, string(specsJSON), strings.Join(cleanTexts, "\n---\n"))

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"approved": {Type: genai.TypeBoolean},
				"reason":   {Type: genai.TypeString},
				"missing_fields": {
					Type:  genai.TypeArray,
					Items: &genai.Schema{Type: genai.TypeString},
				},
			},
			Required: []string{"approved", "reason"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na autoavaliação via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini na avaliação")
	}

	return ParseEvaluationResponse(resp.Text())
}

// ParseEvaluationResponse valida e decodifica a decisão estruturada do avaliador agêntico.
func ParseEvaluationResponse(rawJSON string) (*models.EvaluationOutcome, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia na avaliação agêntica")
	}

	var outcome models.EvaluationOutcome
	if err := json.Unmarshal([]byte(trimmed), &outcome); err != nil {
		return nil, fmt.Errorf("falha ao decodificar EvaluationOutcome: %w", err)
	}
	if strings.TrimSpace(outcome.Reason) == "" {
		return nil, fmt.Errorf("avaliação agêntica sem justificativa (reason)")
	}
	return &outcome, nil
}

// ExtractAndEvaluateSpecs executa a extração técnica estruturada, captura de source_snippets e autoavaliação agêntica em 1 única chamada Gemini.
func (g *GeminiProvider) ExtractAndEvaluateSpecs(ctx context.Context, sneaker models.Tenis, pages []FetchedSourceInput) (*models.ExtractionEvaluationResult, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("lista de fontes limpas vazia para extração unificada")
	}

	formattedSources := make([]string, 0, len(pages))
	for i, p := range pages {
		text := strings.TrimSpace(p.CleanText)
		if text == "" {
			continue
		}
		header := fmt.Sprintf("[FONTE %d | URL: %s", i+1, strings.TrimSpace(p.URL))
		if title := strings.TrimSpace(p.Title); title != "" {
			header += fmt.Sprintf(" | TÍTULO: %s", title)
		}
		header += "]"
		formattedSources = append(formattedSources, header+"\n"+text)
	}
	if len(formattedSources) == 0 {
		return nil, fmt.Errorf("nenhuma fonte com texto válido para extração unificada")
	}

	sysPrompt := promptGenerator.BuildExtractionPrompt()

	userPrompt := fmt.Sprintf("Tênis: %s (Categoria: %s, Marca: %s)\n\nFontes Web Coletadas:\n%s",
		sneaker.Name, sneaker.Category, sneaker.Brand, strings.Join(formattedSources, "\n\n---\n\n"))

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"dimensions": {
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"length_mm":      {Type: genai.TypeNumber},
						"width_mm":       {Type: genai.TypeNumber},
						"height_mm":      {Type: genai.TypeNumber},
						"foam_height_mm": {Type: genai.TypeNumber},
					},
				},
				"technical_specs": {
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"cushioning_technology": {Type: genai.TypeString},
						"outsole_pattern":       {Type: genai.TypeString},
						"materials_by_part": {
							Type: genai.TypeObject,
							Properties: map[string]*genai.Schema{
								"upper":   {Type: genai.TypeString},
								"midsole": {Type: genai.TypeString},
								"outsole": {Type: genai.TypeString},
								"lining":  {Type: genai.TypeString},
							},
						},
					},
				},
				"source_snippets": {
					Type: genai.TypeArray,
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"field":      {Type: genai.TypeString},
							"source_url": {Type: genai.TypeString},
							"snippet":    {Type: genai.TypeString},
						},
						Required: []string{"field", "source_url", "snippet"},
					},
				},
				"editorial_description": {Type: genai.TypeString},
				"ideal_for":             {Type: genai.TypeString},
				"modalities": {
					Type:  genai.TypeArray,
					Items: &genai.Schema{Type: genai.TypeString},
				},
				"athletes": {
					Type: genai.TypeArray,
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name":      {Type: genai.TypeString},
							"sport":     {Type: genai.TypeString},
							"note":      {Type: genai.TypeString},
							"photo_url": {Type: genai.TypeString},
						},
						Required: []string{"name"},
					},
				},
				"evaluation": {
					Type: genai.TypeObject,
					Properties: map[string]*genai.Schema{
						"approved": {Type: genai.TypeBoolean},
						"reason":   {Type: genai.TypeString},
						"missing_fields": {
							Type:  genai.TypeArray,
							Items: &genai.Schema{Type: genai.TypeString},
						},
					},
					Required: []string{"approved", "reason"},
				},
			},
			Required: []string{"dimensions", "technical_specs", "source_snippets", "evaluation"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na extração e avaliação unificada via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini na extração unificada")
	}

	return ParseExtractionEvaluationResponse(resp.Text())
}

// ParseExtractionEvaluationResponse valida e decodifica o contrato JSON Schema unificado da Etapa 3,
// higienizando source_snippets (máx. 8 itens, snippet <= 240 chars) e aplicando o critério mínimo de aprovação.
func ParseExtractionEvaluationResponse(rawJSON string) (*models.ExtractionEvaluationResult, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia na extração e avaliação unificada")
	}

	var result models.ExtractionEvaluationResult
	if err := json.Unmarshal([]byte(trimmed), &result); err != nil {
		return nil, fmt.Errorf("falha ao decodificar ExtractionEvaluationResult: %w", err)
	}
	if strings.TrimSpace(result.Evaluation.Reason) == "" {
		return nil, fmt.Errorf("avaliação unificada sem justificativa (evaluation.reason)")
	}

	result.SourceSnippets = models.NormalizeSourceSnippets(result.SourceSnippets)
	result.Modalities = models.NormalizeModalities(result.Modalities)

	if result.Evaluation.Approved {
		var missing []string
		if strings.TrimSpace(result.TechnicalSpecs.CushioningTechnology) == "" {
			missing = append(missing, "cushioning_technology")
		}
		matCount := 0
		if strings.TrimSpace(result.TechnicalSpecs.MaterialsByPart.Upper) != "" {
			matCount++
		}
		if strings.TrimSpace(result.TechnicalSpecs.MaterialsByPart.Midsole) != "" {
			matCount++
		}
		if strings.TrimSpace(result.TechnicalSpecs.MaterialsByPart.Outsole) != "" {
			matCount++
		}
		if matCount < 2 {
			missing = append(missing, "materials_by_part (mínimo 2 entre upper, midsole, outsole)")
		}
		if len(result.SourceSnippets) == 0 {
			missing = append(missing, "source_snippets")
		}
		if len(missing) > 0 {
			result.Evaluation.Approved = false
			result.Evaluation.MissingFields = append(result.Evaluation.MissingFields, missing...)
			result.Evaluation.Reason = fmt.Sprintf("Reprovado por critério mínimo obrigatório ausente (%s): %s",
				strings.Join(missing, ", "), result.Evaluation.Reason)
		}
	}

	return &result, nil
}

// CheckSemanticCohesion verifica a coerência semântica entre nome/categoria, dimensões e especificações técnicas do tênis.
func (g *GeminiProvider) CheckSemanticCohesion(ctx context.Context, sneaker models.Tenis) (*models.CohesionOutcome, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}

	payload := struct {
		Name           string                  `json:"name"`
		Brand          string                  `json:"brand,omitempty"`
		Category       string                  `json:"category,omitempty"`
		Dimensions     *models.Dimensions      `json:"dimensions,omitempty"`
		TechnicalSpecs *models.TechnicalSpecs  `json:"technical_specs,omitempty"`
		SourceSnippets []models.SourceEvidence `json:"source_snippets,omitempty"`
	}{
		Name:           sneaker.Name,
		Brand:          sneaker.Brand,
		Category:       sneaker.Category,
		Dimensions:     sneaker.Dimensions,
		TechnicalSpecs: sneaker.TechnicalSpecs,
		SourceSnippets: models.NormalizeSourceSnippets(sneaker.SourceSnippets),
	}

	sneakerJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar tênis para checagem de coesão: %w", err)
	}

	sysPrompt := `Você é um auditor técnico rigoroso de dados de calçados esportivos.
Analise a coesão semântica entre o nome/marca/categoria do tênis, suas dimensões (valores 0 significam não informado), suas especificações técnicas e as evidências factuais coletadas em source_snippets (quando presentes).
Aprove (approved=true) somente se os dados forem tecnicamente plausíveis, consistentes entre si, respaldados pelas evidências em source_snippets e livres de contradições ou texto genérico/sem sentido.
Se detectar inconsistências, dados absurdos ou contradições, reprove (approved=false) explicando em reason e listando os pontos em inconsistencies.`

	userPrompt := fmt.Sprintf("Dados do tênis para auditoria de coesão:\n%s", string(sneakerJSON))

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"approved": {Type: genai.TypeBoolean},
				"reason":   {Type: genai.TypeString},
				"inconsistencies": {
					Type:  genai.TypeArray,
					Items: &genai.Schema{Type: genai.TypeString},
				},
			},
			Required: []string{"approved", "reason"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na checagem de coesão via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini na checagem de coesão")
	}

	return ParseCohesionResponse(resp.Text())
}

// ParseCohesionResponse valida e decodifica a resposta estruturada de coesão semântica.
func ParseCohesionResponse(rawJSON string) (*models.CohesionOutcome, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia na checagem de coesão")
	}

	var outcome models.CohesionOutcome
	if err := json.Unmarshal([]byte(trimmed), &outcome); err != nil {
		return nil, fmt.Errorf("falha ao decodificar CohesionOutcome: %w", err)
	}
	if strings.TrimSpace(outcome.Reason) == "" {
		return nil, fmt.Errorf("checagem de coesão sem justificativa (reason)")
	}
	return &outcome, nil
}

// GenerateNormalizedRatings calcula e normaliza os 5 ratings do tênis como inteiros estritos no intervalo 0-100.
func (g *GeminiProvider) GenerateNormalizedRatings(ctx context.Context, sneaker models.Tenis) (*models.Ratings, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}

	payload := struct {
		Name           string                 `json:"name"`
		Brand          string                 `json:"brand,omitempty"`
		Category       string                 `json:"category,omitempty"`
		Dimensions     *models.Dimensions     `json:"dimensions,omitempty"`
		TechnicalSpecs *models.TechnicalSpecs `json:"technical_specs,omitempty"`
	}{
		Name:           sneaker.Name,
		Brand:          sneaker.Brand,
		Category:       sneaker.Category,
		Dimensions:     sneaker.Dimensions,
		TechnicalSpecs: sneaker.TechnicalSpecs,
	}

	sneakerJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar tênis para geração de ratings: %w", err)
	}

	minVal := 0.0
	maxVal := 100.0
	scoreSchema := func(desc string) *genai.Schema {
		return &genai.Schema{
			Type:        genai.TypeInteger,
			Description: desc,
			Minimum:     &minVal,
			Maximum:     &maxVal,
		}
	}

	sysPrompt := `Você é um especialista em avaliação técnica de calçados esportivos.
Com base nas especificações técnicas e dimensões do tênis, atribua pontuações normalizadas EXCLUSIVAMENTE como números inteiros entre 0 e 100 para os 5 atributos:
- cushioning: nível de amortecimento e absorção de impacto
- grip: tração e aderência do solado
- comfort: conforto geral, ajuste e respirabilidade do cabedal
- weight: eficiência de leveza (quanto mais leve para sua categoria, maior a pontuação)
- durability: resistência ao desgaste dos materiais e solado`

	userPrompt := fmt.Sprintf("Calcule os ratings normalizados (inteiros 0-100) para:\n%s", string(sneakerJSON))

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"cushioning": scoreSchema("Pontuação inteira de amortecimento (0-100)"),
				"grip":       scoreSchema("Pontuação inteira de aderência (0-100)"),
				"comfort":    scoreSchema("Pontuação inteira de conforto (0-100)"),
				"weight":     scoreSchema("Pontuação inteira de leveza (0-100)"),
				"durability": scoreSchema("Pontuação inteira de durabilidade (0-100)"),
			},
			Required: []string{"cushioning", "grip", "comfort", "weight", "durability"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na geração de ratings via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini na geração de ratings")
	}

	return ParseRatingsResponse(resp.Text())
}

// ParseRatingsResponse valida e decodifica o JSON de ratings garantindo presença dos 5 campos e faixa inteira 0-100.
func ParseRatingsResponse(rawJSON string) (*models.Ratings, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia na geração de ratings")
	}

	var raw struct {
		Cushioning *int `json:"cushioning"`
		Grip       *int `json:"grip"`
		Comfort    *int `json:"comfort"`
		Weight     *int `json:"weight"`
		Durability *int `json:"durability"`
	}
	if err := json.Unmarshal([]byte(trimmed), &raw); err != nil {
		return nil, fmt.Errorf("falha ao decodificar Ratings: %w", err)
	}

	if raw.Cushioning == nil || raw.Grip == nil || raw.Comfort == nil || raw.Weight == nil || raw.Durability == nil {
		return nil, fmt.Errorf("ratings incompletos: todos os 5 atributos são obrigatórios")
	}

	ratings := &models.Ratings{
		Cushioning: *raw.Cushioning,
		Grip:       *raw.Grip,
		Comfort:    *raw.Comfort,
		Weight:     *raw.Weight,
		Durability: *raw.Durability,
	}
	if err := ratings.Validate(); err != nil {
		return nil, err
	}
	return ratings, nil
}

// ValidateEmbedding garante que o vetor possui exatamente 768 dimensões finitas.
func ValidateEmbedding(vec []float32) error {
	return models.ValidateEmbedding(vec)
}

// EmbedText gera um embedding semântico de 768 dimensões para o texto informado usando Gemini Embeddings.
func (g *GeminiProvider) EmbedText(ctx context.Context, text string) ([]float32, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("texto vazio não pode ser vetorizado")
	}

	model := strings.TrimSpace(g.embeddingModel)
	if model == "" {
		model = DefaultEmbeddingModel
	}

	dim := int32(EmbeddingDimensions)
	cfg := &genai.EmbedContentConfig{
		OutputDimensionality: &dim,
	}

	resp, err := g.client.Models.EmbedContent(ctx, model, genai.Text(trimmed), cfg)
	if err != nil {
		return nil, fmt.Errorf("erro na geração de embedding via Gemini: %w", err)
	}
	if resp == nil || len(resp.Embeddings) == 0 || resp.Embeddings[0] == nil {
		return nil, fmt.Errorf("resposta vazia recebida do Gemini Embeddings")
	}

	vec := resp.Embeddings[0].Values
	if err := ValidateEmbedding(vec); err != nil {
		return nil, err
	}
	estTokens := int64((len(trimmed) + 3) / 4)
	if estTokens < 1 {
		estTokens = 1
	}
	metrics.Default().RecordLLMUsage(model, estTokens, 0)
	return vec, nil
}

// RecommendSneakers sintetiza recomendações fundamentadas exclusivamente nos candidatos e glossário recuperados.
func (g *GeminiProvider) RecommendSneakers(
	ctx context.Context,
	query string,
	candidates []models.Tenis,
	glossary []models.TechnologyGlossaryEntry,
) (*models.RecommendationSynthesis, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("consulta do usuário não pode ser vazia")
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("nenhum candidato disponível para síntese")
	}

	type candidateDTO struct {
		ID             string                 `json:"id"`
		Name           string                 `json:"name"`
		Brand          string                 `json:"brand,omitempty"`
		Category       string                 `json:"category,omitempty"`
		PriceCents     int64                  `json:"price_cents,omitempty"`
		Ratings        *models.Ratings        `json:"ratings,omitempty"`
		TechnicalSpecs *models.TechnicalSpecs `json:"technical_specs,omitempty"`
	}
	candidateList := make([]candidateDTO, 0, len(candidates))
	for _, c := range candidates {
		candidateList = append(candidateList, candidateDTO{
			ID:             c.ID.Hex(),
			Name:           c.Name,
			Brand:          c.Brand,
			Category:       c.Category,
			PriceCents:     c.PriceCents,
			Ratings:        c.Ratings,
			TechnicalSpecs: c.TechnicalSpecs,
		})
	}

	type glossaryDTO struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		Domain      string `json:"domain"`
		Description string `json:"description"`
	}
	glossaryList := make([]glossaryDTO, 0, len(glossary))
	for _, gEntry := range glossary {
		glossaryList = append(glossaryList, glossaryDTO{
			Key:         gEntry.Key,
			Name:        gEntry.Name,
			Domain:      gEntry.Domain,
			Description: gEntry.Description,
		})
	}

	contextPayload, err := json.Marshal(map[string]any{
		"candidates": candidateList,
		"glossary":   glossaryList,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar contexto RAG: %w", err)
	}

	sysPrompt := `Você é um especialista consultor de tênis esportivos da plataforma Trainki.
Responda em português com base EXCLUSIVAMENTE nos tênis candidatos e no glossário de tecnologias fornecidos.
NUNCA invente modelos, preços, ratings ou IDs que não estejam na lista de candidatos.
Para cada modelo recomendado, informe exatamente o campo "id" do candidato no campo "sneaker_id" e uma justificativa técnica objetiva.
Sempre inclua ao menos 1 modelo em "recommendations" quando houver candidatos compatíveis.`

	userPrompt := fmt.Sprintf("Preferência do usuário: %s\n\nContexto recuperado:\n%s",
		strings.TrimSpace(query), string(contextPayload))

	temp := float32(0)
	minItems := int64(1)
	config := &genai.GenerateContentConfig{
		Temperature: &temp,
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"answer": {Type: genai.TypeString},
				"recommendations": {
					Type:     genai.TypeArray,
					MinItems: &minItems,
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"sneaker_id":    {Type: genai.TypeString},
							"justification": {Type: genai.TypeString},
						},
						Required: []string{"sneaker_id", "justification"},
					},
				},
			},
			Required: []string{"answer", "recommendations"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, userPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("erro na síntese RAG via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini na síntese RAG")
	}

	return ParseRecommendationResponse(resp.Text())
}

// ParseRecommendationResponse valida e decodifica o JSON estruturado da recomendação RAG.
func ParseRecommendationResponse(rawJSON string) (*models.RecommendationSynthesis, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("resposta JSON vazia na síntese RAG")
	}

	var synthesis models.RecommendationSynthesis
	if err := json.Unmarshal([]byte(trimmed), &synthesis); err != nil {
		return nil, fmt.Errorf("falha ao decodificar RecommendationSynthesis: %w", err)
	}
	if strings.TrimSpace(synthesis.Answer) == "" {
		return nil, fmt.Errorf("síntese RAG sem resposta textual (answer)")
	}
	for i, rec := range synthesis.Recommendations {
		if strings.TrimSpace(rec.SneakerID) == "" || strings.TrimSpace(rec.Justification) == "" {
			return nil, fmt.Errorf("recomendação %d inválida: sneaker_id e justification são obrigatórios", i)
		}
	}
	return &synthesis, nil
}

var retryAfterRe = regexp.MustCompile(`(?:Please retry in |retryDelay:)(\d+(?:\.\d+)?)s`)

func isRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Error 429") || strings.Contains(msg, "RESOURCE_EXHAUSTED")
}

func isDailyQuotaError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "PerDay") || strings.Contains(msg, "per day")
}

func parseRetryDelay(errMsg string) time.Duration {
	if m := retryAfterRe.FindStringSubmatch(errMsg); len(m) == 2 {
		if secs, err := strconv.ParseFloat(m[1], 64); err == nil && secs > 0 {
			d := time.Duration(secs*float64(time.Second)) + time.Second
			if d > 90*time.Second {
				return 90 * time.Second
			}
			return d
		}
	}
	return 60 * time.Second
}

func (g *GeminiProvider) waitRateLimit(ctx context.Context) error {
	if g == nil {
		return nil
	}
	g.rpmMu.Lock()
	interval := g.minInterval
	if interval <= 0 {
		g.rpmMu.Unlock()
		return nil
	}
	now := time.Now()
	var wait time.Duration
	if g.nextAllowed.After(now) {
		wait = g.nextAllowed.Sub(now)
		g.nextAllowed = g.nextAllowed.Add(interval)
	} else {
		g.nextAllowed = now.Add(interval)
	}
	g.rpmMu.Unlock()

	if wait <= 0 {
		return nil
	}
	select {
	case <-time.After(wait):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g *GeminiProvider) generateContentWithRetry(ctx context.Context, userPrompt string, config *genai.GenerateContentConfig) (*genai.GenerateContentResponse, error) {
	const (
		maxRateLimitRetries = 2
		perCallTimeout      = 35 * time.Second
	)
	var lastErr error
	for attempt := 0; attempt <= maxRateLimitRetries; attempt++ {
		if err := g.waitRateLimit(ctx); err != nil {
			return nil, err
		}
		callCtx, cancel := context.WithTimeout(ctx, perCallTimeout)
		resp, err := g.client.Models.GenerateContent(callCtx, g.model, genai.Text(userPrompt), config)
		cancel()
		if err == nil {
			if resp != nil && resp.UsageMetadata != nil {
				metrics.Default().RecordLLMUsage(g.model, int64(resp.UsageMetadata.PromptTokenCount), int64(resp.UsageMetadata.CandidatesTokenCount))
			}
			return resp, nil
		}
		lastErr = err
		retryRate := isRateLimitError(err) && !isDailyQuotaError(err)
		retryUnavailable := isTransientServiceError(err)
		modelMissing := isModelNotFoundError(err)

		// Se o modelo não existir (404) ou continuar em 503 após 1 tentativa rápida, aciona cascata de fallback.
		if modelMissing || (retryUnavailable && attempt >= 1) {
			if fbResp, fbErr := g.tryFallbackChain(ctx, userPrompt, config, perCallTimeout); fbErr == nil && fbResp != nil {
				return fbResp, nil
			} else if fbErr != nil {
				lastErr = fbErr
			}
			return nil, lastErr
		}

		if (!retryRate && !retryUnavailable) || attempt == maxRateLimitRetries {
			return nil, err
		}

		wait := 1500 * time.Millisecond
		if retryRate {
			wait = parseRetryDelay(err.Error())
		}
		log.Printf("[GEMINI] erro transitório em %s (%v), aguardando %s antes da tentativa %d/%d", g.model, err, wait.Round(100*time.Millisecond), attempt+1, maxRateLimitRetries)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return nil, lastErr
}

var defaultFallbackChain = []string{
	"gemini-2.5-flash",
	"gemini-2.5-flash-lite",
	"gemini-2.0-flash",
	"gemini-2.0-flash-lite",
}

func (g *GeminiProvider) tryFallbackChain(ctx context.Context, userPrompt string, config *genai.GenerateContentConfig, timeout time.Duration) (*genai.GenerateContentResponse, error) {
	rawEnv := strings.TrimSpace(os.Getenv("GEMINI_FALLBACK_MODEL"))
	if strings.EqualFold(rawEnv, "none") {
		return nil, fmt.Errorf("fallback desabilitado via GEMINI_FALLBACK_MODEL=none")
	}

	candidates := make([]string, 0, len(defaultFallbackChain)+2)
	if rawEnv != "" {
		for _, part := range strings.Split(rawEnv, ",") {
			if m := strings.TrimSpace(part); m != "" {
				candidates = append(candidates, m)
			}
		}
	}
	candidates = append(candidates, defaultFallbackChain...)

	seen := map[string]struct{}{
		strings.ToLower(strings.TrimSpace(g.model)): {},
	}
	var lastErr error
	for _, candidate := range candidates {
		key := strings.ToLower(candidate)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}

		log.Printf("[GEMINI] acionando fallback automático para %s (origem: %s)", candidate, g.model)
		if err := g.waitRateLimit(ctx); err != nil {
			return nil, err
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		resp, err := g.client.Models.GenerateContent(callCtx, candidate, genai.Text(userPrompt), config)
		cancel()
		if err == nil && resp != nil {
			if resp.UsageMetadata != nil {
				metrics.Default().RecordLLMUsage(candidate, int64(resp.UsageMetadata.PromptTokenCount), int64(resp.UsageMetadata.CandidatesTokenCount))
			}
			log.Printf("[GEMINI] resposta obtida com sucesso via fallback %s", candidate)
			return resp, nil
		}
		lastErr = err
		log.Printf("[GEMINI] fallback %s também falhou: %v", candidate, err)
		if !isTransientServiceError(err) && !isRateLimitError(err) && !isModelNotFoundError(err) {
			return nil, err
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("nenhum modelo de fallback disponível")
}

func isModelNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "404") || strings.Contains(msg, "not_found") || strings.Contains(msg, "is not found")
}

type discoveryResponsePayload struct {
	Sneakers []DiscoveredSneakerCandidate `json:"sneakers"`
}

// DiscoverNewSneakers solicita ao Gemini modelos inéditos de tênis de corrida com base em resultados web e lista de exclusão.
func (g *GeminiProvider) DiscoverNewSneakers(ctx context.Context, limit int, existingNames []string, webSnippets []string, topic string) ([]DiscoveredSneakerCandidate, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}
	if limit <= 0 {
		limit = 5
	}

	sysPrompt := "Você é um curador especialista em tênis de corrida e engenharia esportiva. " +
		"Retorne exclusivamente modelos reais e comercializados de tênis de corrida em JSON estruturado, " +
		"sem repetir nenhum modelo já presente na lista de exclusão."

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Sugira %d novos modelos reais de tênis de corrida", limit))
	if trimmed := strings.TrimSpace(topic); trimmed != "" {
		sb.WriteString(fmt.Sprintf(" com foco em: %s", trimmed))
	}
	sb.WriteString(".\n")
	if len(existingNames) > 0 {
		maxExclude := len(existingNames)
		if maxExclude > 120 {
			maxExclude = 120
		}
		sb.WriteString("NÃO repita nenhum destes modelos já catalogados:\n- ")
		sb.WriteString(strings.Join(existingNames[:maxExclude], "\n- "))
		sb.WriteString("\n\n")
	}
	if len(webSnippets) > 0 {
		sb.WriteString("Referências recentes encontradas na web:\n")
		for _, snip := range webSnippets {
			sb.WriteString("- ")
			sb.WriteString(snip)
			sb.WriteString("\n")
		}
	}

	minItems := int64(1)
	minLen := int64(2)
	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"sneakers": {
					Type:        genai.TypeArray,
					Description: "Lista de novos modelos de tênis de corrida descobertos",
					MinItems:    &minItems,
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name": {
								Type:      genai.TypeString,
								MinLength: &minLen,
							},
							"brand": {
								Type:      genai.TypeString,
								MinLength: &minLen,
							},
							"category": {
								Type:      genai.TypeString,
								MinLength: &minLen,
							},
							"price": {
								Type: genai.TypeString,
							},
							"url": {
								Type: genai.TypeString,
							},
						},
						Required: []string{"name", "brand", "category"},
					},
				},
			},
			Required: []string{"sneakers"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, sb.String(), config)
	if err != nil {
		return nil, fmt.Errorf("erro na chamada ao Gemini para descoberta: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini")
	}

	return ParseDiscoveredSneakersResponse(resp.Text())
}

// ParseDiscoveredSneakersResponse valida e extrai a lista de tênis descobertos do JSON retornado pelo LLM.
func ParseDiscoveredSneakersResponse(rawJSON string) ([]DiscoveredSneakerCandidate, error) {
	cleaned := strings.TrimSpace(rawJSON)
	if cleaned == "" {
		return nil, fmt.Errorf("resposta vazia do LLM")
	}
	var payload discoveryResponsePayload
	if err := json.Unmarshal([]byte(cleaned), &payload); err != nil {
		return nil, fmt.Errorf("JSON inválido retornado pelo LLM: %w", err)
	}
	out := make([]DiscoveredSneakerCandidate, 0, len(payload.Sneakers))
	for _, item := range payload.Sneakers {
		name := strings.TrimSpace(item.Name)
		brand := strings.TrimSpace(item.Brand)
		cat := strings.TrimSpace(item.Category)
		if name == "" || brand == "" {
			continue
		}
		if cat == "" {
			cat = "Running"
		}
		out = append(out, DiscoveredSneakerCandidate{
			Name:     name,
			Brand:    brand,
			Category: cat,
			Price:    strings.TrimSpace(item.Price),
			URL:      strings.TrimSpace(item.URL),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("nenhum candidato válido retornado pelo LLM")
	}
	return out, nil
}

func isTransientServiceError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "503") ||
		strings.Contains(msg, "unavailable") ||
		strings.Contains(msg, "high demand") ||
		strings.Contains(msg, "overloaded")
}

// RewriteAndExtractQuery reescreve a query usando histórico recente, extrai filtros de metadados
// e decide se uma rodada curta de qualificação é necessária (apenas quando canQualify=true).
func (g *GeminiProvider) RewriteAndExtractQuery(ctx context.Context, message string, history []string, canQualify bool) (*QueryRewriteResult, error) {
	if g == nil || g.client == nil {
		return nil, fmt.Errorf("GeminiProvider não inicializado")
	}

	sysPrompt := "Você é o analisador de intenção do consultor TRAINKI® de tênis esportivos. " +
		"Reescreva a consulta do usuário em uma query técnica clara para busca vetorial considerando o histórico recente, " +
		"extraia filtros explícitos quando presentes (modalidade, marca, teto de preço em centavos BRL, drop máximo mm, peso máximo g) " +
		"e só marque needs_qualification=true se canQualify for true E o pedido for muito vago/amplo sem modalidade, objetivo ou restrição clara."

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("canQualify: %v\n", canQualify))
	if len(history) > 0 {
		sb.WriteString("Histórico recente do usuário:\n- ")
		sb.WriteString(strings.Join(history, "\n- "))
		sb.WriteString("\n\n")
	}
	sb.WriteString("Mensagem atual: ")
	sb.WriteString(strings.TrimSpace(message))

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{{Text: sysPrompt}},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"rewritten_query":     {Type: genai.TypeString},
				"needs_qualification": {Type: genai.TypeBoolean},
				"qualification_questions": {
					Type:  genai.TypeArray,
					Items: &genai.Schema{Type: genai.TypeString},
				},
				"modality":        {Type: genai.TypeString},
				"brand":           {Type: genai.TypeString},
				"max_price_cents": {Type: genai.TypeInteger},
				"max_drop_mm":     {Type: genai.TypeNumber},
				"max_weight_g":    {Type: genai.TypeNumber},
			},
			Required: []string{"rewritten_query", "needs_qualification"},
		},
	}

	resp, err := g.generateContentWithRetry(ctx, sb.String(), config)
	if err != nil {
		return nil, fmt.Errorf("erro na reescrita de query via Gemini: %w", err)
	}
	if resp == nil {
		return nil, fmt.Errorf("resposta nula recebida do Gemini")
	}

	var parsed QueryRewriteResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(resp.Text())), &parsed); err != nil {
		return nil, fmt.Errorf("JSON inválido retornado pelo Gemini em RewriteAndExtractQuery: %w", err)
	}

	if !canQualify {
		parsed.NeedsQualification = false
		parsed.QualificationQuestions = nil
	} else if len(parsed.QualificationQuestions) > 3 {
		parsed.QualificationQuestions = parsed.QualificationQuestions[:3]
	}

	if strings.TrimSpace(parsed.RewrittenQuery) == "" {
		parsed.RewrittenQuery = strings.TrimSpace(message)
	}
	if mod := models.NormalizeModality(parsed.Modality); mod != "" {
		parsed.Modality = mod
	} else {
		parsed.Modality = ""
	}
	parsed.Brand = strings.TrimSpace(parsed.Brand)

	if resp.UsageMetadata != nil {
		parsed.Tokens = models.TurnTokens{
			InputTokens:  int(resp.UsageMetadata.PromptTokenCount),
			OutputTokens: int(resp.UsageMetadata.CandidatesTokenCount),
			TotalTokens:  int(resp.UsageMetadata.TotalTokenCount),
		}
	}
	return &parsed, nil
}
