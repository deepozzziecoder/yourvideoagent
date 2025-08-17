package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// AlertTrigger represents conditions that trigger real-time alerts
type AlertTrigger struct {
	InsightType    string  `json:"insight_type"`    // e.g., "red_flag", "opportunity"
	Severity       string  `json:"severity"`        // "low", "medium", "high", "critical"
	MinConfidence  float64 `json:"min_confidence"`  // Minimum confidence level to trigger alert
	NotifyUsers    bool    `json:"notify_users"`    // Whether to send notifications to users
	AutoInterrupt  bool    `json:"auto_interrupt"`  // Whether bot should interrupt the meeting
	SuggestActions bool    `json:"suggest_actions"` // Whether to suggest immediate actions
}

type RealTimeInsightsService struct {
	aiService         *AIService
	wsService         WebSocketService
	botConfigs        map[string]*BotInsightConfig // sessionID -> bot config
	activeAnalyzers   map[string]*SessionAnalyzer  // sessionID -> analyzer
	mutex             sync.RWMutex
	transcriptBuffers map[string]*TranscriptBuffer // sessionID -> buffer
}

type BotInsightConfig struct {
	BotID                   string             `json:"bot_id"`
	SessionID               string             `json:"session_id"`
	EnableRealTimeInsights  bool               `json:"enable_real_time_insights"`
	InsightFrequencySeconds int                `json:"insight_frequency_seconds"`
	InsightThresholds       map[string]float64 `json:"insight_thresholds"`
	RealTimeInsightTypes    []string           `json:"real_time_insight_types"`
	AlertTriggers           []AlertTrigger     `json:"alert_triggers"`
	AutoSuggestActions      bool               `json:"auto_suggest_actions"`
}

type SessionAnalyzer struct {
	Config            *BotInsightConfig
	LastAnalysisTime  time.Time
	TranscriptsSeen   int
	InsightsGenerated int
	AlertsTriggered   int
	AnalysisActive    bool
	StopChan          chan bool
	Context           context.Context
	CancelFunc        context.CancelFunc
}

type TranscriptBuffer struct {
	Segments           []TranscriptSegment `json:"segments"`
	LastProcessedIndex int                 `json:"last_processed_index"`
	WindowSizeSeconds  int                 `json:"window_size_seconds"`
	MaxSegments        int                 `json:"max_segments"`
}

type RealTimeAlert struct {
	ID               string                 `json:"id"`
	SessionID        string                 `json:"session_id"`
	BotID            string                 `json:"bot_id"`
	AlertType        string                 `json:"alert_type"` // "insight", "threshold", "pattern"
	Severity         string                 `json:"severity"`   // "low", "medium", "high", "critical"
	Title            string                 `json:"title"`
	Message          string                 `json:"message"`
	Confidence       float64                `json:"confidence"`
	TriggerData      map[string]interface{} `json:"trigger_data"`
	SuggestedActions []string               `json:"suggested_actions"`
	RequiresAction   bool                   `json:"requires_action"`
	AutoInterrupt    bool                   `json:"auto_interrupt"`
	Timestamp        time.Time              `json:"timestamp"`
}

type RealTimeInsightUpdate struct {
	SessionID  string         `json:"session_id"`
	BotID      string         `json:"bot_id"`
	UpdateType string         `json:"update_type"` // "insight", "alert", "summary"
	Insight    *AIInsight     `json:"insight,omitempty"`
	Alert      *RealTimeAlert `json:"alert,omitempty"`
	Summary    interface{}    `json:"summary,omitempty"`
	Timestamp  time.Time      `json:"timestamp"`
}

func NewRealTimeInsightsService(aiService *AIService, wsService WebSocketService) *RealTimeInsightsService {
	return &RealTimeInsightsService{
		aiService:         aiService,
		wsService:         wsService,
		botConfigs:        make(map[string]*BotInsightConfig),
		activeAnalyzers:   make(map[string]*SessionAnalyzer),
		transcriptBuffers: make(map[string]*TranscriptBuffer),
	}
}

