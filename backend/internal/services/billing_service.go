package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/customer"
	"github.com/stripe/stripe-go/v79/paymentmethod"
	"github.com/stripe/stripe-go/v79/subscription"
)

type BillingService struct {
	db              *pgxpool.Pool
	emailService    *EmailService
	stripeSecretKey string
}

// Add Stripe configuration
type StripeConfig struct {
	SecretKey      string
	PublishableKey string
	WebhookSecret  string
}

// CustomerData represents data needed to create a Stripe customer
type CustomerData struct {
	Email   string
	Name    string
	Address BillingAddress
}

type SubscriptionPlan struct {
	ID                      uuid.UUID `json:"id"`
	Name                    string    `json:"name"`
	Slug                    string    `json:"slug"`
	Description             string    `json:"description"`
	MonthlyPriceCents       int       `json:"monthly_price_cents"`
	YearlyPriceCents        *int      `json:"yearly_price_cents"`
	StripeMonthlyPriceID    *string   `json:"stripe_monthly_price_id"`
	StripeYearlyPriceID     *string   `json:"stripe_yearly_price_id"`
	MonthlyInterviewCredits int       `json:"monthly_interview_credits"`
	Features                []string  `json:"features"`
	MaxTeamMembers          *int      `json:"max_team_members"`
	StorageGB               *int      `json:"storage_gb"`
	IsActive                bool      `json:"is_active"`
	IsFeatured              bool      `json:"is_featured"`
	SortOrder               int       `json:"sort_order"`
}

type CreditPackage struct {
	ID            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   string    `json:"description"`
	CreditsAmount int       `json:"credits_amount"`
	PriceCents    int       `json:"price_cents"`
	StripePriceID *string   `json:"stripe_price_id"`
	IsActive      bool      `json:"is_active"`
	IsBonus       bool      `json:"is_bonus"`
	ExpiresDays   *int      `json:"expires_days"`
	Popular       bool      `json:"popular"`
	SortOrder     int       `json:"sort_order"`
}

type CreditTransaction struct {
	ID                       uuid.UUID  `json:"id"`
	OrganizationID           uuid.UUID  `json:"organization_id"`
	TransactionType          string     `json:"transaction_type"`
	Amount                   int        `json:"amount"`
	Description              string     `json:"description"`
	InterviewSessionID       *uuid.UUID `json:"interview_session_id"`
	StripePaymentIntentID    *string    `json:"stripe_payment_intent_id"`
	StripeInvoiceID          *string    `json:"stripe_invoice_id"`
	CreditsBalanceAfter      int        `json:"credits_balance_after"`
	BonusCreditsBalanceAfter int        `json:"bonus_credits_balance_after"`
	CreatedAt                time.Time  `json:"created_at"`
}

type OrganizationCredits struct {
	OrganizationID     uuid.UUID  `json:"organization_id"`
	InterviewCredits   int        `json:"interview_credits"`
	BonusCredits       int        `json:"bonus_credits"`
	CreditsResetDate   *time.Time `json:"credits_reset_date"`
	SubscriptionStatus string     `json:"subscription_status"`
	PlanType           string     `json:"plan_type"`
}

func NewBillingService(db *pgxpool.Pool, emailService *EmailService, stripeSecretKey string) *BillingService {
	// Set the Stripe secret key globally
	stripe.Key = stripeSecretKey

	return &BillingService{
		db:              db,
		emailService:    emailService,
		stripeSecretKey: stripeSecretKey,
	}
}

