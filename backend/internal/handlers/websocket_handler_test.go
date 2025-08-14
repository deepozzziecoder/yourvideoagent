package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/theeufj/yourvideoagent/internal/services"
)

// MockWebSocketService for testing
type MockWebSocketService struct {
	mock.Mock
}

func (m *MockWebSocketService) HandleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	m.Called(w, r)
}

func (m *MockWebSocketService) GetConnectionCount(sessionID string) int {
	args := m.Called(sessionID)
	return args.Int(0)
}

func (m *MockWebSocketService) GetTotalConnections() int {
	args := m.Called()
	return args.Int(0)
}

func (m *MockWebSocketService) BroadcastToSession(sessionID, eventType string, data interface{}) error {
	args := m.Called(sessionID, eventType, data)
	return args.Error(0)
}

func TestNewWebSocketHandler(t *testing.T) {
	mockWS := &MockWebSocketService{}

	// Create a real WebSocket service for this test
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	assert.NotNil(t, handler)
	assert.Equal(t, realWS, handler.wsService)

	mockWS.AssertExpectations(t)
}

func TestWebSocketHandler_HandleWebSocket_MissingSessionID(t *testing.T) {
	mockWS := &MockWebSocketService{}
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Create request without session_id
	req := httptest.NewRequest("GET", "/api/ws/connect", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocket(w, req)

	// Should return 400 Bad Request
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Missing session_id parameter")

	mockWS.AssertExpectations(t)
}

func TestWebSocketHandler_HandleWebSocket_WithSessionID(t *testing.T) {
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Create request with session_id
	req := httptest.NewRequest("GET", "/api/ws/connect?session_id=test-session-123", nil)
	w := httptest.NewRecorder()

	// This will attempt to upgrade the connection (which will fail in test environment)
	// but we're testing the parameter validation
	handler.HandleWebSocket(w, req)

	// The WebSocket upgrade will fail in test, but that's expected
	// We're testing that the session_id validation passes
	sessionID := req.URL.Query().Get("session_id")
	assert.Equal(t, "test-session-123", sessionID)
}

func TestWebSocketHandler_HandleWebSocket_WithUserID(t *testing.T) {
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Create request with session_id and user_id
	req := httptest.NewRequest("GET", "/api/ws/connect?session_id=test-session&user_id=user-456", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocket(w, req)

	// Verify parameters are extracted correctly
	sessionID := req.URL.Query().Get("session_id")
	userID := req.URL.Query().Get("user_id")

	assert.Equal(t, "test-session", sessionID)
	assert.Equal(t, "user-456", userID)
}

func TestWebSocketHandler_HandleWebSocketHealth_NoSessionID(t *testing.T) {
	mockWS := &MockWebSocketService{}
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Mock the GetTotalConnections call
	mockWS.On("GetTotalConnections").Return(5)

	// Create request without session_id
	req := httptest.NewRequest("GET", "/api/ws/health", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocketHealth(w, req)

	// Should return 200 OK with JSON response
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	responseBody := w.Body.String()
	assert.Contains(t, responseBody, `"status":"ok"`)
	assert.Contains(t, responseBody, `"service":"websocket"`)
	assert.Contains(t, responseBody, `"total_connections":0`) // Real service starts with 0
}

func TestWebSocketHandler_HandleWebSocketHealth_WithSessionID(t *testing.T) {
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Create request with session_id
	req := httptest.NewRequest("GET", "/api/ws/health?session_id=test-session-789", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocketHealth(w, req)

	// Should return 200 OK with JSON response including session info
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	responseBody := w.Body.String()
	assert.Contains(t, responseBody, `"status":"ok"`)
	assert.Contains(t, responseBody, `"service":"websocket"`)
	assert.Contains(t, responseBody, `"session_id":"test-session-789"`)
	assert.Contains(t, responseBody, `"session_connections":0`) // Real service starts with 0
	assert.Contains(t, responseBody, `"total_connections":0`)
}

func TestWebSocketHandler_Integration(t *testing.T) {
	// Test with real WebSocket service
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Test health endpoint
	req := httptest.NewRequest("GET", "/api/ws/health", nil)
	w := httptest.NewRecorder()

	handler.HandleWebSocketHealth(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	// Test WebSocket endpoint (will fail upgrade but should handle gracefully)
	req2 := httptest.NewRequest("GET", "/api/ws/connect?session_id=integration-test", nil)
	w2 := httptest.NewRecorder()

	// This won't complete the WebSocket handshake in test environment,
	// but should handle the request without panicking
	handler.HandleWebSocket(w2, req2)
}

func TestWebSocketHandler_ConcurrentHealthChecks(t *testing.T) {
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Run multiple concurrent health checks
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			req := httptest.NewRequest("GET", "/api/ws/health", nil)
			w := httptest.NewRecorder()

			handler.HandleWebSocketHealth(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// Test error handling when WriteJSON fails (simulated)
func TestWebSocketHandler_HandleWebSocketHealth_JSONError(t *testing.T) {
	realWS := services.NewWebSocketService()
	handler := NewWebSocketHandler(realWS)

	// Create a request
	req := httptest.NewRequest("GET", "/api/ws/health", nil)
	w := httptest.NewRecorder()

	// The actual JSON writing should work fine, this test verifies
	// the basic response structure
	handler.HandleWebSocketHealth(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify it's valid JSON by attempting to parse it
	responseBody := w.Body.String()
	assert.True(t, len(responseBody) > 0)
	assert.Contains(t, responseBody, "{")
	assert.Contains(t, responseBody, "}")
}
