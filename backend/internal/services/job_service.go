package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

// Job types
const (
	JobTypeSendEmail           = "send_email"
	JobTypeLowCreditsCheck     = "low_credits_check"
	JobTypeMonthlyCreditsReset = "monthly_credits_reset"
	JobTypeProcessWebhook      = "process_webhook"
	JobTypeScheduleBotInvite   = "schedule_bot_invite"
	JobTypeInviteBotToMeeting  = "invite_bot_to_meeting"
)

// JobService handles background job processing with River queue
type JobService struct {
	client           *river.Client[pgx.Tx]
	workers          *river.Workers
	emailService     *EmailService
	billingService   *BillingService
	interviewService *InterviewService
	db               *pgxpool.Pool
}

// Job argument structs
type SendEmailArgs struct {
	EmailType      string                 `json:"email_type"`
	To             string                 `json:"to"`
	TemplateData   map[string]interface{} `json:"template_data"`
	OrganizationID *uuid.UUID             `json:"organization_id,omitempty"`
	UserID         *uuid.UUID             `json:"user_id,omitempty"`
}

func (SendEmailArgs) Kind() string { return JobTypeSendEmail }

type LowCreditsCheckArgs struct {
	OrganizationID uuid.UUID `json:"organization_id"`
}

func (LowCreditsCheckArgs) Kind() string { return JobTypeLowCreditsCheck }

type MonthlyCreditsResetArgs struct {
	// No specific args needed, processes all organizations
}

func (MonthlyCreditsResetArgs) Kind() string { return JobTypeMonthlyCreditsReset }

type ProcessWebhookArgs struct {
	WebhookType string                 `json:"webhook_type"`
	Data        map[string]interface{} `json:"data"`
}

func (ProcessWebhookArgs) Kind() string { return JobTypeProcessWebhook }

type ScheduleBotInviteArgs struct {
	SessionID      uuid.UUID `json:"session_id"`
	MeetingURL     string    `json:"meeting_url"`
	MeetingStartAt time.Time `json:"meeting_start_at"`
	OrganizationID uuid.UUID `json:"organization_id"`
	MeetingTitle   string    `json:"meeting_title"`
}

func (ScheduleBotInviteArgs) Kind() string { return JobTypeScheduleBotInvite }

type InviteBotToMeetingArgs struct {
	SessionID      uuid.UUID `json:"session_id"`
	MeetingURL     string    `json:"meeting_url"`
	OrganizationID uuid.UUID `json:"organization_id"`
	MeetingTitle   string    `json:"meeting_title"`
}

func (InviteBotToMeetingArgs) Kind() string { return JobTypeInviteBotToMeeting }

// Worker implementations
type SendEmailWorker struct {
	river.WorkerDefaults[SendEmailArgs]
	emailService *EmailService
}

func (w *SendEmailWorker) Work(ctx context.Context, job *river.Job[SendEmailArgs]) error {
	args := job.Args

	emailData := EmailData{
		OrganizationID: args.OrganizationID,
		UserID:         args.UserID,
		Type:           args.EmailType,
		To:             args.To,
		TemplateData:   args.TemplateData,
	}

	err := w.emailService.SendEmail(ctx, emailData)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("Successfully sent %s email to %s", args.EmailType, args.To)
	return nil
}

type LowCreditsCheckWorker struct {
	river.WorkerDefaults[LowCreditsCheckArgs]
	billingService *BillingService
}

func (w *LowCreditsCheckWorker) Work(ctx context.Context, job *river.Job[LowCreditsCheckArgs]) error {
	args := job.Args

	err := w.billingService.CheckLowCredits(ctx, args.OrganizationID)
	if err != nil {
		return fmt.Errorf("failed to check low credits for org %s: %w", args.OrganizationID, err)
	}

	return nil
}

type MonthlyCreditsResetWorker struct {
	river.WorkerDefaults[MonthlyCreditsResetArgs]
	billingService *BillingService
}