// StartRealtimeAnalysis begins real-time analysis for a session with the given bot configuration
func (rt *RealTimeInsightsService) StartRealtimeAnalysis(sessionID string, config *BotInsightConfig) error {
	rt.mutex.Lock()
	defer rt.mutex.Unlock()

	// Stop existing analyzer if running
	if existingAnalyzer, exists := rt.activeAnalyzers[sessionID]; exists {
		existingAnalyzer.CancelFunc()
		delete(rt.activeAnalyzers, sessionID)
	}

	// Store bot configuration
	rt.botConfigs[sessionID] = config

	// Initialize transcript buffer
	rt.transcriptBuffers[sessionID] = &TranscriptBuffer{
		Segments:           make([]TranscriptSegment, 0),
		LastProcessedIndex: 0,
		WindowSizeSeconds:  config.InsightFrequencySeconds * 3, // Keep 3x window size
		MaxSegments:        100,                                // Limit memory usage
	}

	// Create session analyzer
	ctx, cancel := context.WithCancel(context.Background())
	analyzer := &SessionAnalyzer{
		Config:            config,
		LastAnalysisTime:  time.Now(),
		TranscriptsSeen:   0,
		InsightsGenerated: 0,
		AlertsTriggered:   0,
		AnalysisActive:    true,
		StopChan:          make(chan bool),
		Context:           ctx,
		CancelFunc:        cancel,
	}

	rt.activeAnalyzers[sessionID] = analyzer

	// Start analysis loop
	go rt.runAnalysisLoop(sessionID, analyzer)

	log.Printf("[RealTimeInsights] Started real-time analysis for session %s with bot %s", sessionID, config.BotID)
	return nil
}

// StopRealtimeAnalysis stops real-time analysis for a session
func (rt *RealTimeInsightsService) StopRealtimeAnalysis(sessionID string) {
	rt.mutex.Lock()
	defer rt.mutex.Unlock()

	if analyzer, exists := rt.activeAnalyzers[sessionID]; exists {
		analyzer.CancelFunc()
		delete(rt.activeAnalyzers, sessionID)
		delete(rt.botConfigs, sessionID)
		delete(rt.transcriptBuffers, sessionID)
		log.Printf("[RealTimeInsights] Stopped real-time analysis for session %s", sessionID)
	}
}

// ProcessTranscriptSegment adds a new transcript segment and potentially triggers analysis
func (rt *RealTimeInsightsService) ProcessTranscriptSegment(sessionID string, segment TranscriptSegment) error {
	rt.mutex.RLock()
	buffer, hasBuffer := rt.transcriptBuffers[sessionID]
	config, hasConfig := rt.botConfigs[sessionID]
	rt.mutex.RUnlock()

	if !hasBuffer || !hasConfig || !config.EnableRealTimeInsights {
		return nil // Not actively analyzing this session
	}

	rt.mutex.Lock()
	// Add segment to buffer
	buffer.Segments = append(buffer.Segments, segment)

	// Trim buffer if too large
	if len(buffer.Segments) > buffer.MaxSegments {
		// Remove old segments, keeping recent ones
		keepCount := buffer.MaxSegments * 2 / 3 // Keep 2/3 of max
		buffer.Segments = buffer.Segments[len(buffer.Segments)-keepCount:]
		buffer.LastProcessedIndex = max(0, buffer.LastProcessedIndex-keepCount)
	}
	rt.mutex.Unlock()

	// Check if it's time for analysis (for final transcripts only)
	if segment.IsFinal && rt.shouldTriggerAnalysis(sessionID) {
		log.Printf("[RealTimeInsights] Triggering immediate analysis for session %s due to final transcript", sessionID)
		go rt.triggerImmediateAnalysis(sessionID)
	} else if segment.IsFinal {
		rt.mutex.RLock()
		analyzer, exists := rt.activeAnalyzers[sessionID]
		rt.mutex.RUnlock()
		if exists {
			timeSince := time.Since(analyzer.LastAnalysisTime)
			log.Printf("[RealTimeInsights] Skipping immediate analysis for session %s (last analysis %v ago, need %ds)",
				sessionID, timeSince.Round(time.Second), analyzer.Config.InsightFrequencySeconds)
		}
	}

	return nil
}

// runAnalysisLoop runs the periodic analysis loop for a session
func (rt *RealTimeInsightsService) runAnalysisLoop(sessionID string, analyzer *SessionAnalyzer) {
	ticker := time.NewTicker(time.Duration(analyzer.Config.InsightFrequencySeconds) * time.Second)
	defer ticker.Stop()

	log.Printf("[RealTimeInsights] Starting analysis loop for session %s with %d second intervals",
		sessionID, analyzer.Config.InsightFrequencySeconds)

	for {
		select {
		case <-analyzer.Context.Done():
			log.Printf("[RealTimeInsights] Analysis loop stopped for session %s", sessionID)
			return
		case <-ticker.C:
			log.Printf("[RealTimeInsights] Periodic analysis trigger for session %s", sessionID)
			if err := rt.performPeriodicAnalysis(sessionID, analyzer); err != nil {
				log.Printf("[RealTimeInsights] Error in periodic analysis for session %s: %v", sessionID, err)
			}
		}
	}
}

