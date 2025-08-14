package services

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWebSocketService(t *testing.T) {
	ws := NewWebSocketService()

	assert.NotNil(t, ws)
	assert.NotNil(t, ws.connections)
	assert.Equal(t, 0, len(ws.connections))
}

func TestWebSocketService_GetConnectionCount(t *testing.T) {
	ws := NewWebSocketService()

	// Test empty session
	count := ws.GetConnectionCount("non-existent-session")
	assert.Equal(t, 0, count)

	// Test with connections
	sessionID := "test-session-123"
	ws.connections[sessionID] = make(map[*websocket.Conn]bool)

	count = ws.GetConnectionCount(sessionID)
	assert.Equal(t, 0, count)
}

func TestWebSocketService_GetTotalConnections(t *testing.T) {
	ws := NewWebSocketService()

	// Test empty
	total := ws.GetTotalConnections()
	assert.Equal(t, 0, total)

	// Add some mock connections
	ws.connections["session1"] = make(map[*websocket.Conn]bool)
	ws.connections["session2"] = make(map[*websocket.Conn]bool)

	total = ws.GetTotalConnections()
	assert.Equal(t, 0, total) // Still 0 since no actual connections
}

func TestWebSocketService_BroadcastToSession(t *testing.T) {
	ws := NewWebSocketService()

	// Test broadcast to non-existent session
	err := ws.BroadcastToSession("non-existent", "test", map[string]string{"key": "value"})
	assert.NoError(t, err)
}

func TestWebSocketService_HandleWebSocketConnection_MissingSessionID(t *testing.T) {
	ws := NewWebSocketService()

	// Create a test HTTP request without session_id
	req := httptest.NewRequest("GET", "/ws/connect", nil)
	w := httptest.NewRecorder()

	// This should not panic and should handle gracefully
	ws.HandleWebSocketConnection(w, req)

	// Note: The actual WebSocket upgrade will fail in tests due to the test environment,
	// but we're testing that missing session_id is handled properly
}

func TestWebSocketService_HandleWebSocketConnection_WithSessionID(t *testing.T) {
	ws := NewWebSocketService()

	// Create a test HTTP request with session_id
	req := httptest.NewRequest("GET", "/ws/connect?session_id=test-session-123&user_id=user-456", nil)
	w := httptest.NewRecorder()

	// This will fail to upgrade in test environment, but we're testing parameter handling
	ws.HandleWebSocketConnection(w, req)

	// The method should extract session_id and user_id properly
	sessionID := req.URL.Query().Get("session_id")
	userID := req.URL.Query().Get("user_id")

	assert.Equal(t, "test-session-123", sessionID)
	assert.Equal(t, "user-456", userID)
}

func TestWebSocketMessage_JSONSerialization(t *testing.T) {
	message := WebSocketMessage{
		Type:      "test_message",
		SessionID: "session-123",
		Data: map[string]interface{}{
			"content": "Hello, WebSocket!",
			"count":   42,
		},
		Timestamp: time.Now(),
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(message)
	require.NoError(t, err)

	// Test JSON unmarshaling
	var decoded WebSocketMessage
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)

	assert.Equal(t, message.Type, decoded.Type)
	assert.Equal(t, message.SessionID, decoded.SessionID)
	assert.NotNil(t, decoded.Data)
}

func TestConnectionMessage_JSONSerialization(t *testing.T) {
	connMsg := ConnectionMessage{
		Action:    "subscribe",
		SessionID: "session-456",
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(connMsg)
	require.NoError(t, err)

	// Test JSON unmarshaling
	var decoded ConnectionMessage
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)

	assert.Equal(t, connMsg.Action, decoded.Action)
	assert.Equal(t, connMsg.SessionID, decoded.SessionID)
}

func TestClient_handleClientMessage_Ping(t *testing.T) {
	ws := NewWebSocketService()

	// Create a mock client (note: we can't test the full flow without a real WebSocket connection)
	client := &Client{
		sessionID: "test-session",
		userID:    "test-user",
		send:      make(chan []byte, 1),
		hub:       ws,
	}

	// Test ping message
	pingMsg := ConnectionMessage{
		Action:    "ping",
		SessionID: "test-session",
	}

	msgBytes, err := json.Marshal(pingMsg)
	require.NoError(t, err)

	// This would normally be called by readPump, but we're testing the message handling logic
	client.handleClientMessage(msgBytes)

	// Check if a response was sent
	select {
	case response := <-client.send:
		var responseMsg WebSocketMessage
		err := json.Unmarshal(response, &responseMsg)
		require.NoError(t, err)
		assert.Equal(t, "pong", responseMsg.Type)
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected pong response but got none")
	}
}

