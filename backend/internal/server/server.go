package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
	"github.com/theeufj/yourvideoagent/internal/handlers"
	"github.com/theeufj/yourvideoagent/internal/middleware"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type Server struct {
	config                  *config.Config
	database                *database.DB
	router                  *mux.Router
	recallService           *services.RecallService
	interviewService        *services.InterviewService
	webhookService          *services.WebhookService
	webhookHandler          *handlers.WebhookHandler
	websocketService        *services.WebSocketServiceImpl
	websocketHandler        *handlers.WebSocketHandler
	aiService               *services.AIService
	aiHandler               *handlers.AIHandler
	organizationService     *services.OrganizationService
	organizationHandler     *handlers.OrganizationHandler
	adminHandler            *handlers.AdminHandler
	authService             *services.AuthService
	authHandler             *handlers.AuthHandler
	stripeHandler           *handlers.StripeHandler
	emailService            *services.EmailService
	billingService          *services.BillingService
	jobService              *services.JobService
	apiKeyHandler           *handlers.APIKeyHandler
	botConfigHandler        *handlers.BotConfigurationHandler
	emailMonitoringService  *services.EmailMonitoringService
	realTimeInsightsService *services.RealTimeInsightsService
	realTimeInsightsHandler *handlers.RealTimeInsightsHandler
	subscriptionMiddleware  *middleware.SubscriptionMiddleware
	sharedEmailHandler      *handlers.SharedEmailHandler
	recallAIHandler         *handlers.RecallAIHandler
}

