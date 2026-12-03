package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sistemaTenis/internal/audit"
	"sistemaTenis/internal/glossary"
	"sistemaTenis/internal/llm"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/settings"
	"sort"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	MinMessageLength    = 3
	MaxMessageLength    = 1000
	DefaultTopK         = 5
	MaxTopK             = 10
	DefaultGlossaryTopK = 4

	defaultIdempotencyTTL = 5 * time.Minute
	maxIdempotencyEntries = 256
)

type idempotencyCtxKey struct{}

// WithIdempotencyKey anexa uma chave de idempotência ao contexto da requisição.
func WithIdempotencyKey(ctx context.Context, key string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, idempotencyCtxKey{}, trimmed)
}

// IdempotencyKeyFromContext extrai a chave de idempotência do contexto, se presente.
func IdempotencyKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	val, _ := ctx.Value(idempotencyCtxKey{}).(string)
	return strings.TrimSpace(val)
}

// ErrInvalidInput indica falha de validação nos parâmetros da consulta RAG.
var ErrInvalidInput = errors.New("entrada inválida para recomendação RAG")

// RecommendInput representa os parâmetros da consulta conversacional com pré-filtros opcionais.
type RecommendInput struct {
	SessionID         string        `json:"session_id,omitempty"`
	Message           string        `json:"message"`
	SkipQualification bool          `json:"skip_qualification,omitempty"`
	Category          string        `json:"category,omitempty"`
	Modality          string        `json:"modality,omitempty"`
	Brand             string        `json:"brand,omitempty"`
	MinPriceCents     *int64        `json:"min_price_cents,omitempty"`
	MaxPriceCents     *int64        `json:"max_price_cents,omitempty"`
	TopK              int           `json:"top_k,omitempty"`
	UserID            bson.ObjectID `json:"-"`
	UserEmail         string        `json:"-"`
	IsAdmin           bool          `json:"-"`
}

// Validate normaliza e valida estritamente a requisição antes de chamar provedores externos.
func (in *RecommendInput) Validate() error {
	if in == nil {
		return fmt.Errorf("%w: requisição nula", ErrInvalidInput)
	}
	msg := strings.TrimSpace(in.Message)
	if len(msg) < MinMessageLength || len(msg) > MaxMessageLength {
		return fmt.Errorf("%w: mensagem deve ter entre %d e %d caracteres", ErrInvalidInput, MinMessageLength, MaxMessageLength)
	}
	in.Message = msg
	in.Category = strings.TrimSpace(in.Category)
	in.Brand = strings.TrimSpace(in.Brand)

	if in.MinPriceCents != nil && *in.MinPriceCents < 0 {
		return fmt.Errorf("%w: min_price_cents não pode ser negativo", ErrInvalidInput)
	}
	if in.MaxPriceCents != nil && *in.MaxPriceCents < 0 {
		return fmt.Errorf("%w: max_price_cents não pode ser negativo", ErrInvalidInput)
	}
	if in.MinPriceCents != nil && in.MaxPriceCents != nil && *in.MinPriceCents > *in.MaxPriceCents {
		return fmt.Errorf("%w: min_price_cents não pode ser maior que max_price_cents", ErrInvalidInput)
	}

	if in.TopK == 0 {
		in.TopK = DefaultTopK
	}
	if in.TopK < 1 || in.TopK > MaxTopK {
		return fmt.Errorf("%w: top_k deve estar entre 1 e %d", ErrInvalidInput, MaxTopK)
	}
	return nil
}

// RecommendedSneaker combina o modelo real do catálogo com a justificativa gerada pelo LLM.
type RecommendedSneaker struct {
	Sneaker       models.Tenis            `json:"sneaker"`
	AdherencePct  int                     `json:"adherence_pct"`
	Justification string                  `json:"justification"`
	Sources       []models.TurnSourceLink `json:"sources,omitempty"`
}

// GlossaryReference expõe as tecnologias do glossário usadas para fundamentar a recomendação.
type GlossaryReference struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Domain      string `json:"domain"`
	Description string `json:"description"`
}

// RAGDiagnostics expõe métricas de recuperação vetorial e latência exclusivamente para administradores.
type RAGDiagnostics struct {
	RewrittenQuery      string                  `json:"rewritten_query"`
	SimilarityThreshold float64                 `json:"similarity_threshold"`
	Chunks              []models.RetrievedChunk `json:"chunks"`
	Latency             models.TurnLatency      `json:"latency"`
}

// RecommendationResult representa a resposta completa do Chat RAG.
type RecommendationResult struct {
	SessionID              string               `json:"session_id,omitempty"`
	TurnID                 string               `json:"turn_id,omitempty"`
	IsQualification        bool                 `json:"is_qualification"`
	QualificationQuestions []string             `json:"qualification_questions,omitempty"`
	Answer                 string               `json:"answer"`
	Recommendations        []RecommendedSneaker `json:"recommendations"`
	GlossaryTechnologies   []GlossaryReference  `json:"glossary_technologies"`
	RAGDiagnostics         *RAGDiagnostics      `json:"rag_diagnostics,omitempty"`
}