// performPeriodicAnalysis performs scheduled analysis on accumulated transcripts
func (rt *RealTimeInsightsService) performPeriodicAnalysis(sessionID string, analyzer *SessionAnalyzer) error {
	rt.mutex.RLock()
	buffer, hasBuffer := rt.transcriptBuffers[sessionID]
	config := analyzer.Config
	rt.mutex.RUnlock()

	if !hasBuffer || len(buffer.Segments) <= buffer.LastProcessedIndex {
		return nil // No new segments to process
	}

	// Get new segments since last analysis
	newSegments := buffer.Segments[buffer.LastProcessedIndex:]
	if len(newSegments) == 0 {
		return nil
	}

	// Combine segments into analysis text
	analysisText := ""
	speakers := make(map[string]int)
	totalWords := 0

	for _, segment := range newSegments {
		segmentText := strings.TrimSpace(segment.Text)
		if segmentText == "" {
			continue
		}

		analysisText += fmt.Sprintf("%s: %s\n", segment.Speaker, segmentText)
		speakers[segment.Speaker]++

		// Count words for content threshold
		words := strings.Fields(segmentText)
		totalWords += len(words)
	}

	// Only proceed with analysis if there's meaningful conversation content
	minWordsThreshold := 50 // Require at least 50 words of conversation
	if totalWords < minWordsThreshold {
		log.Printf("[RealTimeInsights] Skipping analysis for session %s: insufficient content (%d words, need %d)",
			sessionID, totalWords, minWordsThreshold)
		return nil
	}

	// Require at least 2 speakers for meaningful conversation analysis
	if len(speakers) < 2 {
		log.Printf("[RealTimeInsights] Skipping analysis for session %s: only %d speaker(s), need at least 2 for meaningful insights",
			sessionID, len(speakers))
		return nil
	}

	log.Printf("[RealTimeInsights] Proceeding with analysis for session %s: %d words from %d speakers",
		sessionID, totalWords, len(speakers))

	// Update processed index
	rt.mutex.Lock()
	buffer.LastProcessedIndex = len(buffer.Segments)
	rt.mutex.Unlock()

	// Perform AI analysis focused on real-time insights
	insights, err := rt.generateRealTimeInsights(sessionID, analysisText, speakers, config)
	if err != nil {
		return fmt.Errorf("failed to generate insights: %w", err)
	}

	// Process insights and check for alerts
	for _, insight := range insights {
		// Update analyzer stats
		analyzer.InsightsGenerated++
		analyzer.LastAnalysisTime = time.Now()

		// Broadcast insight
		update := &RealTimeInsightUpdate{
			SessionID:  sessionID,
			BotID:      config.BotID,
			UpdateType: "insight",
			Insight:    &insight,
			Timestamp:  time.Now(),
		}

		if rt.wsService != nil {
			rt.wsService.BroadcastToSession(sessionID, "realtime_insight", update)
		}

		// Check if this insight triggers any alerts
		if alert := rt.checkAlertTriggers(sessionID, &insight, config); alert != nil {
			analyzer.AlertsTriggered++

			alertUpdate := &RealTimeInsightUpdate{
				SessionID:  sessionID,
				BotID:      config.BotID,
				UpdateType: "alert",
				Alert:      alert,
				Timestamp:  time.Now(),
			}

			if rt.wsService != nil {
				rt.wsService.BroadcastToSession(sessionID, "realtime_alert", alertUpdate)
			}

			log.Printf("[RealTimeInsights] Alert triggered for session %s: %s (severity: %s)",
				sessionID, alert.Title, alert.Severity)
		}
	}

	log.Printf("[RealTimeInsights] Processed %d segments, generated %d insights for session %s",
		len(newSegments), len(insights), sessionID)

	return nil
}