func NewServer(cfg *config.Config, database *database.DB) *Server {
	log.Println("🏗️  Initializing services...")

	// Initialize email service first
	log.Println("📧 Initializing email service...")
	emailSvc, err := services.NewEmailService(
		database.Pool,
		cfg.Email.AWSRegion,
		cfg.Email.FromEmail,
		cfg.Email.FromName,
	)
	if err != nil {
		log.Printf("⚠️  Failed to initialize email service: %v", err)
		emailSvc = nil // Continue without email service
	} else {
		log.Println("✅ Email service initialized")
	}

	// Initialize other services
	log.Println("🔄 Initializing recall service...")
	recallSvc := services.NewRecallService(cfg)
	log.Println("✅ Recall service initialized")

	// Initialize RecallAI interview service
	log.Println("🔄 Initializing recall AI interview service...")
	recallAIInterviewSvc := services.NewRecallAIInterviewService(cfg, database.Queries)
	log.Println("✅ RecallAI interview service initialized")

	log.Println("🔌 Initializing websocket service...")
	websocketSvc := services.NewWebSocketService()
	log.Println("✅ WebSocket service initialized")

	log.Println("🪝 Initializing webhook service...")
	webhookSvc := services.NewWebhookService(database.Queries, recallSvc)
	log.Println("✅ Webhook service initialized")

	log.Println("🏢 Initializing organization service...")
	organizationSvc := services.NewOrganizationService(database.Queries)
	log.Println("✅ Organization service initialized")

	// Initialize billing service first
	log.Println("� Initializing billing service...")
	billingSvc := services.NewBillingService(database.Pool, emailSvc, cfg.Stripe.SecretKey)
	log.Println("✅ Billing service initialized")

	log.Println("� Initializing auth service...")
	authSvc := services.NewAuthService(database.Queries, emailSvc, billingSvc, cfg.JWT.Secret, cfg.JWT.TokenDuration)
	log.Println("✅ Auth service initialized")

	log.Println("🎤 Initializing interview service...")
	interviewSvc := services.NewInterviewService(database.Queries, recallSvc, billingSvc, cfg)
	log.Println("✅ Interview service initialized")

	// Initialize AI service
	log.Println("🤖 Initializing AI service...")
	aiSvc, err := services.NewAIService(cfg.AI.GeminiAPIKey, database.Queries)
	if err != nil {
		log.Printf("⚠️  Failed to initialize AI service: %v", err)
		// Continue without AI service for now
		aiSvc = nil
	} else {
		log.Println("✅ AI service initialized")
	}

	// Initialize job service
	log.Println("⚙️  Initializing job service...")
	jobSvc, err := services.NewJobService(database.Pool, emailSvc, billingSvc, interviewSvc)
	if err != nil {
		log.Printf("⚠️  Failed to initialize job service: %v", err)
		return nil
	}
	log.Println("✅ Job service initialized")

	// Connect services
	log.Println("🔗 Connecting services...")
	if aiSvc != nil {
		aiSvc.SetWebSocketService(websocketSvc)
		webhookSvc.SetAIService(aiSvc)
	}
	webhookSvc.SetWebSocketService(websocketSvc)

	// Initialize real-time insights service
	log.Println("⚡ Initializing real-time insights service...")
	realTimeInsightsService := services.NewRealTimeInsightsService(aiSvc, websocketSvc)
	log.Println("✅ Real-time insights service initialized")

	// Connect real-time insights to webhook service
	webhookSvc.SetRealTimeInsightsService(realTimeInsightsService)
	log.Println("✅ Services connected")

	// Initialize handlers
	log.Println("🎯 Initializing handlers...")
	webhookHandler := handlers.NewWebhookHandler(webhookSvc)
	websocketHandler := handlers.NewWebSocketHandler(websocketSvc)
	websocketHandler.SetAuthService(authSvc) // Add auth service for token validation
	organizationHandler := handlers.NewOrganizationHandler(organizationSvc)
	adminHandler := handlers.NewAdminHandler(organizationSvc)
	authHandler := handlers.NewAuthHandler(authSvc, billingSvc)
	stripeHandler := handlers.NewStripeHandler(cfg.Stripe.WebhookSecret, emailSvc, billingSvc)

	// Initialize API key handler
	apiKeyHandler := handlers.NewAPIKeyHandler(organizationSvc)

	// Initialize email monitoring service
	emailMonitoringSvc := services.NewEmailMonitoringService(cfg.Email.EncryptionKey, database.Queries, database.Pool, jobSvc, interviewSvc, aiSvc)
	botConfigHandler, err := handlers.NewBotConfigurationHandler(database.Queries, emailMonitoringSvc, cfg.Email.EncryptionKey)
	if err != nil {
		log.Printf("⚠️  Failed to create bot configuration handler: %v", err)
		return nil
	}

	var aiHandler *handlers.AIHandler
	if aiSvc != nil {
		aiHandler = handlers.NewAIHandler(aiSvc)
	}

	// Initialize real-time insights handler
	var realTimeInsightsHandler *handlers.RealTimeInsightsHandler
	if realTimeInsightsService != nil {
		realTimeInsightsHandler = handlers.NewRealTimeInsightsHandler(realTimeInsightsService)
	}

	// Initialize RecallAI interview handler
	recallAIHandler := handlers.NewRecallAIHandler(recallAIInterviewSvc, database.Queries, realTimeInsightsService)

	// Initialize shared email handler
	sharedEmailHandler, err := handlers.NewSharedEmailHandler(database.Queries, cfg.Email.EncryptionKey)
	if err != nil {
		log.Printf("⚠️  Failed to create shared email handler: %v", err)
		return nil
	}

	log.Println("✅ All handlers initialized")

	// Initialize subscription middleware
	subscriptionMiddleware := middleware.NewSubscriptionMiddleware(database.Pool)

	s := &Server{
		config:                  cfg,
		database:                database,
		router:                  mux.NewRouter(),
		recallService:           recallSvc,
		interviewService:        interviewSvc,
		webhookService:          webhookSvc,
		webhookHandler:          webhookHandler,
		websocketService:        websocketSvc,
		websocketHandler:        websocketHandler,
		aiService:               aiSvc,
		aiHandler:               aiHandler,
		organizationService:     organizationSvc,
		organizationHandler:     organizationHandler,
		adminHandler:            adminHandler,
		authService:             authSvc,
		authHandler:             authHandler,
		stripeHandler:           stripeHandler,
		emailService:            emailSvc,
		billingService:          billingSvc,
		jobService:              jobSvc,
		apiKeyHandler:           apiKeyHandler,
		botConfigHandler:        botConfigHandler,
		emailMonitoringService:  emailMonitoringSvc,
		realTimeInsightsService: realTimeInsightsService,
		realTimeInsightsHandler: realTimeInsightsHandler,
		subscriptionMiddleware:  subscriptionMiddleware,
		sharedEmailHandler:      sharedEmailHandler,
		recallAIHandler:         recallAIHandler,
	}
	log.Println("✅ Server struct created")

	log.Println("🔧 Setting up middleware...")
	s.setupMiddleware()
	log.Println("✅ Middleware configured")

	log.Println("🛣️  Setting up routes...")
	s.setupRoutes()
	log.Println("✅ Routes configured")

	// Start email monitoring service
	log.Println("📧 Starting email monitoring service...")
	go emailMonitoringSvc.StartMonitoring()
	log.Println("✅ Email monitoring service started")

	// Start job service
	log.Println("⚙️  Starting job service...")
	go func() {
		if err := jobSvc.Start(context.Background()); err != nil {
			log.Printf("❌ Failed to start job service: %v", err)
		}
	}()
	log.Println("✅ Job service started")

	log.Println("✅ Server initialization complete")
	return s
}

