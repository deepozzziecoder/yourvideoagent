package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmailService struct {
	db              *pgxpool.Pool
	sesClient       *sesv2.Client
	templateManager *TemplateManager
	fromEmail       string
	fromName        string
}

type EmailTemplate struct {
	Subject     string
	HTMLContent string
	TextContent string
}

type EmailData struct {
	OrganizationID *uuid.UUID
	UserID         *uuid.UUID
	Type           string
	To             string
	TemplateData   map[string]interface{}
}

func NewEmailService(db *pgxpool.Pool, awsRegion, fromEmail, fromName string) (*EmailService, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(awsRegion))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	sesClient := sesv2.NewFromConfig(cfg)

	templateManager, err := NewTemplateManager()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize template manager: %w", err)
	}

	return &EmailService{
		db:              db,
		sesClient:       sesClient,
		templateManager: templateManager,
		fromEmail:       fromEmail,
		fromName:        fromName,
	}, nil
}

// SendEmail sends an email and logs it to the database
func (es *EmailService) SendEmail(ctx context.Context, data EmailData) error {
	template, err := es.getEmailTemplate(data.Type, data.TemplateData)
	if err != nil {
		return fmt.Errorf("failed to get email template: %w", err)
	}

	// Create email notification record
	notificationID := uuid.New()
	_, err = es.db.Exec(ctx, `
		INSERT INTO email_notifications (
			id, organization_id, user_id, email_type, recipient_email, 
			subject, html_content, text_content, template_data, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		notificationID, data.OrganizationID, data.UserID, data.Type, data.To,
		template.Subject, template.HTMLContent, template.TextContent, data.TemplateData, "pending",
	)
	if err != nil {
		return fmt.Errorf("failed to create email notification record: %w", err)
	}

	// Send email via SES
	input := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(fmt.Sprintf("%s <%s>", es.fromName, es.fromEmail)),
		Destination: &types.Destination{
			ToAddresses: []string{data.To},
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{
					Data: aws.String(template.Subject),
				},
				Body: &types.Body{
					Html: &types.Content{
						Data: aws.String(template.HTMLContent),
					},
					Text: &types.Content{
						Data: aws.String(template.TextContent),
					},
				},
			},
		},
	}

	result, err := es.sesClient.SendEmail(ctx, input)
	if err != nil {
		// Update notification record with error
		_, updateErr := es.db.Exec(ctx, `
			UPDATE email_notifications 
			SET status = 'failed', error_message = $1, retry_count = retry_count + 1
			WHERE id = $2`,
			err.Error(), notificationID,
		)
		if updateErr != nil {
			log.Printf("Failed to update email notification error: %v", updateErr)
		}
		return fmt.Errorf("failed to send email: %w", err)
	}

	// Update notification record with success
	_, err = es.db.Exec(ctx, `
		UPDATE email_notifications 
		SET status = 'sent', ses_message_id = $1, sent_at = CURRENT_TIMESTAMP
		WHERE id = $2`,
		*result.MessageId, notificationID,
	)
	if err != nil {
		log.Printf("Failed to update email notification success: %v", err)
	}

	return nil
}

// getEmailTemplate returns the appropriate email template based on type
func (es *EmailService) getEmailTemplate(emailType string, data map[string]interface{}) (*EmailTemplate, error) {
	// Add current time to template data if not present
	if data == nil {
		data = make(map[string]interface{})
	}

	// Add default values and current time
	if _, exists := data["RegistrationTime"]; !exists {
		data["RegistrationTime"] = time.Now().Format("January 2, 2006 at 3:04 PM")
	}
	if _, exists := data["SubscriptionDate"]; !exists {
		data["SubscriptionDate"] = time.Now().Format("January 2, 2006")
	}

	return es.templateManager.RenderTemplate(emailType, data)
}

// Helper function to safely get string from template data
func getStringFromData(data map[string]interface{}, key, defaultValue string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}

// SendWelcomeEmail sends a welcome email to a new user
func (es *EmailService) SendWelcomeEmail(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, email, name, orgName string) error {
	return es.SendEmail(ctx, EmailData{
		OrganizationID: &orgID,
		UserID:         &userID,
		Type:           "welcome",
		To:             email,
		TemplateData: map[string]interface{}{
			"Name":             name,
			"OrganizationName": orgName,
		},
	})
}

// SendPaymentReceipt sends a payment receipt email
func (es *EmailService) SendPaymentReceipt(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, email, name, planName, amount, credits, invoiceNumber string) error {
	return es.SendEmail(ctx, EmailData{
		OrganizationID: &orgID,
		UserID:         &userID,
		Type:           "payment_receipt",
		To:             email,
		TemplateData: map[string]interface{}{
			"Name":          name,
			"Amount":        amount,
			"PlanName":      planName,
			"Credits":       credits,
			"InvoiceNumber": invoiceNumber,
			"Date":          time.Now().Format("January 2, 2006"),
		},
	})
}

// SendLowCreditsAlert sends a low credits warning email
func (es *EmailService) SendLowCreditsAlert(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, email, name string, creditsRemaining int, purchaseLink string) error {
	return es.SendEmail(ctx, EmailData{
		OrganizationID: &orgID,
		UserID:         &userID,
		Type:           "low_credits",
		To:             email,
		TemplateData: map[string]interface{}{
			"Name":             name,
			"CreditsRemaining": fmt.Sprintf("%d", creditsRemaining),
			"PurchaseLink":     purchaseLink,
		},
	})
}

// SendAdminNewUserNotification sends notification to admin about new user
func (es *EmailService) SendAdminNewUserNotification(ctx context.Context, adminEmail, userName, userEmail, orgName string) error {
	return es.SendEmail(ctx, EmailData{
		Type: "admin_new_user",
		To:   adminEmail,
		TemplateData: map[string]interface{}{
			"UserName":         userName,
			"UserEmail":        userEmail,
			"OrganizationName": orgName,
		},
	})
}

// SendEmailVerification sends an email verification email
func (es *EmailService) SendEmailVerification(ctx context.Context, userID uuid.UUID, orgID *uuid.UUID, email, name, verificationLink string) error {
	return es.SendEmail(ctx, EmailData{
		OrganizationID: orgID,
		UserID:         &userID,
		Type:           "email_verification",
		To:             email,
		TemplateData: map[string]interface{}{
			"Name":             name,
			"VerificationLink": verificationLink,
		},
	})
}

// SendCreditsPurchased sends a credits purchased confirmation email
func (es *EmailService) SendCreditsPurchased(ctx context.Context, userID uuid.UUID, orgID uuid.UUID, email, name string, creditsAdded, totalCredits int, amount string) error {
	return es.SendEmail(ctx, EmailData{
		OrganizationID: &orgID,
		UserID:         &userID,
		Type:           "credits_purchased",
		To:             email,
		TemplateData: map[string]interface{}{
			"Name":         name,
			"CreditsAdded": fmt.Sprintf("%d", creditsAdded),
			"TotalCredits": fmt.Sprintf("%d", totalCredits),
			"Amount":       amount,
		},
	})
}

// SendAdminNewSubscription sends notification to admin about new subscription
func (es *EmailService) SendAdminNewSubscription(ctx context.Context, adminEmail, userName, orgName, planName, amount string) error {
	return es.SendEmail(ctx, EmailData{
		Type: "admin_new_subscription",
		To:   adminEmail,
		TemplateData: map[string]interface{}{
			"UserName":         userName,
			"OrganizationName": orgName,
			"PlanName":         planName,
			"Amount":           amount,
		},
	})
}

// SendPasswordReset sends a password reset email
func (es *EmailService) SendPasswordReset(ctx context.Context, userID uuid.UUID, orgID *uuid.UUID, email, name, resetLink string) error {
	return es.SendEmail(ctx, EmailData{
		OrganizationID: orgID,
		UserID:         &userID,
		Type:           "password_reset",
		To:             email,
		TemplateData: map[string]interface{}{
			"Name":      name,
			"ResetLink": resetLink,
		},
	})
}
