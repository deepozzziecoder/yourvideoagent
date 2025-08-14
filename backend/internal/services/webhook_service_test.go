package services

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookService_ProcessWebhook(t *testing.T) {
	// Create a basic webhook service for testing
	// Note: This is a simplified test since we don't have a full database setup
	recallService := &RecallService{}
	webhookService := &WebhookService{
		recallService: recallService,
	}

	tests := []struct {
		name         string
		payload      interface{}
		expectError  bool
		errorMessage string
	}{
		{
			name: "unknown event type",
			payload: map[string]interface{}{
				"event": "unknown.event",
				"data": map[string]interface{}{
					"bot": map[string]interface{}{
						"id": "test-bot-123",
						"metadata": map[string]interface{}{
							"session_id": "test_session_123",
						},
					},
				},
			},
			expectError: false, // Should not error on unknown events
		},
		{
			name:         "invalid JSON payload",
			payload:      "invalid json",
			expectError:  true,
			errorMessage: "invalid webhook payload",
		},
		{
			name: "missing required fields",
			payload: map[string]interface{}{
				"event": "transcript.data",
				// Missing data field
			},
			expectError:  true,
			errorMessage: "invalid webhook payload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var payloadBytes []byte
			var err error

			if str, ok := tt.payload.(string); ok {
				payloadBytes = []byte(str)
			} else {
				payloadBytes, err = json.Marshal(tt.payload)
				require.NoError(t, err)
			}

			err = webhookService.ProcessWebhook(context.Background(), payloadBytes)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMessage != "" {
					assert.Contains(t, err.Error(), tt.errorMessage)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWebhookService_GetSessionIDFromBotMetadata(t *testing.T) {
	webhookService := &WebhookService{}

	tests := []struct {
		name         string
		metadata     map[string]string
		expectedID   string
		expectError  bool
		errorMessage string
	}{
		{
			name: "valid session ID",
			metadata: map[string]string{
				"session_id": "test_session_123",
				"other_key":  "other_value",
			},
			expectedID:  "test_session_123",
			expectError: false,
		},
		{
			name:         "missing session ID",
			metadata:     map[string]string{"other_key": "other_value"},
			expectError:  true,
			errorMessage: "session_id not found in bot metadata",
		},
		{
			name: "empty session ID",
			metadata: map[string]string{
				"session_id": "",
				"other_key":  "other_value",
			},
			expectError:  true,
			errorMessage: "session_id not found in bot metadata",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessionID, err := webhookService.getSessionIDFromBotMetadata(tt.metadata)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMessage)
				assert.Empty(t, sessionID)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedID, sessionID)
			}
		})
	}
}

func TestRealTimeTranscriptUpdate_Serialization(t *testing.T) {
	update := &RealTimeTranscriptUpdate{
		SessionID:      "session_123",
		TranscriptID:   "transcript_456",
		Speaker:        "Speaker 1",
		SpeakerID:      1,
		Content:        "Hello world",
		IsPartial:      false,
		Confidence:     0.95,
		StartTime:      0.0,
		EndTime:        2.5,
		SequenceNumber: 1,
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(update)
	require.NoError(t, err)

	// Test JSON deserialization
	var deserializedUpdate RealTimeTranscriptUpdate
	err = json.Unmarshal(jsonData, &deserializedUpdate)
	require.NoError(t, err)

	// Verify fields
	assert.Equal(t, update.SessionID, deserializedUpdate.SessionID)
	assert.Equal(t, update.TranscriptID, deserializedUpdate.TranscriptID)
	assert.Equal(t, update.Speaker, deserializedUpdate.Speaker)
	assert.Equal(t, update.SpeakerID, deserializedUpdate.SpeakerID)
	assert.Equal(t, update.Content, deserializedUpdate.Content)
	assert.Equal(t, update.IsPartial, deserializedUpdate.IsPartial)
	assert.Equal(t, update.Confidence, deserializedUpdate.Confidence)
	assert.Equal(t, update.StartTime, deserializedUpdate.StartTime)
	assert.Equal(t, update.EndTime, deserializedUpdate.EndTime)
	assert.Equal(t, update.SequenceNumber, deserializedUpdate.SequenceNumber)
}

func TestBotStatusUpdate_Serialization(t *testing.T) {
	update := &BotStatusUpdate{
		SessionID: "session_123",
		BotID:     "bot_456",
		Status:    "in_meeting",
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(update)
	require.NoError(t, err)

	// Test JSON deserialization
	var deserializedUpdate BotStatusUpdate
	err = json.Unmarshal(jsonData, &deserializedUpdate)
	require.NoError(t, err)

	// Verify fields
	assert.Equal(t, update.SessionID, deserializedUpdate.SessionID)
	assert.Equal(t, update.BotID, deserializedUpdate.BotID)
	assert.Equal(t, update.Status, deserializedUpdate.Status)
}
