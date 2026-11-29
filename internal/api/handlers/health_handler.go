package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DBHealthPinger abstrai a verificação de saúde do banco de dados.
type DBHealthPinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler expõe o endpoint /health verificando disponibilidade da API e do MongoDB.
type HealthHandler struct {
	pinger DBHealthPinger
}

// NewHealthHandler cria o handler de healthcheck.
func NewHealthHandler(pinger DBHealthPinger) *HealthHandler {
	return &HealthHandler{pinger: pinger}
}

// Check responde 200 OK quando saudável ou 503 Service Unavailable se o banco estiver indisponível.
func (h *HealthHandler) Check(c *gin.Context) {
	if h.pinger != nil {
		if err := h.pinger.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "degraded",
				"database": "down",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"database": "up",
	})
}
