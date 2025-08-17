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

// RecallAIInterviewService handles Recall.ai integration for interviews
type RecallAIInterviewService struct {
	recallService *RecallService
	db            *db.Queries
}

// NewRecallAIInterviewService creates a new Recall.ai interview service
func NewRecallAIInterviewService(cfg *config.Config, database *db.Queries) *RecallAIInterviewService {
	return &RecallAIInterviewService{
		recallService: NewRecallService(cfg),
		db:            database,
	}
}

// StartRecallBotForInterview starts a Recall.ai bot for an interview session
func (s *RecallAIInterviewService) StartRecallBotForInterview(ctx context.Context, sessionID, meetingURL, userID string) (*BotResponse, error) {
	log.Printf("[RecallAI] Starting bot for interview session: %s, meeting: %s, user: %s", sessionID, meetingURL, userID)

	// Get default bot options
	options := GetDefaultBotOptions()

	// Create the bot
	bot, err := s.recallService.CreateBot(ctx, meetingURL, sessionID, options)
	if err != nil {
		log.Printf("[RecallAI] Failed to create bot: %v", err)
		return nil, fmt.Errorf("failed to create Recall.ai bot: %w", err)
	}

	// Update database with bot information
	err = s.updateSessionWithBotInfo(ctx, sessionID, bot.ID, userID)
	if err != nil {
		log.Printf("[RecallAI] Failed to update session with bot info: %v", err)
		// Don't fail the whole operation, just log the error
	}

	log.Printf("[RecallAI] Successfully started bot %s for session %s", bot.ID, sessionID)
	return bot, nil
}

// StartRecallBotForInterviewWithProvider starts a bot with a specific provider
func (s *RecallAIInterviewService) StartRecallBotForInterviewWithProvider(ctx context.Context, sessionID, meetingURL, provider, userID string) (*BotResponse, error) {
	log.Printf("[RecallAI] Starting bot with provider %s for session: %s", provider, sessionID)

	// For now, we'll use the same options regardless of provider
	// In the future, you could customize based on the provider
	options := GetDefaultBotOptions()

	// Create the bot
	bot, err := s.recallService.CreateBot(ctx, meetingURL, sessionID, options)
	if err != nil {
		return nil, fmt.Errorf("failed to create Recall.ai bot with provider %s: %w", provider, err)
	}

	// Update database with bot information
	err = s.updateSessionWithBotInfo(ctx, sessionID, bot.ID, userID)
	if err != nil {
		log.Printf("[RecallAI] Failed to update session with bot info: %v", err)
	}

	return bot, nil
}

// StopRecallBotForInterview stops a Recall.ai bot for an interview session
func (s *RecallAIInterviewService) StopRecallBotForInterview(ctx context.Context, sessionID, botID string) error {
	log.Printf("[RecallAI] Stopping bot %s for session %s", botID, sessionID)

	// Stop the bot via Recall.ai API
	err := s.recallService.StopBot(ctx, botID)
	if err != nil {
		log.Printf("[RecallAI] Failed to stop bot via API: %v", err)
		return fmt.Errorf("failed to stop Recall.ai bot: %w", err)
	}

	// Update database to reflect bot stopped
	err = s.updateSessionStatus(ctx, sessionID, "bot_stopped")
	if err != nil {
		log.Printf("[RecallAI] Failed to update session status: %v", err)
	}

	log.Printf("[RecallAI] Successfully stopped bot %s for session %s", botID, sessionID)
	return nil
}

// ProcessTranscriptWebhook processes transcript webhook from Recall.ai
func (s *RecallAIInterviewService) ProcessTranscriptWebhook(ctx context.Context, payload *RecallAIWebhookPayload, isPartial bool) error {
	// Extract session ID from bot metadata
	sessionID, ok := payload.Data.Bot.Metadata["session_id"].(string)
	if !ok {
		return fmt.Errorf("no session_id found in bot metadata")
	}

	log.Printf("[RecallAI] Processing transcript webhook for session: %s (partial: %v)", sessionID, isPartial)

	// Extract participant information
	participant := payload.Data.Data.Participant
	speakerName := participant.Name
	if speakerName == "" {
		speakerName = fmt.Sprintf("Speaker_%d", participant.ID)
	}

	// Convert words to text
	var textSegments []string
	for _, word := range payload.Data.Data.Words {
		textSegments = append(textSegments, word.Text)
	}
	content := fmt.Sprintf("%s", textSegments)

	if len(content) == 0 {
		log.Printf("[RecallAI] Empty transcript content for session %s, skipping", sessionID)
		return nil
	}

	// Store transcript in database
	err := s.storeTranscript(ctx, sessionID, speakerName, content, isPartial)
	if err != nil {
		log.Printf("[RecallAI] Failed to store transcript: %v", err)
		return fmt.Errorf("failed to store transcript: %w", err)
	}

	log.Printf("[RecallAI] Successfully processed transcript for session %s: %s", sessionID, content)
	return nil
}

// UpdateSessionStatus updates the status of an interview session
func (s *RecallAIInterviewService) UpdateSessionStatus(ctx context.Context, sessionID, status string) error {
	return s.updateSessionStatus(ctx, sessionID, status)
}

