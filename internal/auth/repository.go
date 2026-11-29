package auth

import (
	"context"
	"errors"
	"fmt"
	"sistemaTenis/internal/models"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const UsersCollection = "users"

var (
	ErrUserNotFound       = errors.New("usuário não encontrado")
	ErrEmailAlreadyExists = errors.New("e-mail já cadastrado")
)

// UserRepository define o contrato de persistência de usuários.
type UserRepository interface {
	EnsureIndexes(ctx context.Context) error
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id bson.ObjectID) (*models.User, error)
}

// MongoUserRepository implementa UserRepository sobre MongoDB.
type MongoUserRepository struct {
	db *mongo.Database
}

// NewMongoUserRepository cria uma instância do repositório de usuários.
func NewMongoUserRepository(db *mongo.Database) *MongoUserRepository {
	return &MongoUserRepository{db: db}
}

// EnsureIndexes cria o índice único uniq_user_email na coleção users.
func (r *MongoUserRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório de usuários não inicializado")
	}

	col := r.db.Collection(UsersCollection)
	idx := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetName("uniq_user_email").SetUnique(true),
	}
	if _, err := col.Indexes().CreateOne(ctx, idx); err != nil {
		return fmt.Errorf("erro ao criar índice em %s: %w", UsersCollection, err)
	}
	return nil
}

// Create insere um novo usuário, retornando ErrEmailAlreadyExists em caso de duplicidade.
func (r *MongoUserRepository) Create(ctx context.Context, user *models.User) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório de usuários não inicializado")
	}
	if user == nil {
		return fmt.Errorf("usuário não pode ser nil")
	}

	if user.ID.IsZero() {
		user.ID = bson.NewObjectID()
	}
	user.Email = NormalizeEmail(user.Email)

	col := r.db.Collection(UsersCollection)
	if _, err := col.InsertOne(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrEmailAlreadyExists
		}
		return fmt.Errorf("erro ao criar usuário: %w", err)
	}
	return nil
}

// FindByEmail busca um usuário pelo e-mail normalizado.
func (r *MongoUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório de usuários não inicializado")
	}

	col := r.db.Collection(UsersCollection)
	var user models.User
	err := col.FindOne(ctx, bson.M{"email": NormalizeEmail(email)}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("erro ao buscar usuário por e-mail: %w", err)
	}
	return &user, nil
}

// FindByID busca um usuário pelo ObjectID.
func (r *MongoUserRepository) FindByID(ctx context.Context, id bson.ObjectID) (*models.User, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório de usuários não inicializado")
	}
	if id.IsZero() {
		return nil, fmt.Errorf("id de usuário inválido")
	}

	col := r.db.Collection(UsersCollection)
	var user models.User
	err := col.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("erro ao buscar usuário por id: %w", err)
	}
	return &user, nil
}

// NormalizeEmail padroniza e-mails removendo espaços e convertendo para minúsculas.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
