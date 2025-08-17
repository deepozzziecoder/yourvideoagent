package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"github.com/theeufj/yourvideoagent/internal/services"
)

// RecallAIHandler handles Recall.ai interview operations
type RecallAIHandler struct {
	recallAIService         *services.RecallAIInterviewService
	db                      *db.Queries
	realTimeInsightsService *services.RealTimeInsightsService
}

// NewRecallAIHandler creates a new handler
func NewRecallAIHandler(recallAIService *services.RecallAIInterviewService, database *db.Queries, realTimeInsightsService *services.RealTimeInsightsService) *RecallAIHandler {
	return &RecallAIHandler{
		recallAIService:         recallAIService,
		db:                      database,
		realTimeInsightsService: realTimeInsightsService,
	}
}

// StartRecallTranscriptionRequest represents the request to start transcription
type StartRecallTranscriptionRequest struct {
	SessionID  string `json:"session_id"`
	MeetingURL string `json:"meeting_url"`
	Provider   string `json:"provider,omitempty"`
}

// StartRecallTranscriptionResponse represents the response
type StartRecallTranscriptionResponse struct {
	Success   bool   `json:"success"`
	BotID     string `json:"bot_id,omitempty"`
	SessionID string `json:"session_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
}

// StartRecallTranscription starts Recall.ai bot for an interview
func (h *RecallAIHandler) StartRecallTranscription(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse request body
	var request StartRecallTranscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("[RecallAI] Error parsing request: %v", err)
		h.sendErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.SessionID == "" || request.MeetingURL == "" {
		h.sendErrorResponse(w, "session_id and meeting_url are required", http.StatusBadRequest)
		return
	}

	log.Printf("[RecallAI] Starting transcription for session %s, meeting: %s", request.SessionID, request.MeetingURL)

	// Create and start Recall.ai bot
	bot, err := h.recallAIService.StartRecallBotForInterview(ctx, request.SessionID, request.MeetingURL, "system")
	if err != nil {
		log.Printf("[RecallAI] Error starting bot: %v", err)
		h.sendErrorResponse(w, "Failed to start transcription bot: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Start real-time insights if service is available and bot configuration exists
	if h.realTimeInsightsService != nil {
		if err := h.startRealTimeInsightsForSession(ctx, request.SessionID); err != nil {
			log.Printf("[RecallAI] Warning: Failed to start real-time insights: %v", err)
			// Don't fail the whole operation, just log the warning
		}
	}

	// Return success response
	response := StartRecallTranscriptionResponse{
		Success:   true,
		BotID:     bot.ID,
		SessionID: request.SessionID,
		Status:    bot.Status,
		Message:   "Recall.ai bot created successfully and joining meeting",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// StopRecallTranscriptionRequest represents the request to stop transcription
type StopRecallTranscriptionRequest struct {
	BotID string `json:"bot_id"`
}

// StopRecallTranscription stops Recall.ai bot for an interview
func (h *RecallAIHandler) StopRecallTranscription(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)
	sessionID := vars["sessionID"]

	if sessionID == "" {
		h.sendErrorResponse(w, "session_id is required", http.StatusBadRequest)
		return
	}

	// Parse request body for bot ID
	var request StopRecallTranscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("[RecallAI] Error parsing request: %v", err)
		h.sendErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.BotID == "" {
		h.sendErrorResponse(w, "bot_id is required", http.StatusBadRequest)
		return
	}

	log.Printf("[RecallAI] Stopping transcription for session %s, bot: %s", sessionID, request.BotID)

	// Stop the bot
	err := h.recallAIService.StopRecallBotForInterview(ctx, sessionID, request.BotID)
	if err != nil {
		log.Printf("[RecallAI] Error stopping bot: %v", err)
		h.sendErrorResponse(w, "Failed to stop transcription bot: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success":    true,
		"session_id": sessionID,
		"bot_id":     request.BotID,
		"message":    "Recall.ai bot stopped successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetRecallTranscriptionStatusResponse represents the status response
type GetRecallTranscriptionStatusResponse struct {
	Success          bool    `json:"success"`
	SessionID        string  `json:"session_id"`
	InterviewID      string  `json:"interview_id"`
	IsActive         bool    `json:"is_active"`
	Provider         string  `json:"provider"`
	WordsTranscribed int     `json:"words_transcribed"`
	SpeakersDetected int     `json:"speakers_detected"`
	Confidence       float64 `json:"confidence"`
	Status           string  `json:"status"`
	TranscriptCount  int     `json:"transcript_count"`
	Message          string  `json:"message,omitempty"`
	Error            string  `json:"error,omitempty"`
}

// GetRecallTranscriptionStatus gets the status of a Recall.ai transcription
func (h *RecallAIHandler) GetRecallTranscriptionStatus(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	vars := mux.Vars(r)
	sessionID := vars["sessionID"]

	if sessionID == "" {
		h.sendErrorResponse(w, "session_id is required", http.StatusBadRequest)
		return
	}

	log.Printf("[RecallAI] Getting transcription status for session: %s", sessionID)

	// Try to find the interview session by interview_id first
	log.Printf("[RecallAI] Step 1: Attempting lookup by interview_id: %s", sessionID)
	interviewSession, err := h.db.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		log.Printf("[RecallAI] Step 1 failed: %v", err)
		// If not found by interview_id, try parsing as UUID and search by UUID
		if sessionUUID, parseErr := uuid.Parse(sessionID); parseErr == nil {
			log.Printf("[RecallAI] Step 2: Attempting lookup by UUID: %s", sessionUUID)
			pgSessionUUID := pgtype.UUID{Bytes: sessionUUID, Valid: true}
			interviewSession, err = h.db.GetInterviewSessionByID(ctx, pgSessionUUID)
			if err != nil {
				log.Printf("[RecallAI] Step 2 failed: %v", err)
				h.sendErrorResponse(w, "Session not found", http.StatusNotFound)
				return
			} else {
				log.Printf("[RecallAI] Step 2 success: Found session by UUID")
			}
		} else {
			log.Printf("[RecallAI] Step 2 skipped: UUID parse failed: %v", parseErr)
			h.sendErrorResponse(w, "Session not found", http.StatusNotFound)
			return
		}
	} else {
		log.Printf("[RecallAI] Step 1 success: Found session by interview_id")
	}

	// Get transcripts for this session
	transcripts, err := h.db.GetTranscriptsBySession(ctx, interviewSession.ID)
	if err != nil {
		log.Printf("[RecallAI] Error getting transcripts: %v", err)
		// Continue without transcripts
		transcripts = []db.InterviewTranscript{}
	}

	// Calculate stats
	totalWords := 0
	speakersDetected := make(map[string]bool)

	for _, transcript := range transcripts {
		// Use word count from database if available
		if transcript.WordCount.Valid {
			totalWords += int(transcript.WordCount.Int32)
		} else {
			// Fallback: simple word count estimation
			totalWords += len(transcript.Content) / 5
		}

		if transcript.SpeakerName.Valid && transcript.SpeakerName.String != "" {
			speakersDetected[transcript.SpeakerName.String] = true
		}
	}

	// Determine if transcription is active based on session status
	isActive := false
	status := "unknown"
	if interviewSession.Status.Valid {
		status = interviewSession.Status.String
		isActive = (status == "active" || status == "bot_joining" || status == "recording")
	}

	// Return status
	response := GetRecallTranscriptionStatusResponse{
		Success:          true,
		SessionID:        sessionID,
		InterviewID:      interviewSession.InterviewID,
		IsActive:         isActive,
		Provider:         "recall_ai",
		WordsTranscribed: totalWords,
		SpeakersDetected: len(speakersDetected),
		Confidence:       0.95, // Recall.ai generally has high confidence
		Status:           status,
		TranscriptCount:  len(transcripts),
		Message:          "Status retrieved successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// TestRecallConnection tests the Recall.ai API connection
func (h *RecallAIHandler) TestRecallConnection(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Test the connection
	err := h.recallAIService.TestConnection(ctx)
	if err != nil {
		log.Printf("[RecallAI] Connection test failed: %v", err)
		response := map[string]interface{}{
			"success":  false,
			"message":  "Recall.ai connection test failed: " + err.Error(),
			"provider": "recall_ai",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"message":  "Recall.ai service is configured and ready",
		"provider": "recall_ai",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ProcessRecallWebhook processes incoming webhooks from Recall.ai
func (h *RecallAIHandler) ProcessRecallWebhook(w http.ResponseWriter, r *http.Request) {
	log.Printf("[RecallAI] Received webhook: %s %s", r.Method, r.URL.Path)

	// Read the webhook payload
	body := make([]byte, r.ContentLength)
	_, err := r.Body.Read(body)
	if err != nil {
		log.Printf("[RecallAI] Error reading webhook body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("[RecallAI] Webhook payload: %s", string(body))

	// Parse the webhook payload
	ctx := context.Background()
	payload, err := h.recallAIService.ParseWebhookPayload(body)
	if err != nil {
		log.Printf("[RecallAI] Error parsing webhook payload: %v", err)
		http.Error(w, "Failed to parse webhook payload", http.StatusBadRequest)
		return
	}

	// Process different types of webhooks
	switch payload.Event {
	case "transcript.partial", "transcript.final":
		// Determine if this is a partial or final transcript
		isPartial := payload.Event == "transcript.partial"

		// Process the transcript
		err = h.recallAIService.ProcessTranscriptWebhook(ctx, payload, isPartial)
		if err != nil {
			log.Printf("[RecallAI] Error processing transcript webhook: %v", err)
			// Don't return error to Recall.ai - we want to keep receiving webhooks
		}

		log.Printf("[RecallAI] Successfully processed %s transcript webhook", payload.Event)

	case "bot.status_change":
		log.Printf("[RecallAI] Bot status change: %s", payload.Data.Bot.Status)
		// You could update bot status in database here if needed

	default:
		log.Printf("[RecallAI] Received unknown webhook event: %s", payload.Event)
	}

	// Always acknowledge receipt to Recall.ai
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// startRealTimeInsightsForSession starts real-time AI analysis for a session with bot-specific configuration
func (h *RecallAIHandler) startRealTimeInsightsForSession(ctx context.Context, sessionID string) error {
	// Get session details to find the bot configuration by session ID string
	session, err := h.db.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session details: %w", err)
	}

	// Get bot configuration for this session
	var botConfig *db.BotConfiguration
	if session.BotConfigurationID.Valid {
		botConfigData, err := h.db.GetBotConfigByID(ctx, session.BotConfigurationID)
		if err != nil {
			log.Printf("[RecallAI] Warning: Could not get bot configuration for bot %s: %v", session.BotConfigurationID.Bytes, err)
		} else {
			botConfig = &botConfigData
		}
	}

	// Convert bot configuration to insight config
	insightConfig := h.convertToInsightConfig(sessionID, botConfig)

	// Start real-time insights analysis
	if err := h.realTimeInsightsService.StartRealtimeAnalysis(sessionID, insightConfig); err != nil {
		return fmt.Errorf("failed to start real-time insights: %w", err)
	}

	log.Printf("[RecallAI] Started real-time insights for session %s with bot config: %s",
		sessionID, insightConfig.BotID)

	return nil
}

// convertToInsightConfig converts a bot configuration to BotInsightConfig for real-time insights
func (h *RecallAIHandler) convertToInsightConfig(sessionID string, botConfig *db.BotConfiguration) *services.BotInsightConfig {
	config := &services.BotInsightConfig{
		BotID:                   "default",
		SessionID:               sessionID,
		EnableRealTimeInsights:  true,
		InsightFrequencySeconds: 30,
		InsightThresholds:       make(map[string]float64),
		RealTimeInsightTypes:    []string{"engagement", "clarity"},
		AlertTriggers:           []services.AlertTrigger{},
		AutoSuggestActions:      false,
	}

	if botConfig != nil {
		config.BotID = uuid.UUID(botConfig.ID.Bytes).String()

		// Set thresholds based on bot purpose
		purpose := "meeting"
		if botConfig.BotPurpose.Valid {
			purpose = botConfig.BotPurpose.String
		}

		// Set purpose-specific insight types and thresholds
		switch purpose {
		case "sales":
			config.RealTimeInsightTypes = []string{"rapport", "objection_handling", "closing_signals", "pain_points"}
			config.InsightThresholds = map[string]float64{
				"rapport":            0.7,
				"objection_handling": 0.8,
				"closing_signals":    0.6,
			}
		case "interview":
			config.RealTimeInsightTypes = []string{"technical_skills", "communication", "problem_solving", "culture_fit"}
			config.InsightThresholds = map[string]float64{
				"technical_skills": 0.7,
				"communication":    0.6,
				"culture_fit":      0.5,
			}
		case "support":
			config.RealTimeInsightTypes = []string{"issue_resolution", "customer_satisfaction", "clarity", "empathy"}
			config.InsightThresholds = map[string]float64{
				"issue_resolution":      0.8,
				"customer_satisfaction": 0.7,
			}
		case "training":
			config.RealTimeInsightTypes = []string{"comprehension", "engagement", "knowledge_retention", "participation"}
			config.InsightThresholds = map[string]float64{
				"comprehension": 0.7,
				"engagement":    0.6,
			}
		default:
			config.RealTimeInsightTypes = []string{"engagement", "clarity", "participation"}
			config.InsightThresholds = map[string]float64{
				"engagement": 0.6,
				"clarity":    0.7,
			}
		}
	}

	return config
}

// sendErrorResponse sends a JSON error response
func (h *RecallAIHandler) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

// SetupRecallAIRoutes sets up the Recall.ai interview routes
func SetupRecallAIRoutes(router *mux.Router, handler *RecallAIHandler) {
	// Test connection
	router.HandleFunc("/api/interviews/recall/test", handler.TestRecallConnection).Methods("GET")

	// Start transcription
	router.HandleFunc("/api/interviews/recall/start", handler.StartRecallTranscription).Methods("POST")

	// Stop transcription
	router.HandleFunc("/api/interviews/recall/{sessionID}/stop", handler.StopRecallTranscription).Methods("POST")

	// Get transcription status
	router.HandleFunc("/api/interviews/recall/{sessionID}/status", handler.GetRecallTranscriptionStatus).Methods("GET")

	// Webhook endpoint
	router.HandleFunc("/api/webhooks/recall", handler.ProcessRecallWebhook).Methods("POST")

	log.Printf("[RecallAI] Interview API routes configured")
}