func (w *MonthlyCreditsResetWorker) Work(ctx context.Context, job *river.Job[MonthlyCreditsResetArgs]) error {
	err := w.billingService.ResetMonthlyCredits(ctx)
	if err != nil {
		return fmt.Errorf("failed to reset monthly credits: %w", err)
	}

	log.Printf("Successfully reset monthly credits")
	return nil
}

type ProcessWebhookWorker struct {
	river.WorkerDefaults[ProcessWebhookArgs]
}

func (w *ProcessWebhookWorker) Work(ctx context.Context, job *river.Job[ProcessWebhookArgs]) error {
	args := job.Args

	// Process different webhook types
	switch args.WebhookType {
	case "stripe":
		// Handle Stripe webhooks
		log.Printf("Processing Stripe webhook: %v", args.Data)
	case "recall":
		// Handle Recall.ai webhooks
		log.Printf("Processing Recall webhook: %v", args.Data)
	default:
		log.Printf("Unknown webhook type: %s", args.WebhookType)
	}

	return nil
}

type ScheduleBotInviteWorker struct {
	river.WorkerDefaults[ScheduleBotInviteArgs]
	jobService *JobService
}

func (w *ScheduleBotInviteWorker) Work(ctx context.Context, job *river.Job[ScheduleBotInviteArgs]) error {
	args := job.Args

	// Calculate when to invite the bot (2 minutes before meeting)
	inviteTime := args.MeetingStartAt.Add(-2 * time.Minute)

	// If the invite time is in the past, invite immediately
	delay := time.Until(inviteTime)
	if delay < 0 {
		delay = 0
	}

	// Schedule the actual bot invitation
	inviteArgs := InviteBotToMeetingArgs{
		SessionID:      args.SessionID,
		MeetingURL:     args.MeetingURL,
		OrganizationID: args.OrganizationID,
		MeetingTitle:   args.MeetingTitle,
	}

	opts := &river.InsertOpts{
		Queue:    "critical",
		Priority: 1,
	}

	err := w.jobService.QueueDelayedJob(ctx, inviteArgs, delay, opts)
	if err != nil {
		return fmt.Errorf("failed to schedule bot invitation: %w", err)
	}

	log.Printf("Scheduled bot invitation for session %s at %s (in %v)",
		args.SessionID, inviteTime.Format(time.RFC3339), delay)
	return nil
}

type InviteBotToMeetingWorker struct {
	river.WorkerDefaults[InviteBotToMeetingArgs]
	interviewService *InterviewService
	billingService   *BillingService
}

func (w *InviteBotToMeetingWorker) Work(ctx context.Context, job *river.Job[InviteBotToMeetingArgs]) error {
	args := job.Args

	log.Printf("Inviting bot to meeting for session %s: %s", args.SessionID, args.MeetingTitle)

	// Check credits before inviting bot
	if w.billingService != nil {
		err := w.billingService.CheckCreditsBeforeBotInvitation(ctx, args.OrganizationID)
		if err != nil {
			log.Printf("Failed credit check for bot invitation: %v", err)
			return fmt.Errorf("insufficient credits for bot invitation: %w", err)
		}
	}

	// Start the interview (this will create the Recall.ai bot)
	session, err := w.interviewService.StartInterview(ctx, args.SessionID)
	if err != nil {
		return fmt.Errorf("failed to start interview session %s: %w", args.SessionID, err)
	}

	log.Printf("Successfully invited bot to meeting: %s (Session: %s)", args.MeetingTitle, session.ID)
	return nil
}

