package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVideoCallContextConfiguration(t *testing.T) {
	tests := []struct {
		name        string
		callType    string
		goals       []string
		roles       map[string]string
		criteria    []string
		expectedLen int
	}{
		{
			name:     "Interview Configuration",
			callType: "interview",
			goals: []string{
				"communication_assessment",
				"technical_competency",
				"cultural_fit",
			},
			roles: map[string]string{
				"interviewer": "interviewer",
				"candidate":   "candidate",
			},
			criteria: []string{
				"technical knowledge",
				"communication clarity",
				"problem-solving",
			},
			expectedLen: 3,
		},
		{
			name:     "Sales Call Configuration",
			callType: "sales_call",
			goals: []string{
				"rapport_building",
				"objection_handling",
				"closing_techniques",
			},
			roles: map[string]string{
				"sales_rep": "sales representative",
				"client":    "potential customer",
			},
			criteria: []string{
				"relationship building",
				"needs identification",
				"value proposition",
			},
			expectedLen: 3,
		},
		{
			name:     "Team Meeting Configuration",
			callType: "team_meeting",
			goals: []string{
				"collaboration_effectiveness",
				"decision_making_process",
				"participation_levels",
			},
			roles: map[string]string{
				"manager":   "team lead",
				"developer": "team member",
				"designer":  "team member",
			},
			criteria: []string{
				"equal participation",
				"clear decision making",
				"actionable outcomes",
			},
			expectedLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := VideoCallContext{
				SessionID:        "test_session_123",
				CallType:         tt.callType,
				AnalysisGoals:    tt.goals,
				ParticipantRoles: tt.roles,
				KeyCriteria:      tt.criteria,
				Context:          "Test call configuration",
				CustomPrompts:    make(map[string]string),
			}

			// Test configuration properties
			assert.Equal(t, tt.callType, config.CallType)
			assert.Equal(t, tt.expectedLen, len(config.AnalysisGoals))
			assert.Equal(t, tt.expectedLen, len(config.KeyCriteria))
			assert.Equal(t, "test_session_123", config.SessionID)
			assert.NotNil(t, config.ParticipantRoles)
			assert.NotNil(t, config.CustomPrompts)

			// Test that analysis goals are set correctly
			for i, goal := range tt.goals {
				assert.Equal(t, goal, config.AnalysisGoals[i])
			}

			// Test that key criteria are set correctly
			for i, criterion := range tt.criteria {
				assert.Equal(t, criterion, config.KeyCriteria[i])
			}

			// Test that participant roles are set correctly
			for participant, role := range tt.roles {
				assert.Equal(t, role, config.ParticipantRoles[participant])
			}
		})
	}
}

func TestInsightTypes(t *testing.T) {
	tests := []struct {
		name        string
		insightType InsightType
		expectedStr string
		description string
	}{
		{
			name:        "Communication Insight",
			insightType: InsightCommunication,
			expectedStr: "communication",
			description: "Communication style, clarity, engagement",
		},
		{
			name:        "Content Insight",
			insightType: InsightContent,
			expectedStr: "content",
			description: "Content quality, relevance, depth",
		},
		{
			name:        "Behavioral Insight",
			insightType: InsightBehavioral,
			expectedStr: "behavioral",
			description: "Behavioral patterns, emotional state",
		},
		{
			name:        "Interaction Insight",
			insightType: InsightInteraction,
			expectedStr: "interaction",
			description: "Participant interactions, dynamics",
		},
		{
			name:        "Engagement Insight",
			insightType: InsightEngagement,
			expectedStr: "engagement",
			description: "Attention, participation levels",
		},
		{
			name:        "Red Flag Insight",
			insightType: InsightRedFlag,
			expectedStr: "red_flag",
			description: "Concerning patterns or issues",
		},
		{
			name:        "Opportunity Insight",
			insightType: InsightOpportunity,
			expectedStr: "opportunity",
			description: "Areas for improvement or follow-up",
		},
		{
			name:        "Summary Insight",
			insightType: InsightSummary,
			expectedStr: "summary",
			description: "Overall analysis and recommendations",
		},
		{
			name:        "Custom Insight",
			insightType: InsightCustom,
			expectedStr: "custom",
			description: "User-defined analysis categories",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedStr, string(tt.insightType))
		})
	}
}

func TestCapitalizeFirst(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "lowercase word",
			input:    "interview",
			expected: "Interview",
		},
		{
			name:     "uppercase word",
			input:    "SALES",
			expected: "SALES",
		},
		{
			name:     "mixed case",
			input:    "teamMeeting",
			expected: "TeamMeeting",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "single character",
			input:    "a",
			expected: "A",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := capitalizeFirst(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAIInsightStructure(t *testing.T) {
	now := time.Now()
	insight := AIInsight{
		ID:          "test_insight_123",
		SessionID:   "test_session_456",
		Type:        InsightCommunication,
		Category:    "verbal_communication",
		Title:       "Clear Communication Demonstrated",
		Description: "The participant demonstrated clear and effective communication throughout the conversation.",
		Confidence:  0.85,
		Severity:    "medium",
		Timestamp:   now,
		Context:     map[string]interface{}{"analysis_type": "real_time"},
		Suggestions: []string{"Continue with current communication style", "Consider more technical examples"},
	}

	// Test insight structure
	assert.Equal(t, "test_insight_123", insight.ID)
	assert.Equal(t, "test_session_456", insight.SessionID)
	assert.Equal(t, InsightCommunication, insight.Type)
	assert.Equal(t, "verbal_communication", insight.Category)
	assert.Equal(t, "Clear Communication Demonstrated", insight.Title)
	assert.Equal(t, 0.85, insight.Confidence)
	assert.Equal(t, "medium", insight.Severity)
	assert.Len(t, insight.Suggestions, 2)
	assert.NotNil(t, insight.Context)
	assert.Equal(t, now, insight.Timestamp)
}

func TestChatSessionManagement(t *testing.T) {
	// This test verifies that chat sessions are properly managed
	// Note: This is a unit test for session management, not actual Gemini integration

	service, err := NewAIService("test-api-key", nil) // Initialize with test key and nil queries for testing
	require.NoError(t, err)
	require.NotNil(t, service)

	sessionID := "test_session_123"

	// Test that chat sessions map is initially empty
	service.sessionMutex.RLock()
	assert.Empty(t, service.chatSessions)
	service.sessionMutex.RUnlock()

	// Test clearing a non-existent session (should not panic)
	service.clearChatSession(sessionID)

	// Verify still empty after clearing non-existent session
	service.sessionMutex.RLock()
	assert.Empty(t, service.chatSessions)
	service.sessionMutex.RUnlock()
}

func TestVideoCallContextForChatSessions(t *testing.T) {
	context := VideoCallContext{
		SessionID:     "chat_test_session",
		CallType:      "team_meeting",
		AnalysisGoals: []string{"collaboration", "decision_making"},
		ParticipantRoles: map[string]string{
			"manager":   "team_lead",
			"developer": "team_member",
		},
		KeyCriteria: []string{"participation", "clarity"},
		Context:     "Weekly team standup",
		CustomPrompts: map[string]string{
			"analysis": "Focus on team dynamics and decision clarity",
		},
	}

	// Test that context is properly structured for chat initialization
	assert.Equal(t, "team_meeting", context.CallType)
	assert.Len(t, context.AnalysisGoals, 2)
	assert.Len(t, context.ParticipantRoles, 2)
	assert.Contains(t, context.CustomPrompts, "analysis")
	assert.Equal(t, "Weekly team standup", context.Context)
}
