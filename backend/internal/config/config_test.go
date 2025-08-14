package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigLoad(t *testing.T) {
	// Set required environment variables for test
	os.Setenv("DATABASE_URL", "postgres://test@localhost/test")
	os.Setenv("RECALL_AI_API_KEY", "test-recall-key")
	os.Setenv("RECALL_AI_WEBHOOK_URL", "http://localhost:8080/webhook")
	os.Setenv("GEMINI_API_KEY", "test-gemini-key")
	os.Setenv("ENVIRONMENT", "test")
	defer func() {
		// Clean up
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("RECALL_AI_API_KEY")
		os.Unsetenv("RECALL_AI_WEBHOOK_URL")
		os.Unsetenv("GEMINI_API_KEY")
		os.Unsetenv("ENVIRONMENT")
	}()

	config, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "8080", config.Port)
	assert.Equal(t, "test", config.Environment)
	assert.Equal(t, "postgres://test@localhost/test", config.DatabaseURL)
	assert.Equal(t, "test-recall-key", config.RecallAI.APIKey)
	assert.Equal(t, "http://localhost:8080/webhook", config.RecallAI.WebhookURL)
	assert.Equal(t, "test-gemini-key", config.AI.GeminiAPIKey)
	assert.Equal(t, "assembly_ai_v3_streaming", config.DefaultTranscriptionProvider)
	assert.Equal(t, "en-US", config.DefaultLanguageCode)
}

func TestConfigValidation(t *testing.T) {
	t.Run("MissingDatabaseURL", func(t *testing.T) {
		os.Setenv("RECALL_AI_API_KEY", "test-key")
		os.Setenv("RECALL_AI_WEBHOOK_URL", "http://localhost:8080/webhook")
		os.Setenv("GEMINI_API_KEY", "test-gemini")
		defer func() {
			os.Unsetenv("RECALL_AI_API_KEY")
			os.Unsetenv("RECALL_AI_WEBHOOK_URL")
			os.Unsetenv("GEMINI_API_KEY")
		}()

		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "DATABASE_URL")
	})

	t.Run("MissingRecallAPIKey", func(t *testing.T) {
		os.Setenv("DATABASE_URL", "postgres://test@localhost/test")
		os.Setenv("RECALL_AI_WEBHOOK_URL", "http://localhost:8080/webhook")
		os.Setenv("GEMINI_API_KEY", "test-gemini")
		defer func() {
			os.Unsetenv("DATABASE_URL")
			os.Unsetenv("RECALL_AI_WEBHOOK_URL")
			os.Unsetenv("GEMINI_API_KEY")
		}()

		_, err := Load()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "RECALL_AI_API_KEY")
	})
}

func TestConfigDefaults(t *testing.T) {
	// Set only required vars
	os.Setenv("DATABASE_URL", "postgres://test@localhost/test")
	os.Setenv("RECALL_AI_API_KEY", "test-key")
	os.Setenv("RECALL_AI_WEBHOOK_URL", "http://localhost:8080/webhook")
	os.Setenv("GEMINI_API_KEY", "test-gemini")
	defer func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("RECALL_AI_API_KEY")
		os.Unsetenv("RECALL_AI_WEBHOOK_URL")
		os.Unsetenv("GEMINI_API_KEY")
	}()

	config, err := Load()
	require.NoError(t, err)

	// Test defaults
	assert.Equal(t, "8080", config.Port)
	assert.Equal(t, "development", config.Environment)
	assert.Equal(t, "https://us-west-2.recall.ai/api/v1", config.RecallAI.BaseURL)
	assert.Equal(t, "assembly_ai_v3_streaming", config.DefaultTranscriptionProvider)
	assert.Equal(t, "en-US", config.DefaultLanguageCode)
}

func TestConfigEnvironmentChecks(t *testing.T) {
	// Set required vars
	os.Setenv("DATABASE_URL", "postgres://test@localhost/test")
	os.Setenv("RECALL_AI_API_KEY", "test-key")
	os.Setenv("RECALL_AI_WEBHOOK_URL", "http://localhost:8080/webhook")
	os.Setenv("GEMINI_API_KEY", "test-gemini")
	defer func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("RECALL_AI_API_KEY")
		os.Unsetenv("RECALL_AI_WEBHOOK_URL")
		os.Unsetenv("GEMINI_API_KEY")
		os.Unsetenv("ENVIRONMENT")
	}()

	t.Run("Development", func(t *testing.T) {
		os.Setenv("ENVIRONMENT", "development")
		config, err := Load()
		require.NoError(t, err)
		assert.True(t, config.IsDevelopment())
		assert.False(t, config.IsProduction())
	})

	t.Run("Production", func(t *testing.T) {
		os.Setenv("ENVIRONMENT", "production")
		config, err := Load()
		require.NoError(t, err)
		assert.False(t, config.IsDevelopment())
		assert.True(t, config.IsProduction())
	})
}
