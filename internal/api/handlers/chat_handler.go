package handlers

import (
	"context"
	"errors"
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/rag"
	"strings"

	"github.com/gin-gonic/gin"
)

// ChatRecommender define o contrato mínimo consumido pelo handler HTTP do Chat RAG.
type ChatRecommender interface {
	Recommend(ctx context.Context, input rag.RecommendInput) (*rag.RecommendationResult, error)
}

// ChatHandler expõe o endpoint conversacional de recomendação com IA (RAG).
type ChatHandler struct {
	recommender ChatRecommender
}

// NewChatHandler cria o handler HTTP do Chat RAG.
func NewChatHandler(recommender ChatRecommender) *ChatHandler {
	return &ChatHandler{recommender: recommender}
}

// RegisterRoutes registra POST /api/v1/chat/recommendations no grupo protegido por autenticação JWT.
func (h *ChatHandler) RegisterRoutes(_ *gin.RouterGroup, protected *gin.RouterGroup, _ *gin.RouterGroup) {
	chat := protected.Group("/chat")
	chat.POST("/recommendations", h.Recommend)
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

	if idempotencyKey != "" {
		c.Header("Idempotency-Key", idempotencyKey)
	}
	api.RespondSuccess(c, http.StatusOK, result)
}
