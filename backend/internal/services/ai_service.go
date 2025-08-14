package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/generative-ai-go/genai"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
	"google.golang.org/api/option"
)

type AIService struct {
	client       *genai.Client
	model        *genai.GenerativeModel
	queries      *db.Queries
	wsService    WebSocketService
	chatSessions map[string]*genai.ChatSession // sessionID -> chat session for context retention
	sessionMutex sync.RWMutex                  // protects chatSessions map
}

// AI Insight Types - Generic categories for any video call analysis
type InsightType string

const (
	InsightCommunication InsightType = "communication" // Communication style, clarity, engagement
	InsightContent       InsightType = "content"       // Content quality, relevance, depth
	InsightBehavioral    InsightType = "behavioral"    // Behavioral patterns, emotional state
	InsightInteraction   InsightType = "interaction"   // Participant interactions, dynamics
	InsightEngagement    InsightType = "engagement"    // Attention, participation levels
	InsightRedFlag       InsightType = "red_flag"      // Concerning patterns or issues
	InsightOpportunity   InsightType = "opportunity"   // Areas for improvement or follow-up
	InsightSummary       InsightType = "summary"       // Overall analysis and recommendations
	InsightCustom        InsightType = "custom"        // User-defined analysis categories
)

// AI Analysis Result Structure
type AIInsight struct {
	ID          string      `json:"id"`
	SessionID   string      `json:"session_id"`
	Type        InsightType `json:"type"`
	Category    string      `json:"category"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Confidence  float64     `json:"confidence"`
	Severity    string      `json:"severity"` // low, medium, high, critical
	Timestamp   time.Time   `json:"timestamp"`
	Context     interface{} `json:"context"`     // Additional context data
	Suggestions []string    `json:"suggestions"` // Action items or recommendations
}

// Generic Video Call Analysis Context
type VideoCallContext struct {
	SessionID         string              `json:"session_id"`
	CallType          string              `json:"call_type"`         // interview, meeting, sales, support, etc.
	AnalysisGoals     []string            `json:"analysis_goals"`    // What the user wants to analyze
	ParticipantRoles  map[string]string   `json:"participant_roles"` // speaker_id -> role mapping
	KeyCriteria       []string            `json:"key_criteria"`      // What to focus on
	Context           string              `json:"context"`           // Additional context from user
	PreviousInsights  []AIInsight         `json:"previous_insights"`
	TranscriptHistory []TranscriptSegment `json:"transcript_history"`
	CustomPrompts     map[string]string   `json:"custom_prompts"` // User-defined analysis prompts
}

type TranscriptSegment struct {
	Text      string    `json:"text"`
	Speaker   string    `json:"speaker"`
	Timestamp time.Time `json:"timestamp"`
	IsFinal   bool      `json:"is_final"`
}

func NewAIService(apiKey string, queries *db.Queries) (*AIService, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	// Configure the model for generic video call analysis
	model := client.GenerativeModel("gemini-1.5-flash")
	model.SetTemperature(0.7)
	model.SetTopK(40)
	model.SetTopP(0.95)
	model.SetMaxOutputTokens(2048)

	// Set system instruction for generic video call analysis
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{
			genai.Text(`You are an expert AI video call analyst for YourVideoAgent.com. 

Your role is to analyze video call transcripts in real-time and provide customized insights based on user-defined goals and context.

You can analyze any type of video call including:
- Interviews (technical, behavioral, cultural fit)
- Business meetings (decision-making, engagement, action items)
- Sales calls (rapport building, objection handling, closing)
- Support calls (problem resolution, customer satisfaction)
- Training sessions (comprehension, engagement, knowledge retention)
- Team collaboration (communication, productivity, team dynamics)

Provide insights in JSON format with confidence scores, severity levels, and actionable suggestions.
Be professional, constructive, and adapt your analysis to the specific context and goals provided.`),
		},
	}

	return &AIService{
		client:       client,
		model:        model,
		queries:      queries,
		chatSessions: make(map[string]*genai.ChatSession),
	}, nil
}

// SetWebSocketService connects the AI service to WebSocket for real-time broadcasting
func (ai *AIService) SetWebSocketService(wsService WebSocketService) {
	ai.wsService = wsService
}

// getChatSession gets or creates a chat session for the given session ID
func (ai *AIService) getChatSession(sessionID string) *genai.ChatSession {
	ai.sessionMutex.RLock()
	session, exists := ai.chatSessions[sessionID]
	ai.sessionMutex.RUnlock()

	if exists {
		return session
	}

	// Create new chat session
	ai.sessionMutex.Lock()
	defer ai.sessionMutex.Unlock()

	// Double-check pattern to avoid race condition
	if session, exists := ai.chatSessions[sessionID]; exists {
		return session
	}

	// Start new chat session with system context
	session = ai.model.StartChat()
	ai.chatSessions[sessionID] = session

	log.Printf("[AI] Created new chat session for %s", sessionID)
	return session
}

// initializeChatSession sets up the initial context for a chat session
func (ai *AIService) initializeChatSession(ctx context.Context, sessionID string, callContext *VideoCallContext) error {
	session := ai.getChatSession(sessionID)

	// Send initial context message to establish the conversation
	contextPrompt := ai.buildInitialContextPrompt(callContext)

	_, err := session.SendMessage(ctx, genai.Text(contextPrompt))
	if err != nil {
		log.Printf("[AI] Failed to initialize chat session for %s: %v", sessionID, err)
		return err
	}

	log.Printf("[AI] Initialized chat session for %s with context: %s", sessionID, callContext.CallType)
	return nil
}

// buildInitialContextPrompt creates the initial context prompt for the chat session
func (ai *AIService) buildInitialContextPrompt(context *VideoCallContext) string {
	goalsStr := strings.Join(context.AnalysisGoals, ", ")
	if goalsStr == "" {
		goalsStr = "communication quality, engagement levels, content relevance"
	}

	criteriaStr := strings.Join(context.KeyCriteria, ", ")
	if criteriaStr == "" {
		criteriaStr = "clarity of communication, participant engagement, actionable outcomes"
	}

	rolesStr := ""
	if len(context.ParticipantRoles) > 0 {
		rolesStr = "\nPARTICIPANT ROLES:\n"
		for participant, role := range context.ParticipantRoles {
			rolesStr += fmt.Sprintf("- %s: %s\n", participant, role)
		}
	}

	customPromptStr := ""
	if customPrompt, exists := context.CustomPrompts["analysis"]; exists {
		customPromptStr = fmt.Sprintf("\nCUSTOM ANALYSIS INSTRUCTIONS:\n%s\n", customPrompt)
	}

	return fmt.Sprintf(`I'm about to analyze a %s video call. Here's the context for our conversation:

CALL CONTEXT:
- Call Type: %s
- Analysis Goals: %s
- Key Criteria: %s
- Additional Context: %s
%s%s

I'll send you transcript segments as the call progresses. For each segment, please provide insights in JSON format focusing on the specified goals and criteria. Maintain awareness of our conversation history to provide contextual analysis that builds on previous insights.

Please acknowledge that you understand this context and are ready to analyze transcript segments.`,
		context.CallType,
		context.CallType,
		goalsStr,
		criteriaStr,
		context.Context,
		rolesStr,
		customPromptStr)
}

// clearChatSession removes the chat session for a given session ID
func (ai *AIService) clearChatSession(sessionID string) {
	ai.sessionMutex.Lock()
	defer ai.sessionMutex.Unlock()

	delete(ai.chatSessions, sessionID)
	log.Printf("[AI] Cleared chat session for %s", sessionID)
}

// AnalyzeTranscriptSegment analyzes a new transcript segment and generates insights
func (ai *AIService) AnalyzeTranscriptSegment(ctx context.Context, sessionID, speaker, text string, isFinal bool) error {
	log.Printf("[AI] Analyzing transcript: session=%s, speaker=%s, final=%v, text=%s",
		sessionID, speaker, isFinal, text[:min(len(text), 50)]+"...")

	// Only perform deep analysis on final transcripts to avoid spam
	if !isFinal {
		return nil
	}

	// Get video call context
	callContext, err := ai.getVideoCallContext(ctx, sessionID)
	if err != nil {
		log.Printf("[AI] Failed to get video call context: %v", err)
		// Continue with basic analysis using default context
		callContext = &VideoCallContext{
			SessionID:     sessionID,
			CallType:      "general",
			AnalysisGoals: []string{"communication", "engagement", "content_quality"},
		}
	}

	// Get or create chat session for this video call
	chatSession := ai.getChatSession(sessionID)

	// Initialize chat session with context if this is the first message
	ai.sessionMutex.RLock()
	_, exists := ai.chatSessions[sessionID]
	ai.sessionMutex.RUnlock()

	if !exists {
		if err := ai.initializeChatSession(ctx, sessionID, callContext); err != nil {
			log.Printf("[AI] Failed to initialize chat session: %v", err)
			// Continue with fallback analysis
			return ai.fallbackAnalysis(ctx, callContext, text, speaker)
		}
	}

	// Add current transcript segment to context
	callContext.TranscriptHistory = append(callContext.TranscriptHistory, TranscriptSegment{
		Text:      text,
		Speaker:   speaker,
		Timestamp: time.Now(),
		IsFinal:   isFinal,
	})

	// Generate AI insights using chat session for context retention
	insights, err := ai.generateInsightsWithChat(ctx, chatSession, callContext, text, speaker)
	if err != nil {
		log.Printf("[AI] Failed to generate insights with chat: %v", err)
		// Fallback to single-prompt analysis
		return ai.fallbackAnalysis(ctx, callContext, text, speaker)
	}

	// Store and broadcast insights
	for _, insight := range insights {
		// Store in database
		if err := ai.storeInsight(ctx, insight); err != nil {
			log.Printf("[AI] Failed to store insight: %v", err)
			continue
		}

		// Broadcast via WebSocket
		if ai.wsService != nil {
			ai.wsService.BroadcastToSession(sessionID, "ai_insight", insight)
		}

		log.Printf("[AI] Generated insight: type=%s, confidence=%.2f, title=%s",
			insight.Type, insight.Confidence, insight.Title)
	}

	return nil
}

// generateInsightsWithChat creates AI insights using persistent chat session
func (ai *AIService) generateInsightsWithChat(ctx context.Context, chatSession *genai.ChatSession, callCtx *VideoCallContext, text, speaker string) ([]AIInsight, error) {
	// Build a focused prompt for this transcript segment
	prompt := fmt.Sprintf(`NEW TRANSCRIPT SEGMENT:
%s: %s

Please analyze this segment and provide insights in JSON format:
{
  "insights": [
    {
      "type": "communication|content|behavioral|interaction|engagement|red_flag|opportunity|custom",
      "category": "specific category",
      "title": "brief insight title",
      "description": "detailed analysis",
      "confidence": 0.85,
      "severity": "low|medium|high|critical",
      "suggestions": ["actionable suggestion 1", "suggestion 2"]
    }
  ]
}

Focus on the analysis goals we discussed earlier. Only provide insights with confidence > 0.7.`, speaker, text)

	resp, err := chatSession.SendMessage(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("failed to send message to chat session: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no AI response generated from chat session")
	}

	// Parse AI response
	responseText := resp.Candidates[0].Content.Parts[0].(genai.Text)
	insights, err := ai.parseAIResponse(string(responseText), callCtx.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return insights, nil
}

// fallbackAnalysis provides analysis when chat session fails
func (ai *AIService) fallbackAnalysis(ctx context.Context, callCtx *VideoCallContext, text, speaker string) error {
	log.Printf("[AI] Using fallback analysis for session %s", callCtx.SessionID)

	insights, err := ai.generateInsights(ctx, callCtx, text, speaker)
	if err != nil {
		log.Printf("[AI] Fallback analysis failed: %v", err)
		return err
	}

	// Store and broadcast insights
	for _, insight := range insights {
		if err := ai.storeInsight(ctx, insight); err != nil {
			log.Printf("[AI] Failed to store fallback insight: %v", err)
			continue
		}

		if ai.wsService != nil {
			ai.wsService.BroadcastToSession(callCtx.SessionID, "ai_insight", insight)
		}
	}

	return nil
}

// EndCallSession cleans up the chat session when a video call ends
func (ai *AIService) EndCallSession(sessionID string) {
	ai.clearChatSession(sessionID)
	log.Printf("[AI] Ended call session: %s", sessionID)
}

// generateInsights creates AI insights based on transcript content
func (ai *AIService) generateInsights(ctx context.Context, callCtx *VideoCallContext, text, speaker string) ([]AIInsight, error) {
	prompt := ai.buildAnalysisPrompt(callCtx, text, speaker)

	resp, err := ai.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, fmt.Errorf("failed to generate AI content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no AI response generated")
	}

	// Parse AI response
	responseText := resp.Candidates[0].Content.Parts[0].(genai.Text)
	insights, err := ai.parseAIResponse(string(responseText), callCtx.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return insights, nil
}

// buildAnalysisPrompt creates the prompt for AI analysis based on call context
func (ai *AIService) buildAnalysisPrompt(context *VideoCallContext, text, speaker string) string {
	recentHistory := ""
	if len(context.TranscriptHistory) > 0 {
		recent := context.TranscriptHistory
		if len(recent) > 5 {
			recent = recent[len(recent)-5:] // Last 5 segments for context
		}

		for _, segment := range recent {
			recentHistory += fmt.Sprintf("%s: %s\n", segment.Speaker, segment.Text)
		}
	}

	// Build analysis goals string
	goalsStr := strings.Join(context.AnalysisGoals, ", ")
	if goalsStr == "" {
		goalsStr = "communication quality, engagement levels, content relevance"
	}

	// Build key criteria string
	criteriaStr := strings.Join(context.KeyCriteria, ", ")
	if criteriaStr == "" {
		criteriaStr = "clarity of communication, participant engagement, actionable outcomes"
	}

	// Build participant roles context
	rolesStr := ""
	if len(context.ParticipantRoles) > 0 {
		rolesStr = "PARTICIPANT ROLES:\n"
		for participant, role := range context.ParticipantRoles {
			rolesStr += fmt.Sprintf("- %s: %s\n", participant, role)
		}
	}

	// Check for custom prompts
	customPromptStr := ""
	if customPrompt, exists := context.CustomPrompts["analysis"]; exists {
		customPromptStr = fmt.Sprintf("\nCUSTOM ANALYSIS INSTRUCTIONS:\n%s\n", customPrompt)
	}

	return fmt.Sprintf(`Analyze this %s call transcript segment:

CALL CONTEXT:
- Call Type: %s
- Analysis Goals: %s
- Key Criteria: %s
- Additional Context: %s

%s

RECENT CONVERSATION:
%s

CURRENT SEGMENT:
%s: %s

%s

Please analyze this segment and provide insights in the following JSON format:
{
  "insights": [
    {
      "type": "communication|content|behavioral|interaction|engagement|red_flag|opportunity|custom",
      "category": "specific category related to analysis goals",
      "title": "brief insight title",
      "description": "detailed analysis",
      "confidence": 0.85,
      "severity": "low|medium|high|critical",
      "suggestions": ["actionable suggestion 1", "suggestion 2"]
    }
  ]
}

Focus on the specified analysis goals and key criteria. Adapt your analysis to the call type and context provided.
Only provide insights with confidence > 0.7. Be constructive and professional.`,
		context.CallType,
		context.CallType,
		goalsStr,
		criteriaStr,
		context.Context,
		rolesStr,
		recentHistory,
		speaker,
		text,
		customPromptStr)
} // parseAIResponse parses the AI response JSON into insights
func (ai *AIService) parseAIResponse(response, sessionID string) ([]AIInsight, error) {
	var aiResponse struct {
		Insights []struct {
			Type        string   `json:"type"`
			Category    string   `json:"category"`
			Title       string   `json:"title"`
			Description string   `json:"description"`
			Confidence  float64  `json:"confidence"`
			Severity    string   `json:"severity"`
			Suggestions []string `json:"suggestions"`
		} `json:"insights"`
	}

	if err := json.Unmarshal([]byte(response), &aiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse AI JSON response: %w", err)
	}

	var insights []AIInsight
	for _, rawInsight := range aiResponse.Insights {
		insight := AIInsight{
			ID:          uuid.New().String(),
			SessionID:   sessionID,
			Type:        InsightType(rawInsight.Type),
			Category:    rawInsight.Category,
			Title:       rawInsight.Title,
			Description: rawInsight.Description,
			Confidence:  rawInsight.Confidence,
			Severity:    rawInsight.Severity,
			Timestamp:   time.Now(),
			Suggestions: rawInsight.Suggestions,
		}

		// Only include high-confidence insights
		if insight.Confidence >= 0.7 {
			insights = append(insights, insight)
		}
	}

	return insights, nil
}

// getVideoCallContext retrieves context for the video call session
func (ai *AIService) getVideoCallContext(ctx context.Context, sessionID string) (*VideoCallContext, error) {
	// Parse session ID to UUID
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session ID format: %w", err)
	}

	// Get session from database
	session, err := ai.queries.GetInterviewSessionByID(ctx, pgtype.UUID{Bytes: sessionUUID, Valid: true})
	if err != nil {
		return nil, err
	}

	// Get previous insights
	insights, err := ai.queries.GetSessionInsights(ctx, sessionID)
	if err != nil {
		log.Printf("[AI] Failed to get previous insights: %v", err)
		insights = []db.AiInsight{} // Continue with empty insights
	}

	// Convert database insights to AI insights
	var previousInsights []AIInsight
	for _, dbInsight := range insights {
		previousInsights = append(previousInsights, AIInsight{
			ID:          dbInsight.ID,
			SessionID:   dbInsight.SessionID,
			Type:        InsightType(dbInsight.InsightType),
			Category:    dbInsight.Category,
			Title:       dbInsight.Title,
			Description: dbInsight.Description,
			Confidence:  numericToFloat64(dbInsight.Confidence),
			Severity:    dbInsight.Severity,
			Timestamp:   dbInsight.CreatedAt.Time,
		})
	}

	// Extract call type and analysis goals from session data
	// For now, default to interview context but this should be configurable
	callType := "interview"
	if textToString(session.Status) == "scheduled" {
		callType = "interview"
	}

	// Default analysis goals - these should come from user configuration
	analysisGoals := []string{
		"communication_assessment",
		"content_quality",
		"engagement_levels",
		"behavioral_indicators",
	}

	// Default participant roles - should be configurable
	participantRoles := make(map[string]string)
	participantRoles["interviewer"] = "interviewer"
	participantRoles["candidate"] = "candidate"

	// Default key criteria
	keyCriteria := []string{
		"clarity of communication",
		"relevance of responses",
		"engagement and enthusiasm",
		"technical competency",
	}

	return &VideoCallContext{
		SessionID:         sessionID,
		CallType:          callType,
		AnalysisGoals:     analysisGoals,
		ParticipantRoles:  participantRoles,
		KeyCriteria:       keyCriteria,
		Context:           fmt.Sprintf("Session for %s", textToString(session.Title)),
		PreviousInsights:  previousInsights,
		TranscriptHistory: []TranscriptSegment{}, // Will be populated with recent history
		CustomPrompts:     make(map[string]string),
	}, nil
}

// storeInsight saves an AI insight to the database
func (ai *AIService) storeInsight(ctx context.Context, insight AIInsight) error {
	// Convert confidence to pgtype.Numeric
	confidence := pgtype.Numeric{}
	if err := confidence.Scan(insight.Confidence); err != nil {
		return fmt.Errorf("failed to convert confidence: %w", err)
	}

	// Store suggestions in metadata
	metadata := map[string]interface{}{
		"suggestions": insight.Suggestions,
		"context":     insight.Context,
	}
	metadataJSON, _ := json.Marshal(metadata)

	_, err := ai.queries.CreateAIInsight(ctx, db.CreateAIInsightParams{
		ID:          insight.ID,
		SessionID:   insight.SessionID,
		InsightType: string(insight.Type),
		Category:    insight.Category,
		Title:       insight.Title,
		Description: insight.Description,
		Confidence:  confidence,
		Severity:    insight.Severity,
		Metadata:    metadataJSON,
	})
	return err
}

// GetSessionInsights retrieves all insights for a session
func (ai *AIService) GetSessionInsights(ctx context.Context, sessionID string) ([]AIInsight, error) {
	dbInsights, err := ai.queries.GetSessionInsights(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	var insights []AIInsight
	for _, dbInsight := range dbInsights {
		// Parse metadata for suggestions
		var metadata map[string]interface{}
		json.Unmarshal(dbInsight.Metadata, &metadata)

		suggestions := []string{}
		if sug, ok := metadata["suggestions"].([]interface{}); ok {
			for _, s := range sug {
				if str, ok := s.(string); ok {
					suggestions = append(suggestions, str)
				}
			}
		}

		insights = append(insights, AIInsight{
			ID:          dbInsight.ID,
			SessionID:   sessionID,
			Type:        InsightType(dbInsight.InsightType),
			Category:    dbInsight.Category,
			Title:       dbInsight.Title,
			Description: dbInsight.Description,
			Confidence:  numericToFloat64(dbInsight.Confidence),
			Severity:    dbInsight.Severity,
			Timestamp:   dbInsight.CreatedAt.Time,
			Suggestions: suggestions,
			Context:     metadata["context"],
		})
	}

	return insights, nil
}

// GetInsightsByType retrieves insights by type for a session
func (ai *AIService) GetInsightsByType(ctx context.Context, sessionID, insightType string) ([]AIInsight, error) {
	dbInsights, err := ai.queries.GetInsightsByType(ctx, db.GetInsightsByTypeParams{
		SessionID:   sessionID,
		InsightType: insightType,
	})
	if err != nil {
		return nil, err
	}

	var insights []AIInsight
	for _, dbInsight := range dbInsights {
		// Parse metadata for suggestions
		var metadata map[string]interface{}
		json.Unmarshal(dbInsight.Metadata, &metadata)

		suggestions := []string{}
		if sug, ok := metadata["suggestions"].([]interface{}); ok {
			for _, s := range sug {
				if str, ok := s.(string); ok {
					suggestions = append(suggestions, str)
				}
			}
		}

		insights = append(insights, AIInsight{
			ID:          dbInsight.ID,
			SessionID:   sessionID,
			Type:        InsightType(dbInsight.InsightType),
			Category:    dbInsight.Category,
			Title:       dbInsight.Title,
			Description: dbInsight.Description,
			Confidence:  numericToFloat64(dbInsight.Confidence),
			Severity:    dbInsight.Severity,
			Timestamp:   dbInsight.CreatedAt.Time,
			Suggestions: suggestions,
			Context:     metadata["context"],
		})
	}

	return insights, nil
}

// GenerateVideoCallSummary creates a comprehensive video call summary
func (ai *AIService) GenerateVideoCallSummary(ctx context.Context, sessionID string) (*AIInsight, error) {
	context, err := ai.getVideoCallContext(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session ID: %w", err)
	}

	// Get all transcripts for the session
	transcripts, err := ai.queries.GetTranscriptsBySession(ctx, pgtype.UUID{Bytes: sessionUUID, Valid: true})
	if err != nil {
		return nil, err
	}

	// Build full conversation
	fullConversation := ""
	for _, transcript := range transcripts {
		speakerName := "Unknown"
		if transcript.SpeakerName.Valid {
			speakerName = transcript.SpeakerName.String
		}
		fullConversation += fmt.Sprintf("%s: %s\n", speakerName, transcript.Content)
	}

	prompt := fmt.Sprintf(`Generate a comprehensive %s call summary:

CALL CONTEXT:
- Call Type: %s
- Analysis Goals: %s
- Key Criteria: %s

FULL CALL TRANSCRIPT:
%s

PREVIOUS AI INSIGHTS:
%v

Please provide a detailed summary in JSON format:
{
  "overall_assessment": "excellent|good|average|poor",
  "key_highlights": ["highlight 1", "highlight 2"],
  "areas_of_concern": ["concern 1", "concern 2"],
  "goal_achievement": "assessment based on analysis goals",
  "communication_quality": "assessment of communication effectiveness",
  "engagement_level": "assessment of participant engagement",
  "recommendations": ["recommendation 1", "recommendation 2"],
  "next_steps": ["action 1", "action 2"],
  "confidence": 0.85
}`,
		context.CallType,
		context.CallType,
		strings.Join(context.AnalysisGoals, ", "),
		strings.Join(context.KeyCriteria, ", "),
		fullConversation,
		context.PreviousInsights)

	resp, err := ai.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, err
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no AI summary generated")
	}

	responseText := string(resp.Candidates[0].Content.Parts[0].(genai.Text))

	summary := &AIInsight{
		ID:          uuid.New().String(),
		SessionID:   sessionID,
		Type:        InsightSummary,
		Category:    fmt.Sprintf("%s_summary", context.CallType),
		Title:       fmt.Sprintf("%s Summary & Analysis", capitalizeFirst(context.CallType)),
		Description: responseText,
		Confidence:  0.9,
		Severity:    "medium",
		Timestamp:   time.Now(),
		Context:     map[string]interface{}{"type": "summary", "call_type": context.CallType},
	}

	// Store summary
	if err := ai.storeInsight(ctx, *summary); err != nil {
		return nil, err
	}

	return summary, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper function to convert pgtype.Numeric to float64
// Helper function to capitalize first letter of a string
func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Helper functions for pgtype conversions
func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0.0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

// Helper function to convert pgtype.Text to string
func textToString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

// ConfigureCallContext allows users to set custom analysis context for a session
func (ai *AIService) ConfigureCallContext(sessionID string, config VideoCallContext) error {
	// Store the custom configuration for this session
	// This could be stored in database or cache for persistence
	// For now, we'll just log it as this requires additional database schema
	log.Printf("[AI] Configured custom context for session %s: type=%s, goals=%v",
		sessionID, config.CallType, config.AnalysisGoals)
	return nil
}

// SetCustomAnalysisGoals sets specific analysis goals for a session
func (ai *AIService) SetCustomAnalysisGoals(sessionID string, goals []string) error {
	log.Printf("[AI] Set custom analysis goals for session %s: %v", sessionID, goals)
	// This would ideally be stored in database for persistence
	return nil
}

// SetParticipantRoles defines roles for different participants in the call
func (ai *AIService) SetParticipantRoles(sessionID string, roles map[string]string) error {
	log.Printf("[AI] Set participant roles for session %s: %v", sessionID, roles)
	// This would ideally be stored in database for persistence
	return nil
}

// AddCustomPrompt adds a custom analysis prompt for specific insights
func (ai *AIService) AddCustomPrompt(sessionID, promptType, prompt string) error {
	log.Printf("[AI] Added custom prompt for session %s, type %s", sessionID, promptType)
	// This would ideally be stored in database for persistence
	return nil
}