type cachedRecommendation struct {
	result    *RecommendationResult
	expiresAt time.Time
}

type inflightRecommendation struct {
	done   chan struct{}
	result *RecommendationResult
	err    error
}

// Service orquestra embedding da intenção, $vectorSearch em shoe + technology_glossary e síntese LLM.
type Service struct {
	shoeRepo      product.ShoeRepository
	glossaryRepo  glossary.GlossaryRepository
	embedder      llm.EmbeddingProvider
	recommender   llm.RecommendationLLM
	queryRewriter llm.QueryRewriterLLM
	settingsRepo  settings.Repository
	auditRepo     audit.Repository

	mu       sync.Mutex
	cache    map[string]cachedRecommendation
	inflight map[string]*inflightRecommendation
	ttl      time.Duration
}

// SetSettingsRepository injeta o repositório de configurações dinâmicas de runtime.
func (s *Service) SetSettingsRepository(repo settings.Repository) {
	if s != nil {
		s.settingsRepo = repo
	}
}

// SetAuditRepository injeta o repositório de sessões, turnos e feedback de conversas.
func (s *Service) SetAuditRepository(repo audit.Repository) {
	if s != nil {
		s.auditRepo = repo
	}
}

// SetQueryRewriter injeta o provedor de reescrita de query e qualificação multi-turno.
func (s *Service) SetQueryRewriter(rewriter llm.QueryRewriterLLM) {
	if s != nil {
		s.queryRewriter = rewriter
	}
}

// NewService cria uma instância do serviço RAG da Seção 3.4.
func NewService(
	shoeRepo product.ShoeRepository,
	glossaryRepo glossary.GlossaryRepository,
	embedder llm.EmbeddingProvider,
	recommender llm.RecommendationLLM,
) (*Service, error) {
	if shoeRepo == nil || glossaryRepo == nil || embedder == nil || recommender == nil {
		return nil, fmt.Errorf("dependências obrigatórias do serviço RAG não configuradas")
	}
	return &Service{
		shoeRepo:     shoeRepo,
		glossaryRepo: glossaryRepo,
		embedder:     embedder,
		recommender:  recommender,
		cache:        make(map[string]cachedRecommendation),
		inflight:     make(map[string]*inflightRecommendation),
		ttl:          defaultIdempotencyTTL,
	}, nil
}

