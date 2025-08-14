package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type BotConfigurationHandler struct {
	// In a real implementation, this would have database and service dependencies
	// db              *sqlc.Queries
	// emailService    *services.EmailMonitoringService
	// encryptionKey   string
}

type BotConfigRequest struct {
	BotEmail                  string   `json:"bot_email" validate:"required,email"`
	BotName                   string   `json:"bot_name" validate:"required,min=1,max=255"`
	BotDisplayName            string   `json:"bot_display_name,omitempty"`
	BotSignature              string   `json:"bot_signature,omitempty"`
	EmailProvider             string   `json:"email_provider" validate:"required,oneof=gmail outlook imap exchange"`
	EmailUsername             string   `json:"email_username" validate:"required"`
	EmailPassword             string   `json:"email_password" validate:"required"`
	IMAPHost                  string   `json:"imap_host,omitempty"`
	IMAPPort                  int      `json:"imap_port,omitempty"`
	IMAPUseSSL                bool     `json:"imap_use_ssl"`
	SMTPHost                  string   `json:"smtp_host,omitempty"`
	SMTPPort                  int      `json:"smtp_port,omitempty"`
	SMTPUseSSL                bool     `json:"smtp_use_ssl"`
	AutoJoinMeetings          bool     `json:"auto_join_meetings"`
	EmailCheckIntervalMinutes int      `json:"email_check_interval_minutes,omitempty"`
	MeetingURLPatterns        []string `json:"meeting_url_patterns,omitempty"`
	SubjectKeywords           []string `json:"subject_keywords,omitempty"`
}

type BotConfigResponse struct {
	ID                        string   `json:"id"`
	BotEmail                  string   `json:"bot_email"`
	BotName                   string   `json:"bot_name"`
	BotDisplayName            string   `json:"bot_display_name"`
	EmailProvider             string   `json:"email_provider"`
	EmailUsername             string   `json:"email_username"`
	IMAPHost                  string   `json:"imap_host"`
	IMAPPort                  int      `json:"imap_port"`
	IMAPUseSSL                bool     `json:"imap_use_ssl"`
	AutoJoinMeetings          bool     `json:"auto_join_meetings"`
	EmailCheckIntervalMinutes int      `json:"email_check_interval_minutes"`
	MeetingURLPatterns        []string `json:"meeting_url_patterns"`
	SubjectKeywords           []string `json:"subject_keywords"`
	IsActive                  bool     `json:"is_active"`
	Status                    string   `json:"status"`
	ConnectionTestPassed      bool     `json:"connection_test_passed"`
	LastEmailCheckAt          *string  `json:"last_email_check_at"`
	CreatedAt                 string   `json:"created_at"`
	UpdatedAt                 string   `json:"updated_at"`
}

type EmailStatsResponse struct {
	EmailsProcessed  int     `json:"emails_processed"`
	MeetingsDetected int     `json:"meetings_detected"`
	SessionsCreated  int     `json:"sessions_created"`
	LastCheck        *string `json:"last_check"`
	HealthStatus     string  `json:"health_status"`
	ErrorCount       int     `json:"error_count"`
}

func NewBotConfigurationHandler() *BotConfigurationHandler {
	return &BotConfigurationHandler{}
}