// GetSubscriptionPlans returns all active subscription plans
func (bs *BillingService) GetSubscriptionPlans(ctx context.Context) ([]SubscriptionPlan, error) {
	query := `
		SELECT id, name, slug, description, monthly_price_cents, yearly_price_cents,
		       stripe_monthly_price_id, stripe_yearly_price_id, monthly_interview_credits,
		       features, max_team_members, storage_gb, is_active, is_featured, sort_order
		FROM subscription_plans 
		WHERE is_active = true 
		ORDER BY sort_order ASC`

	rows, err := bs.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query subscription plans: %w", err)
	}
	defer rows.Close()

	var plans []SubscriptionPlan
	for rows.Next() {
		var plan SubscriptionPlan
		var features []string

		err := rows.Scan(
			&plan.ID, &plan.Name, &plan.Slug, &plan.Description,
			&plan.MonthlyPriceCents, &plan.YearlyPriceCents,
			&plan.StripeMonthlyPriceID, &plan.StripeYearlyPriceID,
			&plan.MonthlyInterviewCredits, &features,
			&plan.MaxTeamMembers, &plan.StorageGB,
			&plan.IsActive, &plan.IsFeatured, &plan.SortOrder,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan subscription plan: %w", err)
		}

		plan.Features = features
		plans = append(plans, plan)
	}

	return plans, nil
}

// GetCreditPackages returns all active credit packages
func (bs *BillingService) GetCreditPackages(ctx context.Context) ([]CreditPackage, error) {
	query := `
		SELECT id, name, slug, description, credits_amount, price_cents,
		       stripe_price_id, is_active, is_bonus, expires_days, popular, sort_order
		FROM credit_packages 
		WHERE is_active = true 
		ORDER BY sort_order ASC`

	rows, err := bs.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query credit packages: %w", err)
	}
	defer rows.Close()

	var packages []CreditPackage
	for rows.Next() {
		var pkg CreditPackage

		err := rows.Scan(
			&pkg.ID, &pkg.Name, &pkg.Slug, &pkg.Description,
			&pkg.CreditsAmount, &pkg.PriceCents, &pkg.StripePriceID,
			&pkg.IsActive, &pkg.IsBonus, &pkg.ExpiresDays,
			&pkg.Popular, &pkg.SortOrder,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan credit package: %w", err)
		}

		packages = append(packages, pkg)
	}

	return packages, nil
}

// GetOrganizationCredits returns the current credit status for an organization
func (bs *BillingService) GetOrganizationCredits(ctx context.Context, orgID uuid.UUID) (*OrganizationCredits, error) {
	query := `
		SELECT id, interview_credits, bonus_credits, credits_reset_date, 
		       subscription_status, plan_type
		FROM organizations 
		WHERE id = $1`

	var credits OrganizationCredits
	err := bs.db.QueryRow(ctx, query, orgID).Scan(
		&credits.OrganizationID, &credits.InterviewCredits, &credits.BonusCredits,
		&credits.CreditsResetDate, &credits.SubscriptionStatus, &credits.PlanType,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get organization credits: %w", err)
	}

	return &credits, nil
}

