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
	model := client.GenerativeModel("gemini-2.5-flash")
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

	systemPromptStr := ""
	if systemPrompt, exists := context.CustomPrompts["system"]; exists {
		systemPromptStr = fmt.Sprintf("\nSYSTEM INSTRUCTIONS:\n%s\n", systemPrompt)
	}

	// Add bot-specific expertise prompts based on call type
	expertisePrompt := ai.getExpertisePromptForCallType(context.CallType)

	return fmt.Sprintf(`I'm about to analyze a %s video call. Here's the context for our conversation:

CALL CONTEXT:
- Call Type: %s
- Analysis Goals: %s
- Key Criteria: %s
%s
SESSION CONTEXT:
%s
%s%s
EXPERTISE FOCUS:
%s

I will analyze transcript segments as they come in and provide insights in JSON format. Each insight will include type, category, title, description, confidence score, severity, and actionable suggestions.

Ready to begin analysis.`,
		context.CallType,
		context.CallType,
		goalsStr,
		criteriaStr,
		rolesStr,
		context.Context,
		systemPromptStr,
		customPromptStr,
		expertisePrompt)
}

// getExpertisePromptForCallType returns specialized prompts based on call type
func (ai *AIService) getExpertisePromptForCallType(callType string) string {
	switch callType {
	case "sales", "sales_call":
		return `As a sales analysis expert, focus on:
- Rapport building and relationship establishment
- Needs discovery and qualification
- Objection handling and resolution
- Closing techniques and timing
- Product/service positioning
- Customer engagement and interest levels
- Next steps and follow-up commitments`

	case "interview", "behavioral_interview", "technical_interview":
		return `As an interview analysis expert, focus on:
- Communication clarity and professionalism
- Answer completeness and relevance
- Technical competency demonstration
- Problem-solving methodology
- Cultural fit indicators
- Leadership and teamwork examples
- Question handling and follow-up`

	case "support", "customer_support":
		return `As a customer support analysis expert, focus on:
- Problem identification and understanding
- Solution effectiveness and accuracy
- Customer satisfaction indicators
- Empathy and communication style
- Resolution time and efficiency
- Follow-up and escalation handling
- Knowledge base utilization`

	case "training", "coaching":
		return `As a training and coaching expert, focus on:
- Knowledge transfer effectiveness
- Participant engagement and comprehension
- Skill development and practice
- Learning objective achievement
- Interactive participation
- Feedback quality and timing
- Action planning and next steps`

	case "meeting", "team_meeting":
		return `As a meeting effectiveness expert, focus on:
- Agenda adherence and time management
- Participation balance and inclusion
- Decision-making processes
- Action item clarity and ownership
- Conflict resolution and consensus
- Outcome achievement
- Follow-up and accountability`

	default:
		return `As a communication analysis expert, focus on:
- Clear and effective communication
- Participant engagement levels
- Content relevance and quality
- Interaction dynamics
- Goal achievement progress
- Areas for improvement
- Actionable next steps`
	}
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
	log.Printf("[AI] Generating insights for session %s, speaker: %s, text length: %d", callCtx.SessionID, speaker, len(text))
	log.Printf("[AI] Call context - Type: %s, Goals: %v, Criteria: %v", callCtx.CallType, callCtx.AnalysisGoals, callCtx.KeyCriteria)
	log.Printf("[AI] Call context - Context: %s", truncateString(callCtx.Context, 200))
	log.Printf("[AI] Call context - Previous insights count: %d, Transcript history count: %d", len(callCtx.PreviousInsights), len(callCtx.TranscriptHistory))

	prompt := ai.buildAnalysisPrompt(callCtx, text, speaker)
	log.Printf("[AI] Generated prompt for session %s (first 1000 chars): %s", callCtx.SessionID, truncateString(prompt, 1000))

	resp, err := ai.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		log.Printf("[AI] Failed to generate AI content for session %s: %v", callCtx.SessionID, err)
		return nil, fmt.Errorf("failed to generate AI content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		log.Printf("[AI] No AI response generated for session %s", callCtx.SessionID)
		return nil, fmt.Errorf("no AI response generated")
	}

	// Parse AI response
	responseText := resp.Candidates[0].Content.Parts[0].(genai.Text)
	log.Printf("[AI] Received AI response for session %s, length: %d", callCtx.SessionID, len(string(responseText)))

	insights, err := ai.parseAIResponse(string(responseText), callCtx.SessionID)
	if err != nil {
		log.Printf("[AI] Failed to parse AI response for session %s: %v", callCtx.SessionID, err)
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	log.Printf("[AI] Successfully generated %d insights for session %s", len(insights), callCtx.SessionID)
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
	// Log the raw response for debugging
	log.Printf("[AI] Raw AI response for session %s (first 500 chars): %s", sessionID, truncateString(response, 500))

	// Clean the response - remove markdown code blocks if present
	cleanedResponse := ai.cleanAIResponse(response)
	log.Printf("[AI] Cleaned AI response for session %s (first 300 chars): %s", sessionID, truncateString(cleanedResponse, 300))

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

	if err := json.Unmarshal([]byte(cleanedResponse), &aiResponse); err != nil {
		log.Printf("[AI] Failed to parse JSON response for session %s. Error: %v", sessionID, err)
		log.Printf("[AI] Problematic response content: %s", cleanedResponse)
		return nil, fmt.Errorf("failed to parse AI JSON response: %w", err)
	}

	log.Printf("[AI] Successfully parsed %d insights for session %s", len(aiResponse.Insights), sessionID)

	var insights []AIInsight
	for i, rawInsight := range aiResponse.Insights {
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
			log.Printf("[AI] Added insight %d for session %s: type=%s, confidence=%.2f, title=%s",
				i+1, sessionID, insight.Type, insight.Confidence, insight.Title)
		} else {
			log.Printf("[AI] Skipped low-confidence insight %d for session %s: confidence=%.2f",
				i+1, sessionID, insight.Confidence)
		}
	}

	// Deduplicate insights before returning
	insights = ai.deduplicateInsights(insights, sessionID)

	return insights, nil
}

