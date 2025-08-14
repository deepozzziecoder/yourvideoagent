package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/theeufj/yourvideoagent/internal/services"
)

type AIHandler struct {
	aiService *services.AIService
}

func NewAIHandler(aiService *services.AIService) *AIHandler {
	return &AIHandler{
		aiService: aiService,
	}
}

// GetSessionInsights returns all AI insights for a session
func (h *AIHandler) GetSessionInsights(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	insights, err := h.aiService.GetSessionInsights(r.Context(), sessionID)
	if err != nil {
		http.Error(w, "Failed to get insights", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"session_id": sessionID,
		"insights":   insights,
		"total":      len(insights),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetInsightsByType returns AI insights of a specific type for a session
func (h *AIHandler) GetInsightsByType(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]
	insightType := vars["type"]

	insights, err := h.aiService.GetInsightsByType(r.Context(), sessionID, insightType)
	if err != nil {
		http.Error(w, "Failed to get insights by type", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"session_id": sessionID,
		"type":       insightType,
		"insights":   insights,
		"total":      len(insights),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GenerateInterviewSummary generates a comprehensive interview summary
func (h *AIHandler) GenerateInterviewSummary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	summary, err := h.aiService.GenerateVideoCallSummary(r.Context(), sessionID)
	if err != nil {
		http.Error(w, "Failed to generate summary", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// ConfigureCallContext allows setting custom analysis context
func (h *AIHandler) ConfigureCallContext(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	var config services.VideoCallContext
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	config.SessionID = sessionID

	if err := h.aiService.ConfigureCallContext(sessionID, config); err != nil {
		http.Error(w, "Failed to configure call context", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// SetAnalysisGoals sets custom analysis goals for a session
func (h *AIHandler) SetAnalysisGoals(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["sessionId"]

	var request struct {
		Goals []string `json:"goals"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.aiService.SetCustomAnalysisGoals(sessionID, request.Goals); err != nil {
		http.Error(w, "Failed to set analysis goals", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
