package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type RealTimeInsightsHandler struct {
	realTimeInsightsService *services.RealTimeInsightsService
}

func NewRealTimeInsightsHandler(service *services.RealTimeInsightsService) *RealTimeInsightsHandler {
	return &RealTimeInsightsHandler{
		realTimeInsightsService: service,
	}
}

// GetSessionStats returns real-time statistics for a session
func (h *RealTimeInsightsHandler) GetSessionStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	stats := h.realTimeInsightsService.GetSessionStats(sessionID)

	response := map[string]interface{}{
		"session_id": sessionID,
		"stats":      stats,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// StartSession starts real-time insights for a session
func (h *RealTimeInsightsHandler) StartSession(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	// Default configuration if none provided
	config := &services.BotInsightConfig{
		EnableRealTimeInsights:  true,
		InsightFrequencySeconds: 30, // 30 seconds
		RealTimeInsightTypes: []string{
			"sentiment_analysis",
			"key_topics",
			"engagement_level",
		},
		AlertTriggers: []services.AlertTrigger{
			{
				InsightType:    "red_flag",
				Severity:       "medium",
				MinConfidence:  0.7,
				NotifyUsers:    true,
				AutoInterrupt:  false,
				SuggestActions: true,
			},
		},
		InsightThresholds: map[string]float64{
			"engagement": 30.0,
		},
		AutoSuggestActions: true,
	}

	// Check if configuration is provided in request body
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(config)
	}

	if err := h.realTimeInsightsService.StartRealtimeAnalysis(sessionID, config); err != nil {
		http.Error(w, "Failed to start real-time insights", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"session_id": sessionID,
		"message":    "Real-time insights started successfully",
		"config":     config,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// StopSession stops real-time insights for a session
func (h *RealTimeInsightsHandler) StopSession(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	h.realTimeInsightsService.StopRealtimeAnalysis(sessionID)

	response := map[string]interface{}{
		"session_id": sessionID,
		"message":    "Real-time insights stopped successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