// cleanAIResponse removes markdown code blocks and other formatting from AI responses
func (ai *AIService) cleanAIResponse(response string) string {
	// Remove markdown code blocks (```json ... ```)
	response = strings.TrimSpace(response)

	// Find JSON content between code blocks
	if strings.Contains(response, "```") {
		// Extract content between code blocks
		lines := strings.Split(response, "\n")
		var jsonLines []string
		inCodeBlock := false

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "```") {
				inCodeBlock = !inCodeBlock
				continue
			}
			if inCodeBlock {
				jsonLines = append(jsonLines, line)
			}
		}

		if len(jsonLines) > 0 {
			response = strings.Join(jsonLines, "\n")
		}
	}

	// Clean any remaining markdown artifacts
	response = strings.ReplaceAll(response, "```json", "")
	response = strings.ReplaceAll(response, "```", "")
	response = strings.TrimSpace(response)

	return response
}

// truncateString safely truncates a string to the specified length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// getVideoCallContext retrieves context for the video call session
func (ai *AIService) getVideoCallContext(ctx context.Context, sessionID string) (*VideoCallContext, error) {
	log.Printf("[AI] Getting video call context for session: %s", sessionID)

	// Parse session ID to UUID
	sessionUUID, err := uuid.Parse(sessionID)
	if err != nil {
		log.Printf("[AI] Invalid session ID format for %s: %v", sessionID, err)
		return nil, fmt.Errorf("invalid session ID format: %w", err)
	}

	// Get session from database
	session, err := ai.queries.GetInterviewSessionByID(ctx, pgtype.UUID{Bytes: sessionUUID, Valid: true})
	if err != nil {
		log.Printf("[AI] Failed to get session %s from database: %v", sessionID, err)
		return nil, err
	}

	log.Printf("[AI] Found session: ID=%s, Title=%s, BotConfigID=%v", sessionID, textToString(session.Title), session.BotConfigurationID.Valid)

	// Get bot configuration for this session if available
	var botConfig *db.BotConfiguration
	if session.BotConfigurationID.Valid {
		config, err := ai.queries.GetBotConfigByID(ctx, session.BotConfigurationID)
		if err != nil {
			log.Printf("[AI] Failed to get bot configuration: %v", err)
		} else {
			botConfig = &config
			log.Printf("[AI] Found bot config: ID=%v, Purpose=%s", botConfig.ID, textToString(botConfig.BotPurpose))
		}
	} else {
		log.Printf("[AI] No bot configuration ID available for session %s", sessionID)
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

	// Extract call type and analysis goals from bot configuration
	callType := "general_meeting"
	analysisGoals := []string{"communication_assessment", "content_quality", "engagement_levels"}
	keyCriteria := []string{"clarity of communication", "relevance of responses", "engagement and enthusiasm"}
	customPrompts := make(map[string]string)
	contextDescription := fmt.Sprintf("Session for %s", textToString(session.Title))

	if botConfig != nil {
		// Use bot-specific configuration
		if botConfig.BotPurpose.Valid && botConfig.BotPurpose.String != "" {
			callType = botConfig.BotPurpose.String
		}

		// Extract meeting goals from bot configuration
		if len(botConfig.MeetingGoals) > 0 {
			analysisGoals = botConfig.MeetingGoals
		}

		// Build context from bot instructions and description
		if botConfig.BotInstructions.Valid && botConfig.BotInstructions.String != "" {
			contextDescription = fmt.Sprintf("Bot Instructions: %s", botConfig.BotInstructions.String)
		}

		// Add custom prompts from bot configuration
		if botConfig.AiSystemPrompt.Valid && botConfig.AiSystemPrompt.String != "" {
			customPrompts["system"] = botConfig.AiSystemPrompt.String
		}
		if botConfig.BotInstructions.Valid && botConfig.BotInstructions.String != "" {
			customPrompts["analysis"] = fmt.Sprintf("Focus analysis on: %s", botConfig.BotInstructions.String)
		}

		// Determine key criteria based on bot purpose
		keyCriteria = ai.getKeyCriteriaForBotPurpose(callType)

		log.Printf("[AI] Using bot configuration: purpose=%s, goals=%v", callType, analysisGoals)
	} else {
		log.Printf("[AI] No bot configuration found, using defaults")
	}

	// Set participant roles based on call type
	participantRoles := ai.getParticipantRolesForCallType(callType)

	return &VideoCallContext{
		SessionID:         sessionID,
		CallType:          callType,
		AnalysisGoals:     analysisGoals,
		ParticipantRoles:  participantRoles,
		KeyCriteria:       keyCriteria,
		Context:           contextDescription,
		PreviousInsights:  previousInsights,
		TranscriptHistory: []TranscriptSegment{}, // Will be populated with recent history
		CustomPrompts:     customPrompts,
	}, nil
}

// getKeyCriteriaForBotPurpose returns appropriate key criteria based on bot purpose
func (ai *AIService) getKeyCriteriaForBotPurpose(botPurpose string) []string {
	switch botPurpose {
	case "sales", "sales_call":
		return []string{
			"rapport building",
			"needs identification",
			"objection handling",
			"closing techniques",
			"product knowledge",
		}
	case "interview", "behavioral_interview", "technical_interview":
		return []string{
			"clarity of communication",
			"relevance of responses",
			"technical competency",
			"problem-solving approach",
			"cultural fit indicators",
		}
	case "support", "customer_support":
		return []string{
			"problem resolution",
			"customer satisfaction",
			"empathy and understanding",
			"technical accuracy",
			"follow-up effectiveness",
		}
	case "training", "coaching":
		return []string{
			"knowledge transfer",
			"engagement levels",
			"comprehension indicators",
			"skill development",
			"learning progression",
		}
	case "meeting", "team_meeting":
		return []string{
			"collaboration effectiveness",
			"decision making",
			"action item clarity",
			"participation balance",
			"meeting objectives",
		}
	default:
		return []string{
			"clarity of communication",
			"relevance of responses",
			"engagement and enthusiasm",
			"content quality",
		}
	}
}

// getParticipantRolesForCallType returns appropriate participant roles based on call type
func (ai *AIService) getParticipantRolesForCallType(callType string) map[string]string {
	roles := make(map[string]string)

	switch callType {
	case "sales", "sales_call":
		roles["sales_rep"] = "sales representative"
		roles["prospect"] = "potential customer"
		roles["client"] = "existing customer"
	case "interview", "behavioral_interview", "technical_interview":
		roles["interviewer"] = "interviewer or hiring manager"
		roles["candidate"] = "job candidate"
		roles["panel_member"] = "interview panel member"
	case "support", "customer_support":
		roles["agent"] = "support agent"
		roles["customer"] = "customer seeking assistance"
		roles["supervisor"] = "support supervisor"
	case "training", "coaching":
		roles["trainer"] = "instructor or coach"
		roles["trainee"] = "learner or participant"
		roles["facilitator"] = "session facilitator"
	case "meeting", "team_meeting":
		roles["moderator"] = "meeting facilitator"
		roles["participant"] = "team member"
		roles["stakeholder"] = "key stakeholder"
		roles["decision_maker"] = "decision authority"
	default:
		roles["facilitator"] = "conversation facilitator"
		roles["participant"] = "active participant"
		roles["observer"] = "passive observer"
	}

	return roles
}

// storeInsight saves an AI insight to the database
func (ai *AIService) storeInsight(ctx context.Context, insight AIInsight) error {
	// Convert confidence to pgtype.Numeric
	confidence := pgtype.Numeric{}
	if err := confidence.Scan(fmt.Sprintf("%.2f", insight.Confidence)); err != nil {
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

// AnalyzeText provides general text analysis using Gemini AI
func (ai *AIService) AnalyzeText(ctx context.Context, prompt string) (string, error) {
	resp, err := ai.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("failed to generate AI content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no AI response generated")
	}

	// Extract the response text
	responseText := resp.Candidates[0].Content.Parts[0].(genai.Text)
	return string(responseText), nil
}

// deduplicateInsights removes similar or duplicate insights
func (ai *AIService) deduplicateInsights(insights []AIInsight, sessionID string) []AIInsight {
	if len(insights) <= 1 {
		return insights
	}

	// First get existing insights from database for this session
	ctx := context.Background()
	existingInsights, err := ai.queries.GetSessionInsights(ctx, sessionID)
	if err != nil {
		log.Printf("[AI] Warning: Failed to get existing insights for deduplication: %v", err)
	}

	var deduplicated []AIInsight

	for _, current := range insights {
		isDuplicate := false

		// Check against existing insights in database
		for _, existing := range existingInsights {
			similarity := ai.calculateInsightSimilarityWithDB(current, existing)
			if similarity > 0.8 { // 80% similarity threshold
				isDuplicate = true
				log.Printf("[AI] Removing duplicate insight for session %s: '%s' is %.2f%% similar to existing '%s'",
					sessionID, current.Title, similarity*100, existing.Title)
				break
			}
		}

		// Check against other insights in this batch
		if !isDuplicate {
			for _, existing := range deduplicated {
				similarity := ai.calculateInsightSimilarity(current, existing)
				if similarity > 0.8 { // 80% similarity threshold
					isDuplicate = true
					log.Printf("[AI] Removing duplicate insight for session %s: '%s' is %.2f%% similar to '%s'",
						sessionID, current.Title, similarity*100, existing.Title)
					break
				}
			}
		}

		if !isDuplicate {
			deduplicated = append(deduplicated, current)
		}
	}

	log.Printf("[AI] Deduplication complete for session %s: %d insights reduced to %d",
		sessionID, len(insights), len(deduplicated))

	return deduplicated
}

// calculateInsightSimilarity calculates similarity between two insights (0.0 to 1.0)
func (ai *AIService) calculateInsightSimilarity(insight1, insight2 AIInsight) float64 {
	// Weight different factors
	titleSimilarity := ai.calculateStringSimilarity(insight1.Title, insight2.Title)
	categorySimilarity := ai.calculateStringSimilarity(insight1.Category, insight2.Category)
	typeSimilarity := 0.0
	if insight1.Type == insight2.Type {
		typeSimilarity = 1.0
	}

	// Description similarity with more weight for shorter descriptions
	descSimilarity := ai.calculateStringSimilarity(insight1.Description, insight2.Description)

	// Weighted average: title and category are most important for deduplication
	similarity := (titleSimilarity*0.4 + categorySimilarity*0.3 + typeSimilarity*0.2 + descSimilarity*0.1)

	return similarity
}

// calculateInsightSimilarityWithDB calculates similarity between new insight and database insight
func (ai *AIService) calculateInsightSimilarityWithDB(newInsight AIInsight, dbInsight db.AiInsight) float64 {
	// Weight different factors
	titleSimilarity := ai.calculateStringSimilarity(newInsight.Title, dbInsight.Title)
	categorySimilarity := ai.calculateStringSimilarity(newInsight.Category, dbInsight.Category)
	typeSimilarity := 0.0
	if string(newInsight.Type) == dbInsight.InsightType {
		typeSimilarity = 1.0
	}

	// Description similarity
	descSimilarity := ai.calculateStringSimilarity(newInsight.Description, dbInsight.Description)

	// Weighted average: title and category are most important for deduplication
	similarity := (titleSimilarity*0.4 + categorySimilarity*0.3 + typeSimilarity*0.2 + descSimilarity*0.1)

	return similarity
}

// calculateStringSimilarity calculates similarity between two strings using a simple approach
func (ai *AIService) calculateStringSimilarity(str1, str2 string) float64 {
	if str1 == str2 {
		return 1.0
	}
	if str1 == "" || str2 == "" {
		return 0.0
	}

	// Normalize strings
	s1 := strings.ToLower(strings.TrimSpace(str1))
	s2 := strings.ToLower(strings.TrimSpace(str2))

	if s1 == s2 {
		return 1.0
	}

	// Simple word overlap approach
	words1 := strings.Fields(s1)
	words2 := strings.Fields(s2)

	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}

	wordMap1 := make(map[string]bool)
	for _, word := range words1 {
		wordMap1[word] = true
	}

	commonWords := 0
	for _, word := range words2 {
		if wordMap1[word] {
			commonWords++
		}
	}

	// Jaccard similarity coefficient
	unionSize := len(words1) + len(words2) - commonWords
	if unionSize == 0 {
		return 0.0
	}

	return float64(commonWords) / float64(unionSize)
}
