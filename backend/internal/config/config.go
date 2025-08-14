package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server configuration
	Port        string
	Environment string

	// Database configuration
	DatabaseURL string

	// Recall.ai configuration
	RecallAI RecallAIConfig

	// AI configuration
	AI AIConfig

	// JWT configuration
	JWT JWTConfig

	// Stripe configuration
	Stripe StripeConfig

	// Email configuration
	Email EmailConfig

	// Application settings
	DefaultTranscriptionProvider string
	DefaultLanguageCode          string
}

type RecallAIConfig struct {
	APIKey     string
	BaseURL    string
	WebhookURL string
}

type AIConfig struct {
	GeminiAPIKey string
	GoogleAPIKey string
}

type JWTConfig struct {
	Secret          string
	TokenDuration   time.Duration
	RefreshDuration time.Duration
}

type StripeConfig struct {
	SecretKey      string
	PublishableKey string
	WebhookSecret  string
}

type EmailConfig struct {
	AWSRegion     string
	FromEmail     string
	FromName      string
	AdminEmail    string
	AWSAccessKey  string
	AWSSecretKey  string
	EncryptionKey string
}

func Load() (*Config, error) {
	// Load .env file in development
	if env := os.Getenv("ENVIRONMENT"); env != "production" {
		_ = godotenv.Load()
	}

	config := &Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		DatabaseURL: getEnv("DATABASE_URL", ""),

		RecallAI: RecallAIConfig{
			APIKey:     getEnv("RECALL_AI_API_KEY", ""),
			BaseURL:    getEnv("RECALL_AI_BASE_URL", "https://us-west-2.recall.ai/api/v1"),
			WebhookURL: getEnv("RECALL_AI_WEBHOOK_URL", ""),
		},

		AI: AIConfig{
			GeminiAPIKey: getEnv("GEMINI_API_KEY", ""),
			GoogleAPIKey: getEnv("GOOGLE_AI_API_KEY", ""),
		},

		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
			TokenDuration:   getEnvDuration("JWT_TOKEN_DURATION", 24*time.Hour),
			RefreshDuration: getEnvDuration("JWT_REFRESH_DURATION", 7*24*time.Hour),
		},

		Stripe: StripeConfig{
			SecretKey:      getEnv("STRIPE_SECRET_KEY", ""),
			PublishableKey: getEnv("STRIPE_PUBLISHABLE_KEY", ""),
			WebhookSecret:  getEnv("STRIPE_WEBHOOK_SECRET", ""),
		},

		Email: EmailConfig{
			AWSRegion:     getEnv("AWS_REGION", "us-west-2"),
			FromEmail:     getEnv("FROM_EMAIL", "noreply@yourvideoagent.com"),
			FromName:      getEnv("FROM_NAME", "YourVideoAgent"),
			AdminEmail:    getEnv("ADMIN_EMAIL", "admin@yourvideoagent.com"),
			AWSAccessKey:  getEnv("AWS_ACCESS_KEY_ID", ""),
			AWSSecretKey:  getEnv("AWS_SECRET_ACCESS_KEY", ""),
			EncryptionKey: getEnv("EMAIL_ENCRYPTION_KEY", "default-32-char-encryption-key!!"),
		},

		DefaultTranscriptionProvider: getEnv("DEFAULT_TRANSCRIPTION_PROVIDER", "assembly_ai_v3_streaming"),
		DefaultLanguageCode:          getEnv("DEFAULT_LANGUAGE_CODE", "en-US"),
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

func (c *Config) Validate() error {
	required := map[string]string{
		"DATABASE_URL":          c.DatabaseURL,
		"RECALL_AI_API_KEY":     c.RecallAI.APIKey,
		"RECALL_AI_WEBHOOK_URL": c.RecallAI.WebhookURL,
		"GEMINI_API_KEY":        c.AI.GeminiAPIKey,
	}

	var missing []string
	for key, value := range required {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return nil
}

func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
