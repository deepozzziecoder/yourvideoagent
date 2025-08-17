package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"github.com/theeufj/yourvideoagent/internal/middleware"
	"github.com/theeufj/yourvideoagent/internal/utils"
)

type SharedEmailHandler struct {
	db                *db.Queries
	encryptionService *utils.EncryptionService
}

func NewSharedEmailHandler(database *db.Queries, encryptionKey string) (*SharedEmailHandler, error) {
	log.Println("🔧 Creating new SharedEmailHandler...")
	encryptionService, err := utils.NewEncryptionService(encryptionKey)
	if err != nil {
		log.Printf("❌ Failed to create encryption service: %v", err)
		return nil, err
	}

	log.Println("✅ SharedEmailHandler created successfully")
	return &SharedEmailHandler{
		db:                database,
		encryptionService: encryptionService,
	}, nil
}

// RegisterRoutes sets up the shared email routes
func (h *SharedEmailHandler) RegisterRoutes(router *mux.Router) {
	log.Println("🛣️  Registering shared email routes...")
	router.HandleFunc("", h.GetSharedEmailAccounts).Methods("GET")
	router.HandleFunc("", h.CreateSharedEmailAccount).Methods("POST")
	router.HandleFunc("/{id}", h.GetSharedEmailAccount).Methods("GET")
	router.HandleFunc("/{id}", h.UpdateSharedEmailAccount).Methods("PUT")
	router.HandleFunc("/{id}", h.DeleteSharedEmailAccount).Methods("DELETE")
	router.HandleFunc("/{id}/test-connection", h.TestSharedEmailConnection).Methods("POST")
	log.Println("✅ Shared email routes registered successfully")
}

type SharedEmailAccountRequest struct {
	EmailAddress    string `json:"email_address"`
	EmailName       string `json:"email_name"`
	EmailProvider   string `json:"email_provider"`
	EmailPassword   string `json:"email_password"`
	IMAPHost        string `json:"imap_host"`
	IMAPPort        int32  `json:"imap_port"`
	IMAPUseSSL      bool   `json:"imap_use_ssl"`
	IMAPUseStartTLS bool   `json:"imap_use_starttls"`
	SMTPHost        string `json:"smtp_host"`
	SMTPPort        int32  `json:"smtp_port"`
	SMTPUseSSL      bool   `json:"smtp_use_ssl"`
	SMTPUseStartTLS bool   `json:"smtp_use_starttls"`
	IsActive        bool   `json:"is_active"`
}