// generateRealTimeInsights creates insights focused on real-time monitoring
func (rt *RealTimeInsightsService) generateRealTimeInsights(sessionID, text string, speakers map[string]int, config *BotInsightConfig) ([]AIInsight, error) {
	// Build a focused prompt for real-time analysis
	speakerList := ""
	for speaker, count := range speakers {
		speakerList += fmt.Sprintf("- %s (%d segments)\n", speaker, count)
	}

	prompt := fmt.Sprintf(`REAL-TIME TRANSCRIPT ANALYSIS - ACTIONABLE INSIGHTS FOCUS

SESSION: %s
ANALYSIS TYPES: %v
SPEAKERS IN THIS WINDOW:
%s

TRANSCRIPT WINDOW:
%s

Analyze this transcript window and provide ACTIONABLE real-time insights in JSON format. Focus on providing concrete next steps and suggestions rather than just observations.

{
  "insights": [
    {
      "type": "communication|content|behavioral|interaction|engagement|red_flag|opportunity",
      "category": "specific category",
      "title": "brief actionable insight title",
      "description": "concise analysis of what's happening",
      "confidence": 0.85,
      "severity": "low|medium|high|critical",
      "suggestions": ["specific action 1", "specific action 2", "specific action 3"]
    }
  ]
}

IMPORTANT GUIDELINES:
- Only generate insights if there's meaningful content (avoid repetitive observations)
- Focus on ACTIONABLE insights that help improve the conversation
- Suggestions should be specific next steps, not generic advice
- Avoid duplicating similar insights about basic conversation patterns
- Only include insights with confidence > 0.7
- Prioritize insights that suggest immediate actions
- Look for: engagement drops, communication barriers, missed opportunities, positive momentum

Skip generating insights for routine conversation flow unless there's a specific actionable opportunity.`,
		sessionID, config.RealTimeInsightTypes, speakerList, text)

	// Use actual AI service instead of mock data
	if rt.aiService != nil {
		ctx := context.Background()
		response, err := rt.aiService.AnalyzeText(ctx, prompt)
		if err != nil {
			log.Printf("[RealTimeInsights] AI analysis failed: %v", err)
			return []AIInsight{}, nil // Return empty slice instead of failing
		}

		// Parse AI response
		insights, err := rt.parseAIInsightsResponse(response, sessionID)
		if err != nil {
			log.Printf("[RealTimeInsights] Failed to parse AI response: %v", err)
			return []AIInsight{}, nil
		}

		// Deduplicate insights using AI service
		if len(insights) > 0 && rt.aiService != nil {
			// Store insights in AI service for deduplication against existing ones
			filteredInsights := []AIInsight{}

			for _, insight := range insights {
				// Check for duplicates manually since deduplicateInsights is not exported
				existingInsights, err := rt.aiService.GetSessionInsights(ctx, sessionID)
				if err != nil {
					log.Printf("[RealTimeInsights] Warning: Could not get existing insights for deduplication: %v", err)
					// Still add the insight if we can't check for duplicates
					filteredInsights = append(filteredInsights, insight)
					continue
				}

				// Simple title-based deduplication for real-time insights
				isDuplicate := false
				for _, existing := range existingInsights {
					titleSimilarity := rt.calculateTitleSimilarity(insight.Title, existing.Title)
					if titleSimilarity > 0.8 && insight.Type == existing.Type {
						isDuplicate = true
						log.Printf("[RealTimeInsights] Skipping duplicate insight: '%s' similar to existing '%s'",
							insight.Title, existing.Title)
						break
					}
				}

				if !isDuplicate {
					filteredInsights = append(filteredInsights, insight)
				}
			}

			log.Printf("[RealTimeInsights] Generated %d insights, filtered to %d after deduplication for session %s",
				len(insights), len(filteredInsights), sessionID)
			return filteredInsights, nil
		}

		return insights, nil
	}

	// Fallback to simplified mock if AI service unavailable (should be rare)
	log.Printf("[RealTimeInsights] AI service unavailable, skipping insight generation for session %s", sessionID)
	return []AIInsight{}, nil
}