// NewJobService creates a new job service with River queue
func NewJobService(db *pgxpool.Pool, emailService *EmailService, billingService *BillingService, interviewService *InterviewService) (*JobService, error) {
	// Run River migrations first
	if err := runRiverMigrations(context.Background(), db); err != nil {
		return nil, fmt.Errorf("failed to run River migrations: %w", err)
	}

	// Create job service instance first
	jobService := &JobService{
		emailService:     emailService,
		billingService:   billingService,
		interviewService: interviewService,
		db:               db,
	}

	workers := river.NewWorkers()

	// Register workers
	river.AddWorker(workers, &SendEmailWorker{
		emailService: emailService,
	})

	river.AddWorker(workers, &LowCreditsCheckWorker{
		billingService: billingService,
	})

	river.AddWorker(workers, &MonthlyCreditsResetWorker{
		billingService: billingService,
	})

	river.AddWorker(workers, &ProcessWebhookWorker{})

	river.AddWorker(workers, &ScheduleBotInviteWorker{
		jobService: jobService,
	})

	river.AddWorker(workers, &InviteBotToMeetingWorker{
		interviewService: interviewService,
		billingService:   billingService,
	})

	// Create River client
	riverClient, err := river.NewClient(riverpgxv5.New(db), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
			"critical":         {MaxWorkers: 5},
			"email":            {MaxWorkers: 15},
			"billing":          {MaxWorkers: 5},
			"scheduling":       {MaxWorkers: 3},
		},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create River client: %w", err)
	}

	// Set the River client
	jobService.client = riverClient
	jobService.workers = workers

	return jobService, nil
}

// runRiverMigrations runs River's built-in migrations
func runRiverMigrations(ctx context.Context, db *pgxpool.Pool) error {
	migrator, err := rivermigrate.New(riverpgxv5.New(db), nil)
	if err != nil {
		return fmt.Errorf("failed to create River migrator: %w", err)
	}

	res, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, &rivermigrate.MigrateOpts{})
	if err != nil {
		return fmt.Errorf("failed to run River migrations: %w", err)
	}

	log.Printf("River migrations completed: %d migrations applied", len(res.Versions))
	return nil
}

// Start begins processing jobs
func (js *JobService) Start(ctx context.Context) error {
	return js.client.Start(ctx)
}

// Stop gracefully stops job processing
func (js *JobService) Stop(ctx context.Context) error {
	return js.client.Stop(ctx)
}

// Queue email sending job
func (js *JobService) QueueSendEmail(ctx context.Context, emailType, to string, templateData map[string]interface{}, orgID, userID *uuid.UUID) error {
	args := SendEmailArgs{
		EmailType:      emailType,
		To:             to,
		TemplateData:   templateData,
		OrganizationID: orgID,
		UserID:         userID,
	}

	_, err := js.client.Insert(ctx, args, &river.InsertOpts{
		Queue:    "email",
		Priority: 2,
	})
	return err
}

// Queue low credits check job
func (js *JobService) QueueLowCreditsCheck(ctx context.Context, orgID uuid.UUID) error {
	args := LowCreditsCheckArgs{
		OrganizationID: orgID,
	}

	_, err := js.client.Insert(ctx, args, &river.InsertOpts{
		Queue:    "billing",
		Priority: 3,
	})
	return err
}

// Queue monthly credits reset job (typically called by cron)
func (js *JobService) QueueMonthlyCreditsReset(ctx context.Context) error {
	args := MonthlyCreditsResetArgs{}

	_, err := js.client.Insert(ctx, args, &river.InsertOpts{
		Queue:    "billing",
		Priority: 1,
		UniqueOpts: river.UniqueOpts{
			ByPeriod: 24 * time.Hour, // Only allow one reset job per day
		},
	})
	return err
}

// Queue webhook processing job
func (js *JobService) QueueWebhookProcessing(ctx context.Context, webhookType string, data map[string]interface{}) error {
	args := ProcessWebhookArgs{
		WebhookType: webhookType,
		Data:        data,
	}

	_, err := js.client.Insert(ctx, args, &river.InsertOpts{
		Queue:    "critical",
		Priority: 1,
	})
	return err
}

