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
	queries          *db.Queries
	recallService    *RecallService
	wsService        WebSocketService         // For real-time updates
	aiService        *AIService               // For AI analysis
	realTimeInsights *RealTimeInsightsService // For real-time insights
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

// SetRealTimeInsightsService sets the real-time insights service
func (w *WebhookService) SetRealTimeInsightsService(service *RealTimeInsightsService) {
	w.realTimeInsights = service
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
	// Bot lifecycle events
	case "bot.joining_call":
		return w.handleBotJoiningCall(ctx, webhookData, requestID)
	case "bot.in_waiting_room":
		return w.handleBotInWaitingRoom(ctx, webhookData, requestID)
	case "bot.call_ended":
		return w.handleBotCallEnded(ctx, webhookData, requestID)
	case "bot.done":
		return w.handleBotDone(ctx, webhookData, requestID)
	// Real-time endpoint events
	case "realtime_endpoint.running":
		return w.handleRealtimeEndpointRunning(ctx, webhookData, requestID)
	case "meeting_metadata.processing":
		return w.handleMeetingMetadataProcessing(ctx, webhookData, requestID)
	default:
		log.Printf("[Webhook:%s] Unhandled event type: %s", requestID, webhookData.Event)
		return nil // Don't fail on unknown events
	}
}

// handlePartialTranscript processes real-time streaming transcripts
func (w *WebhookService) handlePartialTranscript(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	if webhook.Data.Data == nil {
		return fmt.Errorf("transcript data missing in partial transcript event")
	}

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Create a context with timeout to avoid hanging queries
	queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Get session from database
	session, err := w.queries.GetInterviewSessionByInterviewID(queryCtx, sessionID)
	if err != nil {
		if sessions, debugErr := w.queries.GetActiveInterviewSessions(queryCtx); debugErr == nil {
			log.Printf("[Webhook:%s] Found %d active sessions in database", requestID, len(sessions))
			for i, s := range sessions {
				if i < 5 { // Only log first 5 to avoid spam
					log.Printf("[Webhook:%s] Active session %d: interview_id=%s, status=%s", requestID, i+1, s.InterviewID, s.Status.String)
				}
			}
		} else {
			log.Printf("[Webhook:%s] Could not list sessions for debugging: %v", requestID, debugErr)
		}

		return fmt.Errorf("session not found: %w", err)
	}

	log.Printf("[Webhook:%s] Found session: ID=%v, Status=%s", requestID, session.ID, session.Status.String)

	// Extract transcript data from the new format
	transcriptData := webhook.Data.Data
	speaker := transcriptData.Participant.Name
	speakerID := transcriptData.Participant.ID

	// Convert words to text
	var text strings.Builder
	var startTime, endTime float64

	for i, word := range transcriptData.Words {
		if i > 0 {
			text.WriteString(" ")
		}
		text.WriteString(word.Text)

		// Use the first word's start time and last word's end time
		if i == 0 {
			startTime = word.StartTimestamp.Relative
		}
		if i == len(transcriptData.Words)-1 {
			endTime = word.EndTimestamp.Relative
		}
	}

	fullText := text.String()

	log.Printf("[Webhook:%s] Partial transcript: session=%s, speaker=%s, text_length=%d",
		requestID, sessionID, speaker, len(fullText))

	// For partial transcripts, we primarily use them for real-time UI updates
	// We don't store every partial result to avoid database bloat

	// Send real-time update via WebSocket
	if w.wsService != nil {
		sessionUUID, _ := uuid.FromBytes(session.ID.Bytes[:])
		update := &RealTimeTranscriptUpdate{
			SessionID:  sessionUUID.String(),
			Speaker:    speaker,
			SpeakerID:  speakerID,
			Content:    fullText,
			IsPartial:  true,
			Confidence: 0.9, // Default confidence for partial transcripts
			StartTime:  startTime,
			EndTime:    endTime,
			Timestamp:  time.Now(),
		}

		log.Printf("[Webhook:%s] Sending partial transcript via WebSocket: session=%s, speaker=%s, content_length=%d",
			requestID, sessionUUID.String(), speaker, len(fullText))

		if err := w.wsService.BroadcastToSession(sessionUUID.String(), "transcript_partial", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast partial transcript: %v", requestID, err)
		} else {
			log.Printf("[Webhook:%s] Successfully broadcast partial transcript", requestID)
		}

		// Feed partial transcript to real-time insights service
		if w.realTimeInsights != nil {
			segment := TranscriptSegment{
				Text:      fullText,
				Speaker:   speaker,
				Timestamp: time.Now(),
				IsFinal:   false,
			}
			w.realTimeInsights.ProcessTranscriptSegment(sessionUUID.String(), segment)
		}
	}

	return nil
}

