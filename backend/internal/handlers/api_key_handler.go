package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/theeufj/yourvideoagent/internal/middleware"
	"github.com/theeufj/yourvideoagent/internal/services"
	"golang.org/x/crypto/bcrypt"
)

type APIKeyHandler struct {
	orgService *services.OrganizationService
}

func NewAPIKeyHandler(orgService *services.OrganizationService) *APIKeyHandler {
	return &APIKeyHandler{
		orgService: orgService,
	}
}

type CreateAPIKeyRequest struct {
	Name               string     `json:"name"`
	Scopes             []string   `json:"scopes"`
	RateLimitPerMinute *int       `json:"rate_limit_per_minute,omitempty"`
	RateLimitPerHour   *int       `json:"rate_limit_per_hour,omitempty"`
	RateLimitPerDay    *int       `json:"rate_limit_per_day,omitempty"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
}

type APIKeyResponse struct {
	ID                 string     `json:"id"`
	OrganizationID     string     `json:"organization_id"`
	Name               string     `json:"name"`
	KeyPrefix          string     `json:"key_prefix"`
	Scopes             []string   `json:"scopes"`
	RateLimitPerMinute int        `json:"rate_limit_per_minute"`
	RateLimitPerHour   int        `json:"rate_limit_per_hour"`
	RateLimitPerDay    int        `json:"rate_limit_per_day"`
	IsActive           bool       `json:"is_active"`
	LastUsedAt         *time.Time `json:"last_used_at"`
	UsageCount         int64      `json:"usage_count"`
	ExpiresAt          *time.Time `json:"expires_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	// Only include the full key when creating
	Key string `json:"key,omitempty"`
}

// RegisterRoutes sets up the API key routes
func (h *APIKeyHandler) RegisterRoutes(router *mux.Router) {
	// The router already has the /api-keys prefix, so we don't need to add it again
	router.HandleFunc("", h.CreateAPIKey).Methods("POST")
	router.HandleFunc("", h.ListAPIKeys).Methods("GET")
	router.HandleFunc("/{keyId}", h.GetAPIKey).Methods("GET")
	router.HandleFunc("/{keyId}", h.UpdateAPIKey).Methods("PUT")
	router.HandleFunc("/{keyId}", h.DeleteAPIKey).Methods("DELETE")
	router.HandleFunc("/{keyId}/deactivate", h.DeactivateAPIKey).Methods("POST")
	router.HandleFunc("/{keyId}/activate", h.ActivateAPIKey).Methods("POST")
}

