package audit

import (
	"context"
	"errors"
	"fmt"
	"sistemaTenis/internal/models"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	SessionsCollection = "chat_sessions"
	TurnsCollection    = "chat_turns"

	FilterAll       = "all"
	FilterPositive  = "positive"
	FilterNegative  = "negative"
	FilterNone      = "none"
	FilterAttention = "attention"
	FilterGuardrail = "guardrail"
)

var ErrSessionNotFound = errors.New("sessão de chat não encontrada")
var ErrTurnNotFound = errors.New("turno de chat não encontrado")

// SessionDetail agrupa a sessão e todos os seus turnos ordenados cronologicamente.
type SessionDetail struct {
	Session models.ChatSession `json:"session"`
	Turns   []models.ChatTurn  `json:"turns"`
}

// Repository define o contrato de persistência de auditoria e feedback do chat.
type Repository interface {
	EnsureIndexes(ctx context.Context) error
	GetOrCreateSession(ctx context.Context, sessionID *bson.ObjectID, userID bson.ObjectID, userEmail string) (*models.ChatSession, error)
	AppendTurn(ctx context.Context, turn *models.ChatTurn) error
	RecordFeedback(ctx context.Context, turnID bson.ObjectID, userID bson.ObjectID, feedback string) (*models.ChatTurn, error)
	ListRecentUserMessages(ctx context.Context, sessionID bson.ObjectID, limit int) ([]string, error)
	ListSessions(ctx context.Context, filter string, page, limit int64) ([]models.ChatSession, int64, error)
	GetSessionDetail(ctx context.Context, sessionID bson.ObjectID) (*SessionDetail, error)
}

// MongoRepository implementa Repository sobre MongoDB.
type MongoRepository struct {
	db *mongo.Database
}

// NewMongoRepository cria o repositório de auditoria de conversas.
func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{db: db}
}

// EnsureIndexes cria índices para consultas rápidas de sessão, turno e filtros administrativos.
func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}

	_, err := r.db.Collection(SessionsCollection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "last_feedback", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "has_guardrail_trigger", Value: 1}, {Key: "updated_at", Value: -1}}},
		{Keys: bson.D{{Key: "requires_attention", Value: 1}, {Key: "updated_at", Value: -1}}},
	})
	if err != nil {
		return fmt.Errorf("erro ao criar índices em %s: %w", SessionsCollection, err)
	}

	_, err = r.db.Collection(TurnsCollection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "session_id", Value: 1}, {Key: "created_at", Value: 1}}},
	})
	if err != nil {
		return fmt.Errorf("erro ao criar índices em %s: %w", TurnsCollection, err)
	}
	return nil
}

// GetOrCreateSession busca uma sessão pertencente ao usuário ou cria uma nova.
func (r *MongoRepository) GetOrCreateSession(ctx context.Context, sessionID *bson.ObjectID, userID bson.ObjectID, userEmail string) (*models.ChatSession, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	col := r.db.Collection(SessionsCollection)
	if sessionID != nil && !sessionID.IsZero() {
		var existing models.ChatSession
		err := col.FindOne(ctx, bson.M{"_id": *sessionID, "user_id": userID}).Decode(&existing)
		if err == nil {
			return &existing, nil
		}
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return nil, err
		}
	}

	now := time.Now().UTC()
	sess := models.ChatSession{
		ID:        bson.NewObjectID(),
		UserID:    userID,
		UserEmail: strings.TrimSpace(userEmail),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := col.InsertOne(ctx, sess); err != nil {
		return nil, fmt.Errorf("erro ao criar sessão de chat: %w", err)
	}
	return &sess, nil
}

// AppendTurn grava o turno completo e atualiza contadores agregados da sessão.
func (r *MongoRepository) AppendTurn(ctx context.Context, turn *models.ChatTurn) error {
	if r == nil || r.db == nil {
		return fmt.Errorf("repositório MongoDB não inicializado")
	}
	if turn == nil {
		return fmt.Errorf("turno não pode ser nil")
	}
	if turn.ID.IsZero() {
		turn.ID = bson.NewObjectID()
	}
	if turn.CreatedAt.IsZero() {
		turn.CreatedAt = time.Now().UTC()
	}

	if _, err := r.db.Collection(TurnsCollection).InsertOne(ctx, turn); err != nil {
		return fmt.Errorf("erro ao inserir turno de chat: %w", err)
	}

	lowAdherence := false
	for _, rec := range turn.Recommendations {
		if rec.AdherencePct > 0 && rec.AdherencePct < 70 {
			lowAdherence = true
			break
		}
	}
	needsAttention := turn.GuardrailTriggered || lowAdherence || turn.LatencyMS.TotalMS > 5000

	setFields := bson.M{
		"updated_at":     turn.CreatedAt,
		"avg_latency_ms": turn.LatencyMS.TotalMS,
	}
	if turn.IsQualification {
		setFields["qualification_used"] = true
	}
	if turn.GuardrailTriggered {
		setFields["has_guardrail_trigger"] = true
	}
	if needsAttention {
		setFields["requires_attention"] = true
	}

	_, err := r.db.Collection(SessionsCollection).UpdateOne(
		ctx,
		bson.M{"_id": turn.SessionID},
		bson.M{
			"$set": setFields,
			"$inc": bson.M{
				"turn_count":   1,
				"total_tokens": turn.Tokens.TotalTokens,
			},
		},
	)
	return err
}

