package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/discovery"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/pipeline"
	"sistemaTenis/internal/product"
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/internal/queryStorage"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// PipelineSneakerItem representa um tênis na visão das tabelas do dashboard.
type PipelineSneakerItem struct {
	ID                     string     `json:"id"`
	Name                   string     `json:"name"`
	Brand                  string     `json:"brand,omitempty"`
	Category               string     `json:"category"`
	Price                  string     `json:"price,omitempty"`
	Url                    string     `json:"url,omitempty"`
	ImageURL               string     `json:"image_url,omitempty"`
	SourceCount            int        `json:"source_count,omitempty"`
	Status                 string     `json:"status"`
	TableGroup             string     `json:"table_group"`
	Progress               int        `json:"progress"`
	Paused                 bool       `json:"paused"`
	PausedReason           string     `json:"paused_reason,omitempty"`
	CollectionAttempts     int        `json:"collection_attempts,omitempty"`
	ValidationAttempts     int        `json:"validation_attempts,omitempty"`
	VectorizationAttempts  int        `json:"vectorization_attempts,omitempty"`
	LastError              string     `json:"last_error,omitempty"`
	AllowedRollbackTargets []string   `json:"allowed_rollback_targets,omitempty"`
	UpdatedAt              *time.Time `json:"updated_at,omitempty"`
}

// PipelineBoardResponse agrupa os itens e as contagens para as 6 tabelas do dashboard.
type PipelineBoardResponse struct {
	Items  []PipelineSneakerItem `json:"items"`
	Counts map[string]int        `json:"counts"`
}

// TableGroupForStatus mapeia o status persistido no MongoDB para uma das 6 tabelas da tela.
func TableGroupForStatus(status string) string {
	switch status {
	case models.StatusPending:
		return models.StatusPending
	case models.StatusGeneratedQueries:
		return models.StatusGeneratedQueries
	case models.StatusCollecting, models.StatusDataExtracted:
		return models.StatusCollecting
	case models.StatusValidating, models.StatusDataFullyCollected:
		return models.StatusDataFullyCollected
	case models.StatusHumanVerification:
		return models.StatusHumanVerification
	case models.StatusVectorizing, models.StatusVectorized:
		return models.StatusVectorized
	case models.StatusCollectionFailed, models.StatusValidationFailed, models.StatusVectorizationFailed:
		return "failed"
	default:
		return "failed"
	}
}

// DefaultProgressForStatus retorna o percentual estimado de conclusão (0-100) do tênis no pipeline.
func DefaultProgressForStatus(status string) int {
	switch status {
	case models.StatusPending:
		return 10
	case models.StatusGeneratedQueries:
		return 25
	case models.StatusCollecting:
		return 40
	case models.StatusDataExtracted:
		return 60
	case models.StatusValidating:
		return 70
	case models.StatusDataFullyCollected:
		return 82
	case models.StatusVectorizing:
		return 90
	case models.StatusVectorized:
		return 100
	default:
		return 0
	}
}

func toPipelineSneakerItem(s models.Tenis) PipelineSneakerItem {
	lastErr := s.LastVectorizationError
	if lastErr == "" {
		lastErr = s.LastValidationError
	}
	if lastErr == "" {
		lastErr = s.LastCollectionError
	}
	var updatedAt *time.Time
	if !s.UpdatedAt.IsZero() {
		t := s.UpdatedAt
		updatedAt = &t
	}
	return PipelineSneakerItem{
		ID:                     s.ID.Hex(),
		Name:                   s.Name,
		Brand:                  s.Brand,
		Category:               s.Category,
		Price:                  s.Price,
		Url:                    s.Url,
		ImageURL:               s.ImageURL,
		SourceCount:            len(s.SourceSnippets),
		Status:                 s.Status,
		TableGroup:             TableGroupForStatus(s.Status),
		Progress:               DefaultProgressForStatus(s.Status),
		Paused:                 s.Paused,
		PausedReason:           s.PausedReason,
		CollectionAttempts:     s.CollectionAttempts,
		ValidationAttempts:     s.ValidationAttempts,
		VectorizationAttempts:  s.VectorizationAttempts,
		LastError:              lastErr,
		AllowedRollbackTargets: product.AllowedRollbackTargets(s.Status),
		UpdatedAt:              updatedAt,
	}
}

// DiscoveryRunner abstrai a execução da etapa de descoberta de novos tênis.
type DiscoveryRunner interface {
	Discover(ctx context.Context, limit int, topic string) (discovery.Result, error)
}

