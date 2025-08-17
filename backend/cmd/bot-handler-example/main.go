package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"

	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"github.com/theeufj/yourvideoagent/internal/handlers"
	"github.com/theeufj/yourvideoagent/internal/services"
)

func main() {
	// Database connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost/yourvideoagent?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	queries := db.New(pool)

	// Encryption key for sensitive data (must be 32 bytes for AES-256)
	encryptionKey := os.Getenv("ENCRYPTION_KEY")
	if encryptionKey == "" {
		encryptionKey = "your-32-byte-encryption-key-here!" // ⚠️ Change this in production!
	}

	// Initialize services
	emailService := &services.EmailMonitoringService{} // Initialize with proper dependencies

	// Create bot configuration handler
	botHandler, err := handlers.NewBotConfigurationHandler(queries, emailService, encryptionKey)
	if err != nil {
		log.Fatal("Failed to create bot configuration handler:", err)
	}

	// Setup router
	router := mux.NewRouter()

	// Add authentication middleware here
	// router.Use(authMiddleware)

	// Register bot configuration routes
	botHandler.RegisterRoutes(router.PathPrefix("/api/v1").Subrouter())

	// Start server
	log.Println("Starting server on :8080...")
	log.Fatal(http.ListenAndServe(":8080", router))
}

// Example authentication middleware (implement according to your auth system)
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract organization_id from JWT token, API key, or session
		// and set it in the request context

		// Example:
		// orgID := extractOrgIDFromAuth(r)
		// ctx := context.WithValue(r.Context(), "organization_id", orgID)
		// r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