// CreateBotConfiguration creates a new bot configuration for the organization
func (h *BotConfigurationHandler) CreateBotConfiguration(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	var req BotConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if err := h.validateBotConfigRequest(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Check if organization already has a bot configuration
	existing, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to check existing configuration", http.StatusInternalServerError)
		return
	}
	if existing != nil {
		http.Error(w, "Organization already has a bot configuration", http.StatusConflict)
		return
	}

	// Check if bot email is already in use
	if h.isBotEmailInUse(req.BotEmail) {
		http.Error(w, "Bot email address is already in use", http.StatusConflict)
		return
	}

	// Create bot configuration
	config, err := h.createBotConfig(orgID, req)
	if err != nil {
		log.Printf("Failed to create bot configuration: %v", err)
		http.Error(w, "Failed to create bot configuration", http.StatusInternalServerError)
		return
	}

	// Test email connection
	connectionOK := h.testEmailConnection(config.ID)

	// Update connection status
	h.updateConnectionStatus(config.ID, connectionOK)

	response := h.toBotConfigResponse(*config)
	response.ConnectionTestPassed = connectionOK

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// GetBotConfiguration returns the bot configuration for the organization
func (h *BotConfigurationHandler) GetBotConfiguration(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}

	if config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	response := h.toBotConfigResponse(*config)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdateBotConfiguration updates the bot configuration
func (h *BotConfigurationHandler) UpdateBotConfiguration(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	var req BotConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if err := h.validateBotConfigRequest(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get existing configuration
	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	// Check if new bot email conflicts with other bots
	if req.BotEmail != config.BotEmail && h.isBotEmailInUse(req.BotEmail) {
		http.Error(w, "Bot email address is already in use", http.StatusConflict)
		return
	}

	// Update configuration
	updatedConfig, err := h.updateBotConfig(config.ID, req)
	if err != nil {
		log.Printf("Failed to update bot configuration: %v", err)
		http.Error(w, "Failed to update bot configuration", http.StatusInternalServerError)
		return
	}

	// Test email connection if email settings changed
	connectionOK := true
	if h.emailSettingsChanged(*config, req) {
		connectionOK = h.testEmailConnection(config.ID)
		h.updateConnectionStatus(config.ID, connectionOK)
	}

	response := h.toBotConfigResponse(*updatedConfig)
	response.ConnectionTestPassed = connectionOK

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeleteBotConfiguration deletes the bot configuration
func (h *BotConfigurationHandler) DeleteBotConfiguration(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	// Delete configuration
	if err := h.deleteBotConfig(config.ID); err != nil {
		log.Printf("Failed to delete bot configuration: %v", err)
		http.Error(w, "Failed to delete bot configuration", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// TestBotConnection tests the email connection for the bot
func (h *BotConfigurationHandler) TestBotConnection(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	// Test connection
	connectionOK := h.testEmailConnection(config.ID)

	// Update status
	h.updateConnectionStatus(config.ID, connectionOK)

	response := map[string]interface{}{
		"connection_successful": connectionOK,
		"tested_at":             "2024-12-23T10:00:00Z", // Current timestamp
	}

	if !connectionOK {
		response["error"] = "Failed to connect to email server"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetEmailStats returns email processing statistics for the bot
func (h *BotConfigurationHandler) GetEmailStats(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	// Get days parameter (default 7 days)
	daysStr := r.URL.Query().Get("days")
	days := 7
	if daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 && d <= 90 {
			days = d
		}
	}

	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	// Get statistics
	stats, err := h.getEmailStats(config.ID, days)
	if err != nil {
		log.Printf("Failed to get email stats: %v", err)
		http.Error(w, "Failed to fetch email statistics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// GetEmailLogs returns recent email processing logs
func (h *BotConfigurationHandler) GetEmailLogs(w http.ResponseWriter, r *http.Request) {
	orgID := r.Context().Value("organization_id").(uuid.UUID)

	// Get pagination parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 50 // default
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	// Get email logs
	logs, total, err := h.getEmailLogs(config.ID, limit, offset)
	if err != nil {
		log.Printf("Failed to get email logs: %v", err)
		http.Error(w, "Failed to fetch email logs", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"logs":   logs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Private helper methods (placeholder implementations)

type BotConfig struct {
	ID                        uuid.UUID
	OrganizationID            uuid.UUID
	BotEmail                  string
	BotName                   string
	BotDisplayName            string
	EmailProvider             string
	EmailUsername             string
	EmailPasswordEncrypted    string
	IMAPHost                  string
	IMAPPort                  int
	IMAPUseSSL                bool
	AutoJoinMeetings          bool
	EmailCheckIntervalMinutes int
	MeetingURLPatterns        []string
	SubjectKeywords           []string
	IsActive                  bool
	Status                    string
	ConnectionTestPassed      bool
	LastEmailCheckAt          *string
	CreatedAt                 string
	UpdatedAt                 string
}

func (h *BotConfigurationHandler) validateBotConfigRequest(req BotConfigRequest) error {
	// Implement validation logic
	// - Required fields
	// - Email format
	// - Provider-specific settings
	return nil
}

func (h *BotConfigurationHandler) getBotConfigByOrgID(orgID uuid.UUID) (*BotConfig, error) {
	// Query: SELECT * FROM bot_configurations WHERE organization_id = $1
	return nil, nil
}

func (h *BotConfigurationHandler) isBotEmailInUse(email string) bool {
	// Query: SELECT COUNT(*) FROM bot_configurations WHERE bot_email = $1
	return false
}

func (h *BotConfigurationHandler) createBotConfig(orgID uuid.UUID, req BotConfigRequest) (*BotConfig, error) {
	// INSERT INTO bot_configurations with encrypted password
	config := &BotConfig{
		ID:             uuid.New(),
		OrganizationID: orgID,
		BotEmail:       req.BotEmail,
		BotName:        req.BotName,
		// ... other fields
		CreatedAt: "2024-12-23T10:00:00Z",
		UpdatedAt: "2024-12-23T10:00:00Z",
	}
	return config, nil
}

func (h *BotConfigurationHandler) updateBotConfig(configID uuid.UUID, req BotConfigRequest) (*BotConfig, error) {
	// UPDATE bot_configurations SET ... WHERE id = $1
	return nil, nil
}

func (h *BotConfigurationHandler) deleteBotConfig(configID uuid.UUID) error {
	// DELETE FROM bot_configurations WHERE id = $1
	return nil
}

func (h *BotConfigurationHandler) testEmailConnection(configID uuid.UUID) bool {
	// Test actual email connection using EmailMonitoringService
	return true
}

func (h *BotConfigurationHandler) updateConnectionStatus(configID uuid.UUID, success bool) {
	// UPDATE bot_configurations SET connection_test_passed = $1, last_error = $2 WHERE id = $3
}

func (h *BotConfigurationHandler) emailSettingsChanged(existing BotConfig, req BotConfigRequest) bool {
	return existing.EmailUsername != req.EmailUsername ||
		existing.IMAPHost != req.IMAPHost ||
		existing.IMAPPort != req.IMAPPort
}

func (h *BotConfigurationHandler) getEmailStats(configID uuid.UUID, days int) (*EmailStatsResponse, error) {
	// Query email_monitoring_logs for statistics
	stats := &EmailStatsResponse{
		EmailsProcessed:  42,
		MeetingsDetected: 15,
		SessionsCreated:  12,
		LastCheck:        stringPtr("2024-12-23T09:45:00Z"),
		HealthStatus:     "healthy",
		ErrorCount:       0,
	}
	return stats, nil
}

func (h *BotConfigurationHandler) getEmailLogs(configID uuid.UUID, limit, offset int) ([]map[string]interface{}, int, error) {
	// Query email_monitoring_logs with pagination
	logs := []map[string]interface{}{
		{
			"id":               "log-123",
			"message_id":       "msg-456",
			"subject":          "Weekly Team Sync",
			"sender_email":     "manager@company.com",
			"meeting_detected": true,
			"session_created":  true,
			"created_at":       "2024-12-23T09:30:00Z",
		},
	}
	return logs, 1, nil
}

func (h *BotConfigurationHandler) toBotConfigResponse(config BotConfig) BotConfigResponse {
	return BotConfigResponse{
		ID:                        config.ID.String(),
		BotEmail:                  config.BotEmail,
		BotName:                   config.BotName,
		BotDisplayName:            config.BotDisplayName,
		EmailProvider:             config.EmailProvider,
		EmailUsername:             config.EmailUsername,
		IMAPHost:                  config.IMAPHost,
		IMAPPort:                  config.IMAPPort,
		IMAPUseSSL:                config.IMAPUseSSL,
		AutoJoinMeetings:          config.AutoJoinMeetings,
		EmailCheckIntervalMinutes: config.EmailCheckIntervalMinutes,
		MeetingURLPatterns:        config.MeetingURLPatterns,
		SubjectKeywords:           config.SubjectKeywords,
		IsActive:                  config.IsActive,
		Status:                    config.Status,
		ConnectionTestPassed:      config.ConnectionTestPassed,
		LastEmailCheckAt:          config.LastEmailCheckAt,
		CreatedAt:                 config.CreatedAt,
		UpdatedAt:                 config.UpdatedAt,
	}
}

func stringPtr(s string) *string {
	return &s
}