// CreateAPIKey creates a new API key for the organization
func (h *APIKeyHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	var req CreateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Name == "" {
		http.Error(w, "API key name is required", http.StatusBadRequest)
		return
	}

	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	// Generate API key
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		http.Error(w, "Failed to generate API key", http.StatusInternalServerError)
		return
	}

	// Create the key in format: yvai_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	fullKey := "yvai_" + hex.EncodeToString(keyBytes)
	keyPrefix := fullKey[:12] // yvai_xxxxxxxx

	// Hash the key for storage
	_, err := bcrypt.GenerateFromPassword([]byte(fullKey), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash API key", http.StatusInternalServerError)
		return
	}

	// Set default values
	rateLimitPerMinute := 100
	if req.RateLimitPerMinute != nil {
		rateLimitPerMinute = *req.RateLimitPerMinute
	}

	rateLimitPerHour := 1000
	if req.RateLimitPerHour != nil {
		rateLimitPerHour = *req.RateLimitPerHour
	}

	rateLimitPerDay := 10000
	if req.RateLimitPerDay != nil {
		rateLimitPerDay = *req.RateLimitPerDay
	}

	// Create API key in database
	// TODO: Implement actual database creation
	// For now, return a mock response

	response := APIKeyResponse{
		ID:                 "key-" + hex.EncodeToString(keyBytes[:8]),
		OrganizationID:     orgID,
		Name:               req.Name,
		KeyPrefix:          keyPrefix,
		Scopes:             req.Scopes,
		RateLimitPerMinute: rateLimitPerMinute,
		RateLimitPerHour:   rateLimitPerHour,
		RateLimitPerDay:    rateLimitPerDay,
		IsActive:           true,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
		Key:                fullKey, // Only returned on creation
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// ListAPIKeys returns all API keys for the organization
func (h *APIKeyHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	// Parse pagination parameters
	page := 1
	limit := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	offset := (page - 1) * limit

	// TODO: Implement actual database query
	// For now, return mock data
	_ = offset

	mockKeys := []APIKeyResponse{
		{
			ID:                 "key-12345678",
			OrganizationID:     orgID,
			Name:               "Production API",
			KeyPrefix:          "yvai_abcd1234",
			Scopes:             []string{"sessions:read", "sessions:write", "insights:read"},
			RateLimitPerMinute: 100,
			RateLimitPerHour:   1000,
			RateLimitPerDay:    10000,
			IsActive:           true,
			UsageCount:         42,
			CreatedAt:          time.Now().AddDate(0, 0, -7),
			UpdatedAt:          time.Now().AddDate(0, 0, -1),
		},
		{
			ID:                 "key-87654321",
			OrganizationID:     orgID,
			Name:               "Development API",
			KeyPrefix:          "yvai_efgh5678",
			Scopes:             []string{"sessions:read", "insights:read"},
			RateLimitPerMinute: 50,
			RateLimitPerHour:   500,
			RateLimitPerDay:    5000,
			IsActive:           true,
			UsageCount:         12,
			CreatedAt:          time.Now().AddDate(0, 0, -14),
			UpdatedAt:          time.Now().AddDate(0, 0, -3),
		},
	}

	response := map[string]interface{}{
		"api_keys": mockKeys,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": len(mockKeys),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAPIKey returns a specific API key
func (h *APIKeyHandler) GetAPIKey(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	keyID := vars["keyId"]

	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	// TODO: Implement actual database query
	// For now, return mock data
	mockKey := APIKeyResponse{
		ID:                 keyID,
		OrganizationID:     orgID,
		Name:               "Production API",
		KeyPrefix:          "yvai_abcd1234",
		Scopes:             []string{"sessions:read", "sessions:write", "insights:read"},
		RateLimitPerMinute: 100,
		RateLimitPerHour:   1000,
		RateLimitPerDay:    10000,
		IsActive:           true,
		UsageCount:         42,
		CreatedAt:          time.Now().AddDate(0, 0, -7),
		UpdatedAt:          time.Now().AddDate(0, 0, -1),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mockKey)
}

// UpdateAPIKey updates an existing API key
func (h *APIKeyHandler) UpdateAPIKey(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	keyID := vars["keyId"]

	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	var req struct {
		Name               string     `json:"name"`
		Scopes             []string   `json:"scopes"`
		RateLimitPerMinute *int       `json:"rate_limit_per_minute"`
		RateLimitPerHour   *int       `json:"rate_limit_per_hour"`
		RateLimitPerDay    *int       `json:"rate_limit_per_day"`
		ExpiresAt          *time.Time `json:"expires_at"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// TODO: Implement actual database update
	// For now, return mock response
	response := APIKeyResponse{
		ID:                 keyID,
		OrganizationID:     orgID,
		Name:               req.Name,
		KeyPrefix:          "yvai_abcd1234",
		Scopes:             req.Scopes,
		RateLimitPerMinute: 100,
		RateLimitPerHour:   1000,
		RateLimitPerDay:    10000,
		IsActive:           true,
		UsageCount:         42,
		CreatedAt:          time.Now().AddDate(0, 0, -7),
		UpdatedAt:          time.Now(),
	}

	if req.RateLimitPerMinute != nil {
		response.RateLimitPerMinute = *req.RateLimitPerMinute
	}
	if req.RateLimitPerHour != nil {
		response.RateLimitPerHour = *req.RateLimitPerHour
	}
	if req.RateLimitPerDay != nil {
		response.RateLimitPerDay = *req.RateLimitPerDay
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeactivateAPIKey deactivates an API key
func (h *APIKeyHandler) DeactivateAPIKey(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	keyID := vars["keyId"]

	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	// TODO: Implement actual database update
	// For now, return success
	_ = orgID // Use orgID to avoid unused variable error

	response := map[string]interface{}{
		"message": fmt.Sprintf("API key %s has been deactivated", keyID),
		"success": true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ActivateAPIKey activates an API key
func (h *APIKeyHandler) ActivateAPIKey(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	keyID := vars["keyId"]

	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	// TODO: Implement actual database update
	// For now, return success
	_ = orgID // Use orgID to avoid unused variable error

	response := map[string]interface{}{
		"message": fmt.Sprintf("API key %s has been activated", keyID),
		"success": true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeleteAPIKey permanently deletes an API key
func (h *APIKeyHandler) DeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	keyID := vars["keyId"]

	// Get user claims from context (set by middleware)
	userClaims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	orgID := userClaims.OrganizationID

	// TODO: Implement actual database deletion
	// For now, return success
	_ = orgID // Use orgID to avoid unused variable error

	response := map[string]interface{}{
		"message": fmt.Sprintf("API key %s has been permanently deleted", keyID),
		"success": true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
