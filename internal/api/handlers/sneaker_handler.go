package handlers

import (
	"fmt"
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/crawler"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/product"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// SneakerHandler expõe listagem filtrada, comparador e CRUD idempotente de tênis.
type SneakerHandler struct {
	repo product.ShoeRepository
}

// NewSneakerHandler cria o handler de catálogo e comparação.
func NewSneakerHandler(repo product.ShoeRepository) *SneakerHandler {
	return &SneakerHandler{repo: repo}
}

// RegisterRoutes registra rotas públicas de leitura/comparação e administrativas de escrita.
func (h *SneakerHandler) RegisterRoutes(public, _, admin *gin.RouterGroup) {
	sneakersPublic := public.Group("/sneakers")
	sneakersPublic.GET("", h.List)
	sneakersPublic.GET("/modalities", h.GetModalities)
	sneakersPublic.GET("/compare", h.Compare)
	sneakersPublic.POST("/compare", h.Compare)
	sneakersPublic.GET("/:id", h.GetByID)

	sneakersAdmin := admin.Group("/sneakers")
	sneakersAdmin.POST("", h.Create)
	sneakersAdmin.PUT("/:id", h.Update)
	sneakersAdmin.DELETE("/:id", h.Delete)
}

// GetModalities retorna as modalidades padronizadas com a contagem de tênis vetorizados.
func (h *SneakerHandler) GetModalities(c *gin.Context) {
	items, err := h.repo.ListModalitiesWithCount(c.Request.Context())
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao listar modalidades")
		return
	}
	api.RespondSuccess(c, http.StatusOK, items)
}

type sneakerPayload struct {
	Name       string          `json:"name"`
	Brand      string          `json:"brand"`
	Price      string          `json:"price"`
	PriceCents int64           `json:"price_cents"`
	Category   string          `json:"category"`
	Url        string          `json:"url"`
	Ratings    *models.Ratings `json:"ratings"`
}

// List retorna tênis paginados aplicando filtros combinados de catálogo e ratings (0-100).
func (h *SneakerHandler) List(c *gin.Context) {
	filter, err := parseSneakerFilter(c)
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}

	items, total, err := h.repo.ListFiltered(c.Request.Context(), filter)
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao listar tênis")
		return
	}
	if modSlug := models.NormalizeModality(filter.Modality); modSlug != "" {
		metrics.Default().IncModalitySearch(modSlug)
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	api.RespondSuccessWithMeta(c, http.StatusOK, items, gin.H{
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

// GetByID retorna um tênis específico pelo seu ObjectID.
func (h *SneakerHandler) GetByID(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "identificador de tênis inválido")
		return
	}

	shoe, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		api.RespondError(c, http.StatusNotFound, "NOT_FOUND", "tênis não encontrado")
		return
	}

	api.RespondSuccess(c, http.StatusOK, shoe)
}