// Recommend executa a recomendação RAG de forma idempotente e somente leitura sobre o catálogo.
func (s *Service) Recommend(ctx context.Context, input RecommendInput) (*RecommendationResult, error) {
	if s == nil {
		return nil, fmt.Errorf("serviço RAG não inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}

	cacheKey := buildIdempotencyCacheKey(IdempotencyKeyFromContext(ctx), input)
	if cached := s.getCached(cacheKey); cached != nil {
		return cached, nil
	}

	s.mu.Lock()
	if flight, ok := s.inflight[cacheKey]; ok {
		s.mu.Unlock()
		select {
		case <-flight.done:
			if flight.err != nil {
				return nil, flight.err
			}
			return cloneRecommendationResult(flight.result), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	flight := &inflightRecommendation{done: make(chan struct{})}
	s.inflight[cacheKey] = flight
	s.mu.Unlock()

	result, err := s.executeRecommend(ctx, input)
	if err == nil && result != nil && len(result.Recommendations) > 0 {
		s.putCached(cacheKey, result)
	}

	flight.result = result
	flight.err = err
	close(flight.done)

	s.mu.Lock()
	delete(s.inflight, cacheKey)
	s.mu.Unlock()

	if err != nil {
		return nil, err
	}
	return cloneRecommendationResult(result), nil
}

func (s *Service) executeRecommend(ctx context.Context, input RecommendInput) (*RecommendationResult, error) {
	totalStart := time.Now()

	// 1. Lê configurações dinâmicas de guardrails e regras comerciais sem cache obsoleto.
	runtimeCfg := models.DefaultSystemSettings()
	if s.settingsRepo != nil {
		if loaded, err := s.settingsRepo.GetRuntimeSettings(ctx); err == nil {
			runtimeCfg = loaded
		}
	}

	// 2. Recupera/cria sessão e histórico recente quando auditoria está habilitada.
	var sess *models.ChatSession
	var history []string
	if s.auditRepo != nil && !input.UserID.IsZero() {
		var sessObjID *bson.ObjectID
		if oid, err := bson.ObjectIDFromHex(strings.TrimSpace(input.SessionID)); err == nil {
			sessObjID = &oid
		}
		if loadedSess, err := s.auditRepo.GetOrCreateSession(ctx, sessObjID, input.UserID, input.UserEmail); err == nil {
			sess = loadedSess
			history, _ = s.auditRepo.ListRecentUserMessages(ctx, sess.ID, 4)
		}
	}

	// 3. Query rewriting + qualificação (máximo 1 rodada consolidada por sessão).
	canQualify := !input.SkipQualification && (sess == nil || !sess.QualificationUsed)
	rewrittenQuery := input.Message
	var rewriteTokens models.TurnTokens
	extractedModality := models.NormalizeModality(input.Modality)
	extractedBrand := input.Brand
	extractedMaxPrice := input.MaxPriceCents

	if s.queryRewriter != nil {
		rewriteStart := time.Now()
		rw, rwErr := s.queryRewriter.RewriteAndExtractQuery(ctx, input.Message, history, canQualify)
		metrics.Default().ObserveRAGStage("query_rewrite", time.Since(rewriteStart))
		if rwErr == nil && rw != nil {
			rewriteTokens = rw.Tokens
			if strings.TrimSpace(rw.RewrittenQuery) != "" {
				rewrittenQuery = strings.TrimSpace(rw.RewrittenQuery)
			}
			if rw.NeedsQualification && len(rw.QualificationQuestions) > 0 && canQualify {
				totalMS := time.Since(totalStart).Milliseconds()
				turnID := s.recordTurn(ctx, sess, input, rewrittenQuery, nil, true, rw.QualificationQuestions, "Para recomendar o modelo ideal com precisão, responda rapidamente:", nil, nil, false, runtimeCfg.SimilarityThreshold, models.TurnLatency{TotalMS: totalMS}, rewriteTokens)
				res := &RecommendationResult{
					SessionID:              sessionHex(sess),
					TurnID:                 turnID,
					IsQualification:        true,
					QualificationQuestions: rw.QualificationQuestions,
					Answer:                 "Para recomendar o modelo ideal com precisão, responda rapidamente:",
					Recommendations:        []RecommendedSneaker{},
					GlossaryTechnologies:   []GlossaryReference{},
				}
				return res, nil
			}
			if extractedModality == "" && rw.Modality != "" {
				extractedModality = rw.Modality
			}
			if extractedBrand == "" && rw.Brand != "" {
				extractedBrand = rw.Brand
			}
			if extractedMaxPrice == nil && rw.MaxPriceCents != nil && *rw.MaxPriceCents > 0 {
				extractedMaxPrice = rw.MaxPriceCents
			}
		}
	} else if canQualify && isVaguePrompt(input.Message, history) && input.Brand == "" && input.Category == "" && input.Modality == "" && input.MaxPriceCents == nil {
		questions := []string{
			"Qual modalidade você pratica (ex.: corrida de rua, trilha, academia, basquete)?",
			"Qual é o seu objetivo principal (amortecimento máximo, leveza/velocidade ou uso diário)?",
			"Tem alguma faixa de preço ou marca preferida?",
		}
		totalMS := time.Since(totalStart).Milliseconds()
		turnID := s.recordTurn(ctx, sess, input, rewrittenQuery, nil, true, questions, "Para indicar o tênis mais aderente, me conte só mais 3 pontos rápidos:", nil, nil, false, runtimeCfg.SimilarityThreshold, models.TurnLatency{TotalMS: totalMS}, rewriteTokens)
		return &RecommendationResult{
			SessionID:              sessionHex(sess),
			TurnID:                 turnID,
			IsQualification:        true,
			QualificationQuestions: questions,
			Answer:                 "Para indicar o tênis mais aderente, me conte só mais 3 pontos rápidos:",
			Recommendations:        []RecommendedSneaker{},
			GlossaryTechnologies:   []GlossaryReference{},
		}, nil
	}

	// 4. Embedding + busca vetorial / fallback + glossário.
	vectorStart := time.Now()
	queryVec, err := s.embedder.EmbedText(ctx, rewrittenQuery)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar embedding da consulta: %w", err)
	}
	if err := models.ValidateEmbedding(queryVec); err != nil {
		return nil, fmt.Errorf("vetor de consulta inválido: %w", err)
	}

	filter := product.SneakerFilter{
		Category:      input.Category,
		Modality:      extractedModality,
		Brand:         extractedBrand,
		MinPriceCents: input.MinPriceCents,
		MaxPriceCents: extractedMaxPrice,
	}

	candidates, err := s.retrieveCandidates(ctx, queryVec, filter, input.TopK)
	if err != nil {
		return nil, fmt.Errorf("erro na busca de tênis recomendados: %w", err)
	}
	vectorSearchDur := time.Since(vectorStart)
	vectorSearchMS := vectorSearchDur.Milliseconds()
	metrics.Default().ObserveRAGStage("vector_search", vectorSearchDur)

	glossaryEntries, glossaryErr := s.glossaryRepo.VectorSearch(ctx, queryVec, DefaultGlossaryTopK, "")
	if glossaryErr != nil {
		glossaryEntries = nil
	}
	glossaryRefs := make([]GlossaryReference, 0, len(glossaryEntries))
	for _, g := range glossaryEntries {
		glossaryRefs = append(glossaryRefs, GlossaryReference{
			Key:         g.Key,
			Name:        g.Name,
			Domain:      g.Domain,
			Description: g.Description,
		})
	}

	// 5. Scoring técnico, corte pelo similarity_threshold e re-ranking com bônus comercial apenas no desempate.
	rerankStart := time.Now()
	scored := scoreAndRankCandidates(candidates, rewrittenQuery, filter, runtimeCfg)
	chunks := buildRetrievedChunks(scored)

	var approved []scoredCandidate
	for _, sc := range scored {
		if sc.technicalScore >= runtimeCfg.SimilarityThreshold {
			approved = append(approved, sc)
		}
	}
	metrics.Default().ObserveRAGStage("rerank", time.Since(rerankStart))

	if len(approved) == 0 {
		reason := "below_threshold"
		if len(candidates) == 0 {
			reason = "no_candidates"
		}
		metrics.Default().IncGuardrailTrigger(reason)
		totalMS := time.Since(totalStart).Milliseconds()
		latency := models.TurnLatency{VectorSearchMS: vectorSearchMS, TotalMS: totalMS}
		guardrailMsg := "Não encontrei tênis validados com aderência suficiente para os critérios e rigor configurados no momento."
		turnID := s.recordTurn(ctx, sess, input, rewrittenQuery, filterMap(filter), false, nil, guardrailMsg, nil, chunks, true, runtimeCfg.SimilarityThreshold, latency, rewriteTokens)
		res := &RecommendationResult{
			SessionID:            sessionHex(sess),
			TurnID:               turnID,
			Answer:               guardrailMsg,
			Recommendations:      []RecommendedSneaker{},
			GlossaryTechnologies: glossaryRefs,
		}
		if input.IsAdmin {
			res.RAGDiagnostics = &RAGDiagnostics{
				RewrittenQuery:      rewrittenQuery,
				SimilarityThreshold: runtimeCfg.SimilarityThreshold,
				Chunks:              chunks,
				Latency:             latency,
			}
		}
		return res, nil
	}

	// 6. Síntese LLM sobre os candidatos aprovados.
	approvedShoes := make([]models.Tenis, len(approved))
	scoreByID := make(map[string]int, len(approved))
	orderByID := make(map[string]int, len(approved))
	for i, sc := range approved {
		approvedShoes[i] = sc.shoe
		idKey := strings.ToLower(sc.shoe.ID.Hex())
		scoreByID[idKey] = sc.adherencePct
		orderByID[idKey] = i
	}

	llmStart := time.Now()
	synthesis, synthErr := s.recommender.RecommendSneakers(ctx, rewrittenQuery, approvedShoes, glossaryEntries)
	llmDur := time.Since(llmStart)
	llmMS := llmDur.Milliseconds()
	metrics.Default().ObserveRAGStage("llm_generation", llmDur)

	var finalRecs []RecommendedSneaker
	var answerText string
	if synthErr != nil || synthesis == nil {
		for _, sc := range approved {
			finalRecs = append(finalRecs, RecommendedSneaker{
				Sneaker:       sc.shoe,
				AdherencePct:  sc.adherencePct,
				Justification: buildFallbackJustification(sc.shoe),
				Sources:       extractSneakerSources(sc.shoe),
			})
		}
		answerText = fmt.Sprintf("Encontrei %d modelo(s) compatível(is) no catálogo para \"%s\" (síntese automática direta enquanto o modelo de IA está sob alta demanda).", len(finalRecs), input.Message)
	} else {
		candidateByID := make(map[string]models.Tenis, len(approvedShoes))
		candidateByName := make(map[string]models.Tenis, len(approvedShoes))
		for _, c := range approvedShoes {
			candidateByID[strings.ToLower(c.ID.Hex())] = c
			if nameKey := strings.ToLower(strings.TrimSpace(c.Name)); nameKey != "" {
				if _, exists := candidateByName[nameKey]; !exists {
					candidateByName[nameKey] = c
				}
			}
		}

		seenIDs := make(map[string]struct{}, len(approvedShoes))
		for _, rec := range synthesis.Recommendations {
			normID := normalizeCandidateID(rec.SneakerID)
			if normID == "" {
				continue
			}
			sneaker, exists := candidateByID[normID]
			if !exists {
				sneaker, exists = candidateByName[strings.ToLower(strings.TrimSpace(rec.SneakerID))]
			}
			if !exists {
				continue
			}
			canonicalID := strings.ToLower(sneaker.ID.Hex())
			if _, dup := seenIDs[canonicalID]; dup {
				continue
			}
			seenIDs[canonicalID] = struct{}{}
			finalRecs = append(finalRecs, RecommendedSneaker{
				Sneaker:       sneaker,
				AdherencePct:  scoreByID[canonicalID],
				Justification: strings.TrimSpace(rec.Justification),
				Sources:       extractSneakerSources(sneaker),
			})
		}

		if len(finalRecs) == 0 {
			for _, sc := range approved {
				finalRecs = append(finalRecs, RecommendedSneaker{
					Sneaker:       sc.shoe,
					AdherencePct:  sc.adherencePct,
					Justification: buildFallbackJustification(sc.shoe),
					Sources:       extractSneakerSources(sc.shoe),
				})
			}
		} else {
			// Preserva a ordem ranqueada por aderência + desempate comercial.
			sort.SliceStable(finalRecs, func(i, j int) bool {
				oi := orderByID[strings.ToLower(finalRecs[i].Sneaker.ID.Hex())]
				oj := orderByID[strings.ToLower(finalRecs[j].Sneaker.ID.Hex())]
				return oi < oj
			})
		}
		answerText = strings.TrimSpace(synthesis.Answer)
	}

	// 7. Cardinalidade dinâmica: >=90% -> 1; 78..89% -> 2; <78% -> 3 (respeitando TopK se menor).
	finalRecs = applyDynamicCardinality(finalRecs, input.TopK)
	for _, rec := range finalRecs {
		metrics.Default().ObserveAdherence(rec.AdherencePct)
	}

	totalMS := time.Since(totalStart).Milliseconds()
	latency := models.TurnLatency{
		VectorSearchMS:  vectorSearchMS,
		LLMGenerationMS: llmMS,
		TotalMS:         totalMS,
	}
	turnID := s.recordTurn(ctx, sess, input, rewrittenQuery, filterMap(filter), false, nil, answerText, finalRecs, chunks, false, runtimeCfg.SimilarityThreshold, latency, rewriteTokens)

	res := &RecommendationResult{
		SessionID:            sessionHex(sess),
		TurnID:               turnID,
		Answer:               answerText,
		Recommendations:      finalRecs,
		GlossaryTechnologies: glossaryRefs,
	}
	if input.IsAdmin {
		res.RAGDiagnostics = &RAGDiagnostics{
			RewrittenQuery:      rewrittenQuery,
			SimilarityThreshold: runtimeCfg.SimilarityThreshold,
			Chunks:              chunks,
			Latency:             latency,
		}
	}
	return res, nil
}

func normalizeCandidateID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, `objectid("`) && strings.HasSuffix(lower, `")`) {
		s = s[len(`objectid("`) : len(s)-2]
	} else if strings.HasPrefix(lower, `objectid('`) && strings.HasSuffix(lower, `')`) {
		s = s[len(`objectid('`) : len(s)-2]
	}
	s = strings.Trim(s, `"'`)
	return strings.ToLower(strings.TrimSpace(s))
}

func buildFallbackJustification(s models.Tenis) string {
	parts := make([]string, 0, 3)
	if brand := strings.TrimSpace(s.Brand); brand != "" {
		if cat := strings.TrimSpace(s.Category); cat != "" {
			parts = append(parts, fmt.Sprintf("%s (%s)", brand, cat))
		} else {
			parts = append(parts, brand)
		}
	} else if cat := strings.TrimSpace(s.Category); cat != "" {
		parts = append(parts, cat)
	}
	if s.Ratings != nil {
		parts = append(parts, fmt.Sprintf(
			"Amortecimento %d/100, Aderência %d/100, Conforto %d/100",
			s.Ratings.Cushioning, s.Ratings.Grip, s.Ratings.Comfort,
		))
	}
	if len(parts) == 0 {
		return "Modelo compatível recuperado do catálogo vetorizado."
	}
	return "Modelo compatível recuperado via busca vetorial: " + strings.Join(parts, " · ") + "."
}

func buildIdempotencyCacheKey(explicitKey string, in RecommendInput) string {
	type canonicalInput struct {
		SessionID         string `json:"session_id,omitempty"`
		Message           string `json:"message"`
		SkipQualification bool   `json:"skip_qualification,omitempty"`
		Category          string `json:"category,omitempty"`
		Modality          string `json:"modality,omitempty"`
		Brand             string `json:"brand,omitempty"`
		MinPriceCents     *int64 `json:"min_price_cents,omitempty"`
		MaxPriceCents     *int64 `json:"max_price_cents,omitempty"`
		TopK              int    `json:"top_k"`
	}
	payload, _ := json.Marshal(canonicalInput{
		SessionID:         strings.TrimSpace(in.SessionID),
		Message:           strings.Join(strings.Fields(strings.ToLower(in.Message)), " "),
		SkipQualification: in.SkipQualification,
		Category:          strings.ToLower(strings.TrimSpace(in.Category)),
		Modality:          strings.ToLower(strings.TrimSpace(in.Modality)),
		Brand:             strings.ToLower(strings.TrimSpace(in.Brand)),
		MinPriceCents:     in.MinPriceCents,
		MaxPriceCents:     in.MaxPriceCents,
		TopK:              in.TopK,
	})
	sum := sha256.Sum256(payload)
	inputHash := hex.EncodeToString(sum[:])
	if explicitKey != "" {
		return explicitKey + ":" + inputHash
	}
	return inputHash
}

func (s *Service) getCached(key string) *RecommendationResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.cache[key]
	if !ok {
		return nil
	}
	if time.Now().After(entry.expiresAt) {
		delete(s.cache, key)
		return nil
	}
	return cloneRecommendationResult(entry.result)
}

