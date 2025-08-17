package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type WebSocketServiceImpl struct {
	// Connection management
	connections map[string]map[*websocket.Conn]bool // sessionID -> connections
	mutex       sync.RWMutex

	// WebSocket upgrader configuration
	upgrader websocket.Upgrader

	// Message deduplication
	recentMessages map[string]time.Time // messageKey -> timestamp
	messageMutex   sync.RWMutex
}

// Client represents a connected WebSocket client
type Client struct {
	conn      *websocket.Conn
	sessionID string
	userID    string
	send      chan []byte
	hub       *WebSocketServiceImpl
}

// WebSocket message structure
type WebSocketMessage struct {
	Type      string      `json:"type"`
	SessionID string      `json:"session_id"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// Connection management messages
type ConnectionMessage struct {
	Action    string `json:"action"` // "subscribe", "unsubscribe"
	SessionID string `json:"session_id"`
}

func NewWebSocketService() *WebSocketServiceImpl {
	return &WebSocketServiceImpl{
		connections:    make(map[string]map[*websocket.Conn]bool),
		recentMessages: make(map[string]time.Time),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper origin checking
				return true
			},
		},
	}
}

// HandleWebSocketConnection handles new WebSocket connections
func (ws *WebSocketServiceImpl) HandleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	// Upgrade HTTP connection to WebSocket
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WebSocket] Failed to upgrade connection: %v", err)
		return
	}

	// Extract session ID from URL path or query parameters
	sessionID := r.URL.Query().Get("session_id")
	if sessionID == "" {
		log.Printf("[WebSocket] Missing session_id in WebSocket connection")
		conn.Close()
		return
	}

	// Create client
	client := &Client{
		conn:      conn,
		sessionID: sessionID,
		userID:    r.URL.Query().Get("user_id"), // Optional user identification
		send:      make(chan []byte, 256),
		hub:       ws,
	}

	log.Printf("[WebSocket] Client connected: session=%s, user=%s", sessionID, client.userID)

	// Register client
	ws.registerClient(client)

	// Start client goroutines
	go client.writePump()
	go client.readPump()
}

// registerClient adds a client to the session's connection pool
func (ws *WebSocketServiceImpl) registerClient(client *Client) {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()

	if ws.connections[client.sessionID] == nil {
		ws.connections[client.sessionID] = make(map[*websocket.Conn]bool)
	}
	ws.connections[client.sessionID][client.conn] = true

	log.Printf("[WebSocket] Client registered: session=%s, total_connections=%d",
		client.sessionID, len(ws.connections[client.sessionID]))

	// Send welcome message
	welcomeMsg := WebSocketMessage{
		Type:      "connection_established",
		SessionID: client.sessionID,
		Data: map[string]interface{}{
			"message":    "Connected to YourVideoAgent real-time updates",
			"session_id": client.sessionID,
		},
		Timestamp: time.Now(),
	}

	if msgBytes, err := json.Marshal(welcomeMsg); err == nil {
		select {
		case client.send <- msgBytes:
		default:
			close(client.send)
		}
	}
}

// unregisterClient removes a client from the session's connection pool
func (ws *WebSocketServiceImpl) unregisterClient(client *Client) {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()

	if connections, exists := ws.connections[client.sessionID]; exists {
		if _, exists := connections[client.conn]; exists {
			delete(connections, client.conn)
			close(client.send)

			// Clean up empty session maps
			if len(connections) == 0 {
				delete(ws.connections, client.sessionID)
			}

			log.Printf("[WebSocket] Client unregistered: session=%s, remaining_connections=%d",
				client.sessionID, len(connections))
		}
	}
}

// BroadcastToSession sends a message to all clients connected to a specific session
func (ws *WebSocketServiceImpl) BroadcastToSession(sessionID, messageType string, data interface{}) error {
	// Generate message key for deduplication
	messageKey := ws.generateMessageKey(sessionID, messageType, data)

	// Check for recent duplicates
	ws.messageMutex.Lock()
	if lastSent, exists := ws.recentMessages[messageKey]; exists {
		if time.Since(lastSent) < 2*time.Second { // Prevent duplicates within 2 seconds
			ws.messageMutex.Unlock()
			log.Printf("[WebSocket] Ignoring duplicate message: session=%s, type=%s", sessionID, messageType)
			return nil
		}
	}

	// Record this message
	ws.recentMessages[messageKey] = time.Now()

	// Clean up old entries periodically
	ws.cleanupOldMessages()
	ws.messageMutex.Unlock()

	message := WebSocketMessage{
		Type:      messageType,
		SessionID: sessionID,
		Data:      data,
		Timestamp: time.Now(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}

	ws.mutex.RLock()
	connections, exists := ws.connections[sessionID]
	ws.mutex.RUnlock()

	if !exists {
		log.Printf("[WebSocket] No connections found for session: %s", sessionID)
		return nil
	}

	// Send to all connections for this session
	sentCount := 0
	failedConnections := make([]*websocket.Conn, 0)

	for conn := range connections {
		err := conn.WriteMessage(websocket.TextMessage, messageBytes)
		if err != nil {
			// Connection is broken, mark for removal
			failedConnections = append(failedConnections, conn)
		} else {
			sentCount++
		}
	}

	// Remove failed connections
	for _, conn := range failedConnections {
		ws.removeConnection(sessionID, conn)
	}

	log.Printf("[WebSocket] Broadcast sent: session=%s, type=%s, recipients=%d",
		sessionID, messageType, sentCount)

	return nil
}

// generateMessageKey creates a unique key for message deduplication
func (ws *WebSocketServiceImpl) generateMessageKey(sessionID, messageType string, data interface{}) string {
	if messageType == "transcript_partial" || messageType == "transcript_final" {
		// For transcript messages, try to extract content from the data
		if dataMap, ok := data.(map[string]interface{}); ok {
			speaker := fmt.Sprintf("%v", dataMap["speaker"])
			content := fmt.Sprintf("%v", dataMap["content"])
			isPartial := fmt.Sprintf("%v", dataMap["is_partial"])

			if len(content) > 50 {
				content = content[:50] // First 50 chars
			}
			return fmt.Sprintf("%s:%s:%s:%s:%s", sessionID, messageType, speaker, isPartial, content)
		}

		// Try to use reflection to access fields
		dataStr := fmt.Sprintf("%v", data)
		if len(dataStr) > 100 {
			dataStr = dataStr[:100]
		}
		return fmt.Sprintf("%s:%s:%s", sessionID, messageType, dataStr)
	}

	// For other messages, use a simpler key
	dataStr := fmt.Sprintf("%v", data)
	if len(dataStr) > 100 {
		dataStr = dataStr[:100]
	}
	return fmt.Sprintf("%s:%s:%s", sessionID, messageType, dataStr)
}

// cleanupOldMessages removes old message entries to prevent memory leaks
func (ws *WebSocketServiceImpl) cleanupOldMessages() {
	cutoff := time.Now().Add(-5 * time.Minute) // Keep messages for 5 minutes
	for key, timestamp := range ws.recentMessages {
		if timestamp.Before(cutoff) {
			delete(ws.recentMessages, key)
		}
	}
}

// removeConnection safely removes a specific connection
func (ws *WebSocketServiceImpl) removeConnection(sessionID string, conn *websocket.Conn) {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()

	if connections, exists := ws.connections[sessionID]; exists {
		if _, exists := connections[conn]; exists {
			delete(connections, conn)
			conn.Close()

			if len(connections) == 0 {
				delete(ws.connections, sessionID)
			}
		}
	}
}

// GetConnectionCount returns the number of active connections for a session
func (ws *WebSocketServiceImpl) GetConnectionCount(sessionID string) int {
	ws.mutex.RLock()
	defer ws.mutex.RUnlock()

	if connections, exists := ws.connections[sessionID]; exists {
		return len(connections)
	}
	return 0
}

// GetTotalConnections returns the total number of active connections
func (ws *WebSocketServiceImpl) GetTotalConnections() int {
	ws.mutex.RLock()
	defer ws.mutex.RUnlock()

	total := 0
	for _, connections := range ws.connections {
		total += len(connections)
	}
	return total
}

// Client methods

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// readPump pumps messages from the WebSocket connection
func (c *Client) readPump() {
	defer func() {
		c.hub.unregisterClient(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[WebSocket] Unexpected close error: %v", err)
			}
			break
		}

		// Handle client messages (subscription changes, etc.)
		c.handleClientMessage(message)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleClientMessage processes messages from the client
func (c *Client) handleClientMessage(message []byte) {
	var connMsg ConnectionMessage
	if err := json.Unmarshal(message, &connMsg); err != nil {
		log.Printf("[WebSocket] Invalid client message: %v", err)
		return
	}

	switch connMsg.Action {
	case "ping":
		// Respond to ping with pong
		pongMsg := WebSocketMessage{
			Type:      "pong",
			SessionID: c.sessionID,
			Data:      map[string]string{"message": "pong"},
			Timestamp: time.Now(),
		}
		if msgBytes, err := json.Marshal(pongMsg); err == nil {
			select {
			case c.send <- msgBytes:
			default:
				close(c.send)
			}
		}

	case "get_status":
		// Send current connection status
		statusMsg := WebSocketMessage{
			Type:      "status",
			SessionID: c.sessionID,
			Data: map[string]interface{}{
				"connected":        true,
				"session_id":       c.sessionID,
				"user_id":          c.userID,
				"connection_count": c.hub.GetConnectionCount(c.sessionID),
				"server_time":      time.Now(),
			},
			Timestamp: time.Now(),
		}
		if msgBytes, err := json.Marshal(statusMsg); err == nil {
			select {
			case c.send <- msgBytes:
			default:
				close(c.send)
			}
		}

	default:
		log.Printf("[WebSocket] Unknown client action: %s", connMsg.Action)
	}
}
