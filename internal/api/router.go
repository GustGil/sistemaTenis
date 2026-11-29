package api

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// RouteRegistrar permite registrar grupos de rotas de forma modular sem acoplamento direto.
type RouteRegistrar interface {
	RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, admin *gin.RouterGroup)
}

// RouterConfig agrupa os middlewares e registradores de rotas da API.
type RouterConfig struct {
	RequireAuth  gin.HandlerFunc
	RequireAdmin gin.HandlerFunc
	HealthCheck  gin.HandlerFunc
	Registrars   []RouteRegistrar
}

// NewRouter cria e configura o engine Gin com recuperação de pânico, logging estruturado e grupos de rotas.
func NewRouter(cfg RouterConfig) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), structuredLogger())

	if cfg.HealthCheck != nil {
		r.GET("/health", cfg.HealthCheck)
	}

	v1 := r.Group("/api/v1")

	protected := v1.Group("")
	if cfg.RequireAuth != nil {
		protected.Use(cfg.RequireAuth)
	}

	admin := protected.Group("")
	if cfg.RequireAdmin != nil {
		admin.Use(cfg.RequireAdmin)
	}

	for _, reg := range cfg.Registrars {
		if reg != nil {
			reg.RegisterRoutes(v1, protected, admin)
		}
	}

	return r
}

func structuredLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		log.Printf("[API] method=%s path=%s status=%d latency=%s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency.String(),
		)
	}
}