func (s *Service) putCached(key string, res *RecommendationResult) {
	if res == nil {
		return
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cache) >= maxIdempotencyEntries {
		for k, v := range s.cache {
			if now.After(v.expiresAt) {
				delete(s.cache, k)
			}
		}
		if len(s.cache) >= maxIdempotencyEntries {
			for k := range s.cache {
				delete(s.cache, k)
				break
			}
		}
	}

	s.cache[key] = cachedRecommendation{
		result:    cloneRecommendationResult(res),
		expiresAt: now.Add(s.ttl),
	}
}

func cloneRecommendationResult(in *RecommendationResult) *RecommendationResult {
	if in == nil {
		return nil
	}
	recs := make([]RecommendedSneaker, len(in.Recommendations))
	copy(recs, in.Recommendations)
	gloss := make([]GlossaryReference, len(in.GlossaryTechnologies))
	copy(gloss, in.GlossaryTechnologies)
	qual := make([]string, len(in.QualificationQuestions))
	copy(qual, in.QualificationQuestions)
	return &RecommendationResult{
		SessionID:              in.SessionID,
		TurnID:                 in.TurnID,
		IsQualification:        in.IsQualification,
		QualificationQuestions: qual,
		Answer:                 in.Answer,
		Recommendations:        recs,
		GlossaryTechnologies:   gloss,
		RAGDiagnostics:         in.RAGDiagnostics,
	}
}

