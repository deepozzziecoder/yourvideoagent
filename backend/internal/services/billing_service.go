package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BillingService struct {
	db           *pgxpool.Pool
	emailService *EmailService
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

func NewBillingService(db *pgxpool.Pool, emailService *EmailService) *BillingService {
	return &BillingService{
		db:           db,
		emailService: emailService,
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
			purchaseLink := fmt.Sprintf("https://app.yourvideoagent.com/billing?org=%s", orgID)
			err = bs.emailService.SendLowCreditsAlert(ctx, uuid.Nil, orgID, userEmail, userName, credits, purchaseLink)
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
