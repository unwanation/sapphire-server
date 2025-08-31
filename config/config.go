package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
}

func GetOpenAIKey() string {
	return os.Getenv("OPENAI_API_KEY")
}

func GetOpenAIEndpoint() string {
	if endpoint := os.Getenv("OPENAI_API_ENDPOINT"); endpoint != "" {
		return endpoint
	}
	return "localhost:1234"
}

func GetProtocol() string {
	if httpMode := os.Getenv("HTTP_MODE"); httpMode != "" {
		return "http://"
	}
	return "https://"
}

func GetSystemPrompt(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