// RecordFeedback registra voto "useful" ou "not_useful" em um turno e propaga para a sessão.
func (r *MongoRepository) RecordFeedback(ctx context.Context, turnID bson.ObjectID, userID bson.ObjectID, feedback string) (*models.ChatTurn, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if feedback != models.FeedbackUseful && feedback != models.FeedbackNotUseful {
		return nil, fmt.Errorf("feedback inválido: %q", feedback)
	}

	var turn models.ChatTurn
	err := r.db.Collection(TurnsCollection).FindOne(ctx, bson.M{"_id": turnID}).Decode(&turn)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrTurnNotFound
		}
		return nil, err
	}

	var sess models.ChatSession
	err = r.db.Collection(SessionsCollection).FindOne(ctx, bson.M{"_id": turn.SessionID}).Decode(&sess)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	if sess.UserID != userID {
		return nil, ErrTurnNotFound
	}

	now := time.Now().UTC()
	var updated models.ChatTurn
	err = r.db.Collection(TurnsCollection).FindOneAndUpdate(
		ctx,
		bson.M{"_id": turnID},
		bson.M{"$set": bson.M{"feedback": feedback, "feedback_at": now}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updated)
	if err != nil {
		return nil, err
	}

	sessSet := bson.M{
		"last_feedback": feedback,
		"updated_at":    now,
	}
	if feedback == models.FeedbackNotUseful {
		sessSet["requires_attention"] = true
	}
	_, _ = r.db.Collection(SessionsCollection).UpdateOne(
		ctx,
		bson.M{"_id": turn.SessionID},
		bson.M{"$set": sessSet},
	)

	return &updated, nil
}

// ListRecentUserMessages retorna as últimas mensagens do usuário na sessão para query rewriting.
func (r *MongoRepository) ListRecentUserMessages(ctx context.Context, sessionID bson.ObjectID, limit int) ([]string, error) {
	if r == nil || r.db == nil || sessionID.IsZero() {
		return nil, nil
	}
	if limit <= 0 {
		limit = 4
	}
	cursor, err := r.db.Collection(TurnsCollection).Find(
		ctx,
		bson.M{"session_id": sessionID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(int64(limit)),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var turns []models.ChatTurn
	if err := cursor.All(ctx, &turns); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(turns))
	for i := len(turns) - 1; i >= 0; i-- {
		if msg := strings.TrimSpace(turns[i].UserMessage); msg != "" {
			out = append(out, msg)
		}
	}
	return out, nil
}

// ListSessions lista sessões paginadas para o painel de auditoria com os 5 filtros rápidos.
func (r *MongoRepository) ListSessions(ctx context.Context, filter string, page, limit int64) ([]models.ChatSession, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, fmt.Errorf("repositório MongoDB não inicializado")
	}
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	query := bson.M{}
	switch strings.TrimSpace(strings.ToLower(filter)) {
	case FilterPositive:
		query["last_feedback"] = models.FeedbackUseful
	case FilterNegative:
		query["last_feedback"] = models.FeedbackNotUseful
	case FilterNone:
		query["$or"] = []bson.M{{"last_feedback": bson.M{"$exists": false}}, {"last_feedback": ""}}
	case FilterAttention:
		query["requires_attention"] = true
	case FilterGuardrail:
		query["has_guardrail_trigger"] = true
	}

	col := r.db.Collection(SessionsCollection)
	total, err := col.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := col.Find(
		ctx,
		query,
		options.Find().
			SetSort(bson.D{{Key: "updated_at", Value: -1}}).
			SetSkip((page-1)*limit).
			SetLimit(limit),
	)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var items []models.ChatSession
	if err := cursor.All(ctx, &items); err != nil {
		return nil, 0, err
	}
	if items == nil {
		items = []models.ChatSession{}
	}
	return items, total, nil
}

// GetSessionDetail retorna a sessão completa e todos os turnos para inspeção detalhada.
func (r *MongoRepository) GetSessionDetail(ctx context.Context, sessionID bson.ObjectID) (*SessionDetail, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("repositório MongoDB não inicializado")
	}
	var sess models.ChatSession
	err := r.db.Collection(SessionsCollection).FindOne(ctx, bson.M{"_id": sessionID}).Decode(&sess)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	cursor, err := r.db.Collection(TurnsCollection).Find(
		ctx,
		bson.M{"session_id": sessionID},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var turns []models.ChatTurn
	if err := cursor.All(ctx, &turns); err != nil {
		return nil, err
	}
	if turns == nil {
		turns = []models.ChatTurn{}
	}
	return &SessionDetail{Session: sess, Turns: turns}, nil
}
