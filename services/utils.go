package services

import (
	"fmt"
	"github.com/openai/openai-go"
	"sapphire-server/config"
	"sapphire-server/db"
	"strings"
)

func ToOpenAIHistory(chat *db.Chat) []openai.ChatCompletionMessageParamUnion {
	history := make([]openai.ChatCompletionMessageParamUnion, 0)
	for _, message := range chat.Messages {
		query := fmt.Sprintf("%s: \"%s\"", message.Author.Name, message.Text)

		if message.AuthorID == chat.UserCharacterID {
			history = append(history, openai.UserMessage(query))
		} else {
			history = append(history, openai.AssistantMessage(query))
		}
	}

	return history
}

func PopulateSystemPrompt(chat *db.Chat, filePath string) (string, error) {
	prompt, err := config.GetSystemPrompt(filePath)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("<characters>\n")
	for _, c := range chat.Characters {
		sb.WriteString(fmt.Sprintf(
			"    <character-data>\n        <name>%s</name>\n        <description>%s</description>\n    </character-data>\n",
			c.Name, c.Description,
		))
	}
	sb.WriteString("</characters>")

	prompt = strings.ReplaceAll(prompt, "{{characters}}", sb.String())
	return prompt, nil
}
