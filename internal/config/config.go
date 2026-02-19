package config

import "os"

const (
	DefaultConcurrency = 5
	DefaultTimeout     = "30s"
)

func OpenAIAPIKey() string {
	return os.Getenv("OPENAI_API_KEY")
}

func OpenAIBaseURL() string {
	if v := os.Getenv("OPENAI_BASE_URL"); v != "" {
		return v
	}
	return "https://api.openai.com"
}