// Compare compara 2 a 4 tênis distintos lado a lado destacando os vencedores por atributo, vencedor geral e pares sugeridos.
func (h *SneakerHandler) Compare(c *gin.Context) {
	var rawList []string
	if c.Request.Method == http.MethodPost {
		var body struct {
			IDs []string `json:"ids"`
		}
		if err := decodeStrictJSON(c, &body); err != nil {
			api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
			return
		}
		rawList = body.IDs
	} else {
		rawIDs := strings.TrimSpace(c.Query("ids"))
		if rawIDs != "" {
			rawList = strings.Split(rawIDs, ",")
		}
	}

	if len(rawList) == 0 {
		api.RespondError(c, http.StatusBadRequest, "INVALID_IDS", "informe de 2 a 4 IDs distintos para comparação")
		return
	}

	seen := make(map[bson.ObjectID]struct{}, len(rawList))
	ids := make([]bson.ObjectID, 0, len(rawList))
	for _, p := range rawList {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		id, err := bson.ObjectIDFromHex(trimmed)
		if err != nil {
			api.RespondError(c, http.StatusBadRequest, "INVALID_ID", fmt.Sprintf("ID inválido: %s", trimmed))
			return
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	if len(ids) < 2 || len(ids) > 4 {
		api.RespondError(c, http.StatusBadRequest, "INVALID_IDS", "comparação exige entre 2 e 4 tênis distintos")
		return
	}

	sneakers, err := h.repo.FindByIDs(c.Request.Context(), ids)
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao buscar tênis para comparação")
		return
	}
	if len(sneakers) != len(ids) {
		api.RespondError(c, http.StatusNotFound, "NOT_FOUND", "um ou mais tênis solicitados não foram encontrados")
		return
	}

	// Preserva a ordem solicitada pelos IDs.
	byID := make(map[bson.ObjectID]models.Tenis, len(sneakers))
	for _, s := range sneakers {
		byID[s.ID] = s
	}
	ordered := make([]models.Tenis, 0, len(ids))
	for _, id := range ids {
		if s, ok := byID[id]; ok {
			ordered = append(ordered, s)
		}
	}

	winners := computeRatingWinners(ordered)
	overallWinnerID := computeOverallWinner(ordered, winners)
	suggestedPairs := h.suggestComparisonPairs(c, ordered, seen)

	api.RespondSuccess(c, http.StatusOK, gin.H{
		"sneakers":          ordered,
		"winners":           winners,
		"attribute_winners": winners,
		"overall_winner_id": overallWinnerID,
		"suggested_pairs":   suggestedPairs,
	})
}

// Create persiste um tênis de forma idempotente (201 se inédito; 200 com registro existente se URL já cadastrada).
func (h *SneakerHandler) Create(c *gin.Context) {
	var req sneakerPayload
	if err := decodeStrictJSON(c, &req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}

	canonicalURL := crawler.NormalizeURL(req.Url)
	if canonicalURL == "" || strings.TrimSpace(req.Name) == "" {
		api.RespondError(c, http.StatusBadRequest, "INVALID_INPUT", "name e url válida são obrigatórios")
		return
	}
	if req.Ratings != nil {
		if err := req.Ratings.Validate(); err != nil {
			api.RespondError(c, http.StatusBadRequest, "INVALID_RATINGS", err.Error())
			return
		}
	}

	if existing, err := h.repo.FindByURL(c.Request.Context(), canonicalURL); err == nil && existing != nil {
		api.RespondSuccess(c, http.StatusOK, existing)
		return
	}

	shoe := &models.Tenis{
		ID:         bson.NewObjectID(),
		Name:       strings.TrimSpace(req.Name),
		Brand:      strings.TrimSpace(req.Brand),
		Price:      strings.TrimSpace(req.Price),
		PriceCents: req.PriceCents,
		Category:   strings.TrimSpace(req.Category),
		Url:        canonicalURL,
		Status:     models.StatusPending,
		Ratings:    req.Ratings,
	}

	if err := h.repo.UpsertBasic(c.Request.Context(), shoe); err != nil {
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao criar tênis")
		return
	}

	api.RespondSuccess(c, http.StatusCreated, shoe)
}

// Update atualiza os dados de um tênis existente validando ratings na faixa 0-100.
func (h *SneakerHandler) Update(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "identificador de tênis inválido")
		return
	}

	var req sneakerPayload
	if err := decodeStrictJSON(c, &req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		api.RespondError(c, http.StatusBadRequest, "INVALID_INPUT", "name é obrigatório")
		return
	}
	if req.Ratings != nil {
		if err := req.Ratings.Validate(); err != nil {
			api.RespondError(c, http.StatusBadRequest, "INVALID_RATINGS", err.Error())
			return
		}
	}

	updateShoe := &models.Tenis{
		Name:       strings.TrimSpace(req.Name),
		Brand:      strings.TrimSpace(req.Brand),
		Price:      strings.TrimSpace(req.Price),
		PriceCents: req.PriceCents,
		Category:   strings.TrimSpace(req.Category),
		Ratings:    req.Ratings,
	}

	if err := h.repo.Update(c.Request.Context(), id, updateShoe); err != nil {
		api.RespondError(c, http.StatusNotFound, "NOT_FOUND", "tênis não encontrado")
		return
	}

	updated, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		api.RespondSuccess(c, http.StatusOK, gin.H{"id": id.Hex(), "updated": true})
		return
	}
	api.RespondSuccess(c, http.StatusOK, updated)
}

// Delete remove fisicamente o tênis e suas queries vinculadas.
func (h *SneakerHandler) Delete(c *gin.Context) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "identificador de tênis inválido")
		return
	}

	if err := h.repo.DeleteByID(c.Request.Context(), id); err != nil {
		api.RespondError(c, http.StatusNotFound, "NOT_FOUND", "tênis não encontrado")
		return
	}

	api.RespondSuccess(c, http.StatusOK, gin.H{"deleted": true, "id": id.Hex()})
}

