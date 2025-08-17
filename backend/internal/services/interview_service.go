package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/theeufj/yourvideoagent/internal/config"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
)

type InterviewService struct {
	db             *db.Queries
	recallSvc      *RecallService
	billingService *BillingService
	config         *config.Config
}

type CreateInterviewRequest struct {
	OrganizationID uuid.UUID  `json:"organization_id"`
	UserID         uuid.UUID  `json:"user_id"`
	Title          string     `json:"title"`
	MeetingURL     string     `json:"meeting_url"`
	LanguageCode   string     `json:"language_code,omitempty"`
	ScheduledStart *time.Time `json:"scheduled_start,omitempty"`
}

type InterviewSession struct {
	ID          uuid.UUID  `json:"id"`
	InterviewID string     `json:"interview_id"`
	Title       string     `json:"title"`
	MeetingURL  string     `json:"meeting_url"`
	Status      string     `json:"status"`
	BotID       *string    `json:"bot_id,omitempty"`
	BotStatus   string     `json:"bot_status"`
	CreatedAt   time.Time  `json:"created_at"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
}

func NewInterviewService(database *db.Queries, recallSvc *RecallService, billingService *BillingService, cfg *config.Config) *InterviewService {
	return &InterviewService{
		db:             database,
		recallSvc:      recallSvc,
		billingService: billingService,
		config:         cfg,
	}
}

// CreateInterview creates a new interview session
func (s *InterviewService) CreateInterview(ctx context.Context, req *CreateInterviewRequest) (*InterviewSession, error) {
	// Generate unique interview ID
	interviewID := fmt.Sprintf("interview_%d", time.Now().Unix())

	// Convert types for pgtype
	var orgID pgtype.UUID
	orgID.Bytes = req.OrganizationID
	orgID.Valid = true

	var userID pgtype.UUID
	userID.Bytes = req.UserID
	userID.Valid = true

	var title pgtype.Text
	if req.Title != "" {
		title.String = req.Title
		title.Valid = true
	}

	var langCode pgtype.Text
	if req.LanguageCode != "" {
		langCode.String = req.LanguageCode
		langCode.Valid = true
	}

	var scheduledStart pgtype.Timestamptz
	if req.ScheduledStart != nil {
		scheduledStart.Time = *req.ScheduledStart
		scheduledStart.Valid = true
	}

	var status pgtype.Text
	status.String = "pending"
	status.Valid = true

	// Create database record
	session, err := s.db.CreateInterviewSession(ctx, db.CreateInterviewSessionParams{
		ID:                 pgtype.UUID{Bytes: uuid.New(), Valid: true},
		OrganizationID:     orgID,
		UserID:             userID,
		InterviewID:        interviewID,
		Title:              title,
		MeetingUrl:         req.MeetingURL,
		LanguageCode:       langCode,
		ScheduledStartTime: scheduledStart,
		Status:             status,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create interview session: %w", err)
	}

	log.Printf("[Interview] Created session: %s (%s)", session.InterviewID, session.ID.Bytes)

	return &InterviewSession{
		ID:          session.ID.Bytes,
		InterviewID: session.InterviewID,
		Title:       session.Title.String,
		MeetingURL:  session.MeetingUrl,
		Status:      session.Status.String,
		BotStatus:   session.RecallBotStatus.String,
		CreatedAt:   session.CreatedAt.Time,
		ScheduledAt: &session.ScheduledStartTime.Time,
	}, nil
}

// StartInterview starts the Recall.ai bot for an interview
func (s *InterviewService) StartInterview(ctx context.Context, sessionID uuid.UUID) (*InterviewSession, error) {
	// Convert UUID to pgtype.UUID
	var pgSessionID pgtype.UUID
	pgSessionID.Bytes = sessionID
	pgSessionID.Valid = true

	// Get interview session
	session, err := s.db.GetInterviewSessionByID(ctx, pgSessionID)
	if err != nil {
		return nil, fmt.Errorf("interview session not found: %w", err)
	}

	if session.Status.String == "active" {
		return nil, fmt.Errorf("interview is already active")
	}

	// Check credits before starting the interview
	orgID, err := uuid.FromBytes(session.OrganizationID.Bytes[:])
	if err != nil {
		return nil, fmt.Errorf("invalid organization ID: %w", err)
	}

	if s.billingService != nil {
		err = s.billingService.CheckCreditsBeforeBotInvitation(ctx, orgID)
		if err != nil {
			return nil, err // Return the error message about insufficient credits
		}
	}

	log.Printf("[Interview] Starting interview: %s", session.InterviewID)
	log.Printf("[Interview] Meeting URL: %s", session.MeetingUrl)
	log.Printf("[Interview] Language Code: %s", session.LanguageCode.String)

	// Create Recall.ai bot
	botOptions := GetDefaultBotOptions()
	if session.LanguageCode.Valid && session.LanguageCode.String != "" {
		botOptions.LanguageCode = session.LanguageCode.String
	}

	log.Printf("[Interview] Calling Recall.ai CreateBot with options: %+v", botOptions)
	bot, err := s.recallSvc.CreateBot(ctx, session.MeetingUrl, session.InterviewID, botOptions)
	if err != nil {
		log.Printf("[Interview] ERROR: Failed to create recall bot: %v", err)
		return nil, fmt.Errorf("failed to create recall bot: %w", err)
	}

	log.Printf("[Interview] Recall.ai bot created successfully: ID=%s, Status=%s", bot.ID, bot.Status)

	// Bot created successfully - now deduct the credit
	if s.billingService != nil {
		err = s.billingService.DeductCreditForBotInvitation(ctx, orgID, sessionID, session.MeetingUrl)
		if err != nil {
			log.Printf("Failed to deduct credit after bot creation: %v", err)
			// We could consider this a warning rather than a failure since the bot is already created
		}
	}

	// Update session with bot information
	now := time.Now()
	var botID pgtype.Text
	botID.String = bot.ID
	botID.Valid = true

	var botStatus pgtype.Text
	botStatus.String = "joining"
	botStatus.Valid = true

	var joinTime pgtype.Timestamptz
	joinTime.Time = now
	joinTime.Valid = true

	updatedSession, err := s.db.UpdateRecallBotInfo(ctx, db.UpdateRecallBotInfoParams{
		ID:                pgSessionID,
		RecallBotID:       botID,
		RecallBotStatus:   botStatus,
		RecallBotJoinTime: joinTime,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update session bot info: %w", err)
	}

	// Update status to active
	var activeStatus pgtype.Text
	activeStatus.String = "active"
	activeStatus.Valid = true

	updatedSession, err = s.db.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     pgSessionID,
		Status: activeStatus,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update session status: %w", err)
	}

	log.Printf("[Interview] Interview started successfully: %s (Bot: %s)", session.InterviewID, bot.ID)

	return &InterviewSession{
		ID:          updatedSession.ID.Bytes,
		InterviewID: updatedSession.InterviewID,
		Title:       updatedSession.Title.String,
		MeetingURL:  updatedSession.MeetingUrl,
		Status:      updatedSession.Status.String,
		BotID:       &bot.ID,
		BotStatus:   updatedSession.RecallBotStatus.String,
		CreatedAt:   updatedSession.CreatedAt.Time,
		StartedAt:   &updatedSession.ActualStartTime.Time,
	}, nil
}

// StopInterview stops the interview and Recall.ai bot
func (s *InterviewService) StopInterview(ctx context.Context, sessionID uuid.UUID) error {
	// Convert UUID to pgtype.UUID
	var pgSessionID pgtype.UUID
	pgSessionID.Bytes = sessionID
	pgSessionID.Valid = true

	// Get interview session
	session, err := s.db.GetInterviewSessionByID(ctx, pgSessionID)
	if err != nil {
		return fmt.Errorf("interview session not found: %w", err)
	}

	if session.Status.String == "completed" {
		return fmt.Errorf("interview is already completed")
	}

	log.Printf("[Interview] Stopping interview: %s", session.InterviewID)
	log.Printf("[Interview] Current session status: %s", session.Status.String)
	log.Printf("[Interview] Bot ID: %s, Bot Status: %s", session.RecallBotID.String, session.RecallBotStatus.String)

	// Stop Recall.ai bot if it exists
	if session.RecallBotID.Valid {
		log.Printf("[Interview] Attempting to stop Recall.ai bot: %s", session.RecallBotID.String)
		if err := s.recallSvc.StopBot(ctx, session.RecallBotID.String); err != nil {
			log.Printf("[Interview] Warning: Failed to stop recall bot %s: %v", session.RecallBotID.String, err)
			// Don't fail the entire operation if bot stopping fails
		} else {
			log.Printf("[Interview] Successfully stopped Recall.ai bot: %s", session.RecallBotID.String)
		}
	} else {
		log.Printf("[Interview] No bot ID found, skipping bot stop")
	}

	// Update session status to completed
	var completedStatus pgtype.Text
	completedStatus.String = "completed"
	completedStatus.Valid = true

	_, err = s.db.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     pgSessionID,
		Status: completedStatus,
	})
	if err != nil {
		return fmt.Errorf("failed to update session status: %w", err)
	}

	log.Printf("[Interview] Interview stopped successfully: %s", session.InterviewID)
	return nil
}

// GetInterviewStatus returns the current status of an interview
func (s *InterviewService) GetInterviewStatus(ctx context.Context, sessionID uuid.UUID) (*InterviewSession, error) {
	// Convert UUID to pgtype.UUID
	var pgSessionID pgtype.UUID
	pgSessionID.Bytes = sessionID
	pgSessionID.Valid = true

	session, err := s.db.GetInterviewSessionByID(ctx, pgSessionID)
	if err != nil {
		return nil, fmt.Errorf("interview session not found: %w", err)
	}

	// If we have a bot ID, get current bot status from Recall.ai
	var botStatus string = session.RecallBotStatus.String
	if session.RecallBotID.Valid {
		log.Printf("[Interview] Checking bot status for bot ID: %s", session.RecallBotID.String)
		bot, err := s.recallSvc.GetBot(ctx, session.RecallBotID.String)
		if err != nil {
			log.Printf("[Interview] Warning: Failed to get bot status for bot %s: %v", session.RecallBotID.String, err)
		} else {
			log.Printf("[Interview] Retrieved bot status: %s (was: %s)", bot.Status, session.RecallBotStatus.String)
			botStatus = bot.Status
			// Update bot status in database if changed
			if botStatus != session.RecallBotStatus.String {
				log.Printf("[Interview] Bot status changed from %s to %s, updating database", session.RecallBotStatus.String, botStatus)
				var newBotStatus pgtype.Text
				newBotStatus.String = botStatus
				newBotStatus.Valid = true

				var joinTime pgtype.Timestamptz
				if session.RecallBotJoinTime.Valid {
					joinTime = session.RecallBotJoinTime
				}

				_, err = s.db.UpdateRecallBotInfo(ctx, db.UpdateRecallBotInfoParams{
					ID:                pgSessionID,
					RecallBotID:       session.RecallBotID,
					RecallBotStatus:   newBotStatus,
					RecallBotJoinTime: joinTime,
				})
				if err != nil {
					log.Printf("[Interview] Warning: Failed to update bot status in database: %v", err)
				} else {
					log.Printf("[Interview] Successfully updated bot status in database")
				}
			} else {
				log.Printf("[Interview] Bot status unchanged: %s", botStatus)
			}
		}
	} else {
		log.Printf("[Interview] No bot ID found for session %s", session.InterviewID)
	}

	result := &InterviewSession{
		ID:          session.ID.Bytes,
		InterviewID: session.InterviewID,
		Title:       session.Title.String,
		MeetingURL:  session.MeetingUrl,
		Status:      session.Status.String,
		BotStatus:   botStatus,
		CreatedAt:   session.CreatedAt.Time,
	}

	if session.RecallBotID.Valid {
		result.BotID = &session.RecallBotID.String
	}

	if session.ScheduledStartTime.Valid {
		result.ScheduledAt = &session.ScheduledStartTime.Time
	}

	if session.ActualStartTime.Valid {
		result.StartedAt = &session.ActualStartTime.Time
	}

	if session.ActualEndTime.Valid {
		result.EndedAt = &session.ActualEndTime.Time
	}

	return result, nil
}

// ListInterviews returns a list of interviews for an organization
func (s *InterviewService) ListInterviews(ctx context.Context, organizationID uuid.UUID, limit, offset int32) ([]*InterviewSession, error) {
	// Convert UUID to pgtype.UUID
	var pgOrgID pgtype.UUID
	pgOrgID.Bytes = organizationID
	pgOrgID.Valid = true

	sessions, err := s.db.GetInterviewSessionsByOrganization(ctx, db.GetInterviewSessionsByOrganizationParams{
		OrganizationID: pgOrgID,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get interview sessions: %w", err)
	}

	var interviews []*InterviewSession
	for _, session := range sessions {
		interview := &InterviewSession{
			ID:          session.ID.Bytes,
			InterviewID: session.InterviewID,
			Title:       session.Title.String,
			MeetingURL:  session.MeetingUrl,
			Status:      session.Status.String,
			BotStatus:   session.RecallBotStatus.String,
			CreatedAt:   session.CreatedAt.Time,
		}

		if session.RecallBotID.Valid {
			interview.BotID = &session.RecallBotID.String
		}

		if session.ScheduledStartTime.Valid {
			interview.ScheduledAt = &session.ScheduledStartTime.Time
		}

		if session.ActualStartTime.Valid {
			interview.StartedAt = &session.ActualStartTime.Time
		}

		if session.ActualEndTime.Valid {
			interview.EndedAt = &session.ActualEndTime.Time
		}

		interviews = append(interviews, interview)
	}

	return interviews, nil
}