// AddCredits adds credits to an organization's account
func (bs *BillingService) AddCredits(ctx context.Context, orgID uuid.UUID, credits int, transactionType, description string, stripePaymentIntentID *string) error {
	tx, err := bs.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Update organization credits
	var newBalance int
	err = tx.QueryRow(ctx, `
		UPDATE organizations 
		SET interview_credits = interview_credits + $1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 
		RETURNING interview_credits`,
		credits, orgID,
	).Scan(&newBalance)
	if err != nil {
		return fmt.Errorf("failed to update organization credits: %w", err)
	}

	// Log the transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO credit_transactions (
			organization_id, transaction_type, amount, description,
			stripe_payment_intent_id, credits_balance_after
		) VALUES ($1, $2, $3, $4, $5, $6)`,
		orgID, transactionType, credits, description, stripePaymentIntentID, newBalance,
	)
	if err != nil {
		return fmt.Errorf("failed to log credit transaction: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// UpdateSubscription updates an organization's subscription plan
func (bs *BillingService) UpdateSubscription(ctx context.Context, orgID uuid.UUID, planSlug string, stripeCustomerID, stripeSubscriptionID *string) error {
	// Get the plan details
	var planCredits int
	var planName string
	err := bs.db.QueryRow(ctx, `
		SELECT monthly_interview_credits, name 
		FROM subscription_plans 
		WHERE slug = $1 AND is_active = true`,
		planSlug,
	).Scan(&planCredits, &planName)
	if err != nil {
		return fmt.Errorf("failed to get plan details: %w", err)
	}

	tx, err := bs.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Update organization subscription
	var newCreditsBalance int
	err = tx.QueryRow(ctx, `
		UPDATE organizations 
		SET plan_type = $1,
		    interview_credits = $2,
		    stripe_customer_id = COALESCE($3, stripe_customer_id),
		    stripe_subscription_id = COALESCE($4, stripe_subscription_id),
		    credits_reset_date = CURRENT_TIMESTAMP + INTERVAL '30 days',
		    subscription_status = 'active',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING interview_credits`,
		planSlug, planCredits, stripeCustomerID, stripeSubscriptionID, orgID,
	).Scan(&newCreditsBalance)
	if err != nil {
		return fmt.Errorf("failed to update organization subscription: %w", err)
	}

	// Log the credit transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO credit_transactions (
			organization_id, transaction_type, amount, description,
			credits_balance_after
		) VALUES ($1, $2, $3, $4, $5)`,
		orgID, "subscription_renewal", planCredits,
		fmt.Sprintf("Monthly credits for %s plan", planName),
		newCreditsBalance,
	)
	if err != nil {
		return fmt.Errorf("failed to log subscription transaction: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetCreditTransactions returns credit transaction history for an organization
func (bs *BillingService) GetCreditTransactions(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]CreditTransaction, error) {
	query := `
		SELECT id, organization_id, transaction_type, amount, description,
		       interview_session_id, stripe_payment_intent_id, stripe_invoice_id,
		       credits_balance_after, bonus_credits_balance_after, created_at
		FROM credit_transactions 
		WHERE organization_id = $1 
		ORDER BY created_at DESC 
		LIMIT $2 OFFSET $3`

	rows, err := bs.db.Query(ctx, query, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query credit transactions: %w", err)
	}
	defer rows.Close()

	var transactions []CreditTransaction
	for rows.Next() {
		var tx CreditTransaction

		err := rows.Scan(
			&tx.ID, &tx.OrganizationID, &tx.TransactionType, &tx.Amount,
			&tx.Description, &tx.InterviewSessionID, &tx.StripePaymentIntentID,
			&tx.StripeInvoiceID, &tx.CreditsBalanceAfter, &tx.BonusCreditsBalanceAfter,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan credit transaction: %w", err)
		}

		transactions = append(transactions, tx)
	}

	return transactions, nil
}

// CheckLowCredits checks if organization has low credits and sends alert if needed
func (bs *BillingService) CheckLowCredits(ctx context.Context, orgID uuid.UUID) error {
	// Get organization and user details
	var credits int
	var orgName, userEmail, userName string
	err := bs.db.QueryRow(ctx, `
		SELECT o.interview_credits, o.name, u.email, u.name
		FROM organizations o
		JOIN users u ON u.organization_id = o.id
		WHERE o.id = $1 AND u.role = 'admin'
		LIMIT 1`,
		orgID,
	).Scan(&credits, &orgName, &userEmail, &userName)
	if err != nil {
		return fmt.Errorf("failed to get organization details: %w", err)
	}

	// Check if credits are low (less than 5)
	if credits <= 5 && credits > 0 {
		// Check if we've already sent a low credits email recently (within 7 days)
		var recentAlert bool
		err = bs.db.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM email_notifications 
				WHERE organization_id = $1 
				AND email_type = 'low_credits' 
				AND status = 'sent'
				AND sent_at > CURRENT_TIMESTAMP - INTERVAL '7 days'
			)`,
			orgID,
		).Scan(&recentAlert)
		if err != nil {
			log.Printf("Failed to check recent low credits alert: %v", err)
		}

		if !recentAlert {
			purchaseLink := fmt.Sprintf("https://yourvideoagent.com/billing?org=%s", orgID)
			// Get the actual admin user ID for this organization
			var adminUserID *uuid.UUID
			var tempUserID uuid.UUID
			err = bs.db.QueryRow(ctx, `
				SELECT id FROM users 
				WHERE organization_id = $1 AND role = 'admin' 
				LIMIT 1`,
				orgID,
			).Scan(&tempUserID)
			if err != nil {
				log.Printf("Failed to get admin user ID for org %s: %v", orgID, err)
				adminUserID = nil // use nil when no valid user found
			} else {
				adminUserID = &tempUserID
			}

			err = bs.emailService.SendLowCreditsAlert(ctx, adminUserID, orgID, userEmail, userName, credits, purchaseLink)
			if err != nil {
				log.Printf("Failed to send low credits alert: %v", err)
			}
		}
	}

	return nil
}

// ResetMonthlyCredits resets monthly credits for organizations (called by cron job)
func (bs *BillingService) ResetMonthlyCredits(ctx context.Context) error {
	query := `
		UPDATE organizations 
		SET interview_credits = sp.monthly_interview_credits,
		    interviews_used_this_month = 0,
		    credits_reset_date = CURRENT_TIMESTAMP + INTERVAL '30 days',
		    updated_at = CURRENT_TIMESTAMP
		FROM subscription_plans sp
		WHERE organizations.plan_type = sp.slug
		AND organizations.credits_reset_date < CURRENT_TIMESTAMP
		AND organizations.subscription_status = 'active'`

	result, err := bs.db.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to reset monthly credits: %w", err)
	}

	rowsAffected := result.RowsAffected()
	log.Printf("Reset monthly credits for %d organizations", rowsAffected)

	return nil
}

// CheckCreditsBeforeBotInvitation checks if organization has sufficient credits for bot invitation
// Returns error if insufficient credits, sends low credit notification if applicable
func (bs *BillingService) CheckCreditsBeforeBotInvitation(ctx context.Context, orgID uuid.UUID) error {
	// Get organization credits and owner details
	var credits int
	var orgName, ownerEmail, ownerName string
	var planType string

	err := bs.db.QueryRow(ctx, `
		SELECT o.interview_credits, o.name, o.plan_type, u.email, u.name
		FROM organizations o
		JOIN users u ON u.organization_id = o.id
		WHERE o.id = $1 AND u.role = 'admin'
		LIMIT 1`,
		orgID,
	).Scan(&credits, &orgName, &planType, &ownerEmail, &ownerName)
	if err != nil {
		return fmt.Errorf("failed to get organization details: %w", err)
	}

	// Check if organization has any credits remaining
	if credits <= 0 {
		// No credits available - send urgent notification and block bot invitation
		err = bs.sendUrgentCreditNotification(ctx, orgID, ownerEmail, ownerName, orgName, credits, planType)
		if err != nil {
			log.Printf("Failed to send urgent credit notification: %v", err)
		}
		return fmt.Errorf("insufficient interview credits. Your organization has %d credits remaining. Please purchase more credits or upgrade your plan to continue using bot interviews", credits)
	}

	// Check if credits are low (5 or fewer) and send warning
	if credits <= 5 {
		err = bs.sendLowCreditWarning(ctx, orgID, ownerEmail, ownerName, orgName, credits, planType)
		if err != nil {
			log.Printf("Failed to send low credit warning: %v", err)
		}
	}

	return nil
}

// sendLowCreditWarning sends a warning email when credits are low but not yet exhausted
func (bs *BillingService) sendLowCreditWarning(ctx context.Context, orgID uuid.UUID, email, name, orgName string, credits int, planType string) error {
	// Check if we've already sent a low credits warning recently (within 24 hours)
	var recentWarning bool
	err := bs.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM email_notifications 
			WHERE organization_id = $1 
			AND email_type = 'low_credits_warning' 
			AND status = 'sent'
			AND sent_at > CURRENT_TIMESTAMP - INTERVAL '24 hours'
		)`,
		orgID,
	).Scan(&recentWarning)
	if err != nil {
		log.Printf("Failed to check recent low credits warning: %v", err)
	}

	if recentWarning {
		return nil // Don't spam with warnings
	}

	purchaseLink := fmt.Sprintf("https://yourvideoagent.com/billing?org=%s", orgID)

	if bs.emailService != nil {
		// Get the actual admin user ID for this organization
		var adminUserID *uuid.UUID
		var tempUserID uuid.UUID
		err = bs.db.QueryRow(ctx, `
			SELECT id FROM users 
			WHERE organization_id = $1 AND role = 'admin' 
			LIMIT 1`,
			orgID,
		).Scan(&tempUserID)
		if err != nil {
			log.Printf("Failed to get admin user ID for org %s: %v", orgID, err)
			adminUserID = nil // use nil when no valid user found
		} else {
			adminUserID = &tempUserID
		}

		err = bs.emailService.SendLowCreditsAlert(ctx, adminUserID, orgID, email, name, credits, purchaseLink)
		if err != nil {
			return fmt.Errorf("failed to send low credits warning email: %w", err)
		}
	}

	log.Printf("Sent low credits warning to %s (%s) - %d credits remaining", name, email, credits)
	return nil
}

