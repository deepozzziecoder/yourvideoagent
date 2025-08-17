package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/theeufj/yourvideoagent/internal/middleware"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type WebSocketHandler struct {
	wsService   *services.WebSocketServiceImpl
	authService *services.AuthService
}

func NewWebSocketHandler(wsService *services.WebSocketServiceImpl) *WebSocketHandler {
	return &WebSocketHandler{
		wsService: wsService,
	}
}

// SetAuthService sets the auth service for token validation
func (h *WebSocketHandler) SetAuthService(authService *services.AuthService) {
	h.authService = authService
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

	// For development mode, allow connections without auth
	// In production, you should validate the token here
	token := r.URL.Query().Get("token")
	var userID string
	var orgID string

	if token != "" && h.authService != nil {
		// Validate the token if provided
		claims, err := h.authService.ValidateToken(token)
		if err != nil {
			log.Printf("[WebSocketHandler] Invalid token: %v", err)
			http.Error(w, "Invalid authentication token", http.StatusUnauthorized)
			return
		}
		userID = claims.UserID
		orgID = claims.OrganizationID
		log.Printf("[WebSocketHandler] Authenticated WebSocket connection: user=%s, org=%s", userID, orgID)
	} else {
		// For development, try to get tenant info from context
		if tenant, ok := middleware.GetTenantFromContext(r.Context()); ok {
			orgID = tenant.OrganizationID
			if tenant.UserClaims != nil {
				userID = tenant.UserClaims.UserID
			}
			log.Printf("[WebSocketHandler] WebSocket connection from tenant context: org=%s, user=%s", orgID, userID)
		}
	}

	log.Printf("[WebSocketHandler] WebSocket connection for session: %s, user: %s, org: %s", sessionID, userID, orgID)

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
