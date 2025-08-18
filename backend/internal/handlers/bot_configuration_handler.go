package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"github.com/theeufj/yourvideoagent/internal/middleware"
	"github.com/theeufj/yourvideoagent/internal/services"
	"github.com/theeufj/yourvideoagent/internal/utils"
)

type BotConfigurationHandler struct {
	db                *db.Queries
	emailService      *services.EmailMonitoringService
	encryptionService *utils.EncryptionService
}

func NewBotConfigurationHandler(database *db.Queries, emailService *services.EmailMonitoringService, encryptionKey string) (*BotConfigurationHandler, error) {
	encryptionService, err := utils.NewEncryptionService(encryptionKey)
	if err != nil {
		return nil, err
	}

	return &BotConfigurationHandler{
		db:                database,
		emailService:      emailService,
		encryptionService: encryptionService,
	}, nil
}

// RegisterRoutes sets up the bot configuration routes
func (h *BotConfigurationHandler) RegisterRoutes(router *mux.Router) {
	// Multi-bot support routes
	router.HandleFunc("/bot-configurations", h.GetBotConfigurations).Methods("GET")
	router.HandleFunc("/bot-configurations", h.CreateBotConfiguration).Methods("POST")
	router.HandleFunc("/bot-configurations/{id}", h.GetBotConfiguration).Methods("GET")
	router.HandleFunc("/bot-configurations/{id}", h.UpdateBotConfiguration).Methods("PUT")
	router.HandleFunc("/bot-configurations/{id}", h.DeleteBotConfiguration).Methods("DELETE")
	router.HandleFunc("/bot-configurations/{id}/status", h.UpdateBotStatus).Methods("PUT")
	router.HandleFunc("/bot-configurations/{id}/test-connection", h.TestBotConnection).Methods("POST")
	router.HandleFunc("/bot-configurations/{id}/stats", h.GetEmailStats).Methods("GET")
	router.HandleFunc("/bot-configurations/{id}/logs", h.GetEmailLogs).Methods("GET")

	// Bot templates
	router.HandleFunc("/bot-templates", h.GetBotTemplates).Methods("GET")
	router.HandleFunc("/bot-templates/{id}", h.GetBotTemplate).Methods("GET")
	router.HandleFunc("/bot-configurations/from-template", h.CreateBotFromTemplate).Methods("POST")
}

