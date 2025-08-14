package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/theeufj/yourvideoagent/internal/services"
)

type WebSocketHandler struct {
	wsService *services.WebSocketServiceImpl
}

func NewWebSocketHandler(wsService *services.WebSocketServiceImpl) *WebSocketHandler {
	return &WebSocketHandler{
		wsService: wsService,
	}
}

// HandleWebSocket handles WebSocket connection requests
func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("[WebSocketHandler] Incoming WebSocket connection request")

	// Extract session ID from query parameters
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		log.Printf("[WebSocketHandler] Missing session_id parameter")
		http.Error(w, "Missing session_id parameter", http.StatusBadRequest)
		return
	}

	// Optional: Extract user ID for identification
	userID := r.URL.Query().Get("user_id")

	log.Printf("[WebSocketHandler] WebSocket connection for session: %s, user: %s", sessionID, userID)

	// Delegate to the WebSocket service
	h.wsService.HandleWebSocketConnection(w, r)
}

// HandleWebSocketHealth provides a health check endpoint for WebSocket service
func (h *WebSocketHandler) HandleWebSocketHealth(w http.ResponseWriter, r *http.Request) {
	connectionCount := h.wsService.GetTotalConnections()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Build JSON response manually for consistency with webhook handler
	baseResponse := fmt.Sprintf(`{"status":"ok","service":"websocket","total_connections":%d,"timestamp":"%s"`,
		connectionCount, time.Now().UTC().Format(time.RFC3339))

	// Add session-specific connection count if session_id is provided
	if sessionID := r.URL.Query().Get("session_id"); sessionID != "" {
		sessionConnections := h.wsService.GetConnectionCount(sessionID)
		response := fmt.Sprintf(`%s,"session_id":"%s","session_connections":%d}`,
			baseResponse, sessionID, sessionConnections)
		w.Write([]byte(response))
	} else {
		w.Write([]byte(baseResponse + "}"))
	}

	log.Printf("[WebSocketHandler] Health check: total_connections=%d", connectionCount)
}