// sendUrgentCreditNotification sends an urgent email when credits are completely exhausted
func (bs *BillingService) sendUrgentCreditNotification(ctx context.Context, orgID uuid.UUID, email, name, orgName string, credits int, planType string) error {
	// Check if we've already sent an urgent notification recently (within 12 hours)
	var recentUrgent bool
	err := bs.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM email_notifications 
			WHERE organization_id = $1 
			AND email_type = 'credits_exhausted' 
			AND status = 'sent'
			AND sent_at > CURRENT_TIMESTAMP - INTERVAL '12 hours'
		)`,
		orgID,
	).Scan(&recentUrgent)
	if err != nil {
		log.Printf("Failed to check recent urgent credit notification: %v", err)
	}

	if recentUrgent {
		return nil // Don't spam with urgent notifications
	}

	purchaseLink := fmt.Sprintf("https://yourvideoagent.com/billing?org=%s&urgent=true", orgID)

	if bs.emailService != nil {
		// Send urgent notification using a different email type
		templateData := map[string]interface{}{
			"Name":         name,
			"OrgName":      orgName,
			"Credits":      credits,
			"PurchaseLink": purchaseLink,
			"PlanType":     planType,
		}

		emailData := EmailData{
			OrganizationID: &orgID,
			UserID:         nil,
			Type:           "credits_exhausted",
			To:             email,
			TemplateData:   templateData,
		}

		err = bs.emailService.SendEmail(ctx, emailData)
		if err != nil {
			return fmt.Errorf("failed to send urgent credits notification: %w", err)
		}
	}

	log.Printf("Sent urgent credits exhausted notification to %s (%s) - %d credits remaining", name, email, credits)
	return nil
}

// DeductCreditForBotInvitation deducts a credit when a bot is successfully invited
func (bs *BillingService) DeductCreditForBotInvitation(ctx context.Context, orgID uuid.UUID, sessionID uuid.UUID, meetingURL string) error {
	tx, err := bs.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Deduct one credit and get new balance
	var newBalance int
	err = tx.QueryRow(ctx, `
		UPDATE organizations 
		SET interview_credits = interview_credits - 1,
		    interviews_used_this_month = interviews_used_this_month + 1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND interview_credits > 0
		RETURNING interview_credits`,
		orgID,
	).Scan(&newBalance)
	if err != nil {
		return fmt.Errorf("failed to deduct credit: %w", err)
	}

	// Log the credit transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO credit_transactions (
			organization_id, transaction_type, amount, description,
			interview_session_id, credits_balance_after
		) VALUES ($1, $2, $3, $4, $5, $6)`,
		orgID, "bot_invitation", -1,
		fmt.Sprintf("Bot invited to meeting: %s", meetingURL),
		sessionID, newBalance,
	)
	if err != nil {
		return fmt.Errorf("failed to log credit transaction: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Deducted 1 credit for bot invitation. Organization %s now has %d credits", orgID, newBalance)

	// Check if credits are now low and send notification
	if newBalance <= 5 && newBalance > 0 {
		// Get owner details for notification
		var ownerEmail, ownerName, orgName, planType string
		err = bs.db.QueryRow(ctx, `
			SELECT o.name, o.plan_type, u.email, u.name
			FROM organizations o
			JOIN users u ON u.organization_id = o.id
			WHERE o.id = $1 AND u.role = 'admin'
			LIMIT 1`,
			orgID,
		).Scan(&orgName, &planType, &ownerEmail, &ownerName)
		if err == nil {
			go func() {
				if err := bs.sendLowCreditWarning(context.Background(), orgID, ownerEmail, ownerName, orgName, newBalance, planType); err != nil {
					log.Printf("Failed to send low credit warning after deduction: %v", err)
				}
			}()
		}
	}

	return nil
}

