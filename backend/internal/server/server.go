package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
	"github.com/theeufj/yourvideoagent/internal/handlers"
	"github.com/theeufj/yourvideoagent/internal/middleware"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type Server struct {
	config                 *config.Config
	database               *database.DB
	router                 *mux.Router
	recallService          *services.RecallService
	interviewService       *services.InterviewService
	webhookService         *services.WebhookService
	webhookHandler         *handlers.WebhookHandler
	websocketService       *services.WebSocketServiceImpl
	websocketHandler       *handlers.WebSocketHandler
	aiService              *services.AIService
	aiHandler              *handlers.AIHandler
	organizationService    *services.OrganizationService
	organizationHandler    *handlers.OrganizationHandler
	adminHandler           *handlers.AdminHandler
	authService            *services.AuthService
	authHandler            *handlers.AuthHandler
	stripeHandler          *handlers.StripeHandler
	emailService           *services.EmailService
	billingService         *services.BillingService
	botConfigHandler       *handlers.BotConfigurationHandler
	emailMonitoringService *services.EmailMonitoringService
}

func NewServer(cfg *config.Config, database *database.DB) *Server {
	// Initialize email service first
	emailSvc, err := services.NewEmailService(
		database.Pool,
		cfg.Email.AWSRegion,
		cfg.Email.FromEmail,
		cfg.Email.FromName,
	)
	if err != nil {
		log.Printf("Failed to initialize email service: %v", err)
		emailSvc = nil // Continue without email service
	}

	// Initialize other services
	recallSvc := services.NewRecallService(cfg)
	interviewSvc := services.NewInterviewService(database.Queries, recallSvc, cfg)
	websocketSvc := services.NewWebSocketService()
	webhookSvc := services.NewWebhookService(database.Queries, recallSvc)
	organizationSvc := services.NewOrganizationService(database.Queries)
	authSvc := services.NewAuthService(database.Queries, emailSvc, cfg.JWT.Secret, cfg.JWT.TokenDuration)

	// Initialize billing service
	billingSvc := services.NewBillingService(database.Pool, emailSvc)

	// Initialize AI service
	aiSvc, err := services.NewAIService(cfg.AI.GeminiAPIKey, database.Queries)
	if err != nil {
		log.Printf("Failed to initialize AI service: %v", err)
		// Continue without AI service for now
		aiSvc = nil
	}

	// Connect services
	if aiSvc != nil {
		aiSvc.SetWebSocketService(websocketSvc)
		webhookSvc.SetAIService(aiSvc)
	}
	webhookSvc.SetWebSocketService(websocketSvc)

	// Initialize handlers
	webhookHandler := handlers.NewWebhookHandler(webhookSvc)
	websocketHandler := handlers.NewWebSocketHandler(websocketSvc)
	organizationHandler := handlers.NewOrganizationHandler(organizationSvc)
	adminHandler := handlers.NewAdminHandler(organizationSvc)
	authHandler := handlers.NewAuthHandler(authSvc)
	stripeHandler := handlers.NewStripeHandler(cfg.Stripe.WebhookSecret, emailSvc, billingSvc)

	// Initialize email monitoring service
	emailMonitoringSvc := services.NewEmailMonitoringService(cfg.Email.EncryptionKey)
	botConfigHandler := handlers.NewBotConfigurationHandler()

	var aiHandler *handlers.AIHandler
	if aiSvc != nil {
		aiHandler = handlers.NewAIHandler(aiSvc)
	}

	s := &Server{
		config:                 cfg,
		database:               database,
		router:                 mux.NewRouter(),
		recallService:          recallSvc,
		interviewService:       interviewSvc,
		webhookService:         webhookSvc,
		webhookHandler:         webhookHandler,
		websocketService:       websocketSvc,
		websocketHandler:       websocketHandler,
		aiService:              aiSvc,
		aiHandler:              aiHandler,
		organizationService:    organizationSvc,
		organizationHandler:    organizationHandler,
		adminHandler:           adminHandler,
		authService:            authSvc,
		authHandler:            authHandler,
		stripeHandler:          stripeHandler,
		emailService:           emailSvc,
		billingService:         billingSvc,
		botConfigHandler:       botConfigHandler,
		emailMonitoringService: emailMonitoringSvc,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	// Logging middleware
	s.router.Use(middleware.LoggingMiddleware)

	// CORS middleware
	s.router.Use(middleware.CORSMiddleware)

	// Recovery middleware
	s.router.Use(middleware.RecoveryMiddleware)

	// Organization detection middleware (for white-label)
	s.router.Use(middleware.TenantMiddleware(s.organizationService))
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.HandleFunc("/health", s.healthCheckHandler).Methods("GET")

	// API routes
	api := s.router.PathPrefix("/api").Subrouter()

	// Public routes (no authentication required)
	public := api.PathPrefix("/public").Subrouter()
	public.HandleFunc("/organizations/{domain}/info", s.getOrganizationInfoHandler).Methods("GET", "OPTIONS")

	// Authentication routes (public)
	auth := api.PathPrefix("/auth").Subrouter()
	auth.HandleFunc("/register", s.authHandler.Register).Methods("POST", "OPTIONS")
	auth.HandleFunc("/login", s.authHandler.Login).Methods("POST", "OPTIONS")
	auth.HandleFunc("/refresh", s.authHandler.RefreshToken).Methods("POST", "OPTIONS")
	auth.HandleFunc("/logout", s.authHandler.Logout).Methods("POST", "OPTIONS")

	// Stripe routes (public)
	stripe := api.PathPrefix("/stripe").Subrouter()
	stripe.HandleFunc("/plans", s.stripeHandler.GetPlans).Methods("GET", "OPTIONS")
	stripe.HandleFunc("/webhook", s.stripeHandler.HandleWebhook).Methods("POST", "OPTIONS")

	// Protected Stripe routes (require authentication)
	stripeProtected := api.PathPrefix("/stripe").Subrouter()
	stripeProtected.Use(middleware.AuthenticationMiddleware(s.authService))
	stripeProtected.HandleFunc("/checkout-session", s.stripeHandler.CreateCheckoutSession).Methods("POST", "OPTIONS")
	stripeProtected.HandleFunc("/subscription", s.stripeHandler.GetCurrentSubscription).Methods("GET", "OPTIONS")
	stripeProtected.HandleFunc("/subscription/{subscriptionId}", s.stripeHandler.UpdateSubscription).Methods("PUT", "OPTIONS")
	stripeProtected.HandleFunc("/subscription/{subscriptionId}/cancel", s.stripeHandler.CancelSubscription).Methods("POST", "OPTIONS")
	stripeProtected.HandleFunc("/billing-history", s.stripeHandler.GetBillingHistory).Methods("GET", "OPTIONS")
	stripeProtected.HandleFunc("/payment-methods", s.stripeHandler.GetPaymentMethods).Methods("GET", "OPTIONS")
	stripeProtected.HandleFunc("/customer-portal", s.stripeHandler.GetCustomerPortalURL).Methods("POST", "OPTIONS")

	// Organization routes (public for development)
	organizations := api.PathPrefix("/organizations").Subrouter()
	organizations.HandleFunc("/{id}", s.organizationHandler.GetOrganization).Methods("GET", "OPTIONS")
	organizations.HandleFunc("/by-slug/{slug}", s.organizationHandler.GetOrganizationBySlug).Methods("GET", "OPTIONS")
	organizations.HandleFunc("/by-domain/{domain}", s.organizationHandler.GetOrganizationByDomain).Methods("GET", "OPTIONS")
	organizations.HandleFunc("/{id}", s.organizationHandler.UpdateOrganization).Methods("PUT", "OPTIONS")
	organizations.HandleFunc("/{id}/branding", s.organizationHandler.UpdateBranding).Methods("PUT", "OPTIONS")

	// Bot configuration routes
	botConfig := organizations.PathPrefix("/bot-config").Subrouter()
	botConfig.HandleFunc("", s.botConfigHandler.GetBotConfiguration).Methods("GET", "OPTIONS")
	botConfig.HandleFunc("", s.botConfigHandler.CreateBotConfiguration).Methods("POST", "OPTIONS")
	botConfig.HandleFunc("", s.botConfigHandler.UpdateBotConfiguration).Methods("PUT", "OPTIONS")
	botConfig.HandleFunc("", s.botConfigHandler.DeleteBotConfiguration).Methods("DELETE", "OPTIONS")
	botConfig.HandleFunc("/test", s.botConfigHandler.TestBotConnection).Methods("POST", "OPTIONS")
	botConfig.HandleFunc("/stats", s.botConfigHandler.GetEmailStats).Methods("GET", "OPTIONS")
	botConfig.HandleFunc("/logs", s.botConfigHandler.GetEmailLogs).Methods("GET", "OPTIONS")

	// Admin routes (public for development)
	admin := api.PathPrefix("/admin").Subrouter()
	admin.HandleFunc("/stats", s.adminHandler.GetAdminStats).Methods("GET", "OPTIONS")
	admin.HandleFunc("/organizations", s.adminHandler.ListOrganizations).Methods("GET", "OPTIONS")
	admin.HandleFunc("/organizations", s.adminHandler.CreateOrganization).Methods("POST", "OPTIONS")

	// Webhook routes (no authentication, but should verify webhook signatures in production)
	webhooks := api.PathPrefix("/webhooks").Subrouter()
	webhooks.HandleFunc("/recall/transcript", s.webhookHandler.HandleRecallWebhook).Methods("POST", "OPTIONS")
	webhooks.HandleFunc("/recall/health", s.webhookHandler.HandleWebhookHealth).Methods("GET", "OPTIONS")

	// WebSocket routes (for real-time updates)
	ws := api.PathPrefix("/ws").Subrouter()
	ws.HandleFunc("/connect", s.websocketHandler.HandleWebSocket).Methods("GET", "OPTIONS")
	ws.HandleFunc("/health", s.websocketHandler.HandleWebSocketHealth).Methods("GET", "OPTIONS")

	// For development - make interview routes public (no authentication)
	if s.config.IsDevelopment() {
		// Interview session routes (public for development)
		interviews := api.PathPrefix("/interviews").Subrouter()
		interviews.HandleFunc("", s.createInterviewSessionHandler).Methods("POST", "OPTIONS")
		interviews.HandleFunc("", s.listInterviewSessionsHandler).Methods("GET", "OPTIONS")
		interviews.HandleFunc("/{id}", s.getInterviewSessionHandler).Methods("GET", "OPTIONS")
		interviews.HandleFunc("/{id}/start", s.startInterviewHandler).Methods("POST", "OPTIONS")
		interviews.HandleFunc("/{id}/stop", s.stopInterviewHandler).Methods("POST", "OPTIONS")
		interviews.HandleFunc("/{id}/status", s.getInterviewStatusHandler).Methods("GET", "OPTIONS")
		interviews.HandleFunc("/{id}/transcripts", s.getInterviewTranscriptsHandler).Methods("GET", "OPTIONS")

		// Organization routes (public for development)
		api.HandleFunc("/organizations/current", s.getCurrentOrganizationHandler).Methods("GET", "OPTIONS")
		api.HandleFunc("/organizations/current", s.updateCurrentOrganizationHandler).Methods("PUT", "OPTIONS")

		// AI routes (public for development)
		if s.aiHandler != nil {
			ai := api.PathPrefix("/ai").Subrouter()
			ai.HandleFunc("/insights/{sessionId}", s.aiHandler.GetSessionInsights).Methods("GET", "OPTIONS")
			ai.HandleFunc("/insights/{sessionId}/type/{type}", s.aiHandler.GetInsightsByType).Methods("GET", "OPTIONS")
			ai.HandleFunc("/summary/{sessionId}", s.aiHandler.GenerateInterviewSummary).Methods("POST", "OPTIONS")
			ai.HandleFunc("/config/{sessionId}", s.aiHandler.ConfigureCallContext).Methods("POST", "OPTIONS")
			ai.HandleFunc("/goals/{sessionId}", s.aiHandler.SetAnalysisGoals).Methods("POST", "OPTIONS")
		}

		// Bot management routes (public for development)
		bot := api.PathPrefix("/bot").Subrouter()
		bot.HandleFunc("/start", s.startBotHandler).Methods("POST", "OPTIONS")
		bot.HandleFunc("/stop", s.stopBotHandler).Methods("POST", "OPTIONS")
		bot.HandleFunc("/status/{sessionId}", s.getBotStatusHandler).Methods("GET", "OPTIONS")
	} else {
		// Protected routes (require authentication in production)
		protected := api.PathPrefix("").Subrouter()
		protected.Use(middleware.AuthenticationMiddleware(s.authService))

		// Organization-specific routes
		protected.HandleFunc("/organizations/current", s.getCurrentOrganizationHandler).Methods("GET")
		protected.HandleFunc("/organizations/current", s.updateCurrentOrganizationHandler).Methods("PUT")

		// Interview session routes
		interviews := protected.PathPrefix("/interviews").Subrouter()
		interviews.HandleFunc("", s.createInterviewSessionHandler).Methods("POST")
		interviews.HandleFunc("", s.listInterviewSessionsHandler).Methods("GET")
		interviews.HandleFunc("/{id}", s.getInterviewSessionHandler).Methods("GET")
		interviews.HandleFunc("/{id}/start", s.startInterviewHandler).Methods("POST")
		interviews.HandleFunc("/{id}/stop", s.stopInterviewHandler).Methods("POST")
		interviews.HandleFunc("/{id}/status", s.getInterviewStatusHandler).Methods("GET")
		interviews.HandleFunc("/{id}/transcripts", s.getInterviewTranscriptsHandler).Methods("GET")

		// AI routes (protected in production)
		if s.aiHandler != nil {
			ai := protected.PathPrefix("/ai").Subrouter()
			ai.HandleFunc("/insights/{sessionId}", s.aiHandler.GetSessionInsights).Methods("GET")
			ai.HandleFunc("/insights/{sessionId}/type/{type}", s.aiHandler.GetInsightsByType).Methods("GET")
			ai.HandleFunc("/summary/{sessionId}", s.aiHandler.GenerateInterviewSummary).Methods("POST")
			ai.HandleFunc("/config/{sessionId}", s.aiHandler.ConfigureCallContext).Methods("POST")
			ai.HandleFunc("/goals/{sessionId}", s.aiHandler.SetAnalysisGoals).Methods("POST")
		}
	}

	// WebSocket endpoint for real-time updates
	s.router.HandleFunc("/ws/interview/{sessionId}", s.handleWebSocketConnection).Methods("GET")

	// Static file serving (for frontend in production)
	if !s.config.IsDevelopment() {
		s.router.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))
	}
}

