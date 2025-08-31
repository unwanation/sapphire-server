package services

import (
	"context"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"sapphire-server/config"
)

func GetChatCompletion(ch chan string, history []openai.ChatCompletionMessageParamUnion, systemPrompt string, model string) {
	var client = openai.NewClient(option.WithBaseURL(config.GetProtocol()+config.GetOpenAIEndpoint()+"/v1"), option.WithAPIKey(config.GetOpenAIKey()))

	ctx := context.Background()

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(systemPrompt),
	}

	messages = append(messages, history...)

	params := openai.ChatCompletionNewParams{
		Messages: messages,
		Model:    model,
	}

	stream := client.Chat.Completions.NewStreaming(ctx, params)
	acc := openai.ChatCompletionAccumulator{}

	for stream.Next() {
		chunk := stream.Current()

		acc.AddChunk(chunk)

		if _, ok := acc.JustFinishedContent(); ok {
			println()
			println("finish-event: Content stream finished")
		}

		if refusal, ok := acc.JustFinishedRefusal(); ok {
			println()
			println("finish-event: refusal stream finished:", refusal)
			println()
		}

		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			ch <- chunk.Choices[0].Delta.Content
		}
	}

	if err := stream.Err(); err != nil {
		panic(err)
	}

	if acc.Usage.TotalTokens > 0 {
		println("Total Tokens:", acc.Usage.TotalTokens)
	}
}