// handleFinalTranscript processes final, accurate transcripts for permanent storage
func (w *WebhookService) handleFinalTranscript(ctx context.Context, webhook *WebhookPayload, requestID string) error {

	log.Printf("[Webhook:%s] Processing final transcript event", requestID)
	log.Println("Final meta data:", webhook.Data.Bot.Metadata)
	if webhook.Data.Data == nil {
		return fmt.Errorf("transcript data missing in final transcript event")
	}

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	log.Println("SESSION ID IS", sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Get session from database
	// check what the session id is: ""
	log.Printf("[Webhook:%s] Looking for session with interview_id: %s", requestID, sessionID)
	// create a new context

	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	// Extract transcript data from the new format
	transcriptData := webhook.Data.Data
	speaker := transcriptData.Participant.Name
	speakerID := transcriptData.Participant.ID

	// Convert words to text
	var text strings.Builder
	var startTime, endTime float64

	for i, word := range transcriptData.Words {
		if i > 0 {
			text.WriteString(" ")
		}
		text.WriteString(word.Text)

		// Use the first word's start time and last word's end time
		if i == 0 {
			startTime = word.StartTimestamp.Relative
		}
		if i == len(transcriptData.Words)-1 {
			endTime = word.EndTimestamp.Relative
		}
	}

	fullText := text.String()
	confidence := 0.95 // Default confidence for final transcripts

	log.Printf("[Webhook:%s] Final transcript: session=%s, speaker=%s, words=%d, confidence=%.2f",
		requestID, sessionID, speaker, len(transcriptData.Words), confidence)

	// Get the next sequence number for this session
	sequenceNumber, err := w.getNextSequenceNumber(ctx, session.ID.Bytes)
	if err != nil {
		return fmt.Errorf("failed to get sequence number: %w", err)
	}

	// Calculate timing in milliseconds
	startTimeMs := int64(startTime * 1000)
	endTimeMs := int64(endTime * 1000)

	// Count words for statistics
	wordCount := len(strings.Fields(fullText))

	// Store final transcript in database
	transcriptID := uuid.New()
	_, err = w.queries.CreateInterviewTranscript(ctx, db.CreateInterviewTranscriptParams{
		ID:                 pgtype.UUID{Bytes: transcriptID, Valid: true},
		InterviewSessionID: session.ID,
		SpeakerID:          pgtype.Text{String: strconv.Itoa(speakerID), Valid: true},
		SpeakerName:        pgtype.Text{String: speaker, Valid: speaker != ""},
		SpeakerEmail:       pgtype.Text{Valid: false},
		IsHost:             pgtype.Bool{Valid: false},
		Content:            fullText,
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
			Speaker:        speaker,
			SpeakerID:      speakerID,
			Content:        fullText,
			IsPartial:      false,
			Confidence:     confidence,
			StartTime:      startTime,
			EndTime:        endTime,
			SequenceNumber: sequenceNumber,
			Timestamp:      time.Now(),
		}

		log.Printf("[Webhook:%s] Sending final transcript via WebSocket: session=%s, speaker=%s, content_length=%d, sequence=%d",
			requestID, sessionUUID.String(), speaker, len(fullText), sequenceNumber)

		if err := w.wsService.BroadcastToSession(sessionUUID.String(), "transcript_final", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast final transcript: %v", requestID, err)
		} else {
			log.Printf("[Webhook:%s] Successfully broadcast final transcript", requestID)
		}
	}

	// Trigger AI analysis for this transcript segment
	if w.aiService != nil {
		sessionUUID, _ := uuid.FromBytes(session.ID.Bytes[:])
		go func() {
			if err := w.aiService.AnalyzeTranscriptSegment(context.Background(), sessionUUID.String(), speaker, fullText, true); err != nil {
				log.Printf("[Webhook:%s] Failed to analyze transcript: %v", requestID, err)
			}
		}()

		// Also feed to real-time insights service for immediate processing
		if w.realTimeInsights != nil {
			segment := TranscriptSegment{
				Text:      fullText,
				Speaker:   speaker,
				Timestamp: time.Now(),
				IsFinal:   true,
			}
			w.realTimeInsights.ProcessTranscriptSegment(sessionUUID.String(), segment)
		}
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

func (w *WebhookService) getSessionIDFromBotMetadata(metadata map[string]interface{}) (string, error) {
	sessionIDRaw, ok := metadata["session_id"]
	if !ok {
		return "", fmt.Errorf("session_id not found in bot metadata")
	}

	sessionID, ok := sessionIDRaw.(string)
	if !ok || sessionID == "" {
		return "", fmt.Errorf("session_id is not a valid string")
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

// Bot lifecycle event handlers

// handleBotJoiningCall processes when bot is joining the call
func (w *WebhookService) handleBotJoiningCall(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	log.Printf("[Webhook:%s] Bot joining call: %s", requestID, webhook.Data.Bot.ID)

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	log.Printf("[Webhook:%s] Looking for session with interview_id: %s", requestID, sessionID)

	// Create a context with timeout to avoid hanging queries
	queryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Update session status to indicate bot is joining
	session, err := w.queries.GetInterviewSessionByInterviewID(queryCtx, sessionID)
	if err != nil {
		log.Printf("[Webhook:%s] Failed to find session with interview_id '%s': %v", requestID, sessionID, err)

		// Try to get all sessions to see what's in the database
		log.Printf("[Webhook:%s] Attempting to list recent sessions for debugging...", requestID)
		if sessions, debugErr := w.queries.GetActiveInterviewSessions(queryCtx); debugErr == nil {
			log.Printf("[Webhook:%s] Found %d active sessions in database", requestID, len(sessions))
			for i, s := range sessions {
				if i < 5 { // Only log first 5 to avoid spam
					log.Printf("[Webhook:%s] Active session %d: interview_id=%s, status=%s", requestID, i+1, s.InterviewID, s.Status.String)
				}
			}
		} else {
			log.Printf("[Webhook:%s] Could not list sessions for debugging: %v", requestID, debugErr)
		}

		return fmt.Errorf("session not found: %w", err)
	}

	log.Printf("[Webhook:%s] Found session: ID=%v, Status=%s", requestID, session.ID, session.Status.String)

	_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     session.ID,
		Status: pgtype.Text{String: "bot_joining", Valid: true},
	})
	if err != nil {
		log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
	}

	// Send real-time update via WebSocket
	if w.wsService != nil {
		update := &BotStatusUpdate{
			SessionID: sessionID,
			BotID:     webhook.Data.Bot.ID,
			Status:    "joining_call",
			Timestamp: time.Now(),
		}
		if err := w.wsService.BroadcastToSession(sessionID, "bot_status", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast bot status: %v", requestID, err)
		}
	}

	return nil
}

// handleBotInWaitingRoom processes when bot is in waiting room
func (w *WebhookService) handleBotInWaitingRoom(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	log.Printf("[Webhook:%s] Bot in waiting room: %s", requestID, webhook.Data.Bot.ID)

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Update session status
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     session.ID,
		Status: pgtype.Text{String: "bot_waiting", Valid: true},
	})
	if err != nil {
		log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
	}

	// Send real-time update
	if w.wsService != nil {
		update := &BotStatusUpdate{
			SessionID: sessionID,
			BotID:     webhook.Data.Bot.ID,
			Status:    "in_waiting_room",
			Timestamp: time.Now(),
		}
		if err := w.wsService.BroadcastToSession(sessionID, "bot_status", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast bot status: %v", requestID, err)
		}
	}

	return nil
}

// handleBotCallEnded processes when bot call has ended
func (w *WebhookService) handleBotCallEnded(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	log.Printf("[Webhook:%s] Bot call ended: %s", requestID, webhook.Data.Bot.ID)

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Update session status
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     session.ID,
		Status: pgtype.Text{String: "call_ended", Valid: true},
	})
	if err != nil {
		log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
	}

	// Send real-time update
	if w.wsService != nil {
		update := &BotStatusUpdate{
			SessionID: sessionID,
			BotID:     webhook.Data.Bot.ID,
			Status:    "call_ended",
			Timestamp: time.Now(),
		}
		if err := w.wsService.BroadcastToSession(sessionID, "bot_status", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast bot status: %v", requestID, err)
		}
	}

	return nil
}