// UpdateOrganizationPlan updates an organization's plan type and bot limits based on subscription
func (bs *BillingService) UpdateOrganizationPlan(ctx context.Context, userID uuid.UUID, planType string, maxBots int, stripeCustomerID, stripeSubscriptionID string) error {
	// First, find the organization for this user
	var orgID uuid.UUID
	err := bs.db.QueryRow(ctx, `
		SELECT organization_id 
		FROM users 
		WHERE id = $1
	`, userID).Scan(&orgID)

	if err != nil {
		return fmt.Errorf("failed to find organization for user: %w", err)
	}

	// Update organization with plan type, bot limits, and Stripe info
	query := `
		UPDATE organizations 
		SET plan_type = $1,
		    max_bot_configurations = $2,
		    stripe_customer_id = $3,
		    stripe_subscription_id = $4,
		    subscription_status = 'active',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`

	_, err = bs.db.Exec(ctx, query, planType, maxBots, stripeCustomerID, stripeSubscriptionID, orgID)
	if err != nil {
		return fmt.Errorf("failed to update organization plan: %w", err)
	}

	log.Printf("Updated organization %s to %s plan with %d max bots", orgID, planType, maxBots)
	return nil
}

// GetOrganizationIDByUserID returns the organization ID for a given user ID
func (bs *BillingService) GetOrganizationIDByUserID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var orgID uuid.UUID
	err := bs.db.QueryRow(ctx, `
		SELECT organization_id 
		FROM users 
		WHERE id = $1
	`, userID).Scan(&orgID)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to find organization for user: %w", err)
	}

	return orgID, nil
} // GetSubscriptionPlanBySlug retrieves a subscription plan by its slug
func (bs *BillingService) GetSubscriptionPlanBySlug(ctx context.Context, slug string) (*SubscriptionPlan, error) {
	query := `
		SELECT id, name, slug, description, monthly_price_cents, yearly_price_cents,
		       stripe_monthly_price_id, stripe_yearly_price_id, monthly_interview_credits,
		       features, max_team_members, storage_gb, is_active, is_featured, sort_order
		FROM subscription_plans 
		WHERE slug = $1 AND is_active = true`

	var plan SubscriptionPlan
	var features []string

	err := bs.db.QueryRow(ctx, query, slug).Scan(
		&plan.ID, &plan.Name, &plan.Slug, &plan.Description,
		&plan.MonthlyPriceCents, &plan.YearlyPriceCents,
		&plan.StripeMonthlyPriceID, &plan.StripeYearlyPriceID,
		&plan.MonthlyInterviewCredits, &features,
		&plan.MaxTeamMembers, &plan.StorageGB,
		&plan.IsActive, &plan.IsFeatured, &plan.SortOrder,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription plan %s: %w", slug, err)
	}

	plan.Features = features
	return &plan, nil
}

