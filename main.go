package main

import (
	"context"
	"fmt"
	"os"

	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")

	if apiKey == "" {
		fmt.Println("OPENAI_API_KEY is not set")
		return
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	response, err := client.Responses.New(
		context.Background(),
		openai.ResponseNewParams{
			Model: openai.ChatModelGPT5Nano,
			Input: openai.ResponseNewParamsInputUnion{
				OfString: openai.String("Say hello from Go"),
			},
		},
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(response.OutputText())
}