// handleBotDone processes when bot is completely finished
func (w *WebhookService) handleBotDone(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	log.Printf("[Webhook:%s] Bot done: %s", requestID, webhook.Data.Bot.ID)

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Update session status to completed
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     session.ID,
		Status: pgtype.Text{String: "completed", Valid: true},
	})
	if err != nil {
		log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
	}

	// Send real-time update
	if w.wsService != nil {
		update := &BotStatusUpdate{
			SessionID: sessionID,
			BotID:     webhook.Data.Bot.ID,
			Status:    "done",
			Timestamp: time.Now(),
		}
		if err := w.wsService.BroadcastToSession(sessionID, "bot_status", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast bot status: %v", requestID, err)
		}
	}

	// Trigger final analysis if AI service is available
	if w.realTimeInsights != nil {
		// TODO: Implement TriggerFinalAnalysis method in RealTimeInsightsService
		log.Printf("[Webhook:%s] Bot completed - final analysis could be triggered here", requestID)
	}

	return nil
}

// handleRealtimeEndpointRunning processes when real-time endpoint is active
func (w *WebhookService) handleRealtimeEndpointRunning(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	log.Printf("[Webhook:%s] Real-time endpoint running for bot: %s", requestID, webhook.Data.Bot.ID)

	// Get session ID from bot metadata
	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		return fmt.Errorf("failed to get session ID: %w", err)
	}

	// Update session status to indicate real-time transcription is active
	session, err := w.queries.GetInterviewSessionByInterviewID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	_, err = w.queries.UpdateInterviewSessionStatus(ctx, db.UpdateInterviewSessionStatusParams{
		ID:     session.ID,
		Status: pgtype.Text{String: "recording", Valid: true},
	})
	if err != nil {
		log.Printf("[Webhook:%s] Failed to update session status: %v", requestID, err)
	}

	// Send real-time update
	if w.wsService != nil {
		update := &BotStatusUpdate{
			SessionID: sessionID,
			BotID:     webhook.Data.Bot.ID,
			Status:    "recording_active",
			Timestamp: time.Now(),
		}
		if err := w.wsService.BroadcastToSession(sessionID, "bot_status", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast bot status: %v", requestID, err)
		}
	}

	return nil
}

// handleMeetingMetadataProcessing processes when meeting metadata is being processed
func (w *WebhookService) handleMeetingMetadataProcessing(ctx context.Context, webhook *WebhookPayload, requestID string) error {
	log.Printf("[Webhook:%s] Meeting metadata processing for bot: %s", requestID, webhook.Data.Bot.ID)

	// This is informational - no specific action needed
	// Just log for monitoring purposes

	sessionID, err := w.getSessionIDFromBotMetadata(webhook.Data.Bot.Metadata)
	if err != nil {
		// Don't fail if we can't get session ID for metadata events
		log.Printf("[Webhook:%s] Could not get session ID for metadata event: %v", requestID, err)
		return nil
	}

	// Send informational update
	if w.wsService != nil {
		update := &BotStatusUpdate{
			SessionID: sessionID,
			BotID:     webhook.Data.Bot.ID,
			Status:    "processing_metadata",
			Timestamp: time.Now(),
		}
		if err := w.wsService.BroadcastToSession(sessionID, "bot_status", update); err != nil {
			log.Printf("[Webhook:%s] Failed to broadcast metadata status: %v", requestID, err)
		}
	}

	return nil
}
