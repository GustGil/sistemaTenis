package middleware

import (
	"net/http"
	"net/http/httptest"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/auth"
	"sistemaTenis/internal/models"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeVerifier struct {
	claimsByToken map[string]*auth.Claims
}

func (f fakeVerifier) VerifyToken(token string) (*auth.Claims, error) {
	c, ok := f.claimsByToken[token]
	if !ok {
		return nil, auth.ErrInvalidToken
	}
	return c, nil
}

func TestRequireAuthAndRequireAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	verifier := fakeVerifier{
		claimsByToken: map[string]*auth.Claims{
			"user-token":  {UserID: "u1", Email: "u@test.com", Role: models.RoleUser},
			"admin-token": {UserID: "a1", Email: "a@test.com", Role: models.RoleAdmin},
		},
	}

	r := api.NewRouter(api.RouterConfig{
		RequireAuth:  RequireAuth(verifier),
		RequireAdmin: RequireAdmin(),
		Registrars: []api.RouteRegistrar{
			registrarFunc(func(_ *gin.RouterGroup, protected *gin.RouterGroup, admin *gin.RouterGroup) {
				protected.GET("/me", func(c *gin.Context) {
					c.Status(http.StatusOK)
				})
				admin.POST("/admin-only", func(c *gin.Context) {
					c.Status(http.StatusOK)
				})
			}),
		},
	})

	// 1. Sem cookie -> 401
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without cookie, got %d", rec1.Code)
	}

	// 2. Role user acessa rota protegida -> 200
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req2.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "user-token"})
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for authenticated user on /me, got %d", rec2.Code)
	}

	// 3. Role user em rota admin -> 403
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/admin-only", nil)
	req3.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "user-token"})
	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin user, got %d", rec3.Code)
	}

	// 4. Role admin em rota admin -> 200
	req4 := httptest.NewRequest(http.MethodPost, "/api/v1/admin-only", nil)
	req4.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "admin-token"})
	rec4 := httptest.NewRecorder()
	r.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin user, got %d", rec4.Code)
	}
}

type registrarFunc func(public, protected, admin *gin.RouterGroup)

func (f registrarFunc) RegisterRoutes(public, protected, admin *gin.RouterGroup) {
	f(public, protected, admin)
}