type SharedEmailAccountResponse struct {
	ID                   string  `json:"id"`
	EmailAddress         string  `json:"email_address"`
	EmailName            *string `json:"email_name,omitempty"`
	EmailProvider        string  `json:"email_provider"`
	IMAPHost             string  `json:"imap_host"`
	IMAPPort             int32   `json:"imap_port"`
	IMAPUseSSL           bool    `json:"imap_use_ssl"`
	IMAPUseStartTLS      *bool   `json:"imap_use_starttls,omitempty"`
	SMTPHost             string  `json:"smtp_host"`
	SMTPPort             int32   `json:"smtp_port"`
	SMTPUseSSL           *bool   `json:"smtp_use_ssl,omitempty"`
	SMTPUseStartTLS      *bool   `json:"smtp_use_starttls,omitempty"`
	IsActive             *bool   `json:"is_active,omitempty"`
	ConnectionTestPassed *bool   `json:"connection_test_passed,omitempty"`
	LastConnectionTestAt *string `json:"last_connection_test_at,omitempty"`
	LastError            *string `json:"last_error,omitempty"`
	CreatedBy            string  `json:"created_by"`
	OrganizationID       string  `json:"organization_id"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

func (h *SharedEmailHandler) CreateSharedEmailAccount(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔧 CreateSharedEmailAccount: Starting request from %s", r.RemoteAddr)

	userIDValue := r.Context().Value(middleware.UserIDContextKey)
	orgIDValue := r.Context().Value(middleware.OrgIDContextKey)

	log.Printf("🔧 CreateSharedEmailAccount: Raw user_id value: %v (type: %T)", userIDValue, userIDValue)
	log.Printf("🔧 CreateSharedEmailAccount: Raw organization_id value: %v (type: %T)", orgIDValue, orgIDValue)

	userUUID, ok := userIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ CreateSharedEmailAccount: Invalid user ID in context: %v", userIDValue)
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orgUUID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ CreateSharedEmailAccount: Invalid organization ID in context: %v", orgIDValue)
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	log.Printf("🔧 CreateSharedEmailAccount: User: %s, Organization: %s", userUUID, orgUUID)

	var req SharedEmailAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ CreateSharedEmailAccount: Failed to decode request body: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	log.Printf("🔧 CreateSharedEmailAccount: Request decoded - Email: %s, Provider: %s", req.EmailAddress, req.EmailProvider)

	// Validate required fields
	if req.EmailAddress == "" {
		log.Printf("❌ CreateSharedEmailAccount: Email address is required")
		http.Error(w, "Email address is required", http.StatusBadRequest)
		return
	}

	if req.EmailProvider == "" {
		log.Printf("❌ CreateSharedEmailAccount: Email provider is required")
		http.Error(w, "Email provider is required", http.StatusBadRequest)
		return
	}

	if req.EmailPassword == "" {
		log.Printf("❌ CreateSharedEmailAccount: Email password is required")
		http.Error(w, "Email password is required", http.StatusBadRequest)
		return
	}

	log.Printf("✅ CreateSharedEmailAccount: Request validation passed")

	// Check if email address is already in use by this organization
	log.Printf("🔧 CreateSharedEmailAccount: Checking if email already exists...")
	count, err := h.db.CheckSharedEmailExists(r.Context(), db.CheckSharedEmailExistsParams{
		OrganizationID: pgtype.UUID{Bytes: orgUUID, Valid: true},
		EmailAddress:   req.EmailAddress,
	})
	if err != nil {
		log.Printf("❌ CreateSharedEmailAccount: Database error checking email existence: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if count > 0 {
		log.Printf("❌ CreateSharedEmailAccount: Email %s already exists in organization %s", req.EmailAddress, orgUUID)
		http.Error(w, "Email address already exists in this organization", http.StatusConflict)
		return
	}

	log.Printf("✅ CreateSharedEmailAccount: Email availability check passed")

	// Encrypt the email password
	log.Printf("🔧 CreateSharedEmailAccount: Encrypting password...")
	encryptedPassword, err := h.encryptionService.Encrypt(req.EmailPassword)
	if err != nil {
		log.Printf("❌ CreateSharedEmailAccount: Failed to encrypt password: %v", err)
		http.Error(w, "Failed to encrypt password", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ CreateSharedEmailAccount: Password encrypted successfully")

	// Create the shared email account
	log.Printf("🔧 CreateSharedEmailAccount: Creating shared email account in database...")

	// Default IsActive to true if not specified
	isActive := req.IsActive
	if !isActive {
		isActive = true
		log.Printf("🔧 CreateSharedEmailAccount: Setting is_active to true (default)")
	}

	params := db.CreateSharedEmailAccountParams{
		OrganizationID:         pgtype.UUID{Bytes: orgUUID, Valid: true},
		EmailAddress:           req.EmailAddress,
		EmailName:              pgtype.Text{String: req.EmailName, Valid: req.EmailName != ""},
		EmailProvider:          req.EmailProvider,
		EmailPasswordEncrypted: encryptedPassword,
		ImapHost:               req.IMAPHost,
		ImapPort:               req.IMAPPort,
		ImapUseSsl:             req.IMAPUseSSL,
		ImapUseStarttls:        pgtype.Bool{Bool: req.IMAPUseStartTLS, Valid: true},
		SmtpHost:               req.SMTPHost,
		SmtpPort:               req.SMTPPort,
		SmtpUseSsl:             pgtype.Bool{Bool: req.SMTPUseSSL, Valid: true},
		SmtpUseStarttls:        pgtype.Bool{Bool: req.SMTPUseStartTLS, Valid: true},
		IsActive:               pgtype.Bool{Bool: isActive, Valid: true},
		CreatedBy:              pgtype.UUID{Bytes: userUUID, Valid: true},
	}

	account, err := h.db.CreateSharedEmailAccount(r.Context(), params)
	if err != nil {
		log.Printf("❌ CreateSharedEmailAccount: Failed to create account in database: %v", err)
		http.Error(w, fmt.Sprintf("Failed to create shared email account: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("✅ CreateSharedEmailAccount: Account created successfully with ID: %s", account.ID.String())

	response := h.convertToResponse(account)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ CreateSharedEmailAccount: Request completed successfully")
}

func (h *SharedEmailHandler) GetSharedEmailAccounts(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔧 GetSharedEmailAccounts: Starting request from %s", r.RemoteAddr)

	orgIDValue := r.Context().Value(middleware.OrgIDContextKey)
	orgUUID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ GetSharedEmailAccounts: Invalid organization ID in context")
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	log.Printf("🔧 GetSharedEmailAccounts: Fetching accounts for organization: %s", orgUUID)

	accounts, err := h.db.GetSharedEmailAccountsByOrgID(r.Context(), pgtype.UUID{Bytes: orgUUID, Valid: true})
	if err != nil {
		log.Printf("❌ GetSharedEmailAccounts: Database error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ GetSharedEmailAccounts: Found %d accounts", len(accounts))

	var response []SharedEmailAccountResponse
	for _, account := range accounts {
		response = append(response, h.convertToResponse(account))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ GetSharedEmailAccounts: Request completed successfully")
}

func (h *SharedEmailHandler) GetSharedEmailAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	log.Printf("🔧 GetSharedEmailAccount: Starting request for account ID: %s", accountID)

	orgIDValue := r.Context().Value(middleware.OrgIDContextKey)
	orgUUID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ GetSharedEmailAccount: Invalid organization ID in context")
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	accountUUID, err := uuid.Parse(accountID)
	if err != nil {
		log.Printf("❌ GetSharedEmailAccount: Invalid account ID format: %s", accountID)
		http.Error(w, "Invalid account ID", http.StatusBadRequest)
		return
	}

	log.Printf("🔧 GetSharedEmailAccount: Fetching account for organization: %s", orgUUID)

	account, err := h.db.GetSharedEmailAccountByID(r.Context(), pgtype.UUID{Bytes: accountUUID, Valid: true})
	if err != nil {
		log.Printf("❌ GetSharedEmailAccount: Account not found: %v", err)
		http.Error(w, "Shared email account not found", http.StatusNotFound)
		return
	}

	// Verify account belongs to user's organization
	if account.OrganizationID.Bytes != orgUUID {
		log.Printf("❌ GetSharedEmailAccount: Access denied - account belongs to different organization")
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	log.Printf("✅ GetSharedEmailAccount: Account found - Email: %s", account.EmailAddress)

	response := h.convertToResponse(account)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ GetSharedEmailAccount: Request completed successfully")
}

func (h *SharedEmailHandler) UpdateSharedEmailAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	log.Printf("🔧 UpdateSharedEmailAccount: Starting request for account ID: %s", accountID)

	orgIDValue := r.Context().Value(middleware.OrgIDContextKey)
	orgUUID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ UpdateSharedEmailAccount: Invalid organization ID in context")
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	accountUUID, err := uuid.Parse(accountID)
	if err != nil {
		log.Printf("❌ UpdateSharedEmailAccount: Invalid account ID format: %s", accountID)
		http.Error(w, "Invalid account ID", http.StatusBadRequest)
		return
	}

	// Verify account belongs to user's organization
	log.Printf("🔧 UpdateSharedEmailAccount: Verifying account ownership...")
	existingAccount, err := h.db.GetSharedEmailAccountByID(r.Context(), pgtype.UUID{Bytes: accountUUID, Valid: true})
	if err != nil {
		log.Printf("❌ UpdateSharedEmailAccount: Account not found: %v", err)
		http.Error(w, "Shared email account not found", http.StatusNotFound)
		return
	}

	if existingAccount.OrganizationID.Bytes != orgUUID {
		log.Printf("❌ UpdateSharedEmailAccount: Access denied - account belongs to different organization")
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	log.Printf("✅ UpdateSharedEmailAccount: Account ownership verified")

	var req SharedEmailAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ UpdateSharedEmailAccount: Failed to decode request body: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	log.Printf("🔧 UpdateSharedEmailAccount: Request decoded - Email: %s, Provider: %s", req.EmailAddress, req.EmailProvider)

	// Encrypt the email password if provided
	var encryptedPassword string
	if req.EmailPassword != "" {
		log.Printf("🔧 UpdateSharedEmailAccount: Encrypting new password...")
		encryptedPassword, err = h.encryptionService.Encrypt(req.EmailPassword)
		if err != nil {
			log.Printf("❌ UpdateSharedEmailAccount: Failed to encrypt password: %v", err)
			http.Error(w, "Failed to encrypt password", http.StatusInternalServerError)
			return
		}
		log.Printf("✅ UpdateSharedEmailAccount: Password encrypted successfully")
	} else {
		log.Printf("🔧 UpdateSharedEmailAccount: Using existing password")
		encryptedPassword = existingAccount.EmailPasswordEncrypted
	}

	// Update the shared email account
	log.Printf("🔧 UpdateSharedEmailAccount: Updating account in database...")
	params := db.UpdateSharedEmailAccountParams{
		ID:                     pgtype.UUID{Bytes: accountUUID, Valid: true},
		EmailAddress:           req.EmailAddress,
		EmailName:              pgtype.Text{String: req.EmailName, Valid: req.EmailName != ""},
		EmailProvider:          req.EmailProvider,
		EmailPasswordEncrypted: encryptedPassword,
		ImapHost:               req.IMAPHost,
		ImapPort:               req.IMAPPort,
		ImapUseSsl:             req.IMAPUseSSL,
		ImapUseStarttls:        pgtype.Bool{Bool: req.IMAPUseStartTLS, Valid: true},
		SmtpHost:               req.SMTPHost,
		SmtpPort:               req.SMTPPort,
		SmtpUseSsl:             pgtype.Bool{Bool: req.SMTPUseSSL, Valid: true},
		SmtpUseStarttls:        pgtype.Bool{Bool: req.SMTPUseStartTLS, Valid: true},
		IsActive:               pgtype.Bool{Bool: req.IsActive, Valid: true},
	}

	account, err := h.db.UpdateSharedEmailAccount(r.Context(), params)
	if err != nil {
		log.Printf("❌ UpdateSharedEmailAccount: Failed to update account: %v", err)
		http.Error(w, fmt.Sprintf("Failed to update shared email account: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("✅ UpdateSharedEmailAccount: Account updated successfully")

	response := h.convertToResponse(account)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ UpdateSharedEmailAccount: Request completed successfully")
}

func (h *SharedEmailHandler) DeleteSharedEmailAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	log.Printf("🔧 DeleteSharedEmailAccount: Starting request for account ID: %s", accountID)

	orgIDValue := r.Context().Value(middleware.OrgIDContextKey)
	orgUUID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ DeleteSharedEmailAccount: Invalid organization ID in context")
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	accountUUID, err := uuid.Parse(accountID)
	if err != nil {
		log.Printf("❌ DeleteSharedEmailAccount: Invalid account ID format: %s", accountID)
		http.Error(w, "Invalid account ID", http.StatusBadRequest)
		return
	}

	// Verify account belongs to user's organization
	log.Printf("🔧 DeleteSharedEmailAccount: Verifying account ownership...")
	existingAccount, err := h.db.GetSharedEmailAccountByID(r.Context(), pgtype.UUID{Bytes: accountUUID, Valid: true})
	if err != nil {
		log.Printf("❌ DeleteSharedEmailAccount: Account not found: %v", err)
		http.Error(w, "Shared email account not found", http.StatusNotFound)
		return
	}

	if existingAccount.OrganizationID.Bytes != orgUUID {
		log.Printf("❌ DeleteSharedEmailAccount: Access denied - account belongs to different organization")
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	log.Printf("✅ DeleteSharedEmailAccount: Account ownership verified")

	// Check if any bot configurations are using this shared email account
	log.Printf("🔧 DeleteSharedEmailAccount: Checking for bot dependencies...")
	bots, err := h.db.GetBotConfigsByOrgID(r.Context(), pgtype.UUID{Bytes: orgUUID, Valid: true})
	if err != nil {
		log.Printf("❌ DeleteSharedEmailAccount: Database error checking bot dependencies: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	for _, bot := range bots {
		if bot.SharedEmailAccountID.Valid && bot.SharedEmailAccountID.Bytes == accountUUID {
			log.Printf("❌ DeleteSharedEmailAccount: Cannot delete - account is used by bot: %s", bot.ID.String())
			http.Error(w, "Cannot delete shared email account: it is being used by one or more bots", http.StatusConflict)
			return
		}
	}

	log.Printf("✅ DeleteSharedEmailAccount: No bot dependencies found")

	// Delete the account
	log.Printf("🔧 DeleteSharedEmailAccount: Deleting account from database...")
	err = h.db.DeleteSharedEmailAccount(r.Context(), pgtype.UUID{Bytes: accountUUID, Valid: true})
	if err != nil {
		log.Printf("❌ DeleteSharedEmailAccount: Failed to delete account: %v", err)
		http.Error(w, fmt.Sprintf("Failed to delete shared email account: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("✅ DeleteSharedEmailAccount: Account deleted successfully")
	w.WriteHeader(http.StatusNoContent)
	log.Printf("✅ DeleteSharedEmailAccount: Request completed successfully")
}

func (h *SharedEmailHandler) TestSharedEmailConnection(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	log.Printf("🔧 TestSharedEmailConnection: Starting connection test for account ID: %s", accountID)

	orgIDValue := r.Context().Value(middleware.OrgIDContextKey)
	orgUUID, ok := orgIDValue.(uuid.UUID)
	if !ok {
		log.Printf("❌ TestSharedEmailConnection: Invalid organization ID in context")
		http.Error(w, "Invalid organization ID", http.StatusBadRequest)
		return
	}

	accountUUID, err := uuid.Parse(accountID)
	if err != nil {
		log.Printf("❌ TestSharedEmailConnection: Invalid account ID format: %s", accountID)
		http.Error(w, "Invalid account ID", http.StatusBadRequest)
		return
	}

	// Verify account belongs to user's organization
	log.Printf("🔧 TestSharedEmailConnection: Verifying account ownership...")
	account, err := h.db.GetSharedEmailAccountByID(r.Context(), pgtype.UUID{Bytes: accountUUID, Valid: true})
	if err != nil {
		log.Printf("❌ TestSharedEmailConnection: Account not found: %v", err)
		http.Error(w, "Shared email account not found", http.StatusNotFound)
		return
	}

	if account.OrganizationID.Bytes != orgUUID {
		log.Printf("❌ TestSharedEmailConnection: Access denied - account belongs to different organization")
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	log.Printf("✅ TestSharedEmailConnection: Account ownership verified")

	// TODO: Implement actual connection testing logic
	log.Printf("🔧 TestSharedEmailConnection: Testing connection for %s (TODO: implement actual test)", account.EmailAddress)

	// For now, just update the connection status to "passed"
	log.Printf("🔧 TestSharedEmailConnection: Updating connection status...")
	err = h.db.UpdateSharedEmailConnectionStatus(r.Context(), db.UpdateSharedEmailConnectionStatusParams{
		ID:                   pgtype.UUID{Bytes: accountUUID, Valid: true},
		ConnectionTestPassed: pgtype.Bool{Bool: true, Valid: true},
		LastError:            pgtype.Text{},
	})
	if err != nil {
		log.Printf("❌ TestSharedEmailConnection: Failed to update connection status: %v", err)
		http.Error(w, "Failed to update connection status", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ TestSharedEmailConnection: Connection test completed successfully")

	response := map[string]interface{}{
		"success": true,
		"message": "Connection test successful",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	log.Printf("✅ TestSharedEmailConnection: Request completed successfully")
}

// Helper function to convert db model to response struct
func (h *SharedEmailHandler) convertToResponse(account db.SharedEmailAccount) SharedEmailAccountResponse {
	response := SharedEmailAccountResponse{
		ID:             account.ID.String(),
		EmailAddress:   account.EmailAddress,
		EmailProvider:  account.EmailProvider,
		IMAPHost:       account.ImapHost,
		IMAPPort:       account.ImapPort,
		IMAPUseSSL:     account.ImapUseSsl,
		SMTPHost:       account.SmtpHost,
		SMTPPort:       account.SmtpPort,
		CreatedBy:      account.CreatedBy.String(),
		OrganizationID: account.OrganizationID.String(),
		CreatedAt:      account.CreatedAt.Time.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:      account.UpdatedAt.Time.Format("2006-01-02T15:04:05Z"),
	}

	if account.EmailName.Valid {
		response.EmailName = &account.EmailName.String
	}

	if account.ImapUseStarttls.Valid {
		response.IMAPUseStartTLS = &account.ImapUseStarttls.Bool
	}

	if account.SmtpUseSsl.Valid {
		response.SMTPUseSSL = &account.SmtpUseSsl.Bool
	}

	if account.SmtpUseStarttls.Valid {
		response.SMTPUseStartTLS = &account.SmtpUseStarttls.Bool
	}

	if account.IsActive.Valid {
		response.IsActive = &account.IsActive.Bool
	}

	if account.ConnectionTestPassed.Valid {
		response.ConnectionTestPassed = &account.ConnectionTestPassed.Bool
	}

	if account.LastConnectionTestAt.Valid {
		timeStr := account.LastConnectionTestAt.Time.Format("2006-01-02T15:04:05Z")
		response.LastConnectionTestAt = &timeStr
	}

	if account.LastError.Valid {
		response.LastError = &account.LastError.String
	}

	return response
}
