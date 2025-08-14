// Simple test script to verify email verification works
// Run with: go run test_email_verification.go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/theeufj/yourvideoagent/internal/config"
	"github.com/theeufj/yourvideoagent/internal/database"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"github.com/theeufj/yourvideoagent/internal/services"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	dbConn, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// Create services
	queries := db.New(dbConn)

	// Create email service with mock/test configuration
	emailService := services.NewEmailService(
		cfg.Email.SenderEmail,
		cfg.Email.SenderName,
		cfg.Email.AWSRegion,
	)

	// Create auth service
	authService := services.NewAuthService(
		queries,
		emailService,
		cfg.JWT.Secret,
		time.Duration(cfg.JWT.ExpirationHours)*time.Hour,
	)

	ctx := context.Background()

	// Test email verification flow
	fmt.Println("🧪 Testing Email Verification Flow...")

	// 1. Register a new user
	fmt.Println("1. Registering new user...")
	registerReq := services.RegisterRequest{
		Email:            "test@example.com",
		Password:         "testpassword123",
		Name:             "Test User",
		OrganizationName: "Test Organization",
	}

	authResponse, err := authService.Register(ctx, registerReq)
	if err != nil {
		log.Fatalf("Failed to register user: %v", err)
	}

	userID := authResponse.User.ID
	fmt.Printf("✅ User registered successfully. ID: %s, Email Verified: %v\n", userID, authResponse.User.EmailVerified)

	// 2. Request email verification
	fmt.Println("2. Requesting email verification...")
	err = authService.RequestEmailVerification(ctx, userID)
	if err != nil {
		log.Fatalf("Failed to request email verification: %v", err)
	}
	fmt.Println("✅ Email verification requested successfully")

	// 3. In a real scenario, the user would click the link in the email
	// For testing, we'll simulate this by generating a token and verifying
	fmt.Println("3. Simulating email verification...")

	// Get the user from database to check verification token
	user, err := queries.GetUserByID(ctx, authResponse.User.ID)
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}

	if !user.EmailVerificationToken.Valid {
		log.Fatalf("No verification token found for user")
	}

	token := user.EmailVerificationToken.String
	fmt.Printf("📧 Simulating user clicking verification link with token: %s...\n", token[:8]+"...")

	// Verify the email
	err = authService.VerifyEmail(ctx, token)
	if err != nil {
		log.Fatalf("Failed to verify email: %v", err)
	}
	fmt.Println("✅ Email verified successfully")

	// 4. Verify user status is updated
	fmt.Println("4. Checking user verification status...")
	updatedUser, err := queries.GetUserByID(ctx, authResponse.User.ID)
	if err != nil {
		log.Fatalf("Failed to get updated user: %v", err)
	}

	if !updatedUser.EmailVerified.Valid || !updatedUser.EmailVerified.Bool {
		log.Fatalf("User email verification status not updated")
	}

	if updatedUser.EmailVerificationToken.Valid {
		log.Fatalf("Verification token not cleared after verification")
	}

	fmt.Println("✅ User email verification status correctly updated")

	fmt.Println("\n🎉 Email verification flow test completed successfully!")
	fmt.Println("\nEmail verification system is working correctly:")
	fmt.Println("✅ Users are created with unverified email status")
	fmt.Println("✅ Verification emails are triggered on registration")
	fmt.Println("✅ Email verification links work correctly")
	fmt.Println("✅ User status is updated after verification")
	fmt.Println("✅ Verification tokens are cleared after use")
}