func (s *Server) setupMiddleware() {
	// NOTE: WebSocket routes are handled separately to avoid middleware conflicts

	// Logging middleware
	s.router.Use(middleware.LoggingMiddleware)

	// CORS middleware
	s.router.Use(middleware.CORSMiddleware)

	// Recovery middleware
	s.router.Use(middleware.RecoveryMiddleware)

	// NOTE: Authentication middleware is now applied per-route basis, not globally
	// This allows public routes like /auth/register and /auth/login to work without authentication

	// Organization detection middleware (for white-label)
	s.router.Use(middleware.TenantMiddleware(s.organizationService, s.authService))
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
	auth.HandleFunc("/forgot-password", s.authHandler.ForgotPassword).Methods("POST", "OPTIONS")
	auth.HandleFunc("/reset-password", s.authHandler.ResetPassword).Methods("POST", "OPTIONS")
	auth.HandleFunc("/verify-email/{token}", s.authHandler.VerifyEmail).Methods("GET", "OPTIONS")
	auth.HandleFunc("/request-verification", s.authHandler.RequestEmailVerification).Methods("POST", "OPTIONS")
	auth.HandleFunc("/subscription-plans", s.authHandler.GetSubscriptionPlans).Methods("GET", "OPTIONS")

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

	// API Key management routes (protected and requires active subscription)
	apiKeysProtected := api.PathPrefix("/api-keys").Subrouter()
	apiKeysProtected.Use(middleware.AuthenticationMiddleware(s.authService))
	apiKeysProtected.Use(s.subscriptionMiddleware.RequireActiveSubscription)
	s.apiKeyHandler.RegisterRoutes(apiKeysProtected)

	// Bot configuration routes - MUST be registered BEFORE generic organization routes to avoid conflicts
	log.Println("🛣️  Setting up bot configuration routes under /organizations/bot-config")
	botConfigRoutes := api.PathPrefix("/organizations/bot-config").Subrouter()

	// Add debug middleware to see if requests reach this subrouter
	botConfigRoutes.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("🔍 BotConfig Subrouter: %s %s reached bot config subrouter", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	})

	botConfigRoutes.Use(middleware.AuthenticationMiddleware(s.authService))

	botConfigRoutes.HandleFunc("/debug", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("🔍 Debug route hit: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Bot config routes are working"))
	}).Methods("GET", "POST", "PUT", "DELETE", "OPTIONS")
	log.Println("✅ Registered DEBUG /api/organizations/bot-config/debug -> Debug handler")

	botConfigRoutes.HandleFunc("", s.botConfigHandler.GetBotConfiguration).Methods("GET", "OPTIONS")
	log.Println("✅ Registered GET /api/organizations/bot-config -> GetBotConfiguration")

	botConfigRoutes.HandleFunc("", s.botConfigHandler.CreateBotConfiguration).Methods("POST", "OPTIONS")
	log.Println("✅ Registered POST /api/organizations/bot-config -> CreateBotConfiguration")

	botConfigRoutes.HandleFunc("", s.botConfigHandler.UpdateBotConfiguration).Methods("PUT", "OPTIONS")
	log.Println("✅ Registered PUT /api/organizations/bot-config -> UpdateBotConfiguration")

	botConfigRoutes.HandleFunc("/{id}", s.botConfigHandler.DeleteBotConfiguration).Methods("DELETE", "OPTIONS")
	log.Println("✅ Registered DELETE /api/organizations/bot-config/{id} -> DeleteBotConfiguration")

	botConfigRoutes.HandleFunc("/test", s.botConfigHandler.TestBotConnection).Methods("POST", "OPTIONS")
	log.Println("✅ Registered POST /api/organizations/bot-config/test -> TestBotConnection")

	botConfigRoutes.HandleFunc("/stats", s.botConfigHandler.GetEmailStats).Methods("GET", "OPTIONS")
	log.Println("✅ Registered GET /api/organizations/bot-config/stats -> GetEmailStats")

	botConfigRoutes.HandleFunc("/logs", s.botConfigHandler.GetEmailLogs).Methods("GET", "OPTIONS")
	log.Println("✅ Registered GET /api/organizations/bot-config/logs -> GetEmailLogs")

	// Bot template routes
	botTemplateRoutes := api.PathPrefix("/bot-templates").Subrouter()
	botTemplateRoutes.Use(middleware.AuthenticationMiddleware(s.authService))
	botTemplateRoutes.HandleFunc("", s.botConfigHandler.GetBotTemplates).Methods("GET", "OPTIONS")
	log.Println("✅ Registered GET /api/bot-templates -> GetBotTemplates")
	botTemplateRoutes.HandleFunc("/{id}", s.botConfigHandler.GetBotTemplate).Methods("GET", "OPTIONS")
	log.Println("✅ Registered GET /api/bot-templates/{id} -> GetBotTemplate")

	// Bot from template creation route
	botConfigRoutes.HandleFunc("/from-template", s.botConfigHandler.CreateBotFromTemplate).Methods("POST", "OPTIONS")
	log.Println("✅ Registered POST /api/organizations/bot-config/from-template -> CreateBotFromTemplate")

	log.Println("✅ Bot configuration routes registered")

	// Shared email routes (protected)
	sharedEmailRoutes := api.PathPrefix("/shared-email-accounts").Subrouter()
	sharedEmailRoutes.Use(middleware.AuthenticationMiddleware(s.authService))
	s.sharedEmailHandler.RegisterRoutes(sharedEmailRoutes)
	log.Println("✅ Shared email routes registered")

	// Organization routes (some need protection)
	organizations := api.PathPrefix("/organizations").Subrouter()
	// Public organization routes (no auth needed)
	organizations.HandleFunc("/{id}", s.organizationHandler.GetOrganization).Methods("GET", "OPTIONS")
	organizations.HandleFunc("/by-slug/{slug}", s.organizationHandler.GetOrganizationBySlug).Methods("GET", "OPTIONS")
	organizations.HandleFunc("/by-domain/{domain}", s.organizationHandler.GetOrganizationByDomain).Methods("GET", "OPTIONS")

	// Protected organization routes (need auth)
	organizationsProtected := organizations.PathPrefix("").Subrouter()
	organizationsProtected.Use(middleware.AuthenticationMiddleware(s.authService))
	organizationsProtected.HandleFunc("/{id}", s.organizationHandler.UpdateOrganization).Methods("PUT", "OPTIONS")
	organizationsProtected.HandleFunc("/{id}/branding", s.organizationHandler.UpdateBranding).Methods("PUT", "OPTIONS")

	// Admin routes (should be protected)
	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(middleware.AuthenticationMiddleware(s.authService))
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

		// Real-time insights routes (public for development)
		if s.realTimeInsightsHandler != nil {
			insights := api.PathPrefix("/realtime-insights").Subrouter()
			insights.HandleFunc("/{sessionId}/stats", s.realTimeInsightsHandler.GetSessionStats).Methods("GET", "OPTIONS")
			insights.HandleFunc("/{sessionId}/start", s.realTimeInsightsHandler.StartSession).Methods("POST", "OPTIONS")
			insights.HandleFunc("/{sessionId}/stop", s.realTimeInsightsHandler.StopSession).Methods("POST", "OPTIONS")
		}

		// Bot management routes (public for development)
		bot := api.PathPrefix("/bot").Subrouter()
		bot.HandleFunc("/start", s.startBotHandler).Methods("POST", "OPTIONS")
		bot.HandleFunc("/stop", s.stopBotHandler).Methods("POST", "OPTIONS")
		bot.HandleFunc("/status/{sessionId}", s.getBotStatusHandler).Methods("GET", "OPTIONS")
		bot.HandleFunc("/test-connection", s.testRecallConnectionHandler).Methods("GET", "OPTIONS")

		// RecallAI interview routes (public for development)
		if s.recallAIHandler != nil {
			handlers.SetupRecallAIRoutes(api, s.recallAIHandler)
		}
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

		// Real-time insights routes (protected in production)
		if s.realTimeInsightsHandler != nil {
			insights := protected.PathPrefix("/realtime-insights").Subrouter()
			insights.HandleFunc("/{sessionId}/stats", s.realTimeInsightsHandler.GetSessionStats).Methods("GET")
			insights.HandleFunc("/{sessionId}/start", s.realTimeInsightsHandler.StartSession).Methods("POST")
			insights.HandleFunc("/{sessionId}/stop", s.realTimeInsightsHandler.StopSession).Methods("POST")
		}

		// RecallAI interview routes (protected in production)
		if s.recallAIHandler != nil {
			handlers.SetupRecallAIRoutes(protected, s.recallAIHandler)
		}
	}

	// Static file serving (for frontend in production)
	if !s.config.IsDevelopment() {
		s.router.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))
	}
}

