package metrics

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// HTTPMiddleware intercepta requisições HTTP da API usando o template de rota (c.FullPath())
// para evitar explosão de cardinalidade e registra RPS, erros e latência.
func HTTPMiddleware(reg *Registry) gin.HandlerFunc {
	if reg == nil {
		reg = Default()
	}
	return func(c *gin.Context) {
		// Evita auto-contagem do próprio endpoint /metrics.
		if c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		method := c.Request.Method
		status := strconv.Itoa(c.Writer.Status())

		reg.HTTPRequestsTotal.WithLabelValues(method, route, status).Inc()
		reg.HTTPRequestDurationSeconds.WithLabelValues(method, route).Observe(time.Since(start).Seconds())
	}
}

// BasicAuthMetricsHandler protege GET /metrics com HTTP Basic Auth fail-closed (401 Unauthorized
// sempre que METRICS_BASIC_AUTH_USER/PASS estiverem ausentes ou incorretos).
func BasicAuthMetricsHandler(reg *Registry) gin.HandlerFunc {
	if reg == nil {
		reg = Default()
	}
	h := reg.Handler()
	return func(c *gin.Context) {
		expectedUser := strings.TrimSpace(os.Getenv("METRICS_BASIC_AUTH_USER"))
		expectedPass := os.Getenv("METRICS_BASIC_AUTH_PASS")
		if expectedUser == "" || expectedPass == "" {
			c.Header("WWW-Authenticate", `Basic realm="trainki-metrics"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "autenticação básica obrigatória para métricas"},
			})
			return
		}

		user, pass, ok := c.Request.BasicAuth()
		if !ok ||
			subtle.ConstantTimeCompare([]byte(user), []byte(expectedUser)) != 1 ||
			subtle.ConstantTimeCompare([]byte(pass), []byte(expectedPass)) != 1 {
			c.Header("WWW-Authenticate", `Basic realm="trainki-metrics"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "credenciais inválidas para métricas"},
			})
			return
		}

		h.ServeHTTP(c.Writer, c.Request)
	}
}
