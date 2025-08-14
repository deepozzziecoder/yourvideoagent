package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggingMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test response"))
	})

	middleware := LoggingMiddleware(handler)

	req, err := http.NewRequest("GET", "/test", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "test response", rr.Body.String())
}

func TestCORSMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test response"))
	})

	middleware := CORSMiddleware(handler)

	t.Run("Normal Request", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/test", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "*", rr.Header().Get("Access-Control-Allow-Origin"))
		assert.Contains(t, rr.Header().Get("Access-Control-Allow-Methods"), "GET")
		assert.Contains(t, rr.Header().Get("Access-Control-Allow-Headers"), "Content-Type")
	})

	t.Run("OPTIONS Request", func(t *testing.T) {
		req, err := http.NewRequest("OPTIONS", "/test", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "*", rr.Header().Get("Access-Control-Allow-Origin"))
		// OPTIONS request should not call the handler, so no body
		assert.Empty(t, rr.Body.String())
	})
}

func TestRecoveryMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	middleware := RecoveryMiddleware(handler)

	req, err := http.NewRequest("GET", "/test", nil)
	require.NoError(t, err)

	rr := httptest.NewRecorder()
	middleware.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), "Internal Server Error")
}

func TestAuthenticationMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("authenticated"))
	})

	middleware := AuthenticationMiddleware(handler)

	t.Run("No Authorization Header", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/test", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		assert.Contains(t, rr.Body.String(), "Authorization header required")
	})

	t.Run("Invalid Authorization Format", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/test", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Invalid token")

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		assert.Contains(t, rr.Body.String(), "Invalid authorization format")
	})

	t.Run("Valid Bearer Token", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/test", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer test-token")

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "authenticated", rr.Body.String())
	})
}

func TestContextHelpers(t *testing.T) {
	t.Run("GetOrganizationFromContext - Not Found", func(t *testing.T) {
		ctx := context.Background()
		org, ok := GetOrganizationFromContext(ctx)
		assert.False(t, ok)
		assert.Nil(t, org)
	})

	t.Run("GetUserFromContext - Not Found", func(t *testing.T) {
		ctx := context.Background()
		user, ok := GetUserFromContext(ctx)
		assert.False(t, ok)
		assert.Nil(t, user)
	})
}

func TestResponseWriter(t *testing.T) {
	rr := httptest.NewRecorder()
	wrapped := &responseWriter{ResponseWriter: rr, statusCode: http.StatusOK}

	// Test default status code
	assert.Equal(t, http.StatusOK, wrapped.statusCode)

	// Test writing header
	wrapped.WriteHeader(http.StatusNotFound)
	assert.Equal(t, http.StatusNotFound, wrapped.statusCode)
	assert.Equal(t, http.StatusNotFound, rr.Code)

	// Test writing content
	wrapped.Write([]byte("test content"))
	assert.Equal(t, "test content", rr.Body.String())
}
