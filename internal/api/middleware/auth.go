package middleware

import (
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/auth"
	"sistemaTenis/internal/models"

	"github.com/gin-gonic/gin"
)

const (
	SessionCookieName = "trainki_session"
	ContextUserIDKey  = "user_id"
	ContextEmailKey   = "user_email"
	ContextRoleKey    = "user_role"
)

// TokenVerifier define o contrato mínimo para validação de JWT no middleware.
type TokenVerifier interface {
	VerifyToken(tokenString string) (*auth.Claims, error)
}

// RequireAuth valida o cookie HttpOnly de sessão e injeta as claims no contexto Gin.
func RequireAuth(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(SessionCookieName)
		if err != nil || token == "" {
			api.RespondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "sessão autenticada obrigatória")
			return
		}

		claims, err := verifier.VerifyToken(token)
		if err != nil {
			api.RespondError(c, http.StatusUnauthorized, "INVALID_SESSION", "sessão inválida ou expirada")
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextEmailKey, claims.Email)
		c.Set(ContextRoleKey, claims.Role)
		c.Next()
	}
}

// RequireAdmin garante que o usuário autenticado possua papel admin (403 caso contrário).
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get(ContextRoleKey)
		role, ok := roleVal.(string)
		if !exists || !ok || role != models.RoleAdmin {
			api.RespondError(c, http.StatusForbidden, "FORBIDDEN", "acesso restrito a administradores")
			return
		}
		c.Next()
	}
}