func (s *Service) retrieveCandidates(ctx context.Context, queryVec []float32, filter product.SneakerFilter, limit int) ([]models.Tenis, error) {
	if limit <= 0 {
		limit = DefaultTopK
	}

	candidates, vectorErr := s.shoeRepo.VectorSearch(ctx, queryVec, filter, limit)
	if vectorErr == nil && len(candidates) > 0 {
		return candidates, nil
	}

	// Fallback 1: busca paginada com os mesmos filtros (funciona mesmo sem índice Atlas Vector Search).
	filterWithPage := filter
	filterWithPage.Page = 1
	filterWithPage.Limit = int64(limit)
	if filtered, _, listErr := s.shoeRepo.ListFiltered(ctx, filterWithPage); listErr == nil && len(filtered) > 0 {
		return filtered, nil
	}

	// Fallback 2: relaxa filtros restritivos caso nenhum item tenha batido exatamente.
	if filter.Category != "" || filter.Brand != "" || filter.MinPriceCents != nil || filter.MaxPriceCents != nil {
		if relaxed, _, listErr := s.shoeRepo.ListFiltered(ctx, product.SneakerFilter{
			Page:  1,
			Limit: int64(limit),
		}); listErr == nil && len(relaxed) > 0 {
			return relaxed, nil
		}
	}

	// Fallback 3: aproveita modelos já cadastrados no pipeline mesmo que ainda não estejam vetorizados.
	if board, boardErr := s.shoeRepo.ListPipelineBoard(ctx); boardErr == nil && len(board) > 0 {
		selected := selectBestBoardCandidates(board, filter, limit)
		if len(selected) > 0 {
			return selected, nil
		}
	}

	if vectorErr != nil {
		return nil, vectorErr
	}
	return []models.Tenis{}, nil
}

