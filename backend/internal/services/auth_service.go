package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	queries      *db.Queries
	emailService *EmailService
	jwtSecret    []byte
	tokenTTL     time.Duration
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
	Email            string `json:"email" validate:"required,email"`
	Password         string `json:"password" validate:"required,min=8"`
	Name             string `json:"name" validate:"required"`
	OrganizationName string `json:"organization_name,omitempty"`
}

type AuthResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserInfo  `json:"user"`
}

type UserInfo struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	Name           string `json:"name"`
	Role           string `json:"role"`
	OrganizationID string `json:"organization_id"`
	EmailVerified  bool   `json:"email_verified"`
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

func NewAuthService(queries *db.Queries, emailService *EmailService, jwtSecret string, tokenTTL time.Duration) *AuthService {
	return &AuthService{
		queries:      queries,
		emailService: emailService,
		jwtSecret:    []byte(jwtSecret),
		tokenTTL:     tokenTTL,
	}
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	// Check if user already exists
	existingUser, err := s.queries.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser.ID.Valid {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create organization if provided
	var orgID uuid.UUID
	if req.OrganizationName != "" {
		// Create new organization
		org, err := s.queries.CreateOrganization(ctx, db.CreateOrganizationParams{
			ID:                      pgtype.UUID{Bytes: uuid.New(), Valid: true},
			Name:                    req.OrganizationName,
			Slug:                    generateSlug(req.OrganizationName),
			PrimaryColor:            pgtype.Text{String: "#3b82f6", Valid: true},
			SecondaryColor:          pgtype.Text{String: "#64748b", Valid: true},
			PlanType:                pgtype.Text{String: "free", Valid: true},
			MaxMonthlyInterviews:    pgtype.Int4{Int32: 50, Valid: true},
			InterviewsUsedThisMonth: pgtype.Int4{Int32: 0, Valid: true},
			IsActive:                pgtype.Bool{Bool: true, Valid: true},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create organization: %w", err)
		}
		orgID = uuid.UUID(org.ID.Bytes)
	} else {
		// Use default organization (for single-tenant setups)
		orgID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	}

	// Create user
	userID := uuid.New()

	// Generate email verification token
	verificationToken, err := s.generateVerificationToken(userID.String())
	if err != nil {
		return nil, fmt.Errorf("failed to generate verification token: %w", err)
	}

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
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	token, refreshToken, expiresAt, err := s.generateTokens(userID.String(), orgID.String(), req.Email, "admin")
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	// Send welcome email and email verification
	if s.emailService != nil {
		orgName := req.OrganizationName
		if orgName == "" {
			orgName = "YourVideoAgent"
		}

		// Send email verification first
		verificationLink := fmt.Sprintf("https://app.yourvideoagent.com/auth/verify-email/%s", verificationToken)
		err = s.emailService.SendEmailVerification(
			ctx,
			userID,
			&orgID,
			req.Email,
			req.Name,
			verificationLink,
		)
		if err != nil {
			log.Printf("Failed to send verification email to %s: %v", req.Email, err)
			// Don't fail registration if email fails
		}

		// Also send welcome email (you can remove this if you only want verification email)
		err = s.emailService.SendWelcomeEmail(
			ctx,
			userID,
			orgID,
			req.Email,
			req.Name,
			orgName,
		)
		if err != nil {
			log.Printf("Failed to send welcome email to %s: %v", req.Email, err)
			// Don't fail registration if email fails
		}

		// Send admin notification for new user
		adminEmail := "admin@yourvideoagent.com" // TODO: Make this configurable
		err = s.emailService.SendAdminNewUserNotification(
			ctx,
			adminEmail,
			req.Name,
			req.Email,
			orgName,
		)
		if err != nil {
			log.Printf("Failed to send admin notification for new user %s: %v", req.Email, err)
		}
	}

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
			ID:             userID,
			Email:          user.Email,
			Name:           user.Name,
			Role:           role,
			OrganizationID: orgID,
			EmailVerified:  pgBoolToBool(user.EmailVerified),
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
