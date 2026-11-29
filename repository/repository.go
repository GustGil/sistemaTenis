package repository

import (
	"context"
	"fmt"
	"os"
	"sistemaTenis/internal/models"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	client *mongo.Client
)

func Connect() {
	if err := ConnectWithError(context.Background()); err != nil {
		fmt.Println("Erro ao conectar ao MongoDB:", err)
	}
}

// ConnectWithError inicializa a conexão com o MongoDB usando MONGOSTRING e valida via Ping.
func ConnectWithError(ctx context.Context) error {
	_ = godotenv.Load(".env")

	mongoString := os.Getenv("MONGOSTRING")
	if mongoString == "" {
		return fmt.Errorf("variável de ambiente MONGOSTRING não configurada")
	}

	c, err := mongo.Connect(
		options.Client().
			ApplyURI(mongoString),
	)
	if err != nil {
		return fmt.Errorf("erro ao criar cliente MongoDB: %w", err)
	}

	if err := c.Ping(ctx, nil); err != nil {
		_ = c.Disconnect(context.Background())
		return fmt.Errorf("erro ao conectar ao MongoDB (ping): %w", err)
	}

	client = c
	fmt.Println("Connected to MongoDB!")
	return nil
}

func Disconnect() error {
	if client == nil {
		return nil
	}
	return client.Disconnect(context.Background())
}

func GetDatabase(db string) *mongo.Database {
	return client.Database(db)
}

func GetCollection(database, collection string) *mongo.Collection {
	db := GetDatabase(database)
	return db.Collection(collection)
}

func InsertAny(database, collection string, data any) {
	c := GetCollection(database, collection)

	result, err := c.InsertOne(context.Background(), data)

	if err != nil {
		panic(err)
	}

	fmt.Println(result.InsertedID)
}

func ProjectionAny(database, collection string, Param *bson.M) []bson.M {
	c := GetCollection(database, collection)
	opts := options.Find().SetProjection(Param)

	cursor, err := c.Find(context.Background(), bson.M{}, opts)
	if err != nil {
		panic(err)
		return nil
	}

	var result []bson.M
	if err := cursor.All(context.Background(), &result); err != nil {
		panic(err)
		return nil
	}
	return result
}

func GetAnyByID(ctx context.Context, col string, idHex string) (*models.Tenis, error) {
	c := GetCollection("SneakerDB", col)
	objID, err := bson.ObjectIDFromHex(idHex)
	fmt.Println(objID)
	if err != nil {
		return nil, fmt.Errorf("ID inválido: %w", err)
	}

	var u models.Tenis
	filter := bson.M{"_id": objID}

	fmt.Printf("Filtro: %+v\n", filter)

	err = c.FindOne(ctx, filter).Decode(&u)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("usuário não encontrado")
		}
		return nil, fmt.Errorf("erro ao buscar usuário: %w", err)
	}

	return &u, nil

}
