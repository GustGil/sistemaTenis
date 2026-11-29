package queryGenerator

import (
	"context"
	"fmt"
	"sistemaTenis/internal/product"
	"sistemaTenis/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func Init() {
	ctx := context.Background()
	tenis, err := repository.GetAnyByID(ctx, "shoe", "")
	fmt.Println(tenis)

	/*prompt := promptGenerator.GeneratePrompt(&tenis)

	client := ollama.NewClient(
		ollama.WithTimeout(time.Minute * 10),
	)

	resp, err := client.Chat(context.Background(), ollama.ChatRequest{
		Model:    "qwen3",
		Messages: prompt,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Message.Content)*/
}