// GetBotConfigurations returns all bot configurations for the organization
func (h *BotConfigurationHandler) GetBotConfigurations(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔑 GetBotConfigurations: Headers: %v", r.Header)
	orgIDValue := r.Context().Value("organization_id")
	if orgIDValue == nil {
		log.Printf("❌ GetBotConfigurations: organization_id missing from context")
		http.Error(w, "Unauthorized: organization_id missing", http.StatusUnauthorized)
		return
	}
	orgID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ GetBotConfigurations: organization_id not a UUID: %v", orgIDValue)
		http.Error(w, "Unauthorized: organization_id invalid", http.StatusUnauthorized)
		return
	}
	log.Printf("🔑 GetBotConfigurations: organization_id: %s", orgID)

	configs, err := h.getBotConfigsByOrgID(orgID)
	if err != nil {
		log.Printf("❌ GetBotConfigurations: Failed to fetch bot configurations: %v", err)
		http.Error(w, "Failed to fetch bot configurations", http.StatusInternalServerError)
		return
	}

	responses := make([]BotConfigResponse, len(configs))
	for i, config := range configs {
		responses[i] = h.toBotConfigResponse(config)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

// UpdateBotStatus updates the status of a specific bot
func (h *BotConfigurationHandler) UpdateBotStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	botID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid bot ID", http.StatusBadRequest)
		return
	}

	orgID := r.Context().Value("organization_id").(uuid.UUID)

	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Verify bot belongs to organization
	config, err := h.getBotConfigByID(botID)
	if err != nil || config == nil {
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	if config.OrganizationID != orgID {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Update status
	if err := h.updateBotStatus(botID, req.IsActive); err != nil {
		log.Printf("Failed to update bot status: %v", err)
		http.Error(w, "Failed to update bot status", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// GetBotTemplates returns available bot templates
func (h *BotConfigurationHandler) GetBotTemplates(w http.ResponseWriter, r *http.Request) {
	// Get templates from database
	dbTemplates, err := h.db.GetBotTemplates(r.Context())
	if err != nil {
		log.Printf("❌ Failed to get bot templates: %v", err)
		http.Error(w, "Failed to load templates", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	templates := make([]BotTemplateResponse, len(dbTemplates))
	for i, dbTemplate := range dbTemplates {
		templates[i] = h.convertBotTemplateToResponse(dbTemplate)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(templates)
}

// GetBotTemplate returns a specific bot template
func (h *BotConfigurationHandler) GetBotTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID := vars["id"]

	templateUUID, err := uuid.Parse(templateID)
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	dbTemplate, err := h.db.GetBotTemplateByID(r.Context(), pgtype.UUID{Bytes: templateUUID, Valid: true})
	if err != nil {
		log.Printf("❌ Failed to get bot template %s: %v", templateID, err)
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	template := h.convertBotTemplateToResponse(dbTemplate)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(template)
}

// CreateBotFromTemplate creates a new bot from a template
func (h *BotConfigurationHandler) CreateBotFromTemplate(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(middleware.OrgIDContextKey).(uuid.UUID)
	if !ok {
		log.Printf("❌ BotConfigHandler: Failed to get organization_id from context")
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	var req CreateBotFromTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get template
	templateUUID, err := uuid.Parse(req.TemplateID)
	if err != nil {
		http.Error(w, "Invalid template ID", http.StatusBadRequest)
		return
	}

	dbTemplate, err := h.db.GetBotTemplateByID(r.Context(), pgtype.UUID{Bytes: templateUUID, Valid: true})
	if err != nil {
		log.Printf("❌ Failed to get bot template %s: %v", req.TemplateID, err)
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	template := h.convertBotTemplateToResponse(dbTemplate)

	// Check if bot email is already in use
	if h.isBotEmailInUse(req.BotEmail) {
		http.Error(w, "Bot email address is already in use", http.StatusConflict)
		return
	}

	// Create bot configuration from template
	config, err := h.createBotFromTemplate(orgID, req, template)
	if err != nil {
		log.Printf("Failed to create bot from template: %v", err)
		http.Error(w, "Failed to create bot configuration", http.StatusInternalServerError)
		return
	}

	// Test email connection
	connectionOK := h.testEmailConnection(config.ID)
	h.updateConnectionStatus(config.ID, connectionOK)

	response := h.toBotConfigResponse(*config)
	response.ConnectionTestPassed = connectionOK

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

type BotConfigRequest struct {
	BotEmail                  string                 `json:"bot_email" validate:"required,email"`
	BotName                   string                 `json:"bot_name" validate:"required,min=1,max=255"`
	BotDisplayName            string                 `json:"bot_display_name,omitempty"`
	BotPurpose                string                 `json:"bot_purpose" validate:"required,oneof=interview sales support training team_meeting general"`
	BotDescription            string                 `json:"bot_description,omitempty"`
	BotInstructions           string                 `json:"bot_instructions,omitempty"`
	BotPersona                map[string]interface{} `json:"bot_persona,omitempty"`
	BotSignature              string                 `json:"bot_signature,omitempty"`
	BotAlias                  string                 `json:"bot_alias,omitempty"`
	SharedEmailAddress        string                 `json:"shared_email_address,omitempty"`
	UseSharedEmail            bool                   `json:"use_shared_email"`
	EmailProvider             string                 `json:"email_provider" validate:"required,oneof=gmail outlook imap exchange"`
	EmailUsername             string                 `json:"email_username" validate:"required"`
	EmailPassword             string                 `json:"email_password" validate:"required"`
	IMAPHost                  string                 `json:"imap_host,omitempty"`
	IMAPPort                  int                    `json:"imap_port,omitempty"`
	IMAPUseSSL                bool                   `json:"imap_use_ssl"`
	SMTPHost                  string                 `json:"smtp_host,omitempty"`
	SMTPPort                  int                    `json:"smtp_port,omitempty"`
	SMTPUseSSL                bool                   `json:"smtp_use_ssl"`
	AutoJoinMeetings          bool                   `json:"auto_join_meetings"`
	EmailCheckIntervalMinutes int                    `json:"email_check_interval_minutes,omitempty"`
	MeetingURLPatterns        []string               `json:"meeting_url_patterns,omitempty"`
	SubjectKeywords           []string               `json:"subject_keywords,omitempty"`
	// AIModel removed - all bots will use Gemini
	AITemperature         float64  `json:"ai_temperature,omitempty"`
	AIMaxTokens           int      `json:"ai_max_tokens,omitempty"`
	AISystemPrompt        string   `json:"ai_system_prompt,omitempty"`
	MeetingGoals          []string `json:"meeting_goals,omitempty"`
	IsDefault             bool     `json:"is_default,omitempty"`
	MaxConcurrentMeetings int      `json:"max_concurrent_meetings,omitempty"`
	// Real-time insight configuration
	EnableRealTimeInsights  bool               `json:"enable_real_time_insights"`
	InsightFrequencySeconds int                `json:"insight_frequency_seconds,omitempty"` // How often to generate insights (default: 30)
	InsightThresholds       map[string]float64 `json:"insight_thresholds,omitempty"`        // Confidence thresholds per insight type
	RealTimeInsightTypes    []string           `json:"real_time_insight_types,omitempty"`   // Which insight types to generate in real-time
	AlertTriggers           []AlertTrigger     `json:"alert_triggers,omitempty"`            // Conditions that trigger immediate alerts
	AutoSuggestActions      bool               `json:"auto_suggest_actions"`                // Whether to automatically suggest follow-up actions
}

// Validate implements the BotConfigValidator interface
func (r BotConfigRequest) Validate() error {
	// Validate required fields
	// For shared email, bot_email can be constructed, so it's not always required
	if !r.UseSharedEmail && r.BotEmail == "" {
		return utils.ValidationError("bot_email is required when not using shared email")
	}
	if r.BotEmail != "" {
		if err := utils.ValidateEmail(r.BotEmail); err != nil {
			return utils.ValidationError("invalid bot_email: " + err.Error())
		}
	}

	// For shared email, we need shared_email_address instead
	if r.UseSharedEmail && r.SharedEmailAddress == "" {
		return utils.ValidationError("shared_email_address is required when using shared email")
	}
	if r.UseSharedEmail && r.BotAlias == "" {
		return utils.ValidationError("bot_alias is required when using shared email")
	}

	if r.BotName == "" {
		return utils.ValidationError("bot_name is required")
	}
	if err := utils.ValidateStringLength(r.BotName, "bot_name", 1, 255); err != nil {
		return err
	}

	if r.EmailProvider == "" {
		return utils.ValidationError("email_provider is required")
	}
	if err := utils.ValidateEmailProvider(r.EmailProvider, r.IMAPHost, r.SMTPHost, r.IMAPPort, r.SMTPPort); err != nil {
		return err
	}

	if !r.UseSharedEmail && r.EmailUsername == "" {
		return utils.ValidationError("email_username is required when not using shared email")
	}
	if r.EmailUsername != "" {
		if err := utils.ValidateEmail(r.EmailUsername); err != nil {
			return utils.ValidationError("invalid email_username: " + err.Error())
		}
	}

	if !r.UseSharedEmail && r.EmailPassword == "" {
		return utils.ValidationError("email_password is required when not using shared email")
	}

	if r.BotPurpose != "" {
		if err := utils.ValidateBotPurpose(r.BotPurpose); err != nil {
			return err
		}
	}

	return nil
}

type AlertTrigger struct {
	InsightType    string  `json:"insight_type"`    // e.g., "red_flag", "opportunity"
	Severity       string  `json:"severity"`        // "low", "medium", "high", "critical"
	MinConfidence  float64 `json:"min_confidence"`  // Minimum confidence level to trigger alert
	NotifyUsers    bool    `json:"notify_users"`    // Whether to send notifications to users
	AutoInterrupt  bool    `json:"auto_interrupt"`  // Whether bot should interrupt the meeting
	SuggestActions bool    `json:"suggest_actions"` // Whether to suggest immediate actions
}

type BotConfigResponse struct {
	ID                        string                 `json:"id"`
	BotEmail                  string                 `json:"bot_email"`
	BotName                   string                 `json:"bot_name"`
	BotDisplayName            string                 `json:"bot_display_name"`
	BotPurpose                string                 `json:"bot_purpose"`
	BotDescription            string                 `json:"bot_description"`
	BotInstructions           string                 `json:"bot_instructions"`
	BotPersona                map[string]interface{} `json:"bot_persona"`
	BotAlias                  string                 `json:"bot_alias,omitempty"`
	SharedEmailAddress        string                 `json:"shared_email_address,omitempty"`
	UseSharedEmail            bool                   `json:"use_shared_email"`
	EmailProvider             string                 `json:"email_provider"`
	EmailUsername             string                 `json:"email_username"`
	IMAPHost                  string                 `json:"imap_host"`
	IMAPPort                  int                    `json:"imap_port"`
	IMAPUseSSL                bool                   `json:"imap_use_ssl"`
	AutoJoinMeetings          bool                   `json:"auto_join_meetings"`
	EmailCheckIntervalMinutes int                    `json:"email_check_interval_minutes"`
	MeetingURLPatterns        []string               `json:"meeting_url_patterns"`
	SubjectKeywords           []string               `json:"subject_keywords"`
	AIModel                   string                 `json:"ai_model"`
	AITemperature             float64                `json:"ai_temperature"`
	AIMaxTokens               int                    `json:"ai_max_tokens"`
	AISystemPrompt            string                 `json:"ai_system_prompt"`
	MeetingGoals              []string               `json:"meeting_goals"`
	IsActive                  bool                   `json:"is_active"`
	IsDefault                 bool                   `json:"is_default"`
	MaxConcurrentMeetings     int                    `json:"max_concurrent_meetings"`
	Status                    string                 `json:"status"`
	ConnectionTestPassed      bool                   `json:"connection_test_passed"`
	LastEmailCheckAt          *string                `json:"last_email_check_at"`
	CreatedAt                 string                 `json:"created_at"`
	UpdatedAt                 string                 `json:"updated_at"`
	// Real-time insight configuration
	EnableRealTimeInsights  bool               `json:"enable_real_time_insights"`
	InsightFrequencySeconds int                `json:"insight_frequency_seconds"`
	InsightThresholds       map[string]float64 `json:"insight_thresholds"`
	RealTimeInsightTypes    []string           `json:"real_time_insight_types"`
	AlertTriggers           []AlertTrigger     `json:"alert_triggers"`
	AutoSuggestActions      bool               `json:"auto_suggest_actions"`
}

type EmailStatsResponse struct {
	EmailsProcessed  int     `json:"emails_processed"`
	MeetingsDetected int     `json:"meetings_detected"`
	SessionsCreated  int     `json:"sessions_created"`
	LastCheck        *string `json:"last_check"`
	HealthStatus     string  `json:"health_status"`
	ErrorCount       int     `json:"error_count"`
}

type BotTemplateResponse struct {
	ID                     string                 `json:"id"`
	TemplateName           string                 `json:"template_name"`
	TemplateDescription    string                 `json:"template_description"`
	BotPurpose             string                 `json:"bot_purpose"`
	DefaultBotName         string                 `json:"default_bot_name"`
	DefaultDisplayName     string                 `json:"default_display_name"`
	DefaultDescription     string                 `json:"default_description"`
	DefaultInstructions    string                 `json:"default_instructions"`
	DefaultPersona         map[string]interface{} `json:"default_persona"`
	DefaultSystemPrompt    string                 `json:"default_system_prompt"`
	DefaultMeetingGoals    []string               `json:"default_meeting_goals"`
	RecommendedAIModel     string                 `json:"recommended_ai_model"`
	RecommendedTemperature float64                `json:"recommended_temperature"`
	RecommendedMaxTokens   int                    `json:"recommended_max_tokens"`
}

type CreateBotFromTemplateRequest struct {
	TemplateID        string `json:"template_id" validate:"required"`
	BotEmail          string `json:"bot_email" validate:"required,email"`
	EmailUsername     string `json:"email_username" validate:"required"`
	EmailPassword     string `json:"email_password" validate:"required"`
	EmailProvider     string `json:"email_provider,omitempty"`
	CustomName        string `json:"custom_name,omitempty"`
	CustomDisplayName string `json:"custom_display_name,omitempty"`
	CustomDescription string `json:"custom_description,omitempty"`
}

// CreateBotConfiguration creates a new bot configuration for the organization
func (h *BotConfigurationHandler) CreateBotConfiguration(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔧 CreateBotConfiguration: Starting request")

	orgID, ok := r.Context().Value(middleware.OrgIDContextKey).(uuid.UUID)
	if !ok {
		log.Printf("❌ CreateBotConfiguration: Failed to get organization_id from context")
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}
	log.Printf("🔧 CreateBotConfiguration: Organization ID: %s", orgID)

	var req BotConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ CreateBotConfiguration: Failed to decode request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	log.Printf("🔧 CreateBotConfiguration: Request decoded - BotEmail: %s, BotName: %s", req.BotEmail, req.BotName)

	// Validate request
	log.Printf("🔧 CreateBotConfiguration: Validating request...")
	if err := h.validateBotConfigRequest(req); err != nil {
		log.Printf("❌ CreateBotConfiguration: Validation failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("✅ CreateBotConfiguration: Request validation passed")

	// Check if bot email is already in use (for non-shared email scenarios)
	log.Printf("🔧 CreateBotConfiguration: Checking if bot email is already in use...")
	if !req.UseSharedEmail && h.isBotEmailInUse(req.BotEmail) {
		log.Printf("❌ CreateBotConfiguration: Bot email %s is already in use", req.BotEmail)
		http.Error(w, "Bot email address is already in use", http.StatusConflict)
		return
	}

	// For shared email, check if alias is already in use by this organization
	if req.UseSharedEmail && req.BotAlias != "" {
		log.Printf("🔧 CreateBotConfiguration: Checking if bot alias is already in use...")
		if h.isBotAliasInUse(orgID, req.BotAlias) {
			log.Printf("❌ CreateBotConfiguration: Bot alias %s is already in use by this organization", req.BotAlias)
			http.Error(w, "Bot alias is already in use by your organization", http.StatusConflict)
			return
		}
	}
	log.Printf("✅ CreateBotConfiguration: Email/alias availability check passed")

	// For shared email, construct the bot email from alias and shared email address
	if req.UseSharedEmail && req.BotEmail == "" {
		// Construct bot email as shared+alias@domain.com (e.g., bot+supportagent@cvseeyou.com)
		// Parse the shared email to get the local part and domain
		parts := strings.Split(req.SharedEmailAddress, "@")
		if len(parts) != 2 {
			log.Printf("❌ CreateBotConfiguration: Invalid shared email address format: %s", req.SharedEmailAddress)
			http.Error(w, "Invalid shared email address format", http.StatusBadRequest)
			return
		}

		localPart := parts[0]
		domain := parts[1]
		req.BotEmail = localPart + "+" + req.BotAlias + "@" + domain
		log.Printf("🔧 CreateBotConfiguration: Constructed bot email for shared email: %s", req.BotEmail)
	}

	// Create bot configuration
	log.Printf("🔧 CreateBotConfiguration: Creating bot configuration...")
	config, err := h.createBotConfig(orgID, req)
	if err != nil {
		log.Printf("❌ CreateBotConfiguration: Failed to create bot configuration: %v", err)
		http.Error(w, "Failed to create bot configuration", http.StatusInternalServerError)
		return
	}
	log.Printf("✅ CreateBotConfiguration: Bot configuration created with ID: %s", config.ID)

	// Test email connection
	log.Printf("🔧 CreateBotConfiguration: Testing email connection...")
	connectionOK := h.testEmailConnection(config.ID)
	log.Printf("🔧 CreateBotConfiguration: Email connection test result: %v", connectionOK)

	// Update connection status
	log.Printf("🔧 CreateBotConfiguration: Updating connection status...")
	h.updateConnectionStatus(config.ID, connectionOK)

	log.Printf("🔧 CreateBotConfiguration: Building response...")
	response := h.toBotConfigResponse(*config)
	response.ConnectionTestPassed = connectionOK

	log.Printf("🔧 CreateBotConfiguration: Sending response...")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("❌ CreateBotConfiguration: Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
	log.Printf("✅ CreateBotConfiguration: Request completed successfully")
}

// GetBotConfiguration returns all bot configurations for the organization
func (h *BotConfigurationHandler) GetBotConfiguration(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔧 BotConfigHandler: GetBotConfiguration called")

	orgID, ok := r.Context().Value(middleware.OrgIDContextKey).(uuid.UUID)
	if !ok {
		log.Printf("❌ BotConfigHandler: Failed to get organization_id from context")
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	log.Printf("🔧 BotConfigHandler: Processing request for organization: %s", orgID)

	configs, err := h.getBotConfigsByOrgID(orgID)
	if err != nil {
		log.Printf("❌ BotConfigHandler: Failed to fetch bot configurations: %v", err)
		http.Error(w, "Failed to fetch bot configurations", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ BotConfigHandler: Found %d bot configurations for organization: %s", len(configs), orgID)

	var responses []BotConfigResponse
	for _, config := range configs {
		response := h.toBotConfigResponse(config)
		responses = append(responses, response)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
	log.Printf("✅ BotConfigHandler: Successfully returned %d bot configurations", len(responses))
}

// UpdateBotConfiguration updates the bot configuration
func (h *BotConfigurationHandler) UpdateBotConfiguration(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔧 UpdateBotConfiguration: Starting request")
	log.Printf("🔧 UpdateBotConfiguration: Method: %s, URL: %s", r.Method, r.URL.String())
	log.Printf("🔧 UpdateBotConfiguration: Headers: %v", r.Header)
	log.Printf("🔧 UpdateBotConfiguration: RemoteAddr: %s", r.RemoteAddr)

	// Log all context values for debugging
	log.Printf("🔧 UpdateBotConfiguration: Context values check:")
	if userID := r.Context().Value("user_id"); userID != nil {
		log.Printf("🔧 UpdateBotConfiguration: user_id found: %v", userID)
	} else {
		log.Printf("🔧 UpdateBotConfiguration: user_id not found in context")
	}

	orgIDValue := r.Context().Value("organization_id")
	if orgIDValue == nil {
		log.Printf("❌ UpdateBotConfiguration: organization_id missing from context")
		log.Printf("❌ UpdateBotConfiguration: Available context keys: %v", r.Context())
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	log.Printf("🔧 UpdateBotConfiguration: organization_id raw value: %v (type: %T)", orgIDValue, orgIDValue)

	orgID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ UpdateBotConfiguration: organization_id not a UUID: %v (type: %T)", orgIDValue, orgIDValue)
		http.Error(w, "Invalid organization context", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ UpdateBotConfiguration: Found organization ID: %s", orgID)

	log.Printf("🔧 UpdateBotConfiguration: Reading request body...")
	var req BotConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ UpdateBotConfiguration: Failed to decode request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("🔧 UpdateBotConfiguration: Request decoded successfully")
	log.Printf("🔧 UpdateBotConfiguration: BotEmail: %s, BotName: %s, EmailProvider: %s", req.BotEmail, req.BotName, req.EmailProvider)

	// Validate request
	log.Printf("🔧 UpdateBotConfiguration: Validating request...")
	if err := h.validateBotConfigRequest(req); err != nil {
		log.Printf("❌ UpdateBotConfiguration: Validation failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("✅ UpdateBotConfiguration: Request validation passed")

	log.Printf("🔄 UpdateBotConfiguration: About to fetch bot config for organization: %s", orgID)
	// Get existing configuration
	config, err := h.getBotConfigByOrgID(orgID)
	if err != nil {
		log.Printf("❌ UpdateBotConfiguration: Error fetching bot config: %v", err)
		log.Printf("❌ UpdateBotConfiguration: Database query failed for organization: %s", orgID)
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil {
		log.Printf("❌ UpdateBotConfiguration: No bot config found for organization: %s", orgID)
		log.Printf("❌ UpdateBotConfiguration: This might indicate the organization doesn't have a bot configuration yet")
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	log.Printf("✅ UpdateBotConfiguration: Found bot config %s for organization: %s", config.ID, orgID)
	log.Printf("🔧 UpdateBotConfiguration: Current config - Email: %s, Name: %s, Provider: %s", config.BotEmail, config.BotName, config.EmailProvider)

	// Check if new bot email conflicts with other bots
	log.Printf("🔧 UpdateBotConfiguration: Checking email conflicts...")
	if req.BotEmail != config.BotEmail && h.isBotEmailInUse(req.BotEmail) {
		log.Printf("❌ UpdateBotConfiguration: Bot email %s is already in use", req.BotEmail)
		http.Error(w, "Bot email address is already in use", http.StatusConflict)
		return
	}
	log.Printf("✅ UpdateBotConfiguration: Email conflict check passed")

	// Update configuration
	log.Printf("🔧 UpdateBotConfiguration: Updating bot configuration...")
	updatedConfig, err := h.updateBotConfig(config.ID, req)
	if err != nil {
		log.Printf("❌ UpdateBotConfiguration: Failed to update bot configuration: %v", err)
		log.Printf("❌ UpdateBotConfiguration: Update failed for config ID: %s", config.ID)
		http.Error(w, "Failed to update bot configuration", http.StatusInternalServerError)
		return
	}
	log.Printf("✅ UpdateBotConfiguration: Bot configuration updated successfully")

	// Test email connection if email settings changed
	connectionOK := true
	log.Printf("🔧 UpdateBotConfiguration: Checking if email settings changed...")
	if h.emailSettingsChanged(*config, req) {
		log.Printf("🔧 UpdateBotConfiguration: Email settings changed, testing connection...")
		connectionOK = h.testEmailConnection(config.ID)
		log.Printf("🔧 UpdateBotConfiguration: Connection test result: %v", connectionOK)
		h.updateConnectionStatus(config.ID, connectionOK)
		log.Printf("🔧 UpdateBotConfiguration: Connection status updated")
	} else {
		log.Printf("🔧 UpdateBotConfiguration: Email settings unchanged, skipping connection test")
	}

	log.Printf("🔧 UpdateBotConfiguration: Building response...")
	response := h.toBotConfigResponse(*updatedConfig)
	response.ConnectionTestPassed = connectionOK

	log.Printf("🔧 UpdateBotConfiguration: Sending response...")
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("❌ UpdateBotConfiguration: Failed to encode response: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
	log.Printf("✅ UpdateBotConfiguration: Request completed successfully")
}

// DeleteBotConfiguration deletes the bot configuration
func (h *BotConfigurationHandler) DeleteBotConfiguration(w http.ResponseWriter, r *http.Request) {
	orgID, ok := r.Context().Value(middleware.OrgIDContextKey).(uuid.UUID)
	if !ok {
		log.Printf("❌ DeleteBotConfiguration: Failed to get organization_id from context")
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	botID, err := uuid.Parse(vars["id"])
	if err != nil {
		log.Printf("❌ DeleteBotConfiguration: Invalid bot ID: %v", err)
		http.Error(w, "Invalid bot ID", http.StatusBadRequest)
		return
	}

	log.Printf("🗑️ DeleteBotConfiguration: organization_id: %s, bot_id: %s", orgID, botID)

	// First, verify the bot belongs to this organization
	config, err := h.getBotConfigByID(botID)
	if err != nil {
		log.Printf("❌ DeleteBotConfiguration: Failed to fetch bot configuration: %v", err)
		http.Error(w, "Failed to fetch bot configuration", http.StatusInternalServerError)
		return
	}
	if config == nil || config.OrganizationID != orgID {
		log.Printf("❌ DeleteBotConfiguration: Bot configuration not found or doesn't belong to organization")
		http.Error(w, "Bot configuration not found", http.StatusNotFound)
		return
	}

	// Check if bot has been used in interviews
	sessionCount, err := h.getBotSessionCount(botID)
	if err != nil {
		log.Printf("❌ DeleteBotConfiguration: Failed to check interview sessions: %v", err)
		http.Error(w, "Failed to check bot usage", http.StatusInternalServerError)
		return
	}

	if sessionCount > 0 {
		log.Printf("❌ DeleteBotConfiguration: Bot has %d associated interview sessions", sessionCount)
		errorMsg := fmt.Sprintf("Cannot delete bot: This bot has been used in %d interview sessions. Please delete the associated interview sessions first, or contact support.", sessionCount)
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(errorMsg))
		return
	}

	// Delete configuration
	if err := h.deleteBotConfig(botID); err != nil {
		log.Printf("❌ DeleteBotConfiguration: Failed to delete bot configuration: %v", err)

		// Check if it's a foreign key constraint error
		if strings.Contains(err.Error(), "violates foreign key constraint") {
			if strings.Contains(err.Error(), "interview_sessions") {
				http.Error(w, "Cannot delete bot: This bot has been used in interviews. Please delete the associated interview sessions first, or contact support.", http.StatusConflict)
				return
			}
			http.Error(w, "Cannot delete bot: This bot is referenced by other data. Please contact support.", http.StatusConflict)
			return
		}

		http.Error(w, "Failed to delete bot configuration", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ DeleteBotConfiguration: Successfully deleted bot %s for organization %s", botID, orgID)
	w.WriteHeader(http.StatusNoContent)
}

// TestBotConnection tests the email connection for the bot
func (h *BotConfigurationHandler) TestBotConnection(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔧 TestBotConnection: Starting request")

	orgIDValue := r.Context().Value("organization_id")
	if orgIDValue == nil {
		log.Printf("❌ TestBotConnection: organization_id missing from context")
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	orgID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ TestBotConnection: organization_id not a UUID: %v (type: %T)", orgIDValue, orgIDValue)
		http.Error(w, "Invalid organization context", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ TestBotConnection: Found organization ID: %s", orgID)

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
	BotAlias                  string
	SharedEmailAddress        string
	UseSharedEmail            bool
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

func (h *BotConfigurationHandler) getBotConfigsByOrgID(orgID uuid.UUID) ([]BotConfig, error) {
	ctx := context.Background()
	configs, err := h.db.GetBotConfigsByOrgID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bot configurations: %w", err)
	}

	result := make([]BotConfig, len(configs))
	for i, config := range configs {
		converted, err := h.dbBotConfigToBotConfig(config)
		if err != nil {
			return nil, fmt.Errorf("failed to convert bot config: %w", err)
		}
		result[i] = converted
	}

	return result, nil
}

func (h *BotConfigurationHandler) getBotConfigByID(botID uuid.UUID) (*BotConfig, error) {
	ctx := context.Background()
	config, err := h.db.GetBotConfigByID(ctx, pgtype.UUID{Bytes: botID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bot configuration: %w", err)
	}

	converted, err := h.dbBotConfigToBotConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to convert bot config: %w", err)
	}

	return &converted, nil
}

func (h *BotConfigurationHandler) getBotConfigByOrgID(orgID uuid.UUID) (*BotConfig, error) {
	log.Printf("🔧 getBotConfigByOrgID: Starting query for organization: %s", orgID)

	ctx := context.Background()
	log.Printf("🔧 getBotConfigByOrgID: Created context, calling database query...")

	config, err := h.db.GetBotConfigByOrgID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
	if err != nil {
		// Check if this is a "no rows" error, which is expected when no config exists
		if err.Error() == "no rows in result set" {
			log.Printf("ℹ️ getBotConfigByOrgID: No bot configuration found for organization: %s (this is normal for new organizations)", orgID)
			return nil, nil
		}
		log.Printf("❌ getBotConfigByOrgID: Database query failed: %v", err)
		log.Printf("❌ getBotConfigByOrgID: Query parameters - orgID: %s, pgtype.UUID: %+v", orgID, pgtype.UUID{Bytes: orgID, Valid: true})
		return nil, fmt.Errorf("failed to fetch bot configuration: %w", err)
	}

	log.Printf("✅ getBotConfigByOrgID: Database query successful")
	log.Printf("🔧 getBotConfigByOrgID: Raw database result - ID: %+v, OrgID: %+v, BotEmail: %s", config.ID, config.OrganizationID, config.BotEmail)

	converted, err := h.dbBotConfigToBotConfig(config)
	if err != nil {
		log.Printf("❌ getBotConfigByOrgID: Failed to convert database result: %v", err)
		return nil, fmt.Errorf("failed to convert bot config: %w", err)
	}

	log.Printf("✅ getBotConfigByOrgID: Successfully converted database result")
	log.Printf("🔧 getBotConfigByOrgID: Returning config with ID: %s for organization: %s", converted.ID, converted.OrganizationID)

	return &converted, nil
}

func (h *BotConfigurationHandler) updateBotStatus(botID uuid.UUID, isActive bool) error {
	ctx := context.Background()
	return h.db.UpdateBotStatus(ctx, db.UpdateBotStatusParams{
		ID:       pgtype.UUID{Bytes: botID, Valid: true},
		IsActive: pgtype.Bool{Bool: isActive, Valid: true},
	})
}

// dbBotConfigToBotConfig converts database model to handler model
func (h *BotConfigurationHandler) dbBotConfigToBotConfig(dbConfig db.BotConfiguration) (BotConfig, error) {
	log.Printf("🔧 dbBotConfigToBotConfig: Converting database config...")
	log.Printf("🔧 dbBotConfigToBotConfig: Input - ID: %+v, OrgID: %+v, Email: %s", dbConfig.ID, dbConfig.OrganizationID, dbConfig.BotEmail)

	// Convert pgtype.UUID to uuid.UUID
	var id, orgID uuid.UUID
	if dbConfig.ID.Valid {
		id = dbConfig.ID.Bytes
		log.Printf("🔧 dbBotConfigToBotConfig: Converted ID: %s", id)
	} else {
		log.Printf("❌ dbBotConfigToBotConfig: Invalid ID in database config")
	}
	if dbConfig.OrganizationID.Valid {
		orgID = dbConfig.OrganizationID.Bytes
		log.Printf("🔧 dbBotConfigToBotConfig: Converted OrgID: %s", orgID)
	} else {
		log.Printf("❌ dbBotConfigToBotConfig: Invalid OrganizationID in database config")
	}

	// Convert arrays
	var meetingURLPatterns, subjectKeywords []string
	if dbConfig.MeetingUrlPatterns != nil {
		meetingURLPatterns = dbConfig.MeetingUrlPatterns
		log.Printf("🔧 dbBotConfigToBotConfig: Meeting URL patterns: %v", meetingURLPatterns)
	}
	if dbConfig.SubjectKeywords != nil {
		subjectKeywords = dbConfig.SubjectKeywords
		log.Printf("🔧 dbBotConfigToBotConfig: Subject keywords: %v", subjectKeywords)
	}

	// Convert optional strings
	var lastEmailCheckAt *string
	if dbConfig.LastEmailCheckAt.Valid {
		timeStr := dbConfig.LastEmailCheckAt.Time.Format(time.RFC3339)
		lastEmailCheckAt = &timeStr
		log.Printf("🔧 dbBotConfigToBotConfig: Last email check: %s", timeStr)
	}

	result := BotConfig{
		ID:                        id,
		OrganizationID:            orgID,
		BotEmail:                  dbConfig.BotEmail,
		BotName:                   dbConfig.BotName,
		BotDisplayName:            dbConfig.BotDisplayName.String,
		BotAlias:                  dbConfig.BotAlias.String,
		SharedEmailAddress:        dbConfig.SharedEmailAddress.String,
		UseSharedEmail:            dbConfig.UseSharedEmail.Bool,
		EmailProvider:             dbConfig.EmailProvider,
		EmailUsername:             dbConfig.EmailUsername,
		EmailPasswordEncrypted:    dbConfig.EmailPasswordEncrypted,
		IMAPHost:                  dbConfig.ImapHost.String,
		IMAPPort:                  int(dbConfig.ImapPort.Int32),
		IMAPUseSSL:                dbConfig.ImapUseSsl.Bool,
		AutoJoinMeetings:          dbConfig.AutoJoinMeetings.Bool,
		EmailCheckIntervalMinutes: int(dbConfig.EmailCheckIntervalMinutes.Int32),
		MeetingURLPatterns:        meetingURLPatterns,
		SubjectKeywords:           subjectKeywords,
		IsActive:                  dbConfig.IsActive.Bool,
		Status:                    dbConfig.Status.String,
		ConnectionTestPassed:      dbConfig.ConnectionTestPassed.Bool,
		LastEmailCheckAt:          lastEmailCheckAt,
		CreatedAt:                 dbConfig.CreatedAt.Time.Format(time.RFC3339),
		UpdatedAt:                 dbConfig.UpdatedAt.Time.Format(time.RFC3339),
	}

	log.Printf("✅ dbBotConfigToBotConfig: Conversion successful")
	log.Printf("🔧 dbBotConfigToBotConfig: Result - ID: %s, OrgID: %s, Email: %s, Name: %s",
		result.ID, result.OrganizationID, result.BotEmail, result.BotName)

	return result, nil
}

// convertBotTemplateToResponse converts database bot template to API response format
func (h *BotConfigurationHandler) convertBotTemplateToResponse(dbTemplate db.BotTemplate) BotTemplateResponse {
	// Parse persona JSON
	var persona map[string]interface{}
	if dbTemplate.DefaultPersona != nil {
		if err := json.Unmarshal(dbTemplate.DefaultPersona, &persona); err != nil {
			log.Printf("❌ Failed to parse persona JSON for template %s: %v", dbTemplate.ID, err)
			persona = make(map[string]interface{})
		}
	} else {
		persona = make(map[string]interface{})
	}

	return BotTemplateResponse{
		ID:                     uuid.UUID(dbTemplate.ID.Bytes).String(),
		TemplateName:           dbTemplate.TemplateName,
		TemplateDescription:    h.pgTextToString(dbTemplate.TemplateDescription),
		BotPurpose:             dbTemplate.BotPurpose,
		DefaultBotName:         h.pgTextToString(dbTemplate.DefaultBotName),
		DefaultDisplayName:     h.pgTextToString(dbTemplate.DefaultDisplayName),
		DefaultDescription:     h.pgTextToString(dbTemplate.DefaultDescription),
		DefaultInstructions:    h.pgTextToString(dbTemplate.DefaultInstructions),
		DefaultPersona:         persona,
		DefaultSystemPrompt:    h.pgTextToString(dbTemplate.DefaultSystemPrompt),
		DefaultMeetingGoals:    dbTemplate.DefaultMeetingGoals,
		RecommendedAIModel:     h.pgTextToString(dbTemplate.RecommendedAiModel),
		RecommendedTemperature: h.pgNumericToFloat64(dbTemplate.RecommendedTemperature),
		RecommendedMaxTokens:   h.pgInt4ToInt(dbTemplate.RecommendedMaxTokens),
	}
}

// Helper functions for pgtype conversions
func (h *BotConfigurationHandler) pgTextToString(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}

func (h *BotConfigurationHandler) pgNumericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0.0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func (h *BotConfigurationHandler) pgInt4ToInt(i pgtype.Int4) int {
	if i.Valid {
		return int(i.Int32)
	}
	return 0
}

func (h *BotConfigurationHandler) createBotFromTemplate(orgID uuid.UUID, req CreateBotFromTemplateRequest, template BotTemplateResponse) (*BotConfig, error) {
	// Create bot configuration from template
	config := &BotConfig{
		ID:             uuid.New(),
		OrganizationID: orgID,
		BotEmail:       req.BotEmail,
		BotName:        req.CustomName,
		BotDisplayName: req.CustomDisplayName,
		EmailProvider:  req.EmailProvider,
		EmailUsername:  req.EmailUsername,
		IsActive:       true,
		Status:         "active",
		CreatedAt:      "2024-12-23T10:00:00Z",
		UpdatedAt:      "2024-12-23T10:00:00Z",
	}

	// Use template defaults if custom values not provided
	if config.BotName == "" {
		config.BotName = template.DefaultBotName
	}
	if config.BotDisplayName == "" {
		config.BotDisplayName = template.DefaultDisplayName
	}

	return config, nil
}

func (h *BotConfigurationHandler) validateBotConfigRequest(req BotConfigRequest) error {
	return req.Validate()
}

func (h *BotConfigurationHandler) isBotEmailInUse(email string) bool {
	ctx := context.Background()
	count, err := h.db.CheckBotEmailExists(ctx, email)
	if err != nil {
		log.Printf("Error checking if bot email exists: %v", err)
		return true // Assume it exists to prevent conflicts
	}
	return count > 0
}

func (h *BotConfigurationHandler) isBotAliasInUse(orgID uuid.UUID, alias string) bool {
	// TODO: Implement alias checking when query is available
	// For now, allow all aliases
	return false
}

func (h *BotConfigurationHandler) createBotConfig(orgID uuid.UUID, req BotConfigRequest) (*BotConfig, error) {
	ctx := context.Background()

	var encryptedPassword string
	var err error
	var sharedEmailAccountID pgtype.UUID

	if req.UseSharedEmail {
		log.Printf("🔗 createBotConfig: Bot configured for shared email, finding shared email account...")

		// Find the shared email account for this organization
		sharedAccounts, err := h.db.GetSharedEmailAccountsByOrgID(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
		if err != nil {
			log.Printf("❌ createBotConfig: Failed to get shared email accounts: %v", err)
			return nil, fmt.Errorf("failed to get shared email accounts: %w", err)
		}

		if len(sharedAccounts) == 0 {
			log.Printf("❌ createBotConfig: No shared email account found for organization %s", orgID)
			return nil, fmt.Errorf("no shared email account found for organization. Please create a shared email account first")
		}

		// Use the first active shared email account
		sharedAccount := sharedAccounts[0]
		sharedEmailAccountID = sharedAccount.ID
		log.Printf("✅ createBotConfig: Found shared email account %s (%s) for organization %s",
			sharedEmailAccountID.Bytes, sharedAccount.EmailAddress, orgID)

		// For shared email, we don't store the password in the bot config
		// The shared email account handles authentication
		encryptedPassword = "SHARED_EMAIL_PLACEHOLDER"
	} else {
		// For direct email, encrypt the provided password
		encryptedPassword, err = h.encryptionService.Encrypt(req.EmailPassword)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt password: %w", err)
		}
		// sharedEmailAccountID remains invalid/null
		sharedEmailAccountID.Valid = false
	}

	// Set defaults
	if req.EmailCheckIntervalMinutes == 0 {
		req.EmailCheckIntervalMinutes = 5
	}
	if req.IMAPPort == 0 {
		req.IMAPPort = 993
	}
	if req.SMTPPort == 0 {
		req.SMTPPort = 587
	}

	params := db.CreateBotConfigurationParams{
		OrganizationID:            pgtype.UUID{Bytes: orgID, Valid: true},
		BotEmail:                  req.BotEmail,
		BotName:                   req.BotName,
		BotDisplayName:            pgtype.Text{String: req.BotDisplayName, Valid: req.BotDisplayName != ""},
		BotSignature:              pgtype.Text{String: req.BotSignature, Valid: req.BotSignature != ""},
		BotAlias:                  pgtype.Text{String: req.BotAlias, Valid: req.BotAlias != ""},
		SharedEmailAddress:        pgtype.Text{String: req.SharedEmailAddress, Valid: req.SharedEmailAddress != ""},
		UseSharedEmail:            pgtype.Bool{Bool: req.UseSharedEmail, Valid: true},
		SharedEmailAccountID:      sharedEmailAccountID, // This will be set for shared email, null for direct email
		EmailProvider:             req.EmailProvider,
		EmailUsername:             req.EmailUsername,
		EmailPasswordEncrypted:    encryptedPassword,
		ImapHost:                  pgtype.Text{String: req.IMAPHost, Valid: req.IMAPHost != ""},
		ImapPort:                  pgtype.Int4{Int32: int32(req.IMAPPort), Valid: true},
		ImapUseSsl:                pgtype.Bool{Bool: req.IMAPUseSSL, Valid: true},
		ImapUseStarttls:           pgtype.Bool{Bool: false, Valid: true},
		SmtpHost:                  pgtype.Text{String: req.SMTPHost, Valid: req.SMTPHost != ""},
		SmtpPort:                  pgtype.Int4{Int32: int32(req.SMTPPort), Valid: true},
		SmtpUseSsl:                pgtype.Bool{Bool: req.SMTPUseSSL, Valid: true},
		SmtpUseStarttls:           pgtype.Bool{Bool: true, Valid: true},
		EmailCheckIntervalMinutes: pgtype.Int4{Int32: int32(req.EmailCheckIntervalMinutes), Valid: true},
		AutoJoinMeetings:          pgtype.Bool{Bool: req.AutoJoinMeetings, Valid: true},
		AutoLeaveAfterMinutes:     pgtype.Int4{Int32: 5, Valid: true},
		JoinEarlyMinutes:          pgtype.Int4{Int32: 2, Valid: true},
		MeetingUrlPatterns:        req.MeetingURLPatterns,
		SubjectKeywords:           req.SubjectKeywords,
		IsActive:                  pgtype.Bool{Bool: true, Valid: true},
		Status:                    pgtype.Text{String: "active", Valid: true},
		CreatedBy:                 pgtype.UUID{Valid: false}, // TODO: Get from context
	}

	log.Printf("🔧 createBotConfig: Creating bot configuration with UseSharedEmail=%t, SharedEmailAccountID.Valid=%t",
		req.UseSharedEmail, sharedEmailAccountID.Valid)

	dbConfig, err := h.db.CreateBotConfiguration(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot configuration: %w", err)
	}

	converted, err := h.dbBotConfigToBotConfig(dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to convert bot config: %w", err)
	}

	log.Printf("✅ createBotConfig: Successfully created bot configuration %s with shared email linking", converted.ID)
	return &converted, nil
}

func (h *BotConfigurationHandler) updateBotConfig(configID uuid.UUID, req BotConfigRequest) (*BotConfig, error) {
	log.Printf("🔧 updateBotConfig: Starting update for config ID: %s", configID)

	ctx := context.Background()

	// Get current config to determine organization ID for shared email lookup
	currentConfig, err := h.getBotConfigByID(configID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current bot configuration: %w", err)
	}

	// Encrypt password if provided
	encryptedPassword := ""
	var sharedEmailAccountID pgtype.UUID

	if req.UseSharedEmail {
		log.Printf("🔗 updateBotConfig: Bot configured for shared email, finding shared email account...")

		// Find the shared email account for this organization
		sharedAccounts, err := h.db.GetSharedEmailAccountsByOrgID(ctx, pgtype.UUID{Bytes: currentConfig.OrganizationID, Valid: true})
		if err != nil {
			log.Printf("❌ updateBotConfig: Failed to get shared email accounts: %v", err)
			return nil, fmt.Errorf("failed to get shared email accounts: %w", err)
		}

		if len(sharedAccounts) == 0 {
			log.Printf("❌ updateBotConfig: No shared email account found for organization %s", currentConfig.OrganizationID)
			return nil, fmt.Errorf("no shared email account found for organization. Please create a shared email account first")
		}

		// Use the first active shared email account
		sharedAccount := sharedAccounts[0]
		sharedEmailAccountID = sharedAccount.ID
		log.Printf("✅ updateBotConfig: Found shared email account %s (%s) for organization %s",
			sharedEmailAccountID.Bytes, sharedAccount.EmailAddress, currentConfig.OrganizationID)

		// For shared email, use placeholder password
		encryptedPassword = "SHARED_EMAIL_PLACEHOLDER"
	} else {
		// For direct email, encrypt the provided password if given
		if req.EmailPassword != "" {
			log.Printf("🔧 updateBotConfig: Encrypting password...")
			encrypted, err := h.encryptionService.Encrypt(req.EmailPassword)
			if err != nil {
				log.Printf("❌ updateBotConfig: Failed to encrypt password: %v", err)
				return nil, fmt.Errorf("failed to encrypt password: %w", err)
			}
			encryptedPassword = encrypted
			log.Printf("✅ updateBotConfig: Password encrypted successfully")
		} else {
			log.Printf("🔧 updateBotConfig: No password provided, skipping encryption")
		}
		// sharedEmailAccountID remains invalid/null
		sharedEmailAccountID.Valid = false
	}

	log.Printf("🔧 updateBotConfig: Building update parameters...")
	params := db.UpdateBotConfigurationParams{
		ID:                        pgtype.UUID{Bytes: configID, Valid: true},
		BotEmail:                  req.BotEmail,
		BotName:                   req.BotName,
		BotDisplayName:            pgtype.Text{String: req.BotDisplayName, Valid: req.BotDisplayName != ""},
		BotSignature:              pgtype.Text{String: req.BotSignature, Valid: req.BotSignature != ""},
		BotAlias:                  pgtype.Text{String: req.BotAlias, Valid: req.BotAlias != ""},
		SharedEmailAddress:        pgtype.Text{String: req.SharedEmailAddress, Valid: req.SharedEmailAddress != ""},
		UseSharedEmail:            pgtype.Bool{Bool: req.UseSharedEmail, Valid: true},
		SharedEmailAccountID:      sharedEmailAccountID, // This will be set for shared email, null for direct email
		EmailProvider:             req.EmailProvider,
		EmailUsername:             req.EmailUsername,
		EmailPasswordEncrypted:    encryptedPassword,
		ImapHost:                  pgtype.Text{String: req.IMAPHost, Valid: req.IMAPHost != ""},
		ImapPort:                  pgtype.Int4{Int32: int32(req.IMAPPort), Valid: req.IMAPPort > 0},
		ImapUseSsl:                pgtype.Bool{Bool: req.IMAPUseSSL, Valid: true},
		ImapUseStarttls:           pgtype.Bool{Bool: false, Valid: true},
		SmtpHost:                  pgtype.Text{String: req.SMTPHost, Valid: req.SMTPHost != ""},
		SmtpPort:                  pgtype.Int4{Int32: int32(req.SMTPPort), Valid: req.SMTPPort > 0},
		SmtpUseSsl:                pgtype.Bool{Bool: req.SMTPUseSSL, Valid: true},
		SmtpUseStarttls:           pgtype.Bool{Bool: true, Valid: true},
		EmailCheckIntervalMinutes: pgtype.Int4{Int32: int32(req.EmailCheckIntervalMinutes), Valid: req.EmailCheckIntervalMinutes > 0},
		AutoJoinMeetings:          pgtype.Bool{Bool: req.AutoJoinMeetings, Valid: true},
		AutoLeaveAfterMinutes:     pgtype.Int4{Int32: 5, Valid: true},
		JoinEarlyMinutes:          pgtype.Int4{Int32: 2, Valid: true},
		MeetingUrlPatterns:        req.MeetingURLPatterns,
		SubjectKeywords:           req.SubjectKeywords,
		IsActive:                  pgtype.Bool{Bool: true, Valid: true},
		Status:                    pgtype.Text{String: "active", Valid: true},
	}

	log.Printf("🔧 updateBotConfig: Update parameters prepared - Email: %s, Name: %s, Provider: %s, UseSharedEmail: %t",
		params.BotEmail, params.BotName, params.EmailProvider, req.UseSharedEmail)
	log.Printf("🔧 updateBotConfig: Executing database update...")

	dbConfig, err := h.db.UpdateBotConfiguration(ctx, params)
	if err != nil {
		log.Printf("❌ updateBotConfig: Database update failed: %v", err)
		log.Printf("❌ updateBotConfig: Failed parameters - ConfigID: %s, Email: %s", configID, req.BotEmail)
		return nil, fmt.Errorf("failed to update bot configuration: %w", err)
	}

	log.Printf("✅ updateBotConfig: Database update successful")
	log.Printf("🔧 updateBotConfig: Converting database result...")

	converted, err := h.dbBotConfigToBotConfig(dbConfig)
	if err != nil {
		log.Printf("❌ updateBotConfig: Failed to convert database result: %v", err)
		return nil, fmt.Errorf("failed to convert bot config: %w", err)
	}

	log.Printf("✅ updateBotConfig: Successfully updated and converted config")
	log.Printf("🔧 updateBotConfig: Returning updated config with ID: %s", converted.ID)

	return &converted, nil
}

func (h *BotConfigurationHandler) deleteBotConfig(configID uuid.UUID) error {
	ctx := context.Background()
	return h.db.DeleteBotConfiguration(ctx, pgtype.UUID{Bytes: configID, Valid: true})
}

// getBotSessionCount returns the number of interview sessions associated with a bot
func (h *BotConfigurationHandler) getBotSessionCount(botID uuid.UUID) (int64, error) {
	ctx := context.Background()

	// Use the generated sqlc method to count sessions
	count, err := h.db.CountInterviewSessionsByBot(ctx, pgtype.UUID{Bytes: botID, Valid: true})
	if err != nil {
		return 0, fmt.Errorf("failed to count bot sessions: %w", err)
	}

	return count, nil
}

func (h *BotConfigurationHandler) testEmailConnection(configID uuid.UUID) bool {
	log.Printf("🔧 testEmailConnection: Starting IMAP connection test for config ID: %s", configID)

	// Get the bot configuration from database
	ctx := context.Background()
	dbConfig, err := h.db.GetBotConfigByID(ctx, pgtype.UUID{Bytes: configID, Valid: true})
	if err != nil {
		log.Printf("❌ testEmailConnection: Failed to get bot configuration: %v", err)
		return false
	}

	log.Printf("🔧 testEmailConnection: Retrieved config for bot email: %s", dbConfig.BotEmail)

	// For shared email configurations, skip the connection test
	// The shared email account itself is already tested separately
	if dbConfig.UseSharedEmail.Bool {
		log.Printf("✅ testEmailConnection: Skipping connection test for shared email configuration")
		return true
	}

	// Convert database config to handler config
	handlerConfig, err := h.dbBotConfigToBotConfig(dbConfig)
	if err != nil {
		log.Printf("❌ testEmailConnection: Failed to convert bot configuration: %v", err)
		return false
	}

	// Convert handler config to service config
	serviceConfig := h.handlerConfigToServiceConfig(handlerConfig)

	log.Printf("🔧 testEmailConnection: Testing IMAP connection to %s:%d for %s", serviceConfig.IMAPHost, serviceConfig.IMAPPort, serviceConfig.EmailUsername)

	// Use EmailMonitoringService to test the connection
	err = h.emailService.TestEmailConnection(serviceConfig)
	if err != nil {
		log.Printf("❌ testEmailConnection: IMAP connection test failed: %v", err)
		return false
	}

	log.Printf("✅ testEmailConnection: IMAP connection test successful for %s", serviceConfig.BotEmail)
	return true
}

// handlerConfigToServiceConfig converts handler BotConfig to service BotConfiguration
func (h *BotConfigurationHandler) handlerConfigToServiceConfig(handlerConfig BotConfig) services.BotConfiguration {
	var lastCheckAt *time.Time
	if handlerConfig.LastEmailCheckAt != nil {
		if parsedTime, err := time.Parse(time.RFC3339, *handlerConfig.LastEmailCheckAt); err == nil {
			lastCheckAt = &parsedTime
		}
	}

	return services.BotConfiguration{
		ID:                        handlerConfig.ID,
		OrganizationID:            handlerConfig.OrganizationID,
		BotEmail:                  handlerConfig.BotEmail,
		BotName:                   handlerConfig.BotName,
		EmailProvider:             handlerConfig.EmailProvider,
		EmailUsername:             handlerConfig.EmailUsername,
		EmailPasswordEncrypted:    handlerConfig.EmailPasswordEncrypted,
		IMAPHost:                  handlerConfig.IMAPHost,
		IMAPPort:                  int32(handlerConfig.IMAPPort),
		IMAPUseSSL:                handlerConfig.IMAPUseSSL,
		AutoJoinMeetings:          handlerConfig.AutoJoinMeetings,
		EmailCheckIntervalMinutes: handlerConfig.EmailCheckIntervalMinutes,
		MeetingURLPatterns:        handlerConfig.MeetingURLPatterns,
		SubjectKeywords:           handlerConfig.SubjectKeywords,
		IsActive:                  handlerConfig.IsActive,
		LastEmailCheckAt:          lastCheckAt,
	}
}

func (h *BotConfigurationHandler) updateConnectionStatus(configID uuid.UUID, success bool) {
	ctx := context.Background()

	params := db.UpdateBotConnectionStatusParams{
		ID:                   pgtype.UUID{Bytes: configID, Valid: true},
		ConnectionTestPassed: pgtype.Bool{Bool: success, Valid: true},
		LastError:            pgtype.Text{Valid: false}, // NULL by default
	}

	if !success {
		params.LastError = pgtype.Text{String: "Connection test failed", Valid: true}
	}

	err := h.db.UpdateBotConnectionStatus(ctx, params)
	if err != nil {
		log.Printf("Failed to update connection status: %v", err)
	}
}

func (h *BotConfigurationHandler) emailSettingsChanged(existing BotConfig, req BotConfigRequest) bool {
	return existing.EmailUsername != req.EmailUsername ||
		existing.IMAPHost != req.IMAPHost ||
		existing.IMAPPort != req.IMAPPort
}

func (h *BotConfigurationHandler) getEmailStats(configID uuid.UUID, days int) (*EmailStatsResponse, error) {
	ctx := context.Background()
	stats, err := h.db.GetEmailStatsByBotID(ctx, db.GetEmailStatsByBotIDParams{
		BotConfigurationID: pgtype.UUID{Bytes: configID, Valid: true},
		Column2:            int32(days), // This should match the $2 parameter
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get email stats: %w", err)
	}

	// Handle the interface{} type for LastCheck
	var lastCheck *string
	if stats.LastCheck != nil {
		if timeVal, ok := stats.LastCheck.(time.Time); ok {
			timeStr := timeVal.Format(time.RFC3339)
			lastCheck = &timeStr
		}
	}

	return &EmailStatsResponse{
		EmailsProcessed:  int(stats.EmailsProcessed),
		MeetingsDetected: int(stats.MeetingsDetected),
		SessionsCreated:  int(stats.SessionsCreated),
		LastCheck:        lastCheck,
		HealthStatus:     "healthy", // TODO: Determine based on error rate
		ErrorCount:       int(stats.ErrorCount),
	}, nil
}

func (h *BotConfigurationHandler) getEmailLogs(configID uuid.UUID, limit, offset int) ([]map[string]interface{}, int, error) {
	ctx := context.Background()

	// Get total count
	total, err := h.db.GetEmailLogsCount(ctx, pgtype.UUID{Bytes: configID, Valid: true})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get email logs count: %w", err)
	}

	// Get logs
	logs, err := h.db.GetEmailLogsByBotID(ctx, db.GetEmailLogsByBotIDParams{
		BotConfigurationID: pgtype.UUID{Bytes: configID, Valid: true},
		Limit:              int32(limit),
		Offset:             int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get email logs: %w", err)
	}

	result := make([]map[string]interface{}, len(logs))
	for i, log := range logs {
		result[i] = map[string]interface{}{
			"id":               log.ID.String(),
			"message_id":       log.MessageID.String,
			"subject":          log.Subject.String,
			"sender_email":     log.SenderEmail.String,
			"meeting_detected": log.MeetingDetected.Bool,
			"session_created":  log.SessionCreated.Bool,
			"created_at":       log.CreatedAt.Time.Format(time.RFC3339),
		}
	}

	return result, int(total), nil
}

func (h *BotConfigurationHandler) toBotConfigResponse(config BotConfig) BotConfigResponse {
	// Default real-time insight settings based on bot purpose
	defaultInsightTypes := []string{"communication", "engagement", "content"}
	defaultThresholds := map[string]float64{
		"communication": 0.7,
		"engagement":    0.6,
		"content":       0.8,
		"red_flag":      0.8,
		"opportunity":   0.7,
	}
	defaultAlerts := []AlertTrigger{
		{
			InsightType:    "red_flag",
			Severity:       "high",
			MinConfidence:  0.8,
			NotifyUsers:    true,
			AutoInterrupt:  false,
			SuggestActions: true,
		},
	}

	return BotConfigResponse{
		ID:                        config.ID.String(),
		BotEmail:                  config.BotEmail,
		BotName:                   config.BotName,
		BotDisplayName:            config.BotDisplayName,
		BotPurpose:                "general", // Default purpose for legacy configs
		BotDescription:            "AI Bot Assistant",
		BotInstructions:           "You are an AI assistant that helps facilitate meetings and conversations.",
		BotPersona:                map[string]interface{}{"tone": "professional", "style": "helpful"},
		BotAlias:                  config.BotAlias,
		SharedEmailAddress:        config.SharedEmailAddress,
		UseSharedEmail:            config.UseSharedEmail,
		EmailProvider:             config.EmailProvider,
		EmailUsername:             config.EmailUsername,
		IMAPHost:                  config.IMAPHost,
		IMAPPort:                  config.IMAPPort,
		IMAPUseSSL:                config.IMAPUseSSL,
		AutoJoinMeetings:          config.AutoJoinMeetings,
		EmailCheckIntervalMinutes: config.EmailCheckIntervalMinutes,
		MeetingURLPatterns:        config.MeetingURLPatterns,
		SubjectKeywords:           config.SubjectKeywords,
		AIModel:                   "gemini-pro", // Always use Gemini
		AITemperature:             0.7,
		AIMaxTokens:               2000,
		AISystemPrompt:            "You are a helpful AI assistant for meeting analysis and facilitation.",
		MeetingGoals:              []string{"communication_assessment", "collaboration_effectiveness"},
		IsActive:                  config.IsActive,
		IsDefault:                 false, // Default to false unless specified
		MaxConcurrentMeetings:     1,
		Status:                    config.Status,
		ConnectionTestPassed:      config.ConnectionTestPassed,
		LastEmailCheckAt:          config.LastEmailCheckAt,
		CreatedAt:                 config.CreatedAt,
		UpdatedAt:                 config.UpdatedAt,
		// Real-time insight defaults
		EnableRealTimeInsights:  true,
		InsightFrequencySeconds: 30,
		InsightThresholds:       defaultThresholds,
		RealTimeInsightTypes:    defaultInsightTypes,
		AlertTriggers:           defaultAlerts,
		AutoSuggestActions:      true,
	}
}
