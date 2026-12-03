package handlers

import (
	"errors"
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/api/middleware"
	"sistemaTenis/internal/audit"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/settings"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// AdminHandler expõe governança em tempo real (guardrails, prioridades comerciais) e auditoria de conversas.
type AdminHandler struct {
	settingsRepo settings.Repository
	auditRepo    audit.Repository
}

// NewAdminHandler cria o handler administrativo de configurações e auditoria.
func NewAdminHandler(settingsRepo settings.Repository, auditRepo audit.Repository) *AdminHandler {
	return &AdminHandler{
		settingsRepo: settingsRepo,
		auditRepo:    auditRepo,
	}
}

// RegisterRoutes registra endpoints exclusivos de administrador sob /api/v1/admin.
func (h *AdminHandler) RegisterRoutes(_, _, admin *gin.RouterGroup) {
	if admin == nil {
		return
	}
	grp := admin.Group("/admin")
	grp.GET("/settings", h.GetSettings)
	grp.PUT("/settings", h.UpdateSettings)
	grp.GET("/chat-audits", h.ListChatAudits)
	grp.GET("/chat-audits/:sessionId", h.GetChatAuditDetail)
	grp.GET("/observability", h.GetObservability)
}

// GetObservability retorna o snapshot consolidado de FinOps, RAG, Scraper, Demanda e SRE para o painel /admin.
func (h *AdminHandler) GetObservability(c *gin.Context) {
	api.RespondSuccess(c, http.StatusOK, metrics.Default().Snapshot())
}

// GetSettings retorna as configurações atuais de guardrails e priorização comercial.
func (h *AdminHandler) GetSettings(c *gin.Context) {
	if h.settingsRepo == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "repositório de configurações não configurado")
		return
	}
	cfg, err := h.settingsRepo.GetRuntimeSettings(c.Request.Context())
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "SETTINGS_FETCH_ERROR", err.Error())
		return
	}
	api.RespondSuccess(c, http.StatusOK, cfg)
}

type updateSettingsRequest struct {
	SimilarityThreshold  float64                    `json:"similarity_threshold"`
	CommercialPriorities []models.BrandPriorityRule `json:"commercial_priorities"`
}

// UpdateSettings valida e persiste as configurações de guardrails e regras comerciais sem redeploy.
func (h *AdminHandler) UpdateSettings(c *gin.Context) {
	if h.settingsRepo == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "repositório de configurações não configurado")
		return
	}

	var req updateSettingsRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}

	input := models.SystemSettings{
		ID:                   models.RuntimeGuardrailsSettingsID,
		SimilarityThreshold:  req.SimilarityThreshold,
		CommercialPriorities: req.CommercialPriorities,
		UpdatedBy:            strings.TrimSpace(c.GetString(middleware.ContextEmailKey)),
		UpdatedAt:            time.Now().UTC(),
	}

	saved, err := h.settingsRepo.SaveRuntimeSettings(c.Request.Context(), input)
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_SETTINGS", err.Error())
		return
	}
	api.RespondSuccess(c, http.StatusOK, saved)
}

// ListChatAudits lista sessões de chat para auditoria com suporte aos 5 filtros rápidos.
func (h *AdminHandler) ListChatAudits(c *gin.Context) {
	if h.auditRepo == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "repositório de auditoria não configurado")
		return
	}

	filter := strings.TrimSpace(c.DefaultQuery("filter", audit.FilterAll))
	page := int64(1)
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			api.RespondError(c, http.StatusBadRequest, "INVALID_FILTER", "page deve ser inteiro positivo")
			return
		}
		page = v
	}
	limit := int64(20)
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 || v > 100 {
			api.RespondError(c, http.StatusBadRequest, "INVALID_FILTER", "limit deve estar entre 1 e 100")
			return
		}
		limit = v
	}

	sessions, total, err := h.auditRepo.ListSessions(c.Request.Context(), filter, page, limit)
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "AUDIT_FETCH_ERROR", err.Error())
		return
	}

	api.RespondSuccessWithMeta(c, http.StatusOK, sessions, gin.H{
		"page":   page,
		"limit":  limit,
		"total":  total,
		"filter": filter,
	})
}

// GetChatAuditDetail retorna a sessão completa e todos os seus turnos para inspeção técnica.
func (h *AdminHandler) GetChatAuditDetail(c *gin.Context) {
	if h.auditRepo == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "repositório de auditoria não configurado")
		return
	}

	sessionID, err := bson.ObjectIDFromHex(strings.TrimSpace(c.Param("sessionId")))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "sessionId inválido")
		return
	}

	detail, err := h.auditRepo.GetSessionDetail(c.Request.Context(), sessionID)
	if err != nil {
		if errors.Is(err, audit.ErrSessionNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "AUDIT_DETAIL_ERROR", err.Error())
		return
	}

	api.RespondSuccess(c, http.StatusOK, detail)
}
