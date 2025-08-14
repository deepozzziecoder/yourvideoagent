package services

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
)

type WebhookService struct {
	queries       *db.Queries
	recallService *RecallService
	wsService     WebSocketService // For real-time updates
	aiService     *AIService       // For AI analysis
}

type TranscriptProcessingResult struct {
	TranscriptID   uuid.UUID `json:"transcript_id"`
	SessionID      uuid.UUID `json:"session_id"`
	Content        string    `json:"content"`
	Speaker        string    `json:"speaker"`
	IsPartial      bool      `json:"is_partial"`
	SequenceNumber int32     `json:"sequence_number"`
	ProcessedAt    time.Time `json:"processed_at"`
}

func NewWebhookService(queries *db.Queries, recallSvc *RecallService) *WebhookService {
	return &WebhookService{
		queries:       queries,
		recallService: recallSvc,
	}
}

// SetWebSocketService sets the WebSocket service for real-time updates
func (w *WebhookService) SetWebSocketService(wsService WebSocketService) {
	w.wsService = wsService
}

// SetAIService sets the AI service for real-time analysis
func (w *WebhookService) SetAIService(aiService *AIService) {
	w.aiService = aiService
}

// ProcessWebhook is the main webhook processing function
func (w *WebhookService) ProcessWebhook(ctx context.Context, payload []byte) error {
	// Parse the webhook payload
	webhookData, err := w.recallService.ValidateWebhookPayload(payload)
	if err != nil {
		return fmt.Errorf("invalid webhook payload: %w", err)
	}

	// Generate request ID for tracking
	requestID := fmt.Sprintf("wh_%d", time.Now().UnixNano())

	log.Printf("[Webhook:%s] Processing event: %s", requestID, webhookData.Event)

	// Route to appropriate handler based on event type
	switch webhookData.Event {
	case "transcript.partial_data":
		return w.handlePartialTranscript(ctx, webhookData, requestID)
	case "transcript.data":
		return w.handleFinalTranscript(ctx, webhookData, requestID)
	case "bot.status_change":
		return w.handleBotStatusChange(ctx, webhookData, requestID)
	case "transcript.done":
		return w.handleTranscriptDone(ctx, webhookData, requestID)
	case "transcript.failed":
		return w.handleTranscriptFailed(ctx, webhookData, requestID)
	default:
		log.Printf("[Webhook:%s] Unhandled event type: %s", requestID, webhookData.Event)
		return nil // Don't fail on unknown events
	}
}

// handlePartialTranscript processes real-time streaming transcripts
func (w *WebhookService) handlePartialTranscript(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	if webhook.Data.Transcript == nil {
		return fmt.Errorf("transcript data missing in partial transcript event")
	}

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Get session from database
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	transcriptData := webhook.Data.Transcript

	log.Printf("[Webhook:%s] Partial transcript: session=%s, speaker=%s, text_length=%d",
		requestID, sessionID, transcriptData.Speaker, len(transcriptData.Text))

	// For partial transcripts, we primarily use them for real-time UI updates
	// We don't store every partial result to avoid database bloat

	// Send real-time update via WebSocket
	if w.wsService != nil {
		sessionUUID, _ := uuid.FromBytes(session.ID.Bytes[:])
		update := &RealTimeTranscriptUpdate{
			SessionID:  sessionUUID.String(),
			Speaker:    transcriptData.Speaker,
			SpeakerID:  transcriptData.SpeakerID,
			Content:    transcriptData.Text,
			IsPartial:  true,
			Confidence: transcriptData.Confidence,
			StartTime:  transcriptData.StartTime,
			EndTime:    transcriptData.EndTime,
			Timestamp:  time.Now(),
		}

		if err := w.wsService.BroadcastToSession(sessionUUID.String(), "transcript_partial", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast partial transcript: %v", requestID, err)
		}
	}

	return nil
}

