package handlers

import (
	"context"
	"errors"
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/api/middleware"
	"sistemaTenis/internal/audit"
	"sistemaTenis/internal/metrics"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/rag"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// ChatRecommender define o contrato mínimo consumido pelo handler HTTP do Chat RAG.
type ChatRecommender interface {
	Recommend(ctx context.Context, input rag.RecommendInput) (*rag.RecommendationResult, error)
}

// ChatHandler expõe o endpoint conversacional de recomendação com IA (RAG) e feedback.
type ChatHandler struct {
	recommender ChatRecommender
	auditRepo   audit.Repository
}

// NewChatHandler cria o handler HTTP do Chat RAG.
func NewChatHandler(recommender ChatRecommender) *ChatHandler {
	return &ChatHandler{recommender: recommender}
}

// SetAuditRepository injeta o repositório de auditoria para registro de feedback por turno.
func (h *ChatHandler) SetAuditRepository(repo audit.Repository) {
	if h != nil {
		h.auditRepo = repo
	}
}

// RegisterRoutes registra rotas do Chat RAG e feedback no grupo protegido por autenticação JWT.
func (h *ChatHandler) RegisterRoutes(_ *gin.RouterGroup, protected *gin.RouterGroup, _ *gin.RouterGroup) {
	chat := protected.Group("/chat")
	chat.POST("/recommendations", h.Recommend)
	chat.POST("/turns/:turnId/feedback", h.RecordFeedback)
}

// Recommend processa a consulta em linguagem natural e retorna recomendações fundamentadas via RAG.
func (h *ChatHandler) Recommend(c *gin.Context) {
	if h.recommender == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "serviço de recomendação RAG não configurado")
		return
	}

	var req rag.RecommendInput
	if err := c.ShouldBindJSON(&req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "payload JSON inválido")
		return
	}
	if err := req.Validate(); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		return
	}

	if rawUID := strings.TrimSpace(c.GetString(middleware.ContextUserIDKey)); rawUID != "" {
		if oid, err := bson.ObjectIDFromHex(rawUID); err == nil {
			req.UserID = oid
		}
	}
	req.UserEmail = strings.TrimSpace(c.GetString(middleware.ContextEmailKey))
	req.IsAdmin = strings.EqualFold(strings.TrimSpace(c.GetString(middleware.ContextRoleKey)), models.RoleAdmin)

	idempotencyKey := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	ctx := rag.WithIdempotencyKey(c.Request.Context(), idempotencyKey)

	result, err := h.recommender.Recommend(ctx, req)
	if err != nil {
		if errors.Is(err, rag.ErrInvalidInput) {
			api.RespondError(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
			return
		}
		api.RespondError(c, http.StatusBadGateway, "RECOMMENDATION_ERROR", err.Error())
		return
	}

	if result != nil && !req.IsAdmin {
		result.RAGDiagnostics = nil
	}

	if idempotencyKey != "" {
		c.Header("Idempotency-Key", idempotencyKey)
	}
	api.RespondSuccess(c, http.StatusOK, result)
}

type chatFeedbackRequest struct {
	Feedback string `json:"feedback" binding:"required"`
}

// RecordFeedback registra voto "useful" ou "not_useful" em um turno de conversa do usuário autenticado.
func (h *ChatHandler) RecordFeedback(c *gin.Context) {
	if h.auditRepo == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "repositório de auditoria não configurado")
		return
	}

	turnID, err := bson.ObjectIDFromHex(strings.TrimSpace(c.Param("turnId")))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "turnId inválido")
		return
	}

	userID, err := bson.ObjectIDFromHex(strings.TrimSpace(c.GetString(middleware.ContextUserIDKey)))
	if err != nil {
		api.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "usuário autenticado inválido")
		return
	}

	var req chatFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "feedback é obrigatório")
		return
	}

	feedback := strings.TrimSpace(strings.ToLower(req.Feedback))
	if feedback != models.FeedbackUseful && feedback != models.FeedbackNotUseful {
		api.RespondError(c, http.StatusBadRequest, "INVALID_FEEDBACK", "feedback deve ser 'useful' ou 'not_useful'")
		return
	}

	updated, err := h.auditRepo.RecordFeedback(c.Request.Context(), turnID, userID, feedback)
	if err != nil {
		if errors.Is(err, audit.ErrTurnNotFound) || errors.Is(err, audit.ErrSessionNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", "turno de conversa não encontrado")
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "FEEDBACK_ERROR", err.Error())
		return
	}

	if updated.Feedback == models.FeedbackUseful {
		metrics.Default().IncChatFeedback("POSITIVE")
	} else if updated.Feedback == models.FeedbackNotUseful {
		metrics.Default().IncChatFeedback("NEGATIVE")
	}

	api.RespondSuccess(c, http.StatusOK, gin.H{
		"turn_id":  updated.ID.Hex(),
		"feedback": updated.Feedback,
	})
}