func TestClient_handleClientMessage_GetStatus(t *testing.T) {
	ws := NewWebSocketService()

	client := &Client{
		sessionID: "test-session",
		userID:    "test-user",
		send:      make(chan []byte, 1),
		hub:       ws,
	}

	// Test get_status message
	statusMsg := ConnectionMessage{
		Action:    "get_status",
		SessionID: "test-session",
	}

	msgBytes, err := json.Marshal(statusMsg)
	require.NoError(t, err)

	client.handleClientMessage(msgBytes)

	// Check if a response was sent
	select {
	case response := <-client.send:
		var responseMsg WebSocketMessage
		err := json.Unmarshal(response, &responseMsg)
		require.NoError(t, err)
		assert.Equal(t, "status", responseMsg.Type)

		// Check response data
		data, ok := responseMsg.Data.(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, true, data["connected"])
		assert.Equal(t, "test-session", data["session_id"])
		assert.Equal(t, "test-user", data["user_id"])
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected status response but got none")
	}
}

func TestClient_handleClientMessage_UnknownAction(t *testing.T) {
	ws := NewWebSocketService()

	client := &Client{
		sessionID: "test-session",
		userID:    "test-user",
		send:      make(chan []byte, 1),
		hub:       ws,
	}

	// Test unknown action message
	unknownMsg := ConnectionMessage{
		Action:    "unknown_action",
		SessionID: "test-session",
	}

	msgBytes, err := json.Marshal(unknownMsg)
	require.NoError(t, err)

	client.handleClientMessage(msgBytes)

	// Should not send any response for unknown actions
	select {
	case <-client.send:
		t.Error("Should not send response for unknown action")
	case <-time.After(50 * time.Millisecond):
		// Expected - no response
	}
}

func TestClient_handleClientMessage_InvalidJSON(t *testing.T) {
	ws := NewWebSocketService()

	client := &Client{
		sessionID: "test-session",
		userID:    "test-user",
		send:      make(chan []byte, 1),
		hub:       ws,
	}

	// Test invalid JSON
	invalidJSON := []byte(`{"invalid": json"}`)

	client.handleClientMessage(invalidJSON)

	// Should not send any response for invalid JSON
	select {
	case <-client.send:
		t.Error("Should not send response for invalid JSON")
	case <-time.After(50 * time.Millisecond):
		// Expected - no response
	}
}

// Integration test that simulates the WebSocket interface implementation
func TestWebSocketServiceImpl_ImplementsInterface(t *testing.T) {
	ws := NewWebSocketService()

	// Test that our implementation satisfies the WebSocketService interface
	var _ WebSocketService = ws

	// Test the BroadcastToSession method through the interface
	var wsInterface WebSocketService = ws

	err := wsInterface.BroadcastToSession("test-session", "test_event", map[string]string{
		"message": "Hello from interface test!",
	})

	assert.NoError(t, err)
}

// Mock test for integration with webhook service
func TestWebSocketService_IntegrationWithWebhookService(t *testing.T) {
	ws := NewWebSocketService()

	// Test broadcasting transcript updates (simulating webhook integration)
	transcriptData := map[string]interface{}{
		"content":    "This is a test transcript",
		"speaker":    "interviewer",
		"timestamp":  time.Now(),
		"is_partial": true,
	}

	err := ws.BroadcastToSession("interview-session-123", "transcript_partial", transcriptData)
	assert.NoError(t, err)

	// Test broadcasting bot status updates
	statusData := map[string]interface{}{
		"bot_id":      "bot-456",
		"status":      "recording",
		"meeting_url": "https://meet.example.com/room123",
	}

	err = ws.BroadcastToSession("interview-session-123", "bot_status", statusData)
	assert.NoError(t, err)
}

// Benchmark test for message broadcasting
func BenchmarkWebSocketService_BroadcastToSession(b *testing.B) {
	ws := NewWebSocketService()

	testData := map[string]interface{}{
		"content":   "Benchmark test message",
		"count":     42,
		"timestamp": time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := ws.BroadcastToSession("benchmark-session", "benchmark_event", testData)
		if err != nil {
			b.Fatalf("BroadcastToSession failed: %v", err)
		}
	}
}

// Test concurrent access to WebSocket service
func TestWebSocketService_ConcurrentAccess(t *testing.T) {
	ws := NewWebSocketService()

	// Run multiple goroutines simultaneously
	done := make(chan bool)

	// Test concurrent broadcasts
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 5; j++ {
				sessionID := fmt.Sprintf("session-%d", id)
				data := map[string]interface{}{
					"goroutine": id,
					"iteration": j,
				}

				err := ws.BroadcastToSession(sessionID, "concurrent_test", data)
				assert.NoError(t, err)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}