func (s *Server) ListenAndServe() error {
	log.Printf("🚀 YourVideoAgent server starting on port %s", s.config.Port)
	log.Printf("🌍 Environment: %s", s.config.Environment)
	log.Printf("📡 Webhook URL: %s", s.config.RecallAI.WebhookURL)

	// Create custom handler that intercepts WebSocket routes before middleware
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle WebSocket routes directly (bypass all middleware)
		if strings.HasPrefix(r.URL.Path, "/ws/") {
			s.handleWebSocketDirect(w, r)
			return
		}

		// All other routes go through the normal router with middleware
		s.router.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:         ":" + s.config.Port,
		Handler:      handler,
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
	log.Printf("[Server] Creating interview session via HTTP handler")
	log.Printf("[Server] Request method: %s, URL: %s", r.Method, r.URL.String())

	if r.Body == nil {
		log.Printf("[Server] ERROR: Request body is required for creating interview session")
		http.Error(w, "Request body is required", http.StatusBadRequest)
		return
	}

	var req services.CreateInterviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[Server] ERROR: Invalid request body for creating interview session: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("[Server] Decoded interview request: Title=%s, MeetingURL=%s, LanguageCode=%s",
		req.Title, req.MeetingURL, req.LanguageCode)

	// Get organization from context (set by middleware)
	if tenant, ok := middleware.GetTenantFromContext(r.Context()); ok {
		req.OrganizationID = uuid.MustParse(tenant.OrganizationID)
		log.Printf("[Server] Using organization ID from context: %s", req.OrganizationID.String())
	} else {
		log.Printf("[Server] No organization context found, using new UUID")
	}

	// For now, use a placeholder user ID - in production this would come from authentication
	req.UserID = uuid.New()
	log.Printf("[Server] Using user ID: %s", req.UserID.String())

	interview, err := s.interviewService.CreateInterview(r.Context(), &req)
	if err != nil {
		log.Printf("[Server] ERROR: Failed to create interview: %v", err)
		http.Error(w, "Failed to create interview", http.StatusInternalServerError)
		return
	}

	log.Printf("[Server] Interview session created successfully: ID=%s, InterviewID=%s, Status=%s",
		interview.ID.String(), interview.InterviewID, interview.Status)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(interview)
}

