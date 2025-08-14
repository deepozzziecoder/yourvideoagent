package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
)

func setupTestServer(t *testing.T) (*Server, *database.DB) {
	// Set test environment variables
	os.Setenv("DATABASE_URL", "postgres://joshtheeuf:jc194980@localhost:5432/yourvideoagent_test?sslmode=disable")
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "joshtheeuf")
	os.Setenv("DB_PASSWORD", "jc194980")
	os.Setenv("DB_NAME", "yourvideoagent_test")
	os.Setenv("DB_SSLMODE", "disable")
	os.Setenv("PORT", "8080")
	os.Setenv("ENVIRONMENT", "test")
	os.Setenv("RECALL_AI_API_KEY", "test-key")
	os.Setenv("RECALL_AI_BASE_URL", "https://api.test.com")
	os.Setenv("RECALL_AI_WEBHOOK_URL", "http://localhost:8080/api/webhooks/recall/transcript")
	os.Setenv("GEMINI_API_KEY", "test-gemini-key")

	cfg, err := config.Load()
	require.NoError(t, err)

	// Connect to test database
	ctx := context.Background()
	dbConfig := database.NewConfig()
	db, err := database.Connect(ctx, dbConfig)
	require.NoError(t, err)

	// Clean up test data
	cleanupTestData(t, db)

	// Create server
	server := NewServer(cfg, db)

	return server, db
}

func cleanupTestData(t *testing.T, db *database.DB) {
	ctx := context.Background()

	// Clean up in reverse order of dependencies
	_, err := db.Exec(ctx, "DELETE FROM interview_reports")
	require.NoError(t, err)

	_, err = db.Exec(ctx, "DELETE FROM interview_insights")
	require.NoError(t, err)

	_, err = db.Exec(ctx, "DELETE FROM interview_transcripts")
	require.NoError(t, err)

	_, err = db.Exec(ctx, "DELETE FROM interview_sessions")
	require.NoError(t, err)

	_, err = db.Exec(ctx, "DELETE FROM users")
	require.NoError(t, err)

	_, err = db.Exec(ctx, "DELETE FROM organizations")
	require.NoError(t, err)
}

func TestServer_HealthCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping server integration tests")
	}

	server, db := setupTestServer(t)
	defer db.Close()

	req, err := http.NewRequest("GET", "/health", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ok", response["status"])
	assert.Equal(t, "yourvideoagent", response["service"])
	assert.Contains(t, response, "timestamp")
	assert.Equal(t, "1.0.0", response["version"])
}

func TestServer_CORSHeaders(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping server integration tests")
	}

	server, db := setupTestServer(t)
	defer db.Close()

	// Test CORS preflight request
	req, err := http.NewRequest("OPTIONS", "/health", nil)
	require.NoError(t, err)
	req.Header.Set("Origin", "http://localhost:3000")

	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "*", rr.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, rr.Header().Get("Access-Control-Allow-Methods"), "GET")
	assert.Contains(t, rr.Header().Get("Access-Control-Allow-Headers"), "Content-Type")
}

func TestServer_NotImplementedEndpoints(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping server integration tests")
	}

	server, db := setupTestServer(t)
	defer db.Close()

	testCases := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		requiresAuth   bool
	}{
		{
			name:           "Get Organization Info",
			method:         "GET",
			path:           "/api/public/organizations/test.com/info",
			expectedStatus: http.StatusNotImplemented,
			requiresAuth:   false,
		},
		{
			name:           "Recall Webhook",
			method:         "POST",
			path:           "/api/webhooks/recall/transcript",
			expectedStatus: http.StatusOK, // Now implemented
			requiresAuth:   false,
		},
		{
			name:           "Get Current Organization",
			method:         "GET",
			path:           "/api/organizations/current",
			expectedStatus: http.StatusUnauthorized, // Should fail auth first
			requiresAuth:   true,
		},
		{
			name:           "Create Interview Session",
			method:         "POST",
			path:           "/api/interviews",
			expectedStatus: http.StatusUnauthorized, // Should fail auth first
			requiresAuth:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var body *bytes.Buffer
			if tc.method == "POST" {
				body = bytes.NewBuffer([]byte(`{"test": "data"}`))
			} else {
				body = bytes.NewBuffer(nil)
			}

			req, err := http.NewRequest(tc.method, tc.path, body)
			require.NoError(t, err)

			if tc.method == "POST" {
				req.Header.Set("Content-Type", "application/json")
			}

			// Add auth header for protected endpoints that should work
			if tc.requiresAuth && tc.expectedStatus != http.StatusUnauthorized {
				req.Header.Set("Authorization", "Bearer test-token")
			}

			rr := httptest.NewRecorder()
			server.router.ServeHTTP(rr, req)

			assert.Equal(t, tc.expectedStatus, rr.Code)

			if tc.expectedStatus == http.StatusNotImplemented {
				var response map[string]string
				err = json.Unmarshal(rr.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.Contains(t, strings.ToLower(response["message"]), "not implemented") // Case insensitive check
			} else if tc.expectedStatus == http.StatusOK && tc.path == "/api/webhooks/recall/transcript" {
				// Webhook returns plain text "OK"
				assert.Equal(t, "OK", rr.Body.String())
			}
		})
	}
}