// updateSessionWithBotInfo updates session with bot information
func (s *RecallAIInterviewService) updateSessionWithBotInfo(ctx context.Context, sessionID, botID, userID string) error {
	// Parse session ID as UUID
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID format: %w", err)
	}

	// Convert to pgtype.UUID
	pgSessionUUID := pgtype.UUID{Bytes: sessionUUID, Valid: true}

	// Update the session with bot information
	_, err = s.db.UpdateRecallBotInfo(ctx, db.UpdateRecallBotInfoParams{
		ID:                pgSessionUUID,
		RecallBotID:       pgtype.Text{String: botID, Valid: true},
		RecallBotStatus:   pgtype.Text{String: "creating", Valid: true},
		RecallBotJoinTime: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	})

	if err != nil {
		log.Printf("[RecallAI] Failed to update session %s with bot ID %s: %v", sessionID, botID, err)
		return fmt.Errorf("failed to update session with bot info: %w", err)
	}

	log.Printf("[RecallAI] Successfully updated session %s with bot ID %s", sessionID, botID)
	return nil
}

// updateSessionStatus updates the status of a session
func (s *RecallAIInterviewService) updateSessionStatus(ctx context.Context, sessionID, status string) error {
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID format: %w", err)
	}

	// Convert to pgtype.UUID
	pgSessionUUID := pgtype.UUID{Bytes: sessionUUID, Valid: true}

	_, err = s.db.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     pgSessionUUID,
		Status: pgtype.Text{String: status, Valid: true},
	})

	if err != nil {
		log.Printf("[RecallAI] Failed to update session %s status to %s: %v", sessionID, status, err)
		return fmt.Errorf("failed to update session status: %w", err)
	}

	log.Printf("[RecallAI] Successfully updated session %s status to %s", sessionID, status)
	return nil
}

// storeTranscript stores transcript data in the database
func (s *RecallAIInterviewService) storeTranscript(ctx context.Context, sessionID, speakerName, content string, isPartial bool) error {
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID format: %w", err)
	}

	// Convert to pgtype.UUID
	pgSessionUUID := pgtype.UUID{Bytes: sessionUUID, Valid: true}

	// Get the next sequence number by counting existing transcripts
	count, err := s.db.CountTranscriptsBySession(ctx, pgSessionUUID)
	if err != nil {
		log.Printf("[RecallAI] Warning: Failed to get transcript count for session %s: %v", sessionID, err)
		count = 0
	}

	// Generate new UUID for transcript
	transcriptUUID := uuid.New()
	pgTranscriptUUID := pgtype.UUID{Bytes: transcriptUUID, Valid: true}

	// Create the transcript record
	transcriptParams := db.CreateInterviewTranscriptParams{
		ID:                 pgTranscriptUUID,
		InterviewSessionID: pgSessionUUID,
		SpeakerID:          pgtype.Text{String: speakerName, Valid: true},
		SpeakerName:        pgtype.Text{String: speakerName, Valid: true},
		Content:            content,
		SequenceNumber:     int32(count + 1),
		IsFinal:            pgtype.Bool{Bool: !isPartial, Valid: true},
		IsPartial:          pgtype.Bool{Bool: isPartial, Valid: true},
		Source:             pgtype.Text{String: "recall_ai", Valid: true},
		LanguageCode:       pgtype.Text{String: "en-US", Valid: true},
		ProcessedAt:        pgtype.Timestamptz{Time: time.Now(), Valid: true},
		StartTimeMs:        pgtype.Int8{Int64: 0, Valid: false}, // Will be populated from actual timestamp
		EndTimeMs:          pgtype.Int8{Int64: 0, Valid: false},
		ConfidenceScore:    pgtype.Numeric{Valid: false},                             // Will be populated from actual confidence
		WordCount:          pgtype.Int4{Int32: int32(len(content) / 5), Valid: true}, // Rough estimate
	}

	_, err = s.db.CreateInterviewTranscript(ctx, transcriptParams)
	if err != nil {
		log.Printf("[RecallAI] Failed to store transcript for session %s: %v", sessionID, err)
		return fmt.Errorf("failed to store transcript: %w", err)
	}

	log.Printf("[RecallAI] Successfully stored transcript for session %s: speaker=%s, content=%s, partial=%v",
		sessionID, speakerName, content, isPartial)
	return nil
}

// GetBotStatus gets the status of a bot
func (s *RecallAIInterviewService) GetBotStatus(ctx context.Context, botID string) (*BotResponse, error) {
	return s.recallService.GetBot(ctx, botID)
}

// TestConnection tests the Recall.ai API connection
func (s *RecallAIInterviewService) TestConnection(ctx context.Context) error {
	return s.recallService.TestConnection(ctx)
}

// ParseWebhookPayload parses incoming webhook payload from Recall.ai
func (s *RecallAIInterviewService) ParseWebhookPayload(body []byte) (*RecallAIWebhookPayload, error) {
	return s.recallService.ParseWebhookPayload(body)
}
