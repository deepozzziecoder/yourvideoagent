package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
	"github.com/theeufj/yourvideoagent/internal/server"
)

func main() {
	log.Println("Starting WebSocket integration test...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	ctx := context.Background()
	dbConfig := database.NewConfig()
	db, err := database.Connect(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create server with WebSocket support
	srv := server.NewServer(cfg, db)

	log.Println("Server created successfully with WebSocket support")
	log.Println("WebSocket endpoint: /api/ws/connect?session_id=<session_id>")
	log.Println("WebSocket health: /api/ws/health")

	// Test WebSocket health endpoint
	go func() {
		time.Sleep(2 * time.Second)
		resp, err := http.Get("http://localhost:8080/api/ws/health")
		if err != nil {
			log.Printf("Health check failed: %v", err)
			return
		}
		defer resp.Body.Close()
		log.Printf("WebSocket health check status: %d", resp.StatusCode)
	}()

	// Start server
	log.Println("Starting server on :8080...")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}
}
