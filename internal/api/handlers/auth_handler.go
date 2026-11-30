package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/api/middleware"
	"sistemaTenis/internal/auth"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// AuthHandler expõe os endpoints de autenticação baseados em cookie HttpOnly.
type AuthHandler struct {
	service      *auth.Service
	cookieSecure bool
	rateLimiter  gin.HandlerFunc
}

// NewAuthHandler cria o handler de autenticação com rate-limiting padrão contra força bruta (20 req/min por IP).
func NewAuthHandler(service *auth.Service, cookieSecure bool) *AuthHandler {
	return &AuthHandler{
		service:      service,
		cookieSecure: cookieSecure,
		rateLimiter:  middleware.NewIPRateLimiter(20, time.Minute),
	}
}

// WithRateLimit permite customizar a política de rate-limiting nos endpoints públicos de autenticação.
func (h *AuthHandler) WithRateLimit(maxRequests int, window time.Duration) *AuthHandler {
	h.rateLimiter = middleware.NewIPRateLimiter(maxRequests, window)
	return h
}

// RegisterRoutes registra as rotas de autenticação nos grupos público e protegido.
func (h *AuthHandler) RegisterRoutes(public, protected, _ *gin.RouterGroup) {
	authPublic := public.Group("/auth")
	if h.rateLimiter != nil {
		authPublic.POST("/register", h.rateLimiter, h.Register)
		authPublic.POST("/login", h.rateLimiter, h.Login)
	} else {
		authPublic.POST("/register", h.Register)
		authPublic.POST("/login", h.Login)
	}
	authPublic.POST("/logout", h.Logout)

	authProtected := protected.Group("/auth")
	authProtected.GET("/me", h.Me)
}

type registerRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,max=72"`
}

// Register cria uma nova conta de usuário com papel padrão "user".
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}

	user, err := h.service.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrEmailAlreadyExists):
			api.RespondError(c, http.StatusConflict, "EMAIL_EXISTS", err.Error())
		case errors.Is(err, auth.ErrInvalidInput):
			api.RespondError(c, http.StatusBadRequest, "INVALID_INPUT", err.Error())
		default:
			api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao registrar usuário")
		}
		return
	}

	api.RespondSuccess(c, http.StatusCreated, user)
}

// Login autentica o usuário e emite o JWT em cookie HttpOnly, SameSite=Lax (e Secure configurável).
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := decodeStrictJSON(c, &req); err != nil {
		api.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}

	user, token, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			api.RespondError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao autenticar")
		return
	}

	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(h.service.TokenTTL().Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	api.RespondSuccess(c, http.StatusOK, user)
}

// Logout invalida o cookie de sessão de forma idempotente.
func (h *AuthHandler) Logout(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})

	api.RespondSuccess(c, http.StatusOK, gin.H{"logged_out": true})
}

// Me retorna o perfil do usuário autenticado na sessão atual.
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get(middleware.ContextUserIDKey)
	idStr, _ := userID.(string)

	user, err := h.service.GetProfile(c.Request.Context(), idStr)
	if err != nil {
		if errors.Is(err, auth.ErrUserNotFound) {
			api.RespondError(c, http.StatusNotFound, "USER_NOT_FOUND", err.Error())
			return
		}
		api.RespondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "erro ao carregar perfil")
		return
	}

	api.RespondSuccess(c, http.StatusOK, user)
}

func decodeStrictJSON(c *gin.Context, dst any) error {
	if c.Request.Body == nil {
		return errors.New("corpo da requisição vazio")
	}
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("múltiplos objetos JSON não permitidos")
	}
	var extra any
	if err := dec.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if binding.Validator != nil {
		if err := binding.Validator.ValidateStruct(dst); err != nil {
			return err
		}
	}
	return nil
}
