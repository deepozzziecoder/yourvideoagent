package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
	"github.com/theeufj/yourvideoagent/internal/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	ctx := context.Background()
	dbConfig := database.NewConfig()
	dbConn, err := database.Connect(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	log.Println("✅ Database connected successfully")

	// Test database connection
	if err := dbConn.Health(ctx); err != nil {
		log.Fatalf("Database health check failed: %v", err)
	}

	// Create and start server
	srv := server.NewServer(cfg, dbConn)

	// Handle graceful shutdown
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		log.Println("🛑 Shutting down server...")
		dbConn.Close()
		os.Exit(0)
	}()

	// Start server
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