// handleFinalTranscript processes final, accurate transcripts for permanent storage
func (w *WebhookService) handleFinalTranscript(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	if webhook.Data.Transcript == nil {
		return fmt.Errorf("transcript data missing in final transcript event")
	}

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Get session from database
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	transcriptData := webhook.Data.Transcript

	log.Printf("[Webhook:%s] Final transcript: session=%s, speaker=%s, words=%d, confidence=%.2f",
		requestID, sessionID, transcriptData.Speaker, len(transcriptData.Words), transcriptData.Confidence)

	// Get the next sequence number for this session
	sequenceNumber, err := w.getNextSequenceNumber(ctx, session.ID.Bytes)
	if err != nil {
		return fmt.Errorf("failed to get sequence number: %w", err)
	}

	// Calculate timing in milliseconds
	startTimeMs := int64(transcriptData.StartTime * 1000)
	endTimeMs := int64(transcriptData.EndTime * 1000)

	// Count words for statistics
	wordCount := len(strings.Fields(transcriptData.Text))

	// Store final transcript in database
	transcriptID := uuid.New()
	_, err = w.queries.CreateInterviewTranscript(ctx, db.CreateInterviewTranscriptParams{
		ID:                 pgtype.UUID{Bytes: transcriptID, Valid: true},
		InterviewSessionID: session.ID,
		SpeakerID:          pgtype.Text{String: strconv.Itoa(transcriptData.SpeakerID), Valid: true},
		SpeakerName:        pgtype.Text{String: transcriptData.Speaker, Valid: transcriptData.Speaker != ""},
		SpeakerEmail:       pgtype.Text{Valid: false},
		IsHost:             pgtype.Bool{Valid: false},
		Content:            transcriptData.Text,
		OriginalContent:    pgtype.Text{Valid: false},
		StartTimeMs:        pgtype.Int8{Int64: startTimeMs, Valid: true},
		EndTimeMs:          pgtype.Int8{Int64: endTimeMs, Valid: true},
		SequenceNumber:     sequenceNumber,
		ConfidenceScore:    pgtype.Numeric{Valid: false}, // Convert confidence to numeric if needed
		WordCount:          pgtype.Int4{Int32: int32(wordCount), Valid: true},
		IsFinal:            pgtype.Bool{Bool: true, Valid: true},
		IsPartial:          pgtype.Bool{Bool: false, Valid: true},
		Source:             pgtype.Text{String: "recall_ai", Valid: true},
		LanguageCode:       pgtype.Text{String: session.LanguageCode.String, Valid: session.LanguageCode.Valid},
		LanguageConfidence: pgtype.Numeric{Valid: false},
		WebhookID:          pgtype.Text{Valid: false},
		ProcessedAt:        pgtype.Timestamptz{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to store transcript: %w", err)
	}

	log.Printf("[Webhook:%s] Stored transcript: ID=%s, sequence=%d", requestID, transcriptID.String(), sequenceNumber)

	// Send real-time update via WebSocket
	if w.wsService != nil {
		sessionUUID, _ := uuid.FromBytes(session.ID.Bytes[:])
		update := &RealTimeTranscriptUpdate{
			SessionID:      sessionUUID.String(),
			TranscriptID:   transcriptID.String(),
			Speaker:        transcriptData.Speaker,
			SpeakerID:      transcriptData.SpeakerID,
			Content:        transcriptData.Text,
			IsPartial:      false,
			Confidence:     transcriptData.Confidence,
			StartTime:      transcriptData.StartTime,
			EndTime:        transcriptData.EndTime,
			SequenceNumber: sequenceNumber,
			Timestamp:      time.Now(),
		}

		if err := w.wsService.BroadcastToSession(sessionUUID.String(), "transcript_final", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast final transcript: %v", requestID, err)
		}
	}

	// Trigger AI analysis for this transcript segment
	if w.aiService != nil {
		sessionUUID, _ := uuid.FromBytes(session.ID.Bytes[:])
		go func() {
			if err := w.aiService.AnalyzeTranscriptSegment(context.Background(), sessionUUID.String(), transcriptData.Speaker, transcriptData.Text, true); err != nil {
				log.Printf("[Webhook:%s] Failed to analyze transcript: %v", requestID, err)
			}
		}()
	}

	return nil
}

// handleBotStatusChange processes bot lifecycle events
func (w *WebhookService) handleBotStatusChange(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	botStatus := webhook.Data.Bot.Status

	log.Printf("[Webhook:%s] Bot status change: session=%s, status=%s", requestID, sessionID, botStatus)

	// Update bot status in database
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	_, err = w.queries.UpdateRecallBotInfo(ctx, db.UpdateRecallBotInfoParams{
		ID:              session.ID,
		RecallBotID:     session.RecallBotID,
		RecallBotStatus: pgtype.Text{String: botStatus, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to update bot status: %w", err)
	}

	// Handle specific status changes
	switch botStatus {
	case "in_meeting":
		// Bot has successfully joined - update session timing
		_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
			ID:     session.ID,
			Status: pgtype.Text{String: "active", Valid: true},
		})
		if err != nil {
			log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
		}

		log.Printf("[Webhook:%s] Bot joined meeting successfully: session=%s", requestID, sessionID)

	case "call_ended":
		// Bot has left the meeting - mark session as completed
		_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
			ID:     session.ID,
			Status: pgtype.Text{String: "completed", Valid: true},
		})
		if err != nil {
			log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
		}

		log.Printf("[Webhook:%s] Bot left meeting: session=%s", requestID, sessionID)

	case "failed":
		// Bot failed to join - mark session as failed
		_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
			ID:     session.ID,
			Status: pgtype.Text{String: "failed", Valid: true},
		})
		if err != nil {
			log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
		}

		log.Printf("[Webhook:%s] Bot failed to join: session=%s", requestID, sessionID)
	}

	// Send status update via WebSocket
	if w.wsService != nil {
		sessionUUID, _ := uuid.FromBytes(session.ID.Bytes[:])
		statusUpdate := &BotStatusUpdate{
			SessionID: sessionUUID.String(),
			BotID:     webhook.Data.Bot.ID,
			Status:    botStatus,
			Timestamp: time.Now(),
		}

		if err := w.wsService.BroadcastToSession(sessionUUID.String(), "bot_status", statusUpdate); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast bot status: %v", requestID, err)
		}
	}

	return nil
}

