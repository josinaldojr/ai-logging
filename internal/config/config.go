package config

import (
	"os"
	"time"
)

type Config struct {
	Port          string
	ReportsDir    string
	AI            AIConfig
	Vector        VectorConfig
	Slack         SlackConfig
	Observability ObservabilityConfig
}

type AIConfig struct {
	Provider string
	BaseURL  string
	Token    string
	Model    string
}

type VectorConfig struct {
	BaseURL    string
	Collection string
	Dimension  int
}

type SlackConfig struct {
	WebhookURL string
	Channel    string
}

type ObservabilityConfig struct {
	ProcessInterval time.Duration
	BatchMinRecords int
	SourceName      string
}

func Load() Config {
	return Config{
		Port:       getenv("APP_PORT", "8080"),
		ReportsDir: getenv("REPORTS_DIR", "data/reports"),
		AI: AIConfig{
			Provider: getenv("AI_PROVIDER", "openai"),
			BaseURL:  os.Getenv("OPENAI_BASE_URL"),
			Token:    os.Getenv("OPENAI_API_KEY"),
			Model:    getenv("OPENAI_MODEL", "gpt-4o-mini"),
		},
		Vector: VectorConfig{
			BaseURL:    getenv("QDRANT_URL", "http://localhost:6333"),
			Collection: getenv("QDRANT_COLLECTION", "analysis_chunks"),
			Dimension:  getenvInt("QDRANT_VECTOR_DIM", 256),
		},
		Slack: SlackConfig{
			WebhookURL: os.Getenv("SLACK_WEBHOOK_URL"),
			Channel:    getenv("SLACK_CHANNEL", "#ops"),
		},
		Observability: ObservabilityConfig{
			ProcessInterval: getenvDuration("OTEL_PROCESS_INTERVAL", 5*time.Minute),
			BatchMinRecords: getenvInt("OTEL_BATCH_MIN_RECORDS", 1),
			SourceName:      getenv("OTEL_SOURCE_NAME", "opentelemetry"),
		},
	}
}

func (c Config) HTTPAddress() string {
	return ":" + c.Port
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getenvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		var parsed int
		for _, r := range value {
			if r < '0' || r > '9' {
				return fallback
			}
			parsed = parsed*10 + int(r-'0')
		}
		if parsed > 0 {
			return parsed
		}
	}

	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		parsed, err := time.ParseDuration(value)
		if err == nil && parsed > 0 {
			return parsed
		}
	}

	return fallback
}