// CreateStripeCustomer creates a new Stripe customer
func (bs *BillingService) CreateStripeCustomer(ctx context.Context, customerData CustomerData) (string, error) {
	params := &stripe.CustomerParams{
		Email: stripe.String(customerData.Email),
		Name:  stripe.String(customerData.Name),
		Address: &stripe.AddressParams{
			Line1:      stripe.String(customerData.Address.Line1),
			Line2:      stripe.String(customerData.Address.Line2),
			City:       stripe.String(customerData.Address.City),
			State:      stripe.String(customerData.Address.State),
			PostalCode: stripe.String(customerData.Address.PostalCode),
			Country:    stripe.String(customerData.Address.Country),
		},
	}

	c, err := customer.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create Stripe customer: %w", err)
	}

	log.Printf("✅ Created Stripe customer: %s for %s", c.ID, customerData.Email)
	return c.ID, nil
}

// AttachPaymentMethodToCustomer attaches a payment method to a Stripe customer
func (bs *BillingService) AttachPaymentMethodToCustomer(ctx context.Context, paymentMethodID, customerID string) error {
	params := &stripe.PaymentMethodAttachParams{
		Customer: stripe.String(customerID),
	}

	_, err := paymentmethod.Attach(paymentMethodID, params)
	if err != nil {
		return fmt.Errorf("failed to attach payment method %s to customer %s: %w", paymentMethodID, customerID, err)
	}

	// Set as default payment method
	customerParams := &stripe.CustomerParams{
		InvoiceSettings: &stripe.CustomerInvoiceSettingsParams{
			DefaultPaymentMethod: stripe.String(paymentMethodID),
		},
	}

	_, err = customer.Update(customerID, customerParams)
	if err != nil {
		return fmt.Errorf("failed to set default payment method: %w", err)
	}

	log.Printf("✅ Attached payment method %s to customer %s", paymentMethodID, customerID)
	return nil
}