func (s *Server) ListenAndServe() error {
	log.Printf("🚀 YourVideoAgent server starting on port %s", s.config.Port)
	log.Printf("🌍 Environment: %s", s.config.Environment)
	log.Printf("📡 Webhook URL: %s", s.config.RecallAI.WebhookURL)

	server := &http.Server{
		Addr:         ":" + s.config.Port,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server.ListenAndServe()
}

// Health check handler
func (s *Server) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "ok",
		"service":   "yourvideoagent",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Placeholder handlers - will be implemented in subsequent steps
func (s *Server) getOrganizationInfoHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	org, err := s.organizationService.GetOrganizationByDomain(r.Context(), domain)
	if err != nil {
		// Return default organization info
		org = &services.OrganizationConfig{
			ID:   "default",
			Name: "YourVideoAgent",
			Slug: "yourvideoagent",
			Branding: &services.BrandingConfig{
				PlatformName: "YourVideoAgent",
				BrandColors: map[string]interface{}{
					"primary": "#3b82f6",
				},
			},
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(org)
}

func (s *Server) getCurrentOrganizationHandler(w http.ResponseWriter, r *http.Request) {
	tenant, ok := middleware.GetTenantFromContext(r.Context())
	if !ok {
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tenant.Organization)
}

func (s *Server) updateCurrentOrganizationHandler(w http.ResponseWriter, r *http.Request) {
	tenant, ok := middleware.GetTenantFromContext(r.Context())
	if !ok {
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	var updates services.OrganizationConfig
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// In a real implementation, you'd update the organization
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tenant.Organization)
}

func (s *Server) createInterviewSessionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Body == nil {
		http.Error(w, "Request body is required", http.StatusBadRequest)
		return
	}

	var req services.CreateInterviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get organization from context (set by middleware)
	if tenant, ok := middleware.GetTenantFromContext(r.Context()); ok {
		req.OrganizationID = uuid.MustParse(tenant.OrganizationID)
	}

	// For now, use a placeholder user ID - in production this would come from authentication
	req.UserID = uuid.New()

	interview, err := s.interviewService.CreateInterview(r.Context(), &req)
	if err != nil {
		log.Printf("Failed to create interview: %v", err)
		http.Error(w, "Failed to create interview", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(interview)
}

func (s *Server) listInterviewSessionsHandler(w http.ResponseWriter, r *http.Request) {
	// Get organization from context (optional for development)
	tenant, ok := middleware.GetTenantFromContext(r.Context())
	var orgID uuid.UUID
	if ok && tenant.OrganizationID != "" {
		// Convert string to uuid.UUID
		var err error
		orgID, err = uuid.Parse(tenant.OrganizationID)
		if err != nil {
			orgID = uuid.Nil
		}
	} else {
		// For development without organization context, use nil UUID
		orgID = uuid.Nil
	}

	// Get pagination parameters
	limit := int32(20) // Default limit
	offset := int32(0) // Default offset

	interviews, err := s.interviewService.ListInterviews(r.Context(), orgID, limit, offset)
	if err != nil {
		log.Printf("Failed to list interviews: %v", err)
		http.Error(w, "Failed to list interviews", http.StatusInternalServerError)
		return
	}

	// Return a proper response structure
	response := map[string]interface{}{
		"sessions": interviews,
		"total":    len(interviews),
		"limit":    limit,
		"offset":   offset,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) getInterviewSessionHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	interview, err := s.interviewService.GetInterviewStatus(r.Context(), sessionID)
	if err != nil {
		log.Printf("Failed to get interview: %v", err)
		http.Error(w, "Failed to get interview", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(interview)
}

func (s *Server) startInterviewHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	interview, err := s.interviewService.StartInterview(r.Context(), sessionID)
	if err != nil {
		log.Printf("Failed to start interview: %v", err)
		http.Error(w, "Failed to start interview", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(interview)
}

func (s *Server) stopInterviewHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	if err := s.interviewService.StopInterview(r.Context(), sessionID); err != nil {
		log.Printf("Failed to stop interview: %v", err)
		http.Error(w, "Failed to stop interview", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "stopped"})
}

func (s *Server) getInterviewStatusHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	interview, err := s.interviewService.GetInterviewStatus(r.Context(), sessionID)
	if err != nil {
		log.Printf("Failed to get interview status: %v", err)
		http.Error(w, "Failed to get interview status", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(interview)
}

func (s *Server) getInterviewTranscriptsHandler(w http.ResponseWriter, r *http.Request) {
	// Implementation in interview management step
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	json.NewEncoder(w).Encode(map[string]string{"message": "Not implemented yet"})
}

func (s *Server) handleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	// Add session ID to query parameters for the handler
	q := r.URL.Query()
	q.Set("session_id", sessionID)
	r.URL.RawQuery = q.Encode()

	// Delegate to WebSocket handler
	s.websocketHandler.HandleWebSocket(w, r)
}

// Bot management handlers
func (s *Server) startBotHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID  string `json:"session_id"`
		MeetingURL string `json:"meeting_url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create bot request payload for Recall.ai
	botPayload := map[string]interface{}{
		"meeting_url": req.MeetingURL,
		"bot_name":    "YourVideoAgent Bot",
		"transcription_options": map[string]interface{}{
			"provider": "deepgram",
		},
		"chat": map[string]interface{}{
			"on_bot_join": map[string]string{
				"message": "Hello! I'm here to record this interview session.",
			},
		},
	}

	payloadBytes, _ := json.Marshal(botPayload)

	// Make request to Recall.ai API
	client := &http.Client{Timeout: 30 * time.Second}
	recallReq, err := http.NewRequest("POST", "https://api.recall.ai/api/v1/bot", bytes.NewBuffer(payloadBytes))
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	recallReq.Header.Set("Content-Type", "application/json")
	recallReq.Header.Set("Authorization", "Token "+s.config.RecallAI.APIKey)

	resp, err := client.Do(recallReq)
	if err != nil {
		http.Error(w, "Failed to start bot", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var botResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&botResponse); err != nil {
		http.Error(w, "Failed to parse response", http.StatusInternalServerError)
		return
	}

	// Store bot ID in session if successful
	if botID, ok := botResponse["id"].(string); ok && resp.StatusCode == 201 {
		// TODO: Store bot ID in database with session
		log.Printf("Bot started for session %s with ID: %s", req.SessionID, botID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	json.NewEncoder(w).Encode(botResponse)
}

func (s *Server) stopBotHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotID string `json:"bot_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Make request to Recall.ai API to stop bot
	client := &http.Client{Timeout: 30 * time.Second}
	recallReq, err := http.NewRequest("DELETE", fmt.Sprintf("https://api.recall.ai/api/v1/bot/%s", req.BotID), nil)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	recallReq.Header.Set("Authorization", "Token "+s.config.RecallAI.APIKey)

	resp, err := client.Do(recallReq)
	if err != nil {
		http.Error(w, "Failed to stop bot", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	if resp.StatusCode == 204 {
		json.NewEncoder(w).Encode(map[string]string{"message": "Bot stopped successfully"})
	} else {
		var errorResponse map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorResponse)
		json.NewEncoder(w).Encode(errorResponse)
	}
}

func (s *Server) getBotStatusHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	// TODO: Implement bot status lookup from database
	// For now, return a placeholder response

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"session_id": sessionID,
		"status":     "unknown",
		"message":    "Bot status lookup not implemented yet",
	})
}
