package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"sistemaTenis/internal/models"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("e-mail ou senha inválidos")
	ErrInvalidInput       = errors.New("dados de entrada inválidos")
	ErrInvalidToken       = errors.New("token de sessão inválido ou expirado")
)

// Claims representa os dados assinados dentro do JWT de sessão.
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Service encapsula as regras de autenticação, hash de senha e emissão/validação de JWT.
type Service struct {
	repo      UserRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

// NewService cria um serviço de autenticação configurado.
func NewService(repo UserRepository, jwtSecret string, tokenTTL time.Duration) (*Service, error) {
	if repo == nil {
		return nil, fmt.Errorf("UserRepository obrigatório")
	}
	if strings.TrimSpace(jwtSecret) == "" {
		return nil, fmt.Errorf("JWT_SECRET obrigatório")
	}
	if tokenTTL <= 0 {
		tokenTTL = 24 * time.Hour
	}

	return &Service{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  tokenTTL,
	}, nil
}

// TokenTTL retorna o tempo de expiração configurado para o token/cookie.
func (s *Service) TokenTTL() time.Duration {
	return s.tokenTTL
}

// Register valida os dados, gera hash bcrypt da senha e cria um usuário com papel padrão "user".
func (s *Service) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	cleanName := strings.TrimSpace(name)
	cleanEmail := NormalizeEmail(email)
	if len(cleanName) < 2 || len(cleanName) > 100 {
		return nil, fmt.Errorf("%w: nome deve ter entre 2 e 100 caracteres", ErrInvalidInput)
	}
	if _, err := mail.ParseAddress(cleanEmail); err != nil {
		return nil, fmt.Errorf("%w: e-mail inválido", ErrInvalidInput)
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, fmt.Errorf("%w: senha deve ter entre 8 e 72 caracteres", ErrInvalidInput)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar hash de senha: %w", err)
	}

	now := time.Now().UTC()
	user := &models.User{
		ID:           bson.NewObjectID(),
		Name:         cleanName,
		Email:        cleanEmail,
		PasswordHash: string(hash),
		Role:         models.RoleUser,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login autentica o usuário e retorna o registro + JWT assinado.
func (s *Service) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	cleanEmail := NormalizeEmail(email)
	if cleanEmail == "" || password == "" {
		return nil, "", ErrInvalidCredentials
	}

	user, err := s.repo.FindByEmail(ctx, cleanEmail)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	now := time.Now().UTC()
	claims := Claims{
		UserID: user.ID.Hex(),
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.Hex(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao assinar JWT: %w", err)
	}

	return user, signed, nil
}

// VerifyToken valida a assinatura e expiração do JWT retornando suas claims.
func (s *Service) VerifyToken(tokenString string) (*Claims, error) {
	if strings.TrimSpace(tokenString) == "" {
		return nil, ErrInvalidToken
	}

	parsed, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("algoritmo inesperado: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(*Claims)
	if !ok || claims.UserID == "" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// VerifyActiveSession valida a assinatura/expiração do JWT e sincroniza existência e role atual do usuário no repositório.
func (s *Service) VerifyActiveSession(ctx context.Context, tokenString string) (*Claims, error) {
	claims, err := s.VerifyToken(tokenString)
	if err != nil {
		return nil, err
	}
	if s.repo == nil {
		return claims, nil
	}

	objID, err := bson.ObjectIDFromHex(claims.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	user, err := s.repo.FindByID(ctx, objID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}

	claims.Email = user.Email
	claims.Role = user.Role
	return claims, nil
}

// GetProfile busca o perfil atualizado de um usuário autenticado.
func (s *Service) GetProfile(ctx context.Context, userID string) (*models.User, error) {
	objID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: identificador de usuário inválido", ErrInvalidInput)
	}
	return s.repo.FindByID(ctx, objID)
}
