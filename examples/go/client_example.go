//go:build ignore

package main

import (
	"context"
	"fmt"
	"io"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

func main() {
	baseURL := os.Getenv("BG_GATEWAY_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080/v1"
	}
	apiKey := os.Getenv("BG_API_KEY")
	if apiKey == "" {
		apiKey = "bg-sk-your-app-api-key"
	}

	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = baseURL
	client := openai.NewClientWithConfig(cfg)

	ctx := context.Background()

	fmt.Println("=== BettaGate Go SDK Non-Streaming Chat ===")
	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: "gpt-4o",
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: "Hello from Go client!"},
		},
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Response: %s\n", resp.Choices[0].Message.Content)

	fmt.Println("\n=== BettaGate Go SDK SSE Streaming Chat ===")
	stream, err := client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model: "deepseek-chat",
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: "Explain Go goroutines in one short sentence."},
		},
		Stream: true,
	})
	if err != nil {
		fmt.Printf("Stream Error: %v\n", err)
		return
	}
	defer stream.Close()

	for {
		response, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("\nStream Recv Error: %v\n", err)
			break
		}
		fmt.Print(response.Choices[0].Delta.Content)
	}
	fmt.Println()
}
