package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type AuthHandler struct {
	authService    *services.AuthService
	billingService *services.BillingService
}

func NewAuthHandler(authService *services.AuthService, billingService *services.BillingService) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
		billingService: billingService,
	}
}

// RegisterRoutes sets up the authentication routes
func (h *AuthHandler) RegisterRoutes(router *mux.Router) {
	auth := router.PathPrefix("/auth").Subrouter()

	// Public routes
	auth.HandleFunc("/register", h.Register).Methods("POST")
	auth.HandleFunc("/login", h.Login).Methods("POST")
	auth.HandleFunc("/refresh", h.RefreshToken).Methods("POST")
	auth.HandleFunc("/verify-email/{token}", h.VerifyEmail).Methods("GET")
	auth.HandleFunc("/request-verification", h.RequestEmailVerification).Methods("POST")
	auth.HandleFunc("/forgot-password", h.ForgotPassword).Methods("POST")
	auth.HandleFunc("/reset-password", h.ResetPassword).Methods("POST")
	auth.HandleFunc("/subscription-plans", h.GetSubscriptionPlans).Methods("GET")

	// Protected routes (require authentication)
	// These will be added to the protected subrouter in main server setup
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	log.Println("📋 Starting user registration process...")

	var req services.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ Failed to decode request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("📋 Registration request received for email: %s, organization: %s, plan: %s",
		req.Email, req.OrganizationName, req.PlanSlug)

	// Basic validation
	if err := validateRegisterRequest(req); err != nil {
		log.Printf("❌ Registration validation failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Println("✅ Registration request validation passed")

	// Register user
	log.Println("🔄 Calling auth service register...")
	response, err := h.authService.Register(r.Context(), req)
	if err != nil {
		log.Printf("❌ Auth service registration failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("✅ User registration completed successfully for: %s", req.Email)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// Login handles user authentication
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔐 Login request received from %s", r.RemoteAddr)

	var req services.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ Failed to decode request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("📧 Login attempt for email: %s", req.Email)

	// Basic validation
	if err := validateLoginRequest(req); err != nil {
		log.Printf("❌ Validation failed: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("✅ Request validation passed")

	// Check if auth service is available
	if h.authService == nil {
		log.Printf("❌ Auth service is nil!")
		http.Error(w, "Authentication service unavailable", http.StatusServiceUnavailable)
		return
	}

	log.Printf("🔄 Calling auth service login...")

	// Authenticate user
	response, err := h.authService.Login(r.Context(), req)
	if err != nil {
		log.Printf("❌ Auth service login failed: %v", err)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	log.Printf("✅ Login successful for user: %s", response.User.Email)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔄 Refresh token request received from %s", r.RemoteAddr)

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ Invalid refresh token request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.RefreshToken == "" {
		log.Println("❌ Missing refresh token in request")
		http.Error(w, "Refresh token is required", http.StatusBadRequest)
		return
	}

	log.Println("🔄 Calling auth service refresh token...")
	response, err := h.authService.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		log.Printf("❌ Refresh token failed: %v", err)
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	log.Printf("✅ Token refreshed successfully for user: %s", response.User.Email)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// VerifyEmail handles email verification
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	token := vars["token"]

	if token == "" {
		http.Error(w, "Verification token required", http.StatusBadRequest)
		return
	}

	// Verify email
	err := h.authService.VerifyEmail(r.Context(), token)
	if err != nil {
		http.Error(w, "Invalid or expired verification token", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Email verified successfully",
	})
}

// RequestEmailVerification handles requests for email verification
func (h *AuthHandler) RequestEmailVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string `json:"user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	// Request email verification
	err := h.authService.RequestEmailVerification(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Verification email sent successfully",
	})
}

// ForgotPassword handles password reset requests
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	// Request password reset
	err := h.authService.RequestPasswordReset(r.Context(), req.Email)
	if err != nil {
		// Log the error but don't expose it to prevent user enumeration
		fmt.Printf("Password reset error for %s: %v\n", req.Email, err)
	}

	// Always return success to prevent user enumeration
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "If an account with that email exists, a password reset link has been sent",
	})
}

// ResetPassword handles password reset
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Token == "" || req.NewPassword == "" {
		http.Error(w, "Token and new password are required", http.StatusBadRequest)
		return
	}

	if len(req.NewPassword) < 8 {
		http.Error(w, "Password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	// Reset password
	err := h.authService.ResetPassword(r.Context(), req.Token, req.NewPassword)
	if err != nil {
		http.Error(w, "Invalid or expired reset token", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Password reset successfully",
	})
}

// GetProfile returns the current user's profile
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	// TODO: Implement getting user from context
	http.Error(w, "Get profile not implemented yet", http.StatusNotImplemented)
}

// UpdateProfile updates the current user's profile
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement profile update
	http.Error(w, "Update profile not implemented yet", http.StatusNotImplemented)
}

// ChangePassword allows users to change their password
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		http.Error(w, "Current and new passwords are required", http.StatusBadRequest)
		return
	}

	if len(req.NewPassword) < 8 {
		http.Error(w, "Password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	// TODO: Implement password change
	http.Error(w, "Change password not implemented yet", http.StatusNotImplemented)
}

// GetSubscriptionPlans returns available subscription plans for registration
func (h *AuthHandler) GetSubscriptionPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.billingService.GetSubscriptionPlans(r.Context())
	if err != nil {
		http.Error(w, "Failed to get subscription plans", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plans)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get the authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		// Even if no token, logout is successful (client-side cleanup)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Logged out successfully",
		})
		return
	}

	// Extract token from "Bearer <token>" format
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		// Invalid format, but still allow logout
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Logged out successfully",
		})
		return
	}

	// TODO: In a production system, you might want to:
	// 1. Add the token to a blacklist/revocation list
	// 2. Store revoked tokens in Redis with TTL matching token expiry
	// 3. Check blacklist during token validation in middleware
	//
	// For now, since JWTs are stateless, we rely on client-side token removal
	// and short token expiry times for security

	log.Printf("User logged out with token: %s...", tokenString[:min(len(tokenString), 10)])

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Logged out successfully",
	})
}

// Validation functions
func validateRegisterRequest(req services.RegisterRequest) error {
	log.Printf("🔍 Validating registration request...")
	log.Printf("📋 Request details: Email=%s, OrgName=%s, PlanSlug=%s, BillingCycle=%s, PaymentMethodID=%s",
		req.Email, req.OrganizationName, req.PlanSlug, req.BillingCycle, req.PaymentMethodID)
	log.Printf("📍 Billing Address: Line1=%s, City=%s, State=%s, PostalCode=%s, Country=%s",
		req.BillingAddress.Line1, req.BillingAddress.City, req.BillingAddress.State,
		req.BillingAddress.PostalCode, req.BillingAddress.Country)

	if req.Email == "" {
		log.Println("❌ Validation failed: email is required")
		return fmt.Errorf("email is required")
	}
	if req.Password == "" {
		log.Println("❌ Validation failed: password is required")
		return fmt.Errorf("password is required")
	}
	if len(req.Password) < 8 {
		log.Printf("❌ Validation failed: password must be at least 8 characters (got %d)", len(req.Password))
		return fmt.Errorf("password must be at least 8 characters")
	}
	if req.OrganizationName == "" {
		log.Println("❌ Validation failed: organization name is required")
		return fmt.Errorf("organization name is required")
	}
	if req.PlanSlug == "" {
		log.Println("❌ Validation failed: subscription plan is required")
		return fmt.Errorf("subscription plan is required")
	}
	if req.BillingCycle == "" {
		log.Println("❌ Validation failed: billing cycle is required")
		return fmt.Errorf("billing cycle is required")
	}
	if req.BillingCycle != "monthly" && req.BillingCycle != "yearly" {
		log.Printf("❌ Validation failed: billing cycle must be 'monthly' or 'yearly' (got %s)", req.BillingCycle)
		return fmt.Errorf("billing cycle must be 'monthly' or 'yearly'")
	}
	if req.PaymentMethodID == "" {
		log.Println("❌ Validation failed: payment method is required")
		return fmt.Errorf("payment method is required")
	}
	// Validate billing address
	if req.BillingAddress.Line1 == "" {
		log.Println("❌ Validation failed: billing address line 1 is required")
		return fmt.Errorf("billing address line 1 is required")
	}
	if req.BillingAddress.City == "" {
		log.Println("❌ Validation failed: billing address city is required")
		return fmt.Errorf("billing address city is required")
	}
	if req.BillingAddress.State == "" {
		log.Println("❌ Validation failed: billing address state is required")
		return fmt.Errorf("billing address state is required")
	}
	if req.BillingAddress.PostalCode == "" {
		log.Println("❌ Validation failed: billing address postal code is required")
		return fmt.Errorf("billing address postal code is required")
	}
	if req.BillingAddress.Country == "" {
		log.Println("❌ Validation failed: billing address country is required")
		return fmt.Errorf("billing address country is required")
	}
	// TODO: Add email format validation
	log.Println("✅ Registration request validation completed successfully")
	return nil
}

func validateLoginRequest(req services.LoginRequest) error {
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}
	return nil
}