func (s *Server) listInterviewSessionsHandler(w http.ResponseWriter, r *http.Request) {
	// Get organization from context (set by tenant middleware)
	tenant, ok := middleware.GetTenantFromContext(r.Context())
	if !ok {
		log.Printf("No tenant context found in listInterviewSessionsHandler")
		http.Error(w, "Organization context not found", http.StatusInternalServerError)
		return
	}

	// Convert organization ID from context
	orgID, err := uuid.Parse(tenant.OrganizationID)
	if err != nil {
		log.Printf("Invalid organization ID in context: %s, error: %v", tenant.OrganizationID, err)
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	log.Printf("Listing interviews for organization: %s (%s)", tenant.Organization.Name, orgID.String()) // Get pagination parameters
	limit := int32(20)                                                                                   // Default limit
	offset := int32(0)                                                                                   // Default offset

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
		log.Printf("[Server] ERROR: Invalid session ID in startInterviewHandler: %v", err)
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	log.Printf("[Server] Starting interview via HTTP handler: session_id=%s", sessionID.String())
	log.Printf("[Server] Request method: %s, URL: %s", r.Method, r.URL.String())
	log.Printf("[Server] Request headers: %+v", r.Header)

	interview, err := s.interviewService.StartInterview(r.Context(), sessionID)
	if err != nil {
		log.Printf("[Server] ERROR: Failed to start interview %s: %v", sessionID.String(), err)
		http.Error(w, "Failed to start interview", http.StatusInternalServerError)
		return
	}

	log.Printf("[Server] Interview started successfully via HTTP: session_id=%s, bot_id=%v, status=%s",
		sessionID.String(), interview.BotID, interview.Status)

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
	vars := mux.Vars(r)
	sessionID, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	// Convert UUID to pgtype.UUID
	var pgSessionID pgtype.UUID
	pgSessionID.Bytes = sessionID
	pgSessionID.Valid = true

	// Get transcripts for the session
	transcripts, err := s.database.Queries.GetFinalTranscriptsBySession(r.Context(), pgSessionID)
	if err != nil {
		log.Printf("Failed to get transcripts for session %s: %v", sessionID, err)
		http.Error(w, "Failed to get transcripts", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	type TranscriptResponse struct {
		ID              string    `json:"id"`
		SpeakerName     string    `json:"speaker_name"`
		SpeakerEmail    string    `json:"speaker_email,omitempty"`
		Content         string    `json:"content"`
		StartTimeMs     int64     `json:"start_time_ms"`
		EndTimeMs       int64     `json:"end_time_ms"`
		SequenceNumber  int32     `json:"sequence_number"`
		ConfidenceScore float64   `json:"confidence_score"`
		Timestamp       time.Time `json:"timestamp"`
		IsHost          bool      `json:"is_host"`
		WordCount       int32     `json:"word_count"`
	}

	var response []TranscriptResponse
	for _, transcript := range transcripts {
		// Convert pgtype fields to native types
		var startTimeMs, endTimeMs int64
		if transcript.StartTimeMs.Valid {
			startTimeMs = transcript.StartTimeMs.Int64
		}
		if transcript.EndTimeMs.Valid {
			endTimeMs = transcript.EndTimeMs.Int64
		}

		var confidenceScore float64
		if transcript.ConfidenceScore.Valid {
			// Convert pgtype.Numeric to float64
			float8Val, err := transcript.ConfidenceScore.Float64Value()
			if err == nil {
				confidenceScore = float8Val.Float64
			}
		}

		var wordCount int32
		if transcript.WordCount.Valid {
			wordCount = transcript.WordCount.Int32
		}

		response = append(response, TranscriptResponse{
			ID:              transcript.ID.String(),
			SpeakerName:     transcript.SpeakerName.String,
			SpeakerEmail:    transcript.SpeakerEmail.String,
			Content:         transcript.Content,
			StartTimeMs:     startTimeMs,
			EndTimeMs:       endTimeMs,
			SequenceNumber:  transcript.SequenceNumber,
			ConfidenceScore: confidenceScore,
			Timestamp:       transcript.ProcessedAt.Time,
			IsHost:          transcript.IsHost.Bool,
			WordCount:       wordCount,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"transcripts": response,
		"total":       len(response),
	})
}

func (s *Server) handleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	log.Printf("[Server] WebSocket connection request for session: %s", sessionID)

	// Add session ID to query parameters for the handler
	q := r.URL.Query()
	q.Set("session_id", sessionID)
	r.URL.RawQuery = q.Encode()

	// Delegate directly to WebSocket service (bypass handler middleware)
	s.websocketService.HandleWebSocketConnection(w, r)
}

// handleWebSocketDirect handles WebSocket connections directly without any middleware
func (s *Server) handleWebSocketDirect(w http.ResponseWriter, r *http.Request) {
	// Add basic CORS headers for WebSocket
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Organization-Domain")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Extract session ID from URL path
	// URL format: /ws/interview/{sessionId}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 3 || pathParts[0] != "ws" || pathParts[1] != "interview" {
		log.Printf("[WebSocket] Invalid WebSocket path: %s", r.URL.Path)
		http.Error(w, "Invalid WebSocket path", http.StatusBadRequest)
		return
	}

	sessionID := pathParts[2]
	log.Printf("[Server] Direct WebSocket connection request for session: %s", sessionID)

	// Authentication and Tenant Context (replicate middleware logic)
	var userClaims *services.UserClaims
	var tenantInfo *middleware.TenantInfo

	// Try to get authentication from various sources
	// 1. Authorization header (standard for authenticated requests)
	authHeader := r.Header.Get("Authorization")
	// 2. Token from query parameter (for WebSocket connections that can't set headers)
	tokenParam := r.URL.Query().Get("token")

	log.Printf("[WebSocket] Auth debug - Header: %s, Query token: %s",
		func() string {
			if authHeader != "" {
				return "present"
			} else {
				return "empty"
			}
		}(),
		func() string {
			if tokenParam != "" {
				return "present"
			} else {
				return "empty"
			}
		}())

	var token string
	if authHeader != "" {
		// Extract Bearer token from Authorization header
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		}
	} else if tokenParam != "" {
		token = tokenParam
	}

	// Validate token if present
	if token != "" {
		claims, err := s.authService.ValidateToken(token)
		if err != nil {
			log.Printf("[WebSocket] Token validation failed: %v", err)
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		userClaims = claims
		log.Printf("[WebSocket] Authenticated user: %s (org: %s)", claims.UserID, claims.OrganizationID)
	}

	// Extract tenant information
	if userClaims != nil {
		// Get organization from authenticated user
		org, err := s.organizationService.GetOrganizationConfig(r.Context(), userClaims.OrganizationID)
		if err != nil {
			log.Printf("[WebSocket] Failed to get organization for user: %v", err)
			http.Error(w, "Invalid organization", http.StatusBadRequest)
			return
		}
		tenantInfo = &middleware.TenantInfo{
			OrganizationID:  org.ID,
			Organization:    org,
			IsCustomDomain:  false,
			IsAuthenticated: true,
			UserClaims:      userClaims,
		}
	} else {
		// Fallback to domain-based detection or default organization
		host := r.Host
		if colonIndex := strings.Index(host, ":"); colonIndex != -1 {
			host = host[:colonIndex]
		}

		// Try to get organization by domain
		org, err := s.organizationService.GetOrganizationByDomain(r.Context(), host)
		if err != nil {
			// Default to cvseeyou organization
			org, err = s.organizationService.GetOrganizationBySlug(r.Context(), "cvseeyou")
			if err != nil {
				log.Printf("[WebSocket] Failed to get default organization: %v", err)
				http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
				return
			}
		}

		tenantInfo = &middleware.TenantInfo{
			OrganizationID:  org.ID,
			Organization:    org,
			IsCustomDomain:  host != "localhost" && host != "127.0.0.1" && !strings.Contains(host, "ngrok"),
			IsAuthenticated: false,
			UserClaims:      nil,
		}
	}

	log.Printf("[WebSocket] Tenant context: org=%s, authenticated=%t", tenantInfo.Organization.Name, tenantInfo.IsAuthenticated)

	// Add tenant and auth context to request
	ctx := context.WithValue(r.Context(), middleware.TenantKey, tenantInfo)
	if userClaims != nil {
		userUUID, err := uuid.Parse(userClaims.UserID)
		if err == nil {
			ctx = context.WithValue(ctx, middleware.UserIDContextKey, userUUID)
		}
	}
	orgUUID, err := uuid.Parse(tenantInfo.OrganizationID)
	if err == nil {
		ctx = context.WithValue(ctx, middleware.OrgIDContextKey, orgUUID)
	}

	// Update request with context
	r = r.WithContext(ctx)

	// Add session ID to query parameters for the service
	q := r.URL.Query()
	q.Set("session_id", sessionID)
	if userClaims != nil {
		q.Set("user_id", userClaims.UserID)
	}
	r.URL.RawQuery = q.Encode()

	// Call WebSocket service with authenticated and tenant-aware context
	s.websocketService.HandleWebSocketConnection(w, r)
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

func (s *Server) testRecallConnectionHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[Server] Testing Recall.ai connection...")

	ctx := context.Background()
	err := s.recallService.TestConnection(ctx)

	if err != nil {
		log.Printf("[Server] Recall.ai connection test failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
			"message": "Recall.ai connection test failed",
		})
		return
	}

	log.Printf("[Server] Recall.ai connection test successful")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Recall.ai connection test successful",
	})
}