func selectBestBoardCandidates(board []models.Tenis, filter product.SneakerFilter, limit int) []models.Tenis {
	statusRank := func(status string) int {
		switch status {
		case models.StatusVectorized:
			return 5
		case models.StatusDataFullyCollected:
			return 4
		case models.StatusDataExtracted:
			return 3
		case models.StatusGeneratedQueries:
			return 2
		case models.StatusPending:
			return 1
		default:
			return 0
		}
	}

	matchesFilter := func(s models.Tenis) bool {
		if brand := strings.TrimSpace(strings.ToLower(filter.Brand)); brand != "" {
			if !strings.Contains(strings.ToLower(s.Brand), brand) && !strings.Contains(strings.ToLower(s.Name), brand) {
				return false
			}
		}
		if cat := strings.TrimSpace(strings.ToLower(filter.Category)); cat != "" {
			if !strings.Contains(strings.ToLower(s.Category), cat) {
				return false
			}
		}
		if filter.MaxPriceCents != nil && s.PriceCents > 0 && s.PriceCents > *filter.MaxPriceCents {
			return false
		}
		if filter.MinPriceCents != nil && s.PriceCents > 0 && s.PriceCents < *filter.MinPriceCents {
			return false
		}
		return true
	}

	ranked := make([]models.Tenis, 0, len(board))
	for _, s := range board {
		if matchesFilter(s) {
			ranked = append(ranked, s)
		}
	}
	if len(ranked) == 0 {
		ranked = append(ranked, board...)
	}

	// Ordenação simples por estágio mais completo no pipeline.
	for i := 0; i < len(ranked); i++ {
		for j := i + 1; j < len(ranked); j++ {
			if statusRank(ranked[j].Status) > statusRank(ranked[i].Status) {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}

	if len(ranked) > limit {
		return ranked[:limit]
	}
	return ranked
}

type scoredCandidate struct {
	shoe           models.Tenis
	technicalScore float64
	adherencePct   int
	rankScore      float64
	excerpt        string
}

func scoreAndRankCandidates(candidates []models.Tenis, query string, filter product.SneakerFilter, cfg models.SystemSettings) []scoredCandidate {
	if len(candidates) == 0 {
		return nil
	}

	activeBoosts := make(map[string]float64, len(cfg.CommercialPriorities))
	for _, rule := range cfg.CommercialPriorities {
		if rule.Active && strings.TrimSpace(rule.Brand) != "" && rule.BoostWeight > 0 {
			activeBoosts[strings.ToLower(strings.TrimSpace(rule.Brand))] = rule.BoostWeight
		}
	}

	queryTokens := strings.Fields(strings.ToLower(query))
	out := make([]scoredCandidate, 0, len(candidates))
	for idx, shoe := range candidates {
		// Base técnica decrescente pelo ranking vetorial/catálogo (0.86..0.72), mantendo compatibilidade com threshold padrão 0.70.
		base := 0.86 - float64(idx)*0.025
		if base < 0.72 {
			base = 0.72
		}

		// Bônus técnico por aderência a tokens da query e atributos reais.
		haystack := strings.ToLower(strings.Join([]string{
			shoe.Name,
			shoe.Brand,
			shoe.Category,
			shoe.EditorialDescription,
			shoe.IdealFor,
			strings.Join(shoe.Modalities, " "),
		}, " "))
		hits := 0
		for _, tok := range queryTokens {
			if len(tok) >= 3 && strings.Contains(haystack, tok) {
				hits++
			}
		}
		if hits > 0 {
			bonus := float64(hits) * 0.02
			if bonus > 0.08 {
				bonus = 0.08
			}
			base += bonus
		}
		if filter.Modality != "" {
			for _, m := range shoe.Modalities {
				if m == filter.Modality {
					base += 0.04
					break
				}
			}
		}
		if filter.Brand != "" && strings.EqualFold(strings.TrimSpace(shoe.Brand), strings.TrimSpace(filter.Brand)) {
			base += 0.03
		}
		if base > 0.98 {
			base = 0.98
		}

		adherencePct := int(base*100 + 0.5)
		if adherencePct > 99 {
			adherencePct = 99
		}
		if adherencePct < 1 {
			adherencePct = 1
		}

		// Bônus comercial afeta exclusivamente o desempate/ordenação (rankScore), sem alterar adherencePct.
		rankScore := base
		if boost, ok := activeBoosts[strings.ToLower(strings.TrimSpace(shoe.Brand))]; ok {
			rankScore += boost
		}

		excerpt := strings.TrimSpace(shoe.IdealFor)
		if excerpt == "" {
			excerpt = strings.TrimSpace(shoe.EditorialDescription)
		}
		if excerpt == "" && len(shoe.SourceSnippets) > 0 {
			excerpt = shoe.SourceSnippets[0].Snippet
		}
		if len([]rune(excerpt)) > 180 {
			excerpt = string([]rune(excerpt)[:180]) + "..."
		}

		out = append(out, scoredCandidate{
			shoe:           shoe,
			technicalScore: base,
			adherencePct:   adherencePct,
			rankScore:      rankScore,
			excerpt:        excerpt,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].rankScore > out[j].rankScore
	})
	return out
}

func applyDynamicCardinality(recs []RecommendedSneaker, maxLimit int) []RecommendedSneaker {
	if len(recs) == 0 {
		return recs
	}
	topPct := recs[0].AdherencePct
	target := 3
	if topPct >= 90 {
		target = 1
	} else if topPct >= 78 {
		target = 2
	}
	if maxLimit > 0 && maxLimit < target {
		target = maxLimit
	}
	if len(recs) > target {
		return recs[:target]
	}
	return recs
}

func extractSneakerSources(s models.Tenis) []models.TurnSourceLink {
	seen := make(map[string]struct{})
	out := make([]models.TurnSourceLink, 0, len(s.SourceSnippets)+1)
	for _, ev := range s.SourceSnippets {
		u := strings.TrimSpace(ev.SourceURL)
		if u == "" {
			continue
		}
		if _, dup := seen[u]; dup {
			continue
		}
		seen[u] = struct{}{}
		title := strings.TrimSpace(ev.Field)
		if title == "" {
			title = "Fonte técnica"
		}
		out = append(out, models.TurnSourceLink{Title: title, URL: u})
		if len(out) >= 4 {
			return out
		}
	}
	if u := strings.TrimSpace(s.Url); u != "" {
		if _, dup := seen[u]; !dup {
			out = append(out, models.TurnSourceLink{Title: "Catálogo oficial", URL: u})
		}
	}
	return out
}

func buildRetrievedChunks(scored []scoredCandidate) []models.RetrievedChunk {
	chunks := make([]models.RetrievedChunk, 0, len(scored))
	for _, sc := range scored {
		chunks = append(chunks, models.RetrievedChunk{
			SneakerID:       sc.shoe.ID.Hex(),
			SneakerName:     sc.shoe.Name,
			SimilarityScore: sc.technicalScore,
			Excerpt:         sc.excerpt,
		})
	}
	return chunks
}

func isVaguePrompt(msg string, history []string) bool {
	if len(history) > 0 {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(msg))
	words := strings.Fields(lower)
	if len(words) >= 6 {
		return false
	}
	specificHints := []string{
		"corrida", "trilha", "trail", "basquete", "academia", "treino", "vôlei", "volei",
		"quadra", "casual", "maratona", "asfalto", "nike", "asics", "hoka", "adidas",
		"new balance", "saucony", "mizuno", "r$", "reais", "drop", "leve", "amortecimento",
		"macio", "confortavel", "confortável", "estavel", "estável", "rapido", "rápido", "amortecido",
	}
	for _, hint := range specificHints {
		if strings.Contains(lower, hint) {
			return false
		}
	}
	return true
}

func (s *Service) recordTurn(
	ctx context.Context,
	sess *models.ChatSession,
	input RecommendInput,
	rewritten string,
	filters map[string]any,
	isQual bool,
	questions []string,
	answer string,
	recs []RecommendedSneaker,
	chunks []models.RetrievedChunk,
	guardrailTriggered bool,
	threshold float64,
	latency models.TurnLatency,
	tokens models.TurnTokens,
) string {
	if s.auditRepo == nil || sess == nil {
		return ""
	}
	turnRecs := make([]models.TurnRecommendation, 0, len(recs))
	for _, r := range recs {
		turnRecs = append(turnRecs, models.TurnRecommendation{
			SneakerID:     r.Sneaker.ID.Hex(),
			Name:          r.Sneaker.Name,
			AdherencePct:  r.AdherencePct,
			Justification: r.Justification,
			Sources:       r.Sources,
		})
	}
	turn := &models.ChatTurn{
		ID:                     bson.NewObjectID(),
		SessionID:              sess.ID,
		UserMessage:            input.Message,
		RewrittenQuery:         rewritten,
		ExtractedFilters:       filters,
		IsQualification:        isQual,
		QualificationQuestions: questions,
		AssistantAnswer:        answer,
		Recommendations:        turnRecs,
		RetrievedChunks:        chunks,
		GuardrailTriggered:     guardrailTriggered,
		SimilarityThreshold:    threshold,
		LatencyMS:              latency,
		Tokens:                 tokens,
		CreatedAt:              time.Now().UTC(),
	}
	if err := s.auditRepo.AppendTurn(ctx, turn); err != nil {
		return ""
	}
	return turn.ID.Hex()
}

func sessionHex(sess *models.ChatSession) string {
	if sess == nil || sess.ID.IsZero() {
		return ""
	}
	return sess.ID.Hex()
}

func filterMap(f product.SneakerFilter) map[string]any {
	out := make(map[string]any)
	if f.Modality != "" {
		out["modality"] = f.Modality
	}
	if f.Category != "" {
		out["category"] = f.Category
	}
	if f.Brand != "" {
		out["brand"] = f.Brand
	}
	if f.MaxPriceCents != nil {
		out["max_price_cents"] = *f.MaxPriceCents
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
