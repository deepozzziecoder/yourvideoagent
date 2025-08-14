package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/theeufj/yourvideoagent/internal/config"
)

func TestRecallService_CreateBot(t *testing.T) {
	// Mock server for Recall.ai API
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/bots", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "Token test-api-key", r.Header.Get("Authorization"))

		// Verify request body
		var request CreateBotRequest
		err := json.NewDecoder(r.Body).Decode(&request)
		require.NoError(t, err)

		assert.Equal(t, "https://meet.google.com/test-meeting", request.MeetingURL)
		assert.Equal(t, "YourVideoAgent Interview Assistant", request.BotName)
		assert.NotNil(t, request.TranscriptOptions)
		assert.NotNil(t, request.TranscriptOptions.Provider)
		assert.NotNil(t, request.TranscriptOptions.Provider.AssemblyAI)
		assert.True(t, request.TranscriptOptions.Provider.AssemblyAI.SpeakerLabels)
		assert.Equal(t, "en_us", request.TranscriptOptions.Provider.AssemblyAI.LanguageCode)

		// Return mock response
		response := BotResponse{
			ID:         "bot_123",
			Status:     "created",
			MeetingURL: request.MeetingURL,
			BotName:    request.BotName,
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	// Create service with mock server
	cfg := &config.Config{
		RecallAI: config.RecallAIConfig{
			APIKey:     "test-api-key",
			BaseURL:    mockServer.URL,
			WebhookURL: "https://test.com/webhook",
		},
	}

	service := NewRecallService(cfg)

	// Test bot creation
	options := GetDefaultBotOptions()
	bot, err := service.CreateBot(context.Background(), "https://meet.google.com/test-meeting", "session_123", options)

	require.NoError(t, err)
	assert.Equal(t, "bot_123", bot.ID)
	assert.Equal(t, "created", bot.Status)
	assert.Equal(t, "https://meet.google.com/test-meeting", bot.MeetingURL)
	assert.Equal(t, "YourVideoAgent Interview Assistant", bot.BotName)
}

func TestRecallService_GetBot(t *testing.T) {
	// Mock server for Recall.ai API
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/bots/bot_123", r.URL.Path)
		assert.Equal(t, "Token test-api-key", r.Header.Get("Authorization"))

		response := BotResponse{
			ID:         "bot_123",
			Status:     "in_meeting",
			MeetingURL: "https://meet.google.com/test-meeting",
			BotName:    "YourVideoAgent Interview Assistant",
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	cfg := &config.Config{
		RecallAI: config.RecallAIConfig{
			APIKey:  "test-api-key",
			BaseURL: mockServer.URL,
		},
	}

	service := NewRecallService(cfg)

	bot, err := service.GetBot(context.Background(), "bot_123")

	require.NoError(t, err)
	assert.Equal(t, "bot_123", bot.ID)
	assert.Equal(t, "in_meeting", bot.Status)
}

func TestRecallService_StopBot(t *testing.T) {
	// Mock server for Recall.ai API
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/bots/bot_123", r.URL.Path)
		assert.Equal(t, "Token test-api-key", r.Header.Get("Authorization"))

		w.WriteHeader(http.StatusNoContent)
	}))
	defer mockServer.Close()

	cfg := &config.Config{
		RecallAI: config.RecallAIConfig{
			APIKey:  "test-api-key",
			BaseURL: mockServer.URL,
		},
	}

	service := NewRecallService(cfg)

	err := service.StopBot(context.Background(), "bot_123")
	require.NoError(t, err)
}

func TestRecallService_ValidateWebhookPayload(t *testing.T) {
	cfg := &config.Config{
		RecallAI: config.RecallAIConfig{
			APIKey:  "test-api-key",
			BaseURL: "https://api.recall.ai",
		},
	}

	service := NewRecallService(cfg)

	tests := []struct {
		name    string
		payload string
		valid   bool
	}{
		{
			name: "valid transcript payload",
			payload: `{
				"event": "transcript",
				"data": {
					"bot": {
						"id": "bot_123",
						"status": "in_meeting",
						"metadata": {}
					},
					"transcript": {
						"words": [{"text": "hello", "start": 0.0, "end": 1.0, "confidence": 0.95}],
						"speaker": "Speaker 1",
						"speaker_id": 1,
						"start_time": 0.0,
						"end_time": 1.0,
						"confidence": 0.95,
						"text": "hello",
						"is_final": true
					}
				}
			}`,
			valid: true,
		},
		{
			name: "valid bot status payload",
			payload: `{
				"event": "bot.status_change",
				"data": {
					"bot": {
						"id": "bot_123",
						"status": "in_meeting",
						"metadata": {}
					}
				}
			}`,
			valid: true,
		},
		{
			name:    "invalid json",
			payload: `{"invalid": json}`,
			valid:   false,
		},
		{
			name: "missing event",
			payload: `{
				"data": {
					"bot": {
						"id": "bot_123",
						"status": "in_meeting"
					}
				}
			}`,
			valid: false,
		},
		{
			name: "missing bot id",
			payload: `{
				"event": "transcript",
				"data": {
					"bot": {
						"status": "in_meeting"
					}
				}
			}`,
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload, err := service.ValidateWebhookPayload([]byte(tt.payload))

			if tt.valid {
				require.NoError(t, err)
				assert.NotNil(t, payload)
				assert.NotEmpty(t, payload.Event)
				assert.NotEmpty(t, payload.Data.Bot.ID)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestRecallService_FormatTranscriptText(t *testing.T) {
	cfg := &config.Config{
		RecallAI: config.RecallAIConfig{
			APIKey:  "test-api-key",
			BaseURL: "https://api.recall.ai",
		},
	}

	service := NewRecallService(cfg)

	tests := []struct {
		name     string
		words    []TranscriptWord
		expected string
	}{
		{
			name:     "empty words",
			words:    []TranscriptWord{},
			expected: "",
		},
		{
			name: "single word",
			words: []TranscriptWord{
				{Text: "hello", StartTime: 0.0, EndTime: 1.0, Confidence: 0.95},
			},
			expected: "hello",
		},
		{
			name: "multiple words",
			words: []TranscriptWord{
				{Text: "hello", StartTime: 0.0, EndTime: 1.0, Confidence: 0.95},
				{Text: "world", StartTime: 1.0, EndTime: 2.0, Confidence: 0.93},
				{Text: "how", StartTime: 2.0, EndTime: 3.0, Confidence: 0.97},
				{Text: "are", StartTime: 3.0, EndTime: 4.0, Confidence: 0.92},
				{Text: "you", StartTime: 4.0, EndTime: 5.0, Confidence: 0.98},
			},
			expected: "hello world how are you",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.FormatTranscriptText(tt.words)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetDefaultBotOptions(t *testing.T) {
	options := GetDefaultBotOptions()

	assert.Equal(t, "en_us", options.LanguageCode)
	assert.Equal(t, 2, options.SpeakerCount)
	assert.Contains(t, options.WordBoost, "interview")
	assert.Contains(t, options.WordBoost, "candidate")
	assert.Contains(t, options.WordBoost, "experience")
	assert.Contains(t, options.WordBoost, "skills")
	assert.Contains(t, options.WordBoost, "technical")
	assert.Contains(t, options.WordBoost, "behavioral")
}