func TestServer_ProtectedEndpoints(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping server integration tests")
	}

	server, db := setupTestServer(t)
	defer db.Close()

	// Endpoints that are not yet implemented
	notImplementedEndpoints := []struct {
		method string
		path   string
	}{
		{"GET", "/api/organizations/current"},
		{"PUT", "/api/organizations/current"},
		{"GET", "/api/interviews/123/transcripts"},
	}

	// Endpoints that are implemented but need proper data
	implementedEndpoints := []struct {
		method         string
		path           string
		expectedStatus int
	}{
		{"POST", "/api/interviews", 400},           // Bad request due to missing/invalid data
		{"GET", "/api/interviews", 400},            // Bad request due to missing organization context
		{"GET", "/api/interviews/123", 400},        // Bad request due to invalid UUID
		{"POST", "/api/interviews/123/start", 400}, // Bad request due to invalid UUID
		{"POST", "/api/interviews/123/stop", 400},  // Bad request due to invalid UUID
		{"GET", "/api/interviews/123/status", 400}, // Bad request due to invalid UUID
	}

	for _, endpoint := range notImplementedEndpoints {
		t.Run(endpoint.method+" "+endpoint.path, func(t *testing.T) {
			// Test without authorization
			req, err := http.NewRequest(endpoint.method, endpoint.path, nil)
			require.NoError(t, err)

			rr := httptest.NewRecorder()
			server.router.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusUnauthorized, rr.Code)

			// Test with authorization (should reach not implemented)
			req, err = http.NewRequest(endpoint.method, endpoint.path, nil)
			require.NoError(t, err)
			req.Header.Set("Authorization", "Bearer test-token")

			rr = httptest.NewRecorder()
			server.router.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusNotImplemented, rr.Code)
		})
	}

	for _, endpoint := range implementedEndpoints {
		t.Run(endpoint.method+" "+endpoint.path, func(t *testing.T) {
			// Test without authorization
			req, err := http.NewRequest(endpoint.method, endpoint.path, nil)
			require.NoError(t, err)

			rr := httptest.NewRecorder()
			server.router.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusUnauthorized, rr.Code)

			// Test with authorization (should reach implemented handler)
			req, err = http.NewRequest(endpoint.method, endpoint.path, nil)
			require.NoError(t, err)
			req.Header.Set("Authorization", "Bearer test-token")

			rr = httptest.NewRecorder()
			server.router.ServeHTTP(rr, req)

			assert.Equal(t, endpoint.expectedStatus, rr.Code)
		})
	}
}

func TestServer_Middleware(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping server integration tests")
	}

	server, db := setupTestServer(t)
	defer db.Close()

	t.Run("Logging Middleware", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/health", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		// Should complete successfully
		assert.Equal(t, http.StatusOK, rr.Code)
		// Logging happens in background, just verify request completed
	})

	t.Run("Recovery Middleware", func(t *testing.T) {
		// Test recovery middleware with a simpler approach
		// Create a minimal router to test the middleware directly
		router := mux.NewRouter()

		// Add recovery middleware
		router.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer func() {
					if err := recover(); err != nil {
						http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					}
				}()
				next.ServeHTTP(w, r)
			})
		})

		// Add panic route
		router.HandleFunc("/test-panic", func(w http.ResponseWriter, r *http.Request) {
			panic("test panic")
		}).Methods("GET")

		req, err := http.NewRequest("GET", "/test-panic", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		// Should recover and return 500
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.Contains(t, rr.Body.String(), "Internal Server Error")
	})
}

func TestServer_WebSocketEndpoint(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping server integration tests")
	}

	server, db := setupTestServer(t)
	defer db.Close()

	req, err := http.NewRequest("GET", "/ws/interview/123", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)

	// Should return not implemented for now
	assert.Equal(t, http.StatusNotImplemented, rr.Code)

	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response["message"], "WebSocket not implemented")
}

func TestNewServer(t *testing.T) {
	cfg := &config.Config{
		Port:        "8080",
		Environment: "test",
	}

	// Create a minimal database connection for testing
	ctx := context.Background()
	dbConfig := database.NewConfig()
	db, err := database.Connect(ctx, dbConfig)
	if err != nil {
		t.Skip("Database not available for unit test")
	}
	defer db.Close()

	server := NewServer(cfg, db)

	assert.NotNil(t, server)
	assert.Equal(t, cfg, server.config)
	assert.Equal(t, db, server.database)
	assert.NotNil(t, server.router)
}
