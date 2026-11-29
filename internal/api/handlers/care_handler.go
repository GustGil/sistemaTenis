package handlers

import (
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/care"

	"github.com/gin-gonic/gin"
)

// CareHandler expõe consultas públicas aos guias de cuidados com tênis.
type CareHandler struct {
	service *care.Service
}

// NewCareHandler cria o handler de guias de cuidado.
func NewCareHandler(service *care.Service) *CareHandler {
	return &CareHandler{service: service}
}

// RegisterRoutes registra as rotas públicas de guias de cuidado.
func (h *CareHandler) RegisterRoutes(public, _, _ *gin.RouterGroup) {
	public.GET("/care-guides", h.List)
}

// List retorna guias de cuidados com filtro opcional ?material=.
func (h *CareHandler) List(c *gin.Context) {
	guides, err := h.service.ListGuides(c.Request.Context(), c.Query("material"))
	if err != nil {
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao carregar guias de cuidado")
		return
	}
	api.RespondSuccess(c, http.StatusOK, guides)
}
