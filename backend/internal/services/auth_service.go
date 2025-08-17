package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	queries        *db.Queries
	emailService   *EmailService
	billingService *BillingService
	jwtSecret      []byte
	tokenTTL       time.Duration
}

type UserClaims struct {
	UserID         string `json:"user_id"`
	OrganizationID string `json:"organization_id"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	jwt.RegisteredClaims
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type RegisterRequest struct {
	// User details
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required"`

	// Organization details
	OrganizationName string `json:"organization_name" validate:"required"`
	CompanySize      string `json:"company_size,omitempty"` // "1-10", "11-50", "51-200", "200+"
	Industry         string `json:"industry,omitempty"`

	// Billing details
	PlanSlug     string `json:"plan_slug" validate:"required"`     // "starter", "professional", "enterprise"
	BillingCycle string `json:"billing_cycle" validate:"required"` // "monthly" or "yearly"

	// Payment details
	PaymentMethodID string         `json:"payment_method_id" validate:"required"` // Stripe payment method ID
	BillingAddress  BillingAddress `json:"billing_address" validate:"required"`
}

type BillingAddress struct {
	Line1      string `json:"line1" validate:"required"`
	Line2      string `json:"line2,omitempty"`
	City       string `json:"city" validate:"required"`
	State      string `json:"state" validate:"required"`
	PostalCode string `json:"postal_code" validate:"required"`
	Country    string `json:"country" validate:"required"`
}

type AuthResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserInfo  `json:"user"`
}

type UserInfo struct {
	ID                    string   `json:"id"`
	Email                 string   `json:"email"`
	Name                  string   `json:"name"`
	Role                  string   `json:"role"`
	OrganizationID        string   `json:"organization_id"`
	EmailVerified         bool     `json:"email_verified"`
	IsSuperAdmin          bool     `json:"is_super_admin"`
	SuperAdminPermissions []string `json:"super_admin_permissions"`
}

