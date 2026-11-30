package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sistemaTenis/internal/api"
	"sistemaTenis/internal/auth"
	"sistemaTenis/internal/models"
	"testing"
	"time"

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

type fakeActiveVerifier struct {
	fakeVerifier
	activeByToken map[string]*auth.Claims
}

func (f fakeActiveVerifier) VerifyActiveSession(_ context.Context, token string) (*auth.Claims, error) {
	c, ok := f.activeByToken[token]
	if !ok {
		return nil, auth.ErrInvalidToken
	}
	return c, nil
}

func TestRequireAuth_ActiveSessionRevocationAndRoleSync(t *testing.T) {
	gin.SetMode(gin.TestMode)
	verifier := fakeActiveVerifier{
		activeByToken: map[string]*auth.Claims{
			// Mesmo se o JWT original era admin, no banco foi rebaixado para user:
			"demoted-token": {UserID: "u1", Email: "u1@test.com", Role: models.RoleUser},
		},
	}

	r := api.NewRouter(api.RouterConfig{
		RequireAuth:  RequireAuth(verifier),
		RequireAdmin: RequireAdmin(),
		Registrars: []api.RouteRegistrar{
			registrarFunc(func(_ *gin.RouterGroup, _ *gin.RouterGroup, admin *gin.RouterGroup) {
				admin.POST("/admin-only", func(c *gin.Context) {
					c.Status(http.StatusOK)
				})
			}),
		},
	})

	// Usuário rebaixado no banco recebe 403 imediatamente
	reqDemoted := httptest.NewRequest(http.MethodPost, "/api/v1/admin-only", nil)
	reqDemoted.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "demoted-token"})
	recDemoted := httptest.NewRecorder()
	r.ServeHTTP(recDemoted, reqDemoted)
	if recDemoted.Code != http.StatusForbidden {
		t.Fatalf("expected 403 after live role demotion, got %d", recDemoted.Code)
	}

	// Token de usuário deletado recebe 401
	reqDeleted := httptest.NewRequest(http.MethodPost, "/api/v1/admin-only", nil)
	reqDeleted.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "deleted-token"})
	recDeleted := httptest.NewRecorder()
	r.ServeHTTP(recDeleted, reqDeleted)
	if recDeleted.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked/deleted user session, got %d", recDeleted.Code)
	}
}

func TestNewIPRateLimiter_BlocksAfterThresholdAndResets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/login", NewIPRateLimiter(2, 40*time.Millisecond), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 1; i <= 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "203.0.113.10:54321"
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("attempt %d expected 200, got %d", i, rec.Code)
		}
	}

	// 3ª tentativa dentro da janela -> 429
	reqBlocked := httptest.NewRequest(http.MethodPost, "/login", nil)
	reqBlocked.RemoteAddr = "203.0.113.10:54321"
	recBlocked := httptest.NewRecorder()
	r.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on rate limit exceeded, got %d", recBlocked.Code)
	}

	// Outro IP não é afetado
	reqOtherIP := httptest.NewRequest(http.MethodPost, "/login", nil)
	reqOtherIP.RemoteAddr = "198.51.100.7:12345"
	recOtherIP := httptest.NewRecorder()
	r.ServeHTTP(recOtherIP, reqOtherIP)
	if recOtherIP.Code != http.StatusOK {
		t.Fatalf("expected 200 for distinct IP, got %d", recOtherIP.Code)
	}

	// Após expirar a janela, o IP original volta a passar
	time.Sleep(50 * time.Millisecond)
	reqAfterWindow := httptest.NewRequest(http.MethodPost, "/login", nil)
	reqAfterWindow.RemoteAddr = "203.0.113.10:54321"
	recAfterWindow := httptest.NewRecorder()
	r.ServeHTTP(recAfterWindow, reqAfterWindow)
	if recAfterWindow.Code != http.StatusOK {
		t.Fatalf("expected 200 after rate-limit window reset, got %d", recAfterWindow.Code)
	}
}
