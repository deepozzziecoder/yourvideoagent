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
	log.Println("🚀 Starting YourVideoAgent server...")

	// Load configuration
	log.Println("📋 Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Printf("✅ Configuration loaded - Environment: %s, Port: %s", cfg.Environment, cfg.Port)

	// Connect to database
	log.Println("🔌 Connecting to database...")
	ctx := context.Background()
	dbConfig := database.NewConfig()

	// Log database connection details (mask password for security)
	log.Printf("📊 Database Config: Host=%s, Port=%d, User=%s, DBName=%s, SSLMode=%s",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.DBName, dbConfig.SSLMode)

	dbConn, err := database.Connect(ctx, dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	log.Println("✅ Database connected successfully")

	// Test database connection
	log.Println("🏥 Testing database health...")
	if err := dbConn.Health(ctx); err != nil {
		log.Fatalf("Database health check failed: %v", err)
	}
	log.Println("✅ Database health check passed")

	// Create and start server
	log.Println("🏗️  Creating server instance...")
	srv := server.NewServer(cfg, dbConn)
	log.Println("✅ Server instance created successfully")

	log.Println("✅ Server instance created successfully")

	// Handle graceful shutdown
	log.Println("⚙️  Setting up graceful shutdown handler...")
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		log.Println("🛑 Shutting down server...")
		dbConn.Close()
		os.Exit(0)
	}()
	log.Println("✅ Graceful shutdown handler ready")

	// Start server
	log.Println("🚀 Starting HTTP server...")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