// PipelineHandler expõe controles idempotentes start/stop, visão por estado, descoberta e streaming SSE do pipeline.
type PipelineHandler struct {
	ctrl               *pipeline.Controller
	shoeRepo           product.ShoeRepository
	queryRepo          queryStorage.QueryRepository
	discoverySvc       DiscoveryRunner
	onApproveVectorize func(ctx context.Context)
}

// NewPipelineHandler cria o handler de controle operacional do pipeline.
func NewPipelineHandler(ctrl *pipeline.Controller, shoeRepo product.ShoeRepository, queryRepo queryStorage.QueryRepository) *PipelineHandler {
	return &PipelineHandler{
		ctrl:      ctrl,
		shoeRepo:  shoeRepo,
		queryRepo: queryRepo,
	}
}

// SetDiscoveryService injeta o serviço de descoberta de novos tênis (Etapa 01).
func (h *PipelineHandler) SetDiscoveryService(svc DiscoveryRunner) {
	if h != nil {
		h.discoverySvc = svc
	}
}

// SetVectorizationTrigger injeta callback opcional para disparar vetorização imediata após aprovação humana.
func (h *PipelineHandler) SetVectorizationTrigger(fn func(ctx context.Context)) {
	if h != nil {
		h.onApproveVectorize = fn
	}
}

// RegisterRoutes registra todas as rotas operacionais do pipeline no grupo admin.
func (h *PipelineHandler) RegisterRoutes(_, _, admin *gin.RouterGroup) {
	p := admin.Group("/pipeline")
	p.POST("/start", h.Start)
	p.POST("/stop", h.Stop)
	p.POST("/discover", h.Discover)
	p.GET("/status", h.Status)
	p.GET("/events", h.Events)
	p.GET("/sneakers", h.ListSneakers)
	p.POST("/sneakers/:id/pause", h.PauseSneaker)
	p.POST("/sneakers/:id/resume", h.ResumeSneaker)
	p.POST("/sneakers/:id/rollback", h.RollbackSneaker)
	p.GET("/human-verification", h.ListHumanVerification)
	p.POST("/human-verification/:id/approve", h.ApproveHumanVerification)
	p.POST("/human-verification/:id/reject", h.RejectHumanVerification)
}

// ListSneakers retorna todos os tênis e as contagens agrupadas para as 6 tabelas de estado.
func (h *PipelineHandler) ListSneakers(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}

	shoes, err := h.shoeRepo.ListPipelineBoard(c.Request.Context())
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "BOARD_FETCH_ERROR", err.Error())
		return
	}

	counts := map[string]int{
		models.StatusPending:            0,
		models.StatusGeneratedQueries:   0,
		models.StatusCollecting:         0,
		models.StatusDataFullyCollected: 0,
		models.StatusVectorized:         0,
		"failed":                        0,
	}

	items := make([]PipelineSneakerItem, 0, len(shoes))
	for _, s := range shoes {
		item := toPipelineSneakerItem(s)
		items = append(items, item)
		counts[item.TableGroup]++
	}

	api.RespondSuccess(c, http.StatusOK, PipelineBoardResponse{
		Items:  items,
		Counts: counts,
	})
}

type pauseSneakerRequest struct {
	Reason string `json:"reason"`
}

type rollbackSneakerRequest struct {
	TargetStatus string `json:"target_status" binding:"required"`
	Reason       string `json:"reason"`
}

// PauseSneaker pausa o processamento individual de um tênis de forma idempotente.
func (h *PipelineHandler) PauseSneaker(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}
	oid, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "id do tênis inválido")
		return
	}

	var req pauseSneakerRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "payload inválido")
		return
	}

	updated, err := h.shoeRepo.SetPaused(c.Request.Context(), oid, true, req.Reason)
	if err != nil {
		if errors.Is(err, product.ErrShoeNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "PAUSE_ERROR", err.Error())
		return
	}

	if h.ctrl != nil {
		h.ctrl.Emit(queryGenerator.PipelineEvent{
			Stage:     "pipeline_control",
			SneakerID: updated.ID.Hex(),
			Status:    "paused",
			Error:     strings.TrimSpace(req.Reason),
		})
	}
	api.RespondSuccess(c, http.StatusOK, toPipelineSneakerItem(*updated))
}

// ResumeSneaker retoma o processamento individual de um tênis pausado de forma idempotente.
func (h *PipelineHandler) ResumeSneaker(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}
	oid, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "id do tênis inválido")
		return
	}

	updated, err := h.shoeRepo.SetPaused(c.Request.Context(), oid, false, "")
	if err != nil {
		if errors.Is(err, product.ErrShoeNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "RESUME_ERROR", err.Error())
		return
	}

	if h.ctrl != nil {
		h.ctrl.Emit(queryGenerator.PipelineEvent{
			Stage:     "pipeline_control",
			SneakerID: updated.ID.Hex(),
			Status:    "resumed",
		})
	}
	api.RespondSuccess(c, http.StatusOK, toPipelineSneakerItem(*updated))
}