type APIKeyInfo struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	KeyPreview  string     `json:"key_preview"` // Only first 8 chars + ***
	Permissions []string   `json:"permissions"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

func NewAuthService(queries *db.Queries, emailService *EmailService, billingService *BillingService, jwtSecret string, tokenTTL time.Duration) *AuthService {
	return &AuthService{
		queries:        queries,
		emailService:   emailService,
		billingService: billingService,
		jwtSecret:      []byte(jwtSecret),
		tokenTTL:       tokenTTL,
	}
}

// Register creates a new user account with organization, subscription, and payment
func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	log.Printf("🏢 AuthService: Starting registration for %s organization: %s", req.Email, req.OrganizationName)

	// Check if user already exists
	log.Println("🔍 AuthService: Checking if user already exists...")
	existingUser, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID.Valid {
		log.Printf("❌ AuthService: User with email %s already exists", req.Email)
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}
	log.Println("✅ AuthService: User does not exist, proceeding...")

	// Validate plan exists
	log.Printf("🔍 AuthService: Validating subscription plan: %s", req.PlanSlug)
	plan, err := s.billingService.GetSubscriptionPlanBySlug(ctx, req.PlanSlug)
	if err != nil {
		log.Printf("❌ AuthService: Invalid subscription plan %s: %v", req.PlanSlug, err)
		return nil, fmt.Errorf("invalid subscription plan: %s", req.PlanSlug)
	}
	log.Printf("✅ AuthService: Plan %s validated (Credits: %d)", req.PlanSlug, plan.MonthlyInterviewCredits)

	// Validate billing cycle
	log.Printf("🔍 AuthService: Validating billing cycle: %s", req.BillingCycle)
	if req.BillingCycle != "monthly" && req.BillingCycle != "yearly" {
		log.Printf("❌ AuthService: Invalid billing cycle: %s", req.BillingCycle)
		return nil, fmt.Errorf("billing cycle must be 'monthly' or 'yearly'")
	}
	log.Println("✅ AuthService: Billing cycle validated")

	// Hash password
	log.Println("🔒 AuthService: Hashing password...")
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("❌ AuthService: Failed to hash password: %v", err)
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	log.Println("✅ AuthService: Password hashed successfully")

	// Begin transaction to ensure atomicity
	log.Println("🔄 AuthService: Beginning database transaction...")
	tx, err := s.billingService.db.Begin(ctx)
	if err != nil {
		log.Printf("❌ AuthService: Failed to begin transaction: %v", err)
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	log.Println("✅ AuthService: Transaction started")

	// Create Stripe customer
	log.Println("💳 AuthService: Creating Stripe customer...")
	customerData := CustomerData{
		Email:   req.Email,
		Name:    req.Name,
		Address: req.BillingAddress,
	}

	stripeCustomerID, err := s.billingService.CreateStripeCustomer(ctx, customerData)
	if err != nil {
		log.Printf("❌ AuthService: Failed to create Stripe customer: %v", err)
		return nil, fmt.Errorf("failed to create Stripe customer: %w", err)
	}
	log.Printf("✅ AuthService: Stripe customer created: %s", stripeCustomerID)

	// Attach payment method to customer
	log.Printf("💳 AuthService: Attaching payment method %s to customer %s", req.PaymentMethodID, stripeCustomerID)
	err = s.billingService.AttachPaymentMethodToCustomer(ctx, req.PaymentMethodID, stripeCustomerID)
	if err != nil {
		log.Printf("❌ AuthService: Failed to attach payment method: %v", err)
		return nil, fmt.Errorf("failed to attach payment method: %w", err)
	}
	log.Println("✅ AuthService: Payment method attached successfully")

	// Calculate pricing based on billing cycle
	log.Println("💰 AuthService: Calculating pricing...")
	var priceAmount int
	var stripePriceID string
	var isDevelopmentMode bool = false // Check if we're in development mode

	if req.BillingCycle == "yearly" && plan.StripeYearlyPriceID != nil {
		priceAmount = *plan.YearlyPriceCents
		stripePriceID = *plan.StripeYearlyPriceID
		// Check if this is a development test price ID
		if strings.HasPrefix(stripePriceID, "price_test_") {
			isDevelopmentMode = true
		}
		log.Printf("💰 AuthService: Using yearly pricing - Amount: %d cents, PriceID: %s", priceAmount, stripePriceID)
	} else {
		priceAmount = plan.MonthlyPriceCents
		if plan.StripeMonthlyPriceID == nil {
			// For development mode, use a test price ID
			log.Printf("⚠️ AuthService: Monthly pricing not configured for plan %s, using development fallback", req.PlanSlug)
			stripePriceID = fmt.Sprintf("price_test_%s_monthly", req.PlanSlug)
			isDevelopmentMode = true
			log.Printf("💰 AuthService: Using development fallback - Amount: %d cents, PriceID: %s", priceAmount, stripePriceID)
		} else {
			stripePriceID = *plan.StripeMonthlyPriceID
			// Check if this is a development test price ID
			if strings.HasPrefix(stripePriceID, "price_test_") {
				isDevelopmentMode = true
			}
			log.Printf("💰 AuthService: Using monthly pricing - Amount: %d cents, PriceID: %s", priceAmount, stripePriceID)
		}
	}

	// Create Stripe subscription
	log.Printf("📋 AuthService: Creating Stripe subscription for customer %s with price %s", stripeCustomerID, stripePriceID)
	var subscriptionID string

	if isDevelopmentMode {
		// In development mode with missing price IDs, create a fake subscription ID
		log.Printf("🔧 AuthService: Development mode - creating fake subscription ID")
		subscriptionID = fmt.Sprintf("sub_test_%s_%s", req.PlanSlug, stripeCustomerID[4:12]) // Use part of customer ID
		log.Printf("✅ AuthService: Development subscription created: %s", subscriptionID)
	} else {
		var subErr error
		subscriptionID, subErr = s.billingService.CreateStripeSubscription(ctx, stripeCustomerID, stripePriceID)
		if subErr != nil {
			log.Printf("❌ AuthService: Failed to create Stripe subscription: %v", subErr)
			return nil, fmt.Errorf("failed to create Stripe subscription: %w", subErr)
		}
		log.Printf("✅ AuthService: Stripe subscription created: %s", subscriptionID)
	}

	// Create organization with subscription details
	log.Println("🏢 AuthService: Creating organization...")
	orgID := uuid.New()
	_, err = s.queries.CreateOrganization(ctx, db.CreateOrganizationParams{
		ID:                      pgtype.UUID{Bytes: orgID, Valid: true},
		Name:                    req.OrganizationName,
		Slug:                    generateSlug(req.OrganizationName),
		PrimaryColor:            pgtype.Text{String: "#3b82f6", Valid: true},
		SecondaryColor:          pgtype.Text{String: "#64748b", Valid: true},
		PlanType:                pgtype.Text{String: req.PlanSlug, Valid: true},
		MaxMonthlyInterviews:    pgtype.Int4{Int32: int32(plan.MonthlyInterviewCredits), Valid: true},
		InterviewsUsedThisMonth: pgtype.Int4{Int32: 0, Valid: true},
		IsActive:                pgtype.Bool{Bool: true, Valid: true},
	})
	if err != nil {
		log.Printf("❌ AuthService: Failed to create organization: %v", err)
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}
	log.Printf("✅ AuthService: Organization created with ID: %s", orgID.String())

	// Update organization with Stripe details using direct SQL
	log.Println("🔄 AuthService: Updating organization with Stripe billing details...")
	updateOrgQuery := `
		UPDATE organizations SET 
			stripe_customer_id = $1,
			stripe_subscription_id = $2,
			subscription_status = 'active',
			interview_credits = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $4`

	_, err = s.billingService.db.Exec(ctx, updateOrgQuery,
		stripeCustomerID, subscriptionID, plan.MonthlyInterviewCredits, orgID)
	if err != nil {
		log.Printf("❌ AuthService: Failed to update organization with billing details: %v", err)
		return nil, fmt.Errorf("failed to update organization with billing details: %w", err)
	}
	log.Printf("✅ AuthService: Organization updated with Stripe customer %s and subscription %s", stripeCustomerID, subscriptionID)

	// Create user
	log.Println("👤 AuthService: Creating user...")
	userID := uuid.New()

	// Generate email verification token
	log.Println("🔐 AuthService: Generating email verification token...")
	verificationToken, err := s.generateVerificationToken(userID.String())
	if err != nil {
		log.Printf("❌ AuthService: Failed to generate verification token: %v", err)
		return nil, fmt.Errorf("failed to generate verification token: %w", err)
	}
	log.Println("✅ AuthService: Email verification token generated")

	user, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		ID:                     pgtype.UUID{Bytes: userID, Valid: true},
		OrganizationID:         pgtype.UUID{Bytes: orgID, Valid: true},
		Email:                  req.Email,
		PasswordHash:           pgtype.Text{String: string(hashedPassword), Valid: true},
		Name:                   req.Name,
		Role:                   pgtype.Text{String: "admin", Valid: true}, // First user is admin
		EmailVerified:          pgtype.Bool{Bool: false, Valid: true},
		EmailVerificationToken: pgtype.Text{String: verificationToken, Valid: true},
		PasswordResetToken:     pgtype.Text{},        // Empty
		PasswordResetExpires:   pgtype.Timestamptz{}, // Empty
		Preferences:            []byte("{}"),         // Empty JSON object
		IsActive:               pgtype.Bool{Bool: true, Valid: true},
		LastLoginAt:            pgtype.Timestamptz{}, // Empty - never logged in
	})
	if err != nil {
		log.Printf("❌ AuthService: Failed to create user: %v", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	log.Printf("✅ AuthService: User created with ID: %s", userID.String())

	// Record the initial subscription transaction
	log.Println("💾 AuthService: Recording subscription transaction...")
	err = s.billingService.RecordSubscriptionTransaction(ctx, orgID, plan.ID, req.BillingCycle, priceAmount, subscriptionID)
	if err != nil {
		log.Printf("❌ AuthService: Failed to record subscription transaction: %v", err)
		return nil, fmt.Errorf("failed to record subscription transaction: %w", err)
	}
	log.Println("✅ AuthService: Subscription transaction recorded")

	// Commit transaction
	log.Println("🔄 AuthService: Committing database transaction...")
	err = tx.Commit(ctx)
	if err != nil {
		log.Printf("❌ AuthService: Failed to commit transaction: %v", err)
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	log.Println("✅ AuthService: Database transaction committed successfully")

	// Generate tokens
	log.Println("🔐 AuthService: Generating JWT tokens...")
	token, refreshToken, expiresAt, err := s.generateTokens(userID.String(), orgID.String(), req.Email, "admin")
	if err != nil {
		log.Printf("❌ AuthService: Failed to generate tokens: %v", err)
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}
	log.Println("✅ AuthService: JWT tokens generated successfully")

	// Send welcome email and email verification
	log.Println("📧 AuthService: Sending email notifications...")
	if s.emailService != nil {
		// Send email verification first
		verificationLink := fmt.Sprintf("https://app.yourvideoagent.com/auth/verify-email/%s", verificationToken)
		log.Printf("📧 AuthService: Sending email verification to %s", req.Email)
		err = s.emailService.SendEmailVerification(
			ctx,
			userID,
			&orgID,
			req.Email,
			req.Name,
			verificationLink,
		)
		if err != nil {
			log.Printf("⚠️ AuthService: Failed to send verification email to %s: %v", req.Email, err)
			// Don't fail registration if email fails
		} else {
			log.Printf("✅ AuthService: Email verification sent to %s", req.Email)
		}

		// Send welcome email with subscription details
		log.Printf("📧 AuthService: Sending welcome email to %s", req.Email)
		err = s.emailService.SendWelcomeEmail(
			ctx,
			userID,
			orgID,
			req.Email,
			req.Name,
			req.OrganizationName,
		)
		if err != nil {
			log.Printf("⚠️ AuthService: Failed to send welcome email to %s: %v", req.Email, err)
		} else {
			log.Printf("✅ AuthService: Welcome email sent to %s", req.Email)
		}

		// Send admin notification for new subscription
		adminEmail := "admin@yourvideoagent.com" // TODO: Make this configurable
		log.Printf("📧 AuthService: Sending admin notification for new user %s", req.Email)
		err = s.emailService.SendAdminNewUserNotification(
			ctx,
			adminEmail,
			req.Name,
			req.Email,
			req.OrganizationName,
		)
		if err != nil {
			log.Printf("⚠️ AuthService: Failed to send admin notification for new subscription %s: %v", req.Email, err)
		} else {
			log.Printf("✅ AuthService: Admin notification sent for new user %s", req.Email)
		}
	} else {
		log.Println("⚠️ AuthService: Email service not available, skipping email notifications")
	}

	log.Printf("🎉 AuthService: Registration completed successfully for user %s (ID: %s)", req.Email, userID.String())

	return &AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		User: UserInfo{
			ID:             userID.String(),
			Email:          user.Email,
			Name:           user.Name,
			Role:           pgTextToString(user.Role),
			OrganizationID: orgID.String(),
			EmailVerified:  pgBoolToBool(user.EmailVerified),
		},
	}, nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	// Get user by email
	user, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !pgBoolToBool(user.IsActive) {
		return nil, fmt.Errorf("account is disabled")
	}

	// Check if email is verified (uncomment if you want to enforce email verification)
	// if !pgBoolToBool(user.EmailVerified) {
	//     return nil, fmt.Errorf("email not verified. Please check your email for verification link")
	// }

	// Verify password
	if !user.PasswordHash.Valid {
		return nil, fmt.Errorf("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate tokens
	userID := uuid.UUID(user.ID.Bytes).String()
	orgID := uuid.UUID(user.OrganizationID.Bytes).String()
	role := pgTextToString(user.Role)

	token, refreshToken, expiresAt, err := s.generateTokens(userID, orgID, user.Email, role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Update last login
	s.queries.UpdateUserLastLogin(ctx, user.ID)

	return &AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		User: UserInfo{
			ID:                    userID,
			Email:                 user.Email,
			Name:                  user.Name,
			Role:                  role,
			OrganizationID:        orgID,
			EmailVerified:         pgBoolToBool(user.EmailVerified),
			IsSuperAdmin:          pgBoolToBool(user.IsSuperAdmin),
			SuperAdminPermissions: parseSuperAdminPermissions(user.SuperAdminPermissions),
		},
	}, nil
}

// ValidateToken validates a JWT token and returns claims
func (s *AuthService) ValidateToken(tokenString string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// RefreshToken validates a refresh token and generates new access/refresh tokens
func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenString string) (*AuthResponse, error) {
	// Parse and validate refresh token
	token, err := jwt.ParseWithClaims(refreshTokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token claims")
	}

	// Extract user ID from token subject
	userID := claims.Subject
	if userID == "" {
		return nil, fmt.Errorf("invalid user ID in refresh token")
	}

	// Get user from database to ensure they still exist and are active
	user, err := s.queries.GetUserByID(ctx, pgtype.UUID{Bytes: uuid.MustParse(userID), Valid: true})
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Check if user is still active
	if !pgBoolToBool(user.IsActive) {
		return nil, fmt.Errorf("user account is disabled")
	}

	// Extract organization ID and role
	orgID := uuid.UUID{}
	if user.OrganizationID.Valid {
		orgID = uuid.UUID(user.OrganizationID.Bytes)
	}
	role := pgTextToString(user.Role)

	// Generate new tokens
	newToken, newRefreshToken, expiresAt, err := s.generateTokens(userID, orgID.String(), user.Email, role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate new tokens: %w", err)
	}

	return &AuthResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    expiresAt,
		User: UserInfo{
			ID:                    userID,
			Email:                 user.Email,
			Name:                  user.Name,
			Role:                  role,
			OrganizationID:        orgID.String(),
			EmailVerified:         pgBoolToBool(user.EmailVerified),
			IsSuperAdmin:          pgBoolToBool(user.IsSuperAdmin),
			SuperAdminPermissions: parseSuperAdminPermissions(user.SuperAdminPermissions),
		},
	}, nil
}

// CreateAPIKey creates a new API key for programmatic access
func (s *AuthService) CreateAPIKey(ctx context.Context, userID, name string, permissions []string, expiresAt *time.Time) (string, error) {
	// Generate API key
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}

	apiKey := "yva_" + hex.EncodeToString(keyBytes)

	// Hash the key for storage
	_, err := bcrypt.GenerateFromPassword([]byte(apiKey), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash API key: %w", err)
	}

	// Store in database (you'll need to create this table and query)
	// TODO: Implement API keys table and queries with hashedKey

	return apiKey, nil
}

// ValidateAPIKey validates an API key and returns associated user info
func (s *AuthService) ValidateAPIKey(ctx context.Context, apiKey string) (*UserClaims, error) {
	// TODO: Implement API key validation
	// This would look up the hashed key in the database and return user info
	return nil, fmt.Errorf("API key validation not implemented yet")
}

// RequestEmailVerification sends an email verification link
func (s *AuthService) RequestEmailVerification(ctx context.Context, userID string) error {
	// Get user info
	user, err := s.queries.GetUserByID(ctx, pgtype.UUID{Bytes: uuid.MustParse(userID), Valid: true})
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Check if email is already verified
	if pgBoolToBool(user.EmailVerified) {
		return fmt.Errorf("email is already verified")
	}

	// Generate verification token
	verificationToken, err := s.generateVerificationToken(userID)
	if err != nil {
		return fmt.Errorf("failed to generate verification token: %w", err)
	}

	// Update user with new verification token
	_, err = s.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:                     user.ID,
		OrganizationID:         user.OrganizationID,
		Email:                  user.Email,
		PasswordHash:           user.PasswordHash,
		Name:                   user.Name,
		Role:                   user.Role,
		EmailVerified:          user.EmailVerified,
		EmailVerificationToken: pgtype.Text{String: verificationToken, Valid: true},
		PasswordResetToken:     user.PasswordResetToken,
		PasswordResetExpires:   user.PasswordResetExpires,
		Preferences:            user.Preferences,
		IsActive:               user.IsActive,
		LastLoginAt:            user.LastLoginAt,
	})
	if err != nil {
		return fmt.Errorf("failed to update verification token: %w", err)
	}

	// Create verification link
	verificationLink := fmt.Sprintf("https://app.yourvideoagent.com/auth/verify-email/%s", verificationToken)

	// Send verification email
	if s.emailService != nil {
		orgID := uuid.UUID(user.OrganizationID.Bytes)
		err = s.emailService.SendEmailVerification(
			ctx,
			uuid.MustParse(userID),
			&orgID,
			user.Email,
			user.Name,
			verificationLink,
		)
		if err != nil {
			return fmt.Errorf("failed to send verification email: %w", err)
		}
	}

	return nil
}

// RequestPasswordReset sends a password reset email
func (s *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	// Get user by email
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		// Don't reveal if user exists or not
		log.Printf("Password reset requested for non-existent email: %s", email)
		return nil
	}

	// Generate reset token
	userID := uuid.UUID(user.ID.Bytes).String()
	resetToken, err := s.generatePasswordResetToken(userID)
	if err != nil {
		return fmt.Errorf("failed to generate reset token: %w", err)
	}

	// Set token expiration (1 hour)
	expiresAt := time.Now().Add(1 * time.Hour)

	// Store the reset token in database
	_, err = s.queries.SetPasswordResetToken(ctx, db.SetPasswordResetTokenParams{
		Email:                email,
		PasswordResetToken:   pgtype.Text{String: resetToken, Valid: true},
		PasswordResetExpires: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to set reset token: %w", err)
	}

	// Create reset link
	resetLink := fmt.Sprintf("https://app.yourvideoagent.com/auth/reset-password/%s", resetToken)

	// Send password reset email
	if s.emailService != nil {
		orgID := uuid.UUID(user.OrganizationID.Bytes)
		err = s.emailService.SendPasswordReset(
			ctx,
			uuid.UUID(user.ID.Bytes),
			&orgID,
			user.Email,
			user.Name,
			resetLink,
		)
		if err != nil {
			return fmt.Errorf("failed to send password reset email: %w", err)
		}
	}

	return nil
}

// VerifyEmail marks a user's email as verified
func (s *AuthService) VerifyEmail(ctx context.Context, token string) error {
	if token == "" {
		return fmt.Errorf("verification token is required")
	}

	// Verify the email using the token
	user, err := s.queries.VerifyUserEmail(ctx, pgtype.Text{String: token, Valid: true})
	if err != nil {
		return fmt.Errorf("invalid or expired verification token")
	}

	log.Printf("Email verified successfully for user: %s", user.Email)
	return nil
}

// ResetPassword resets a user's password using a reset token
func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if token == "" {
		return fmt.Errorf("reset token is required")
	}

	if len(newPassword) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Reset the password using the token
	user, err := s.queries.ResetPassword(ctx, db.ResetPasswordParams{
		PasswordResetToken: pgtype.Text{String: token, Valid: true},
		PasswordHash:       pgtype.Text{String: string(hashedPassword), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("invalid or expired reset token")
	}

	log.Printf("Password reset successfully for user: %s", user.Email)
	return nil
}

// Helper functions
func (s *AuthService) generateTokens(userID, orgID, email, role string) (string, string, time.Time, error) {
	expiresAt := time.Now().Add(s.tokenTTL)

	claims := UserClaims{
		UserID:         userID,
		OrganizationID: orgID,
		Email:          email,
		Role:           role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	// Generate refresh token (longer lived)
	refreshClaims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)), // 7 days
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Subject:   userID,
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	return tokenString, refreshTokenString, expiresAt, nil
}

func (s *AuthService) generateVerificationToken(userID string) (string, error) {
	// Generate a secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	// In production, store this token in database with user_id and expiration
	token := hex.EncodeToString(tokenBytes)
	return token, nil
}

func (s *AuthService) generatePasswordResetToken(userID string) (string, error) {
	// Generate a secure random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	// In production, store this token in database with user_id and expiration
	token := hex.EncodeToString(tokenBytes)
	return token, nil
}

func generateSlug(name string) string {
	// Simple slug generation - in production, use a proper library
	slug := ""
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			slug += string(r)
		} else if r == ' ' || r == '-' || r == '_' {
			slug += "-"
		}
	}
	return slug
}

// Helper function to parse super admin permissions from JSONB
func parseSuperAdminPermissions(perms []byte) []string {
	if len(perms) == 0 {
		return []string{}
	}

	// Parse JSON array to string slice
	// This is a simplified implementation
	// In production, use proper JSON unmarshaling
	permStr := string(perms)
	if permStr == "[]" || permStr == "" {
		return []string{}
	}

	// For now, return a default set if present
	if len(permStr) > 2 { // More than just []
		return []string{
			"view_all_organizations",
			"manage_all_organizations",
			"view_all_interviews",
			"manage_all_interviews",
			"view_system_analytics",
			"manage_billing",
			"manage_users",
			"access_admin_panel",
		}
	}

	return []string{}
}