// Queue delayed job (for scheduling)
func (js *JobService) QueueDelayedJob(ctx context.Context, args river.JobArgs, delay time.Duration, opts *river.InsertOpts) error {
	if opts == nil {
		opts = &river.InsertOpts{}
	}
	opts.ScheduledAt = time.Now().Add(delay)

	_, err := js.client.Insert(ctx, args, opts)
	return err
}

// Get job count by state
func (js *JobService) GetJobCounts(ctx context.Context) (map[string]int, error) {
	// This is a simplified version - River doesn't have built-in statistics
	// You would query the river_job table directly for stats
	counts := make(map[string]int)

	rows, err := js.db.Query(ctx, `
		SELECT state, COUNT(*) 
		FROM river_job 
		GROUP BY state
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var state string
		var count int
		if err := rows.Scan(&state, &count); err != nil {
			return nil, err
		}
		counts[state] = count
	}

	return counts, nil
}

// Helper method to queue welcome email
func (js *JobService) QueueWelcomeEmail(ctx context.Context, userID, orgID uuid.UUID, email, name, orgName string) error {
	templateData := map[string]interface{}{
		"name":              name,
		"organization_name": orgName,
	}

	return js.QueueSendEmail(ctx, "welcome", email, templateData, &orgID, &userID)
}

// Helper method to queue payment receipt email
func (js *JobService) QueuePaymentReceiptEmail(ctx context.Context, userID, orgID uuid.UUID, email, name, planName, amount, credits, invoiceNumber string) error {
	templateData := map[string]interface{}{
		"name":           name,
		"amount":         amount,
		"plan_name":      planName,
		"credits":        credits,
		"invoice_number": invoiceNumber,
		"date":           time.Now().Format("January 2, 2006"),
	}

	return js.QueueSendEmail(ctx, "payment_receipt", email, templateData, &orgID, &userID)
}

// Helper method to queue low credits alert
func (js *JobService) QueueLowCreditsAlert(ctx context.Context, userID, orgID uuid.UUID, email, name string, creditsRemaining int, purchaseLink string) error {
	templateData := map[string]interface{}{
		"name":              name,
		"credits_remaining": fmt.Sprintf("%d", creditsRemaining),
		"purchase_link":     purchaseLink,
	}

	return js.QueueSendEmail(ctx, "low_credits", email, templateData, &orgID, &userID)
}

// Helper method to queue admin notification
func (js *JobService) QueueAdminNotification(ctx context.Context, adminEmail, notificationType string, templateData map[string]interface{}) error {
	return js.QueueSendEmail(ctx, notificationType, adminEmail, templateData, nil, nil)
}

// QueueBotInvitation schedules a bot invitation for a meeting
func (js *JobService) QueueBotInvitation(ctx context.Context, sessionID, orgID uuid.UUID, meetingURL, meetingTitle string, meetingStartAt time.Time) error {
	args := ScheduleBotInviteArgs{
		SessionID:      sessionID,
		MeetingURL:     meetingURL,
		MeetingStartAt: meetingStartAt,
		OrganizationID: orgID,
		MeetingTitle:   meetingTitle,
	}

	_, err := js.client.Insert(ctx, args, &river.InsertOpts{
		Queue:    "scheduling",
		Priority: 2,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true, // Prevent duplicate invitations for the same session
		},
	})
	return err
}

// QueueImmediateBotInvitation invites a bot to a meeting immediately (for manual triggers)
func (js *JobService) QueueImmediateBotInvitation(ctx context.Context, sessionID, orgID uuid.UUID, meetingURL, meetingTitle string) error {
	args := InviteBotToMeetingArgs{
		SessionID:      sessionID,
		MeetingURL:     meetingURL,
		OrganizationID: orgID,
		MeetingTitle:   meetingTitle,
	}

	_, err := js.client.Insert(ctx, args, &river.InsertOpts{
		Queue:    "critical",
		Priority: 1,
	})
	return err
}