// RollbackSneaker reverte manualmente um tênis para um estágio anterior válido de forma idempotente.
func (h *PipelineHandler) RollbackSneaker(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}
	oid, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "id do tênis inválido")
		return
	}

	var req rollbackSneakerRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.TargetStatus) == "" {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "target_status é obrigatório")
		return
	}

	updated, err := h.shoeRepo.RollbackToStage(c.Request.Context(), oid, strings.TrimSpace(req.TargetStatus), req.Reason)
	if err != nil {
		if errors.Is(err, product.ErrShoeNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusBadRequest, "INVALID_ROLLBACK", err.Error())
		return
	}

	if updated.Status == models.StatusPending && h.queryRepo != nil {
		_ = h.queryRepo.ArchiveActiveBySneaker(c.Request.Context(), oid)
	}

	if h.ctrl != nil {
		h.ctrl.Emit(queryGenerator.PipelineEvent{
			Stage:     "pipeline_control",
			SneakerID: updated.ID.Hex(),
			Status:    "rollback:" + updated.Status,
			Error:     strings.TrimSpace(req.Reason),
		})
	}
	api.RespondSuccess(c, http.StatusOK, toPipelineSneakerItem(*updated))
}

type startPipelineRequest struct {
	SneakerIDs []string `json:"sneaker_ids"`
}

// Start inicia o pipeline de forma idempotente em contexto desacoplado da requisição HTTP.
// Se sneaker_ids for informado, descongela os selecionados (recuperando falhas se necessário)
// e congela os demais tênis ativos para execução seletiva.
func (h *PipelineHandler) Start(c *gin.Context) {
	var req startPipelineRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "payload inválido para inicialização do pipeline")
		return
	}

	if len(req.SneakerIDs) > 0 && h.shoeRepo != nil {
		selectedSet := make(map[string]struct{}, len(req.SneakerIDs))
		for _, rawID := range req.SneakerIDs {
			if trimmed := strings.TrimSpace(rawID); trimmed != "" {
				selectedSet[trimmed] = struct{}{}
			}
		}

		if len(selectedSet) > 0 {
			ctx := c.Request.Context()
			if shoes, err := h.shoeRepo.ListPipelineBoard(ctx); err == nil {
				for _, s := range shoes {
					hexID := s.ID.Hex()
					_, isSelected := selectedSet[hexID]
					if isSelected {
						if s.Paused {
							_, _ = h.shoeRepo.SetPaused(ctx, s.ID, false, "")
						}
						switch s.Status {
						case models.StatusCollectionFailed:
							_, _ = h.shoeRepo.RollbackToStage(ctx, s.ID, models.StatusGeneratedQueries, "Retomado em lote seletivo")
						case models.StatusValidationFailed:
							_, _ = h.shoeRepo.RollbackToStage(ctx, s.ID, models.StatusDataExtracted, "Retomado em lote seletivo")
						case models.StatusVectorizationFailed:
							_, _ = h.shoeRepo.RollbackToStage(ctx, s.ID, models.StatusDataFullyCollected, "Retomado em lote seletivo")
						}
					} else if s.Status != models.StatusVectorized && !s.Paused {
						_, _ = h.shoeRepo.SetPaused(ctx, s.ID, true, "Congelado automaticamente para execução exclusiva dos selecionados")
					}
				}
			}
		}
	}

	res := h.ctrl.Start(context.Background())
	api.RespondSuccess(c, http.StatusOK, res)
}

type discoverRequest struct {
	Limit int    `json:"limit"`
	Topic string `json:"topic"`
}

type discoverResponse struct {
	Requested       int                   `json:"requested"`
	Discovered      int                   `json:"discovered"`
	SkippedExisting int                   `json:"skipped_existing"`
	Items           []PipelineSneakerItem `json:"items"`
}

// Discover executa a busca e cadastro de novos tênis inéditos na Etapa 01 (status pending).
func (h *PipelineHandler) Discover(c *gin.Context) {
	if h.discoverySvc == nil {
		api.RespondError(c, http.StatusServiceUnavailable, "DISCOVERY_UNAVAILABLE", "serviço de descoberta não configurado (verifique GEMINI_API_KEY)")
		return
	}

	var req discoverRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "payload inválido para descoberta de tênis")
		return
	}
	if req.Limit <= 0 {
		req.Limit = discovery.DefaultLimit
	}
	if req.Limit > discovery.MaxDiscoveryLimit {
		api.RespondError(c, http.StatusBadRequest, "INVALID_LIMIT", "quantidade máxima por descoberta é 20 tênis")
		return
	}

	res, err := h.discoverySvc.Discover(c.Request.Context(), req.Limit, req.Topic)
	if err != nil {
		api.RespondError(c, http.StatusBadGateway, "DISCOVERY_FAILED", err.Error())
		return
	}

	items := make([]PipelineSneakerItem, 0, len(res.Items))
	for _, s := range res.Items {
		items = append(items, toPipelineSneakerItem(s))
	}

	api.RespondSuccess(c, http.StatusOK, discoverResponse{
		Requested:       res.Requested,
		Discovered:      res.Discovered,
		SkippedExisting: res.SkippedExisting,
		Items:           items,
	})
}