// parseAIInsightsResponse parses the AI response and extracts insights
func (rt *RealTimeInsightsService) parseAIInsightsResponse(response, sessionID string) ([]AIInsight, error) {
	// Clean the response
	cleanResponse := strings.TrimSpace(response)

	// Remove markdown code blocks if present
	if strings.Contains(cleanResponse, "```json") {
		start := strings.Index(cleanResponse, "```json") + 7
		end := strings.Index(cleanResponse[start:], "```")
		if end != -1 {
			cleanResponse = strings.TrimSpace(cleanResponse[start : start+end])
		}
	} else if strings.Contains(cleanResponse, "```") {
		start := strings.Index(cleanResponse, "```") + 3
		end := strings.Index(cleanResponse[start:], "```")
		if end != -1 {
			cleanResponse = strings.TrimSpace(cleanResponse[start : start+end])
		}
	}

	// Parse JSON response
	type AIInsightResponse struct {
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

	var aiResponse AIInsightResponse
	if err := json.Unmarshal([]byte(cleanResponse), &aiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse AI insights response: %w", err)
	}

	var insights []AIInsight
	for _, rawInsight := range aiResponse.Insights {
		// Skip low-confidence insights
		if rawInsight.Confidence < 0.7 {
			continue
		}

		// Skip insights without actionable suggestions
		if len(rawInsight.Suggestions) == 0 {
			continue
		}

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

		insights = append(insights, insight)
	}

	return insights, nil
}

// checkAlertTriggers checks if an insight should trigger any configured alerts
func (rt *RealTimeInsightsService) checkAlertTriggers(sessionID string, insight *AIInsight, config *BotInsightConfig) *RealTimeAlert {
	for _, trigger := range config.AlertTriggers {
		if string(insight.Type) == trigger.InsightType &&
			insight.Severity == trigger.Severity &&
			insight.Confidence >= trigger.MinConfidence {

			alert := &RealTimeAlert{
				ID:               uuid.New().String(),
				SessionID:        sessionID,
				BotID:            config.BotID,
				AlertType:        "insight_threshold",
				Severity:         trigger.Severity,
				Title:            fmt.Sprintf("Alert: %s", insight.Title),
				Message:          insight.Description,
				Confidence:       insight.Confidence,
				TriggerData:      map[string]interface{}{"insight_id": insight.ID, "trigger_type": trigger.InsightType},
				SuggestedActions: insight.Suggestions,
				RequiresAction:   trigger.NotifyUsers,
				AutoInterrupt:    trigger.AutoInterrupt,
				Timestamp:        time.Now(),
			}

			return alert
		}
	}

	return nil
}

// shouldTriggerAnalysis determines if immediate analysis should be triggered
func (rt *RealTimeInsightsService) shouldTriggerAnalysis(sessionID string) bool {
	rt.mutex.RLock()
	defer rt.mutex.RUnlock()

	analyzer, exists := rt.activeAnalyzers[sessionID]
	if !exists {
		return false
	}

	// Enforce the full frequency interval for immediate analysis to prevent over-triggering
	timeSinceLastAnalysis := time.Since(analyzer.LastAnalysisTime)
	minInterval := time.Duration(analyzer.Config.InsightFrequencySeconds) * time.Second

	return timeSinceLastAnalysis >= minInterval
}

// triggerImmediateAnalysis performs immediate analysis for urgent situations
func (rt *RealTimeInsightsService) triggerImmediateAnalysis(sessionID string) {
	rt.mutex.RLock()
	analyzer, exists := rt.activeAnalyzers[sessionID]
	rt.mutex.RUnlock()

	if !exists {
		return
	}

	log.Printf("[RealTimeInsights] Triggering immediate analysis for session %s", sessionID)

	if err := rt.performPeriodicAnalysis(sessionID, analyzer); err != nil {
		log.Printf("[RealTimeInsights] Error in immediate analysis for session %s: %v", sessionID, err)
	}
}

// GetSessionStats returns real-time statistics for a session
func (rt *RealTimeInsightsService) GetSessionStats(sessionID string) map[string]interface{} {
	rt.mutex.RLock()
	defer rt.mutex.RUnlock()

	analyzer, exists := rt.activeAnalyzers[sessionID]
	if !exists {
		return map[string]interface{}{"active": false}
	}

	buffer := rt.transcriptBuffers[sessionID]

	return map[string]interface{}{
		"active":             analyzer.AnalysisActive,
		"transcripts_seen":   analyzer.TranscriptsSeen,
		"insights_generated": analyzer.InsightsGenerated,
		"alerts_triggered":   analyzer.AlertsTriggered,
		"last_analysis":      analyzer.LastAnalysisTime,
		"buffer_size":        len(buffer.Segments),
		"frequency_seconds":  analyzer.Config.InsightFrequencySeconds,
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// calculateTitleSimilarity calculates similarity between two insight titles (0.0 to 1.0)
func (rt *RealTimeInsightsService) calculateTitleSimilarity(title1, title2 string) float64 {
	if title1 == title2 {
		return 1.0
	}
	if title1 == "" || title2 == "" {
		return 0.0
	}

	// Convert to lowercase for comparison
	t1 := strings.ToLower(strings.TrimSpace(title1))
	t2 := strings.ToLower(strings.TrimSpace(title2))

	if t1 == t2 {
		return 1.0
	}

	// Check for substring containment (one title contains the other)
	if strings.Contains(t1, t2) || strings.Contains(t2, t1) {
		return 0.9
	}

	// Simple word overlap similarity
	words1 := strings.Fields(t1)
	words2 := strings.Fields(t2)

	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}

	commonWords := 0
	for _, word1 := range words1 {
		for _, word2 := range words2 {
			if word1 == word2 && len(word1) > 2 { // Only count meaningful words
				commonWords++
				break
			}
		}
	}

	maxWords := len(words1)
	if len(words2) > maxWords {
		maxWords = len(words2)
	}

	return float64(commonWords) / float64(maxWords)
}