func parseSneakerFilter(c *gin.Context) (product.SneakerFilter, error) {
	var f product.SneakerFilter
	f.Category = c.Query("category")
	f.Modality = c.Query("modality")
	f.Search = c.Query("search")
	f.Brand = c.Query("brand")

	if raw := c.Query("page"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			return f, fmt.Errorf("page deve ser inteiro positivo")
		}
		f.Page = v
	}
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 || v > 100 {
			return f, fmt.Errorf("limit deve estar entre 1 e 100")
		}
		f.Limit = v
	}
	if raw := c.Query("min_price_cents"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			return f, fmt.Errorf("min_price_cents inválido")
		}
		f.MinPriceCents = &v
	}
	if raw := c.Query("max_price_cents"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			return f, fmt.Errorf("max_price_cents inválido")
		}
		f.MaxPriceCents = &v
	}

	var err error
	if f.MinCushioning, err = parseRatingParam(c, "min_cushioning"); err != nil {
		return f, err
	}
	if f.MinGrip, err = parseRatingParam(c, "min_grip"); err != nil {
		return f, err
	}
	if f.MinComfort, err = parseRatingParam(c, "min_comfort"); err != nil {
		return f, err
	}
	if f.MinWeight, err = parseRatingParam(c, "min_weight"); err != nil {
		return f, err
	}
	if f.MinDurability, err = parseRatingParam(c, "min_durability"); err != nil {
		return f, err
	}

	return f, nil
}

func parseRatingParam(c *gin.Context, key string) (*int, error) {
	raw := c.Query(key)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 || v > 100 {
		return nil, fmt.Errorf("%s deve ser um inteiro entre 0 e 100", key)
	}
	return &v, nil
}

func computeRatingWinners(sneakers []models.Tenis) map[string]string {
	attrs := []struct {
		key string
		get func(r *models.Ratings) int
	}{
		{"cushioning", func(r *models.Ratings) int { return r.Cushioning }},
		{"grip", func(r *models.Ratings) int { return r.Grip }},
		{"comfort", func(r *models.Ratings) int { return r.Comfort }},
		{"weight", func(r *models.Ratings) int { return r.Weight }},
		{"durability", func(r *models.Ratings) int { return r.Durability }},
	}

	winners := make(map[string]string)
	for _, a := range attrs {
		bestVal := -1
		bestID := ""
		for _, s := range sneakers {
			if s.Ratings == nil {
				continue
			}
			val := a.get(s.Ratings)
			if val > bestVal {
				bestVal = val
				bestID = s.ID.Hex()
			}
		}
		if bestID != "" {
			winners[a.key] = bestID
		}
	}
	return winners
}

func computeOverallWinner(sneakers []models.Tenis, attrWinners map[string]string) string {
	winCount := make(map[string]int, len(sneakers))
	for _, id := range attrWinners {
		winCount[id]++
	}
	bestID := ""
	bestScore := -1
	bestWins := -1
	for _, s := range sneakers {
		if s.Ratings == nil {
			continue
		}
		total := s.Ratings.Cushioning + s.Ratings.Grip + s.Ratings.Comfort + s.Ratings.Weight + s.Ratings.Durability
		idHex := s.ID.Hex()
		wins := winCount[idHex]
		if total > bestScore || (total == bestScore && wins > bestWins) {
			bestScore = total
			bestWins = wins
			bestID = idHex
		}
	}
	return bestID
}

type suggestedCompareItem struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Brand      string   `json:"brand"`
	Price      string   `json:"price"`
	ImageURL   string   `json:"image_url,omitempty"`
	Modalities []string `json:"modalities,omitempty"`
	IdealFor   string   `json:"ideal_for,omitempty"`
}

func (h *SneakerHandler) suggestComparisonPairs(c *gin.Context, current []models.Tenis, exclude map[bson.ObjectID]struct{}) []suggestedCompareItem {
	filter := product.SneakerFilter{Limit: 8, Page: 1}
	if len(current) > 0 {
		if len(current[0].Modalities) > 0 {
			filter.Modality = current[0].Modalities[0]
		} else if current[0].Category != "" {
			filter.Category = current[0].Category
		}
	}
	candidates, _, err := h.repo.ListFiltered(c.Request.Context(), filter)
	if err != nil {
		return []suggestedCompareItem{}
	}
	suggestions := make([]suggestedCompareItem, 0, 3)
	for _, cand := range candidates {
		if _, skip := exclude[cand.ID]; skip {
			continue
		}
		suggestions = append(suggestions, suggestedCompareItem{
			ID:         cand.ID.Hex(),
			Name:       cand.Name,
			Brand:      cand.Brand,
			Price:      cand.Price,
			ImageURL:   cand.ImageURL,
			Modalities: cand.Modalities,
			IdealFor:   cand.IdealFor,
		})
		if len(suggestions) >= 3 {
			break
		}
	}
	return suggestions
}