// handleTranscriptDone processes session completion events
func (w *WebhookService) handleTranscriptDone(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	log.Printf("[Webhook:%s] Transcript completed: session=%s", requestID, sessionID)

	// Get session and ensure it's marked as completed
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	if session.Status.String != "completed" {
		_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
			ID:     session.ID,
			Status: pgtype.Text{String: "completed", Valid: true},
		})
		if err != nil {
			return fmt.Errorf("failed to update session status: %w", err)
		}
	}

	// TODO: Trigger final AI analysis and report generation
	// This will be implemented in the AI Analysis step

	return nil
}

// handleTranscriptFailed processes transcription failure events
func (w *WebhookService) handleTranscriptFailed(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	log.Printf("[Webhook:%s] Transcript failed: session=%s", requestID, sessionID)

	// Mark session as failed
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     session.ID,
		Status: pgtype.Text{String: "failed", Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to update session status: %w", err)
	}

	// TODO: Send failure notification to client
	// This could trigger an email or in-app notification

	return nil
}

// Helper functions

func (w *WebhookService) getSessionIDFromBotMetadata(metadata map[string]string) (string, error) {
	sessionID, ok := metadata["session_id"]
	if !ok || sessionID == "" {
		return "", fmt.Errorf("session_id not found in bot metadata")
	}
	return sessionID, nil
}

func (w *WebhookService) getNextSequenceNumber(ctx context.Context, sessionID uuid.UUID) (int32, error) {
	// Get the count of existing transcripts for this session
	count, err := w.queries.CountTranscriptsBySession(ctx, pgtype.UUID{Bytes: sessionID, Valid: true})
	if err != nil {
		// If query fails, start with 1
		return 1, nil
	}

	// Return next sequence number
	return int32(count + 1), nil
}

// Data structures for real-time updates

type RealTimeTranscriptUpdate struct {
	SessionID      string    `json:"session_id"`
	TranscriptID   string    `json:"transcript_id,omitempty"`
	Speaker        string    `json:"speaker"`
	SpeakerID      int       `json:"speaker_id"`
	Content        string    `json:"content"`
	IsPartial      bool      `json:"is_partial"`
	Confidence     float64   `json:"confidence"`
	StartTime      float64   `json:"start_time"`
	EndTime        float64   `json:"end_time"`
	SequenceNumber int32     `json:"sequence_number,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
}

type BotStatusUpdate struct {
	SessionID string    `json:"session_id"`
	BotID     string    `json:"bot_id"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

// WebSocketService interface (will be implemented in next step)
type WebSocketService interface {
	BroadcastToSession(sessionID, eventType string, data interface{}) error
}
