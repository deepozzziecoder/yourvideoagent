package middleware

import (
	"context"
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type contextKey string

const (
	OrganizationKey contextKey = "organization"
	UserKey         contextKey = "user"
)

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)
		log.Printf("%s %s %d %v", r.Method, r.URL.Path, wrapped.statusCode, duration)
	})
}

// CORSMiddleware handles Cross-Origin Resource Sharing
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organization-Domain")
		w.Header().Set("Access-Control-Expose-Headers", "X-Organization-Name, X-Organization-Brand")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RecoveryMiddleware recovers from panics
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("🚨 PANIC in %s %s: %v\n%s", r.Method, r.URL.Path, err, debug.Stack())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}()
		log.Printf("🔄 Recovery middleware: Processing %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("✅ Recovery middleware: Completed %s %s", r.Method, r.URL.Path)
	})
}

// OrganizationMiddleware detects organization from domain/subdomain
func OrganizationMiddleware(queries *db.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract domain from Host header
			host := r.Host
			if strings.Contains(host, ":") {
				host = strings.Split(host, ":")[0]
			}

			// Skip organization detection for localhost and main domain
			if host == "localhost" || host == "yourvideoagent.com" {
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.Background()

			// Try to find organization by domain
			org, err := queries.GetOrganizationByDomain(ctx, host)
			if err != nil {
				// Try by subdomain
				parts := strings.Split(host, ".")
				if len(parts) > 0 {
					subdomain := parts[0]
					org, err = queries.GetOrganizationBySlug(ctx, subdomain)
				}
			}

			if err == nil {
				// Add organization to context
				ctx = context.WithValue(r.Context(), OrganizationKey, org)

				// Add organization info to response headers
				w.Header().Set("X-Organization-Name", org.Name)
				if org.BrandName.Valid {
					w.Header().Set("X-Organization-Brand", org.BrandName.String)
				}

				r = r.WithContext(ctx)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AuthenticationMiddleware validates JWT tokens and API keys
func AuthenticationMiddleware(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			var userClaims *services.UserClaims
			var err error

			if strings.HasPrefix(authHeader, "Bearer ") {
				// JWT token authentication
				token := strings.TrimPrefix(authHeader, "Bearer ")
				userClaims, err = authService.ValidateToken(token)
				if err != nil {
					http.Error(w, "Invalid token", http.StatusUnauthorized)
					return
				}
			} else if strings.HasPrefix(authHeader, "ApiKey ") {
				// API key authentication
				apiKey := strings.TrimPrefix(authHeader, "ApiKey ")
				userClaims, err = authService.ValidateAPIKey(r.Context(), apiKey)
				if err != nil {
					http.Error(w, "Invalid API key", http.StatusUnauthorized)
					return
				}
			} else {
				http.Error(w, "Invalid authorization format. Use 'Bearer <token>' or 'ApiKey <key>'", http.StatusUnauthorized)
				return
			}

			// Add user info to context
			ctx := context.WithValue(r.Context(), UserKey, userClaims)
			if userClaims != nil {
				ctx = context.WithValue(ctx, "user_id", userClaims.UserID)
			}
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}

// GetOrganizationFromContext retrieves organization from context
func GetOrganizationFromContext(ctx context.Context) (*db.Organization, bool) {
	org, ok := ctx.Value(OrganizationKey).(db.Organization)
	if !ok {
		return nil, false
	}
	return &org, true
}

// GetUserFromContext retrieves user claims from context
func GetUserFromContext(ctx context.Context) (*services.UserClaims, bool) {
	user, ok := ctx.Value(UserKey).(*services.UserClaims)
	if !ok {
		return nil, false
	}
	return user, true
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