// CreateStripeSubscription creates a new Stripe subscription
func (bs *BillingService) CreateStripeSubscription(ctx context.Context, customerID, priceID string) (string, error) {
	params := &stripe.SubscriptionParams{
		Customer: stripe.String(customerID),
		Items: []*stripe.SubscriptionItemsParams{
			{
				Price: stripe.String(priceID),
			},
		},
		PaymentBehavior: stripe.String("default_incomplete"),
		PaymentSettings: &stripe.SubscriptionPaymentSettingsParams{
			SaveDefaultPaymentMethod: stripe.String("on_subscription"),
		},
		Expand: []*string{
			stripe.String("latest_invoice.payment_intent"),
		},
	}

	s, err := subscription.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create Stripe subscription: %w", err)
	}

	// Check if payment was successful
	if s.LatestInvoice != nil && s.LatestInvoice.PaymentIntent != nil {
		pi := s.LatestInvoice.PaymentIntent
		if pi.Status != stripe.PaymentIntentStatusSucceeded && pi.Status != stripe.PaymentIntentStatusRequiresCapture {
			return "", fmt.Errorf("payment failed with status: %s", pi.Status)
		}
	}

	log.Printf("✅ Created Stripe subscription: %s for customer %s", s.ID, customerID)
	return s.ID, nil
}

// RecordSubscriptionTransaction records a subscription transaction in the database
func (bs *BillingService) RecordSubscriptionTransaction(ctx context.Context, orgID, planID uuid.UUID, billingCycle string, amount int, subscriptionID string) error {
	query := `
		INSERT INTO credit_transactions (
			organization_id, transaction_type, amount, description,
			stripe_payment_intent_id, credits_balance_after, bonus_credits_balance_after
		) VALUES (
			$1, 'subscription_payment', $2, $3, $4, 
			(SELECT COALESCE(interview_credits, 0) FROM organizations WHERE id = $1),
			(SELECT COALESCE(bonus_credits, 0) FROM organizations WHERE id = $1)
		)`

	description := fmt.Sprintf("Subscription payment for %s billing cycle", billingCycle)
	_, err := bs.db.Exec(ctx, query, orgID, amount, description, subscriptionID)
	if err != nil {
		return fmt.Errorf("failed to record subscription transaction: %w", err)
	}

	return nil
}
