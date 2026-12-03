package api

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sistemaTenis/internal/metrics"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RouteRegistrar permite registrar grupos de rotas de forma modular sem acoplamento direto.
type RouteRegistrar interface {
	RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, admin *gin.RouterGroup)
}

// RouterConfig agrupa os middlewares e registradores de rotas da API.
type RouterConfig struct {
	RequireAuth     gin.HandlerFunc
	RequireAdmin    gin.HandlerFunc
	HealthCheck     gin.HandlerFunc
	MetricsRegistry *metrics.Registry
	FrontendDir     string
	Registrars      []RouteRegistrar
}

// NewRouter cria e configura o engine Gin com recuperação de pânico, logging estruturado e grupos de rotas.
func NewRouter(cfg RouterConfig) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	reg := cfg.MetricsRegistry
	if reg == nil {
		reg = metrics.Default()
	}
	r.Use(gin.Recovery(), structuredLogger(), metrics.HTTPMiddleware(reg))

	if cfg.HealthCheck != nil {
		r.GET("/health", cfg.HealthCheck)
	}
	r.GET("/metrics", metrics.BasicAuthMetricsHandler(reg))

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

	registerSPA(r, cfg.FrontendDir)

	return r
}

func registerSPA(r *gin.Engine, frontendDir string) {
	dir := strings.TrimSpace(frontendDir)
	if dir == "" {
		return
	}
	indexPath := filepath.Join(dir, "index.html")
	if info, err := os.Stat(indexPath); err != nil || info.IsDir() {
		return
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return
	}

	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{"code": "NOT_FOUND", "message": "rota não encontrada"},
			})
			return
		}

		reqPath := c.Request.URL.Path
		if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{
				"error": gin.H{"code": "NOT_FOUND", "message": "endpoint não encontrado"},
			})
			return
		}

		cleanRel := strings.TrimPrefix(filepath.Clean("/"+reqPath), string(filepath.Separator))
		if cleanRel != "" && cleanRel != "." {
			candidate := filepath.Join(absDir, cleanRel)
			if strings.HasPrefix(candidate, absDir+string(filepath.Separator)) {
				if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
					if strings.HasPrefix(reqPath, "/assets/") {
						c.Header("Cache-Control", "public, max-age=2592000, immutable")
					}
					c.File(candidate)
					return
				}
			}
		}

		c.Header("Cache-Control", "no-cache")
		c.File(indexPath)
	})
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
