package auth

import (
	"context"
	"errors"
	"sistemaTenis/internal/models"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeUserRepo struct {
	byEmail map[string]*models.User
	byID    map[bson.ObjectID]*models.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		byEmail: make(map[string]*models.User),
		byID:    make(map[bson.ObjectID]*models.User),
	}
}

func (f *fakeUserRepo) EnsureIndexes(_ context.Context) error { return nil }

func (f *fakeUserRepo) Create(_ context.Context, user *models.User) error {
	email := NormalizeEmail(user.Email)
	if _, exists := f.byEmail[email]; exists {
		return ErrEmailAlreadyExists
	}
	copyUser := *user
	f.byEmail[email] = &copyUser
	f.byID[user.ID] = &copyUser
	return nil
}

func (f *fakeUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := f.byEmail[NormalizeEmail(email)]
	if !ok {
		return nil, ErrUserNotFound
	}
	copyUser := *u
	return &copyUser, nil
}

func (f *fakeUserRepo) FindByID(_ context.Context, id bson.ObjectID) (*models.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	copyUser := *u
	return &copyUser, nil
}

func TestAuthService_RegisterLoginAndVerify(t *testing.T) {
	repo := newFakeUserRepo()
	svc, err := NewService(repo, "super-secret-test-key", time.Hour)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}

	user, err := svc.Register(context.Background(), "Maria Silva", "Maria@Example.com ", "SenhaForte123")
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if user.Email != "maria@example.com" || user.Role != models.RoleUser {
		t.Fatalf("unexpected user fields: %+v", user)
	}
	if user.PasswordHash == "SenhaForte123" || user.PasswordHash == "" {
		t.Fatal("password must be hashed with bcrypt")
	}

	// Registro duplicado deve retornar ErrEmailAlreadyExists.
	if _, err := svc.Register(context.Background(), "Outra", "maria@example.com", "SenhaForte123"); !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}

	// Login com senha incorreta deve falhar.
	if _, _, err := svc.Login(context.Background(), "maria@example.com", "errada"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Login válido gera JWT verificável.
	loggedUser, token, err := svc.Login(context.Background(), "MARIA@EXAMPLE.COM", "SenhaForte123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loggedUser.ID != user.ID || token == "" {
		t.Fatalf("unexpected login result: user=%+v tokenLen=%d", loggedUser, len(token))
	}

	claims, err := svc.VerifyToken(token)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}
	if claims.UserID != user.ID.Hex() || claims.Role != models.RoleUser {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	if _, err := svc.VerifyToken(token + "tampered"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken for tampered token, got %v", err)
	}

	// Senha > 72 bytes deve retornar ErrInvalidInput (evitando erro 500 do bcrypt).
	tooLongPass := strings.Repeat("A", 73)
	if _, err := svc.Register(context.Background(), "João", "joao@example.com", tooLongPass); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for >72 byte password, got %v", err)
	}

	// VerifyActiveSession sincroniza promoção/rebaixamento de role imediatamente a partir do banco.
	stored := repo.byID[user.ID]
	stored.Role = models.RoleAdmin
	repo.byID[user.ID] = stored

	activeClaims, err := svc.VerifyActiveSession(context.Background(), token)
	if err != nil {
		t.Fatalf("VerifyActiveSession failed: %v", err)
	}
	if activeClaims.Role != models.RoleAdmin {
		t.Fatalf("expected live role %q synced from repo, got %q", models.RoleAdmin, activeClaims.Role)
	}

	// Se o usuário for removido do banco, VerifyActiveSession revoga a sessão imediatamente.
	delete(repo.byID, user.ID)
	if _, err := svc.VerifyActiveSession(context.Background(), token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken when user no longer exists, got %v", err)
	}
}