// Stop solicita parada graciosa do pipeline de forma idempotente.
func (h *PipelineHandler) Stop(c *gin.Context) {
	res := h.ctrl.Stop()
	api.RespondSuccess(c, http.StatusOK, res)
}

// Status retorna o estado atual do pipeline.
func (h *PipelineHandler) Status(c *gin.Context) {
	api.RespondSuccess(c, http.StatusOK, h.ctrl.Status())
}

// Events transmite eventos estruturados do pipeline via Server-Sent Events (SSE).
func (h *PipelineHandler) Events(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	ch, unsubscribe := h.ctrl.Subscribe()
	defer unsubscribe()

	// Envia snapshot inicial de estado ao conectar.
	if initData, err := json.Marshal(h.ctrl.Status()); err == nil {
		_, _ = c.Writer.WriteString("event: status\ndata: " + string(initData) + "\n\n")
		c.Writer.Flush()
	}

	ctx := c.Request.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case evt, ok := <-ch:
			if !ok {
				return
			}
			payload, err := json.Marshal(evt)
			if err != nil {
				continue
			}
			_, _ = c.Writer.WriteString("event: pipeline\ndata: " + string(payload) + "\n\n")
			c.Writer.Flush()
		}
	}
}

// ListHumanVerification lista os tênis retidos na fila de verificação humana.
func (h *PipelineHandler) ListHumanVerification(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}
	items, err := h.shoeRepo.ListHumanVerification(c.Request.Context())
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "HUMAN_VERIFICATION_FETCH_ERROR", err.Error())
		return
	}
	api.RespondSuccess(c, http.StatusOK, items)
}

// ApproveHumanVerification aplica edições manuais opcionais, aprova o item para vetorização e emite evento SSE.
func (h *PipelineHandler) ApproveHumanVerification(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}
	oid, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "id do tênis inválido")
		return
	}

	var patch product.HumanVerificationPatch
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&patch); err != nil && !errors.Is(err, io.EOF) {
			api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "payload inválido para aprovação")
			return
		}
	}

	updated, err := h.shoeRepo.ApproveHumanVerification(c.Request.Context(), oid, patch)
	if err != nil {
		if errors.Is(err, product.ErrShoeNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "APPROVE_ERROR", err.Error())
		return
	}

	if h.ctrl != nil {
		h.ctrl.Emit(queryGenerator.PipelineEvent{
			Stage:     "human_verification",
			SneakerID: updated.ID.Hex(),
			Status:    models.StatusDataFullyCollected,
			Progress:  82,
			Message:   "Aprovado na verificação humana — encaminhado para vetorização",
		})
	}
	if h.onApproveVectorize != nil {
		go h.onApproveVectorize(context.Background())
	}

	api.RespondSuccess(c, http.StatusOK, updated)
}

// RejectHumanVerification descarta especificações extraídas e re-enfileira o tênis para nova coleta.
func (h *PipelineHandler) RejectHumanVerification(c *gin.Context) {
	if h.shoeRepo == nil {
		api.RespondError(c, http.StatusInternalServerError, "SERVICE_UNAVAILABLE", "repositório de tênis não configurado")
		return
	}
	oid, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_ID", "id do tênis inválido")
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	if c.Request.Body != nil && c.Request.ContentLength != 0 {
		_ = c.ShouldBindJSON(&body)
	}
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "Reprovado na verificação humana; re-enfileirado para nova coleta."
	}

	updated, err := h.shoeRepo.RejectHumanVerification(c.Request.Context(), oid, reason)
	if err != nil {
		if errors.Is(err, product.ErrShoeNotFound) {
			api.RespondError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "REJECT_ERROR", err.Error())
		return
	}

	if h.ctrl != nil {
		h.ctrl.Emit(queryGenerator.PipelineEvent{
			Stage:     "human_verification",
			SneakerID: updated.ID.Hex(),
			Status:    models.StatusGeneratedQueries,
			Progress:  25,
			Message:   reason,
		})
	}

	api.RespondSuccess(c, http.StatusOK, updated)
}
