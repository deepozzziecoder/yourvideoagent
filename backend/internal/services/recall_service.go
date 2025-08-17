package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/theeufj/yourvideoagent/internal/config"
)

type RecallService struct {
	apiKey     string
	baseURL    string
	webhookURL string
	httpClient *http.Client
}

// Bot creation request structures
type CreateBotRequest struct {
	MeetingURL      string            `json:"meeting_url"`
	BotName         string            `json:"bot_name,omitempty"`
	JoinAt          *time.Time        `json:"join_at,omitempty"`
	RecordingConfig *RecordingConfig  `json:"recording_config,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

type RecordingConfig struct {
	OverrideRecordingStartDelaySeconds int                `json:"override_recording_start_delay_seconds,omitempty"`
	Transcript                         *TranscriptConfig  `json:"transcript,omitempty"`
	RealtimeEndpoints                  []RealtimeEndpoint `json:"realtime_endpoints,omitempty"`
}

type TranscriptConfig struct {
	Provider *TranscriptProvider `json:"provider"`
}

type RealtimeEndpoint struct {
	Type   string   `json:"type"`
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

type AssemblyAIV3StreamingConfig struct {
	// Format turns controls whether to return formatted final transcripts
	FormatTurns *bool `json:"format_turns,omitempty"`

	// Confidence threshold (0.0 to 1.0) for determining end of turn
	EndOfTurnConfidenceThreshold *string `json:"end_of_turn_confidence_threshold,omitempty"`

	// Minimum silence in milliseconds to detect end of turn when confident
	MinEndOfTurnSilenceWhenConfident *string `json:"min_end_of_turn_silence_when_confident,omitempty"`

	// Maximum silence in milliseconds allowed in a turn before end of turn is triggered
	MaxTurnSilence *string `json:"max_turn_silence,omitempty"`
}

type TranscriptOptions struct {
	Provider                *TranscriptProvider `json:"provider"`
	TranscriptOutputOptions *OutputOptions      `json:"transcript_output_options,omitempty"`
}

type TranscriptProvider struct {
	AssemblyAI            *AssemblyAIConfig            `json:"assembly_ai,omitempty"`
	AssemblyAIV3Streaming *AssemblyAIV3StreamingConfig `json:"assembly_ai_v3_streaming,omitempty"`
}

type AssemblyAIConfig struct {
	SpeakerLabels bool     `json:"speaker_labels"`
	SpeakerCount  int      `json:"speakers_expected,omitempty"`
	LanguageCode  string   `json:"language_code"`
	WordBoost     []string `json:"word_boost,omitempty"`
	Redact        []string `json:"redact,omitempty"`
}

type OutputOptions struct {
	OutputType string `json:"output_type"` // "live_transcript", "final_transcript", "both"
}

type ChatOptions struct {
	On bool `json:"on"`
}

// Bot response structures
type BotResponse struct {
	ID            string            `json:"id"`
	Status        string            `json:"status"`
	MeetingURL    MeetingURLInfo    `json:"meeting_url"`
	BotName       string            `json:"bot_name"`
	JoinAt        *time.Time        `json:"join_at"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Metadata      map[string]string `json:"metadata"`
	StatusChanges []StatusChange    `json:"status_changes"`
}

type MeetingURLInfo struct {
	MeetingID string `json:"meeting_id"`
	Platform  string `json:"platform"`
}

// GetMeetingURL returns the meeting URL as a string for backwards compatibility
func (m MeetingURLInfo) GetMeetingURL() string {
	switch m.Platform {
	case "google_meet":
		return fmt.Sprintf("https://meet.google.com/%s", m.MeetingID)
	case "zoom":
		return fmt.Sprintf("https://zoom.us/j/%s", m.MeetingID)
	case "teams":
		return fmt.Sprintf("https://teams.microsoft.com/l/meetup-join/%s", m.MeetingID)
	default:
		return m.MeetingID // fallback to just the ID
	}
}

type StatusChange struct {
	Code      string    `json:"code"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// Webhook payload structures (what we receive from Recall.ai)
type WebhookPayload struct {
	Event string      `json:"event"`
	Data  WebhookData `json:"data"`
}

type WebhookData struct {
	Bot              BotInfo                  `json:"bot"`
	Transcript       *WebhookTranscriptInfo   `json:"transcript,omitempty"`
	Data             *WebhookDataItem         `json:"data,omitempty"`
	RealtimeEndpoint *WebhookRealtimeEndpoint `json:"realtime_endpoint,omitempty"`
	Recording        *WebhookRecording        `json:"recording,omitempty"`
}

type WebhookTranscriptInfo struct {
	ID       string                 `json:"id"`
	Metadata map[string]interface{} `json:"metadata"`
}

type WebhookRealtimeEndpoint struct {
	ID       string                 `json:"id"`
	Metadata map[string]interface{} `json:"metadata"`
}

type WebhookRecording struct {
	ID       string                 `json:"id"`
	Metadata map[string]interface{} `json:"metadata"`
}

type WebhookDataItem struct {
	Participant ParticipantInfo `json:"participant"`
	Words       []WordInfo      `json:"words"`
}

type BotInfo struct {
	ID       string                 `json:"id"`
	Status   string                 `json:"status"`
	Metadata map[string]interface{} `json:"metadata"`
}

// RecallAI webhook payload structures for transcript events
type RecallAIWebhookPayload struct {
	Event string                   `json:"event"`
	Data  RecallAIWebhookEventData `json:"data"`
}

type RecallAIWebhookEventData struct {
	Bot  RecallAIBotInfo            `json:"bot"`
	Data RecallAITranscriptDataItem `json:"data"`
}

type RecallAIBotInfo struct {
	ID       string                 `json:"id"`
	Status   string                 `json:"status"`
	Metadata map[string]interface{} `json:"metadata"`
}

type RecallAITranscriptDataItem struct {
	Participant ParticipantInfo `json:"participant"`
	Words       []WordInfo      `json:"words"`
}

type ParticipantInfo struct {
	ID        int                    `json:"id"`
	Name      string                 `json:"name"`
	IsHost    bool                   `json:"is_host"`
	Platform  string                 `json:"platform"`
	ExtraData map[string]interface{} `json:"extra_data"`
}

type WordInfo struct {
	Text           string        `json:"text"`
	StartTimestamp TimestampInfo `json:"start_timestamp"`
	EndTimestamp   TimestampInfo `json:"end_timestamp"`
}

type TimestampInfo struct {
	Relative float64 `json:"relative"`
	Absolute string  `json:"absolute"`
}

type TranscriptData struct {
	Words      []TranscriptWord `json:"words"`
	Speaker    string           `json:"speaker"`
	SpeakerID  int              `json:"speaker_id"`
	StartTime  float64          `json:"start_time"`
	EndTime    float64          `json:"end_time"`
	Confidence float64          `json:"confidence"`
	Text       string           `json:"text"`
	IsFinal    bool             `json:"is_final"`
}

type TranscriptWord struct {
	Text       string  `json:"text"`
	StartTime  float64 `json:"start"`
	EndTime    float64 `json:"end"`
	Confidence float64 `json:"confidence"`
	Speaker    string  `json:"speaker,omitempty"`
	SpeakerID  int     `json:"speaker_id,omitempty"`
}

func NewRecallService(cfg *config.Config) *RecallService {
	return &RecallService{
		apiKey:     cfg.RecallAI.APIKey,
		baseURL:    cfg.RecallAI.BaseURL,
		webhookURL: cfg.RecallAI.WebhookURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreateBot creates a new Recall.ai bot for meeting transcription with real-time streaming
func (r *RecallService) CreateBot(ctx context.Context, meetingURL, sessionID string, options *CreateBotOptions) (*BotResponse, error) {
	log.Printf("[Recall.ai] Creating bot for meeting: %s, session: %s", meetingURL, sessionID)
	log.Printf("[Recall.ai] Bot options: LanguageCode=%s, SpeakerCount=%d, WordBoost=%v",
		options.LanguageCode, options.SpeakerCount, options.WordBoost)
	log.Printf("[Recall.ai] Real-time webhook URL: %s", r.webhookURL)

	// Configure bot creation with real-time transcription
	request := CreateBotRequest{
		MeetingURL: meetingURL,
		BotName:    "YourVideoAgent Interview Assistant",
		RecordingConfig: &RecordingConfig{
			OverrideRecordingStartDelaySeconds: 0,
			Transcript: &TranscriptConfig{
				Provider: &TranscriptProvider{
					AssemblyAIV3Streaming: &AssemblyAIV3StreamingConfig{
						FormatTurns:                      boolPtr(true),     // Enable formatted final transcripts for interviews
						EndOfTurnConfidenceThreshold:     stringPtr("0.8"),  // Higher confidence for cleaner turns
						MinEndOfTurnSilenceWhenConfident: stringPtr("200"),  // Slightly longer pause for thoughtful responses
						MaxTurnSilence:                   stringPtr("3000"), // Allow up to 3 seconds for thinking pauses
					},
				},
			},
			RealtimeEndpoints: []RealtimeEndpoint{
				{
					Type:   "webhook",
					URL:    r.webhookURL,
					Events: []string{"transcript.data", "transcript.partial_data"},
				},
			},
		},
		Metadata: map[string]string{
			"session_id":  sessionID,
			"service":     "yourvideoagent",
			"webhook_url": r.webhookURL,
			"created_by":  "yourvideoagent_api",
		},
	}

	// Serialize request
	requestBody, err := json.Marshal(request)
	if err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to marshal request: %v", err)
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Log the API endpoint and request size
	apiURL := r.baseURL + "/bot/"
	log.Printf("[Recall.ai] Making API call to: %s", apiURL)
	log.Printf("[Recall.ai] Base URL from config: %s", r.baseURL)
	log.Printf("[Recall.ai] API Key present: %t (length: %d)", r.apiKey != "", len(r.apiKey))
	log.Printf("[Recall.ai] Request body size: %d bytes", len(requestBody))
	log.Printf("[Recall.ai] Request payload: %s", string(requestBody))

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to create HTTP request: %v", err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+r.apiKey)

	// Log request headers (without exposing the full API key)
	maskedAPIKey := r.apiKey
	if len(maskedAPIKey) > 8 {
		maskedAPIKey = maskedAPIKey[:4] + "***" + maskedAPIKey[len(maskedAPIKey)-4:]
	}
	log.Printf("[Recall.ai] Request headers: Content-Type=application/json, Authorization=Token %s", maskedAPIKey)

	// Send request
	log.Printf("[Recall.ai] Sending HTTP request...")
	startTime := time.Now()
	resp, err := r.httpClient.Do(req)
	requestDuration := time.Since(startTime)

	if err != nil {
		log.Printf("[Recall.ai] ERROR: HTTP request failed after %v: %v", requestDuration, err)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("[Recall.ai] HTTP response received after %v: Status=%d %s",
		requestDuration, resp.StatusCode, resp.Status)

	// Read response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to read response body: %v", err)
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("[Recall.ai] Response body size: %d bytes", len(responseBody))
	log.Printf("[Recall.ai] Response body: %s", string(responseBody))

	// Check for CloudFront errors specifically
	if resp.StatusCode == 403 && bytes.Contains(responseBody, []byte("CloudFront")) {
		log.Printf("[Recall.ai] ERROR: CloudFront 403 detected - possible API endpoint or rate limiting issue")
		log.Printf("[Recall.ai] Current base URL: %s", r.baseURL)
		log.Printf("[Recall.ai] Full API URL: %s", apiURL)
		log.Printf("[Recall.ai] This might indicate rate limiting, incorrect endpoint, or API key issues")
		return nil, fmt.Errorf("CloudFront 403 error - check API endpoint and rate limits. Base URL: %s", r.baseURL)
	}

	if resp.StatusCode != http.StatusCreated {
		log.Printf("[Recall.ai] ERROR: API returned error status %d: %s", resp.StatusCode, string(responseBody))
		return nil, fmt.Errorf("recall.ai API error: %d %s", resp.StatusCode, string(responseBody))
	}

	// Parse response
	var botResponse BotResponse
	if err := json.Unmarshal(responseBody, &botResponse); err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to parse response JSON: %v", err)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("[Recall.ai] Bot created successfully: ID=%s, Status=%s, MeetingURL=%s",
		botResponse.ID, botResponse.Status, botResponse.MeetingURL.GetMeetingURL())
	log.Printf("[Recall.ai] Real-time transcription enabled with webhook: %s", r.webhookURL)
	log.Printf("[Recall.ai] Bot join time: %v, Created: %v, Updated: %v",
		botResponse.JoinAt, botResponse.CreatedAt, botResponse.UpdatedAt)

	if len(botResponse.StatusChanges) > 0 {
		log.Printf("[Recall.ai] Bot status changes: %d entries", len(botResponse.StatusChanges))
		for i, change := range botResponse.StatusChanges {
			log.Printf("[Recall.ai] Status change %d: Code=%s, Message=%s, Time=%v",
				i+1, change.Code, change.Message, change.CreatedAt)
		}
	}

	return &botResponse, nil
}

// GetBot retrieves information about a specific bot
func (r *RecallService) GetBot(ctx context.Context, botID string) (*BotResponse, error) {
	log.Printf("[Recall.ai] Getting bot status for ID: %s", botID)

	apiURL := r.baseURL + "/bot/" + botID
	log.Printf("[Recall.ai] Making GET request to: %s", apiURL)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to create GET request: %v", err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+r.apiKey)

	// Log request (with masked API key)
	maskedAPIKey := r.apiKey
	if len(maskedAPIKey) > 8 {
		maskedAPIKey = maskedAPIKey[:4] + "***" + maskedAPIKey[len(maskedAPIKey)-4:]
	}
	log.Printf("[Recall.ai] Request headers: Authorization=Token %s", maskedAPIKey)

	startTime := time.Now()
	resp, err := r.httpClient.Do(req)
	requestDuration := time.Since(startTime)

	if err != nil {
		log.Printf("[Recall.ai] ERROR: GET request failed after %v: %v", requestDuration, err)
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("[Recall.ai] GET response received after %v: Status=%d %s",
		requestDuration, resp.StatusCode, resp.Status)

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to read GET response body: %v", err)
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("[Recall.ai] GET response body size: %d bytes", len(responseBody))
	log.Printf("[Recall.ai] GET response body: %s", string(responseBody))

	if resp.StatusCode != http.StatusOK {
		log.Printf("[Recall.ai] ERROR: GET request returned error status %d: %s", resp.StatusCode, string(responseBody))
		return nil, fmt.Errorf("recall.ai API error: %d %s", resp.StatusCode, string(responseBody))
	}

	var botResponse BotResponse
	if err := json.Unmarshal(responseBody, &botResponse); err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to parse GET response JSON: %v", err)
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("[Recall.ai] Bot status retrieved: ID=%s, Status=%s, MeetingURL=%s",
		botResponse.ID, botResponse.Status, botResponse.MeetingURL.GetMeetingURL())
	log.Printf("[Recall.ai] Bot timestamps: JoinAt=%v, Created=%v, Updated=%v",
		botResponse.JoinAt, botResponse.CreatedAt, botResponse.UpdatedAt)

	if len(botResponse.StatusChanges) > 0 {
		log.Printf("[Recall.ai] Bot has %d status changes", len(botResponse.StatusChanges))
		for i, change := range botResponse.StatusChanges {
			log.Printf("[Recall.ai] Status change %d: Code=%s, Message=%s, Time=%v",
				i+1, change.Code, change.Message, change.CreatedAt)
		}
	} else {
		log.Printf("[Recall.ai] Bot has no status changes recorded")
	}

	return &botResponse, nil
}

// StopBot stops a running bot
func (r *RecallService) StopBot(ctx context.Context, botID string) error {
	log.Printf("[Recall.ai] Stopping bot: %s", botID)

	apiURL := r.baseURL + "/bot/" + botID
	log.Printf("[Recall.ai] Making DELETE request to: %s", apiURL)

	req, err := http.NewRequestWithContext(ctx, "DELETE", apiURL, nil)
	if err != nil {
		log.Printf("[Recall.ai] ERROR: Failed to create DELETE request: %v", err)
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+r.apiKey)

	// Log request (with masked API key)
	maskedAPIKey := r.apiKey
	if len(maskedAPIKey) > 8 {
		maskedAPIKey = maskedAPIKey[:4] + "***" + maskedAPIKey[len(maskedAPIKey)-4:]
	}
	log.Printf("[Recall.ai] DELETE request headers: Authorization=Token %s", maskedAPIKey)

	startTime := time.Now()
	resp, err := r.httpClient.Do(req)
	requestDuration := time.Since(startTime)

	if err != nil {
		log.Printf("[Recall.ai] ERROR: DELETE request failed after %v: %v", requestDuration, err)
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("[Recall.ai] DELETE response received after %v: Status=%d %s",
		requestDuration, resp.StatusCode, resp.Status)

	if resp.StatusCode != http.StatusNoContent {
		responseBody, _ := io.ReadAll(resp.Body)
		log.Printf("[Recall.ai] ERROR: DELETE request failed with status %d", resp.StatusCode)
		log.Printf("[Recall.ai] DELETE error response: %s", string(responseBody))
		return fmt.Errorf("recall.ai API error: %d %s", resp.StatusCode, string(responseBody))
	}

	log.Printf("[Recall.ai] Bot stopped successfully: %s", botID)
	return nil
}

// ValidateWebhookPayload validates and parses webhook payload from Recall.ai
func (r *RecallService) ValidateWebhookPayload(body []byte) (*WebhookPayload, error) {
	var payload WebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("failed to parse webhook payload: %w", err)
	}

	// Basic validation
	if payload.Event == "" {
		return nil, fmt.Errorf("webhook payload missing event type")
	}

	if payload.Data.Bot.ID == "" {
		return nil, fmt.Errorf("webhook payload missing bot ID")
	}

	return &payload, nil
}

// TestConnection tests the connection to Recall.ai API
func (r *RecallService) TestConnection(ctx context.Context) error {
	log.Printf("[Recall.ai] Testing connection to API...")
	log.Printf("[Recall.ai] Base URL: %s", r.baseURL)
	log.Printf("[Recall.ai] API Key present: %t (length: %d)", r.apiKey != "", len(r.apiKey))

	// Test with a simple GET request to bot endpoint (should return empty list or 401 if unauthorized)
	apiURL := r.baseURL + "/bot/"
	log.Printf("[Recall.ai] Testing connection to: %s", apiURL)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create test request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("test request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, _ := io.ReadAll(resp.Body)
	log.Printf("[Recall.ai] Test response: Status=%d, Body=%s", resp.StatusCode, string(responseBody))

	if resp.StatusCode == 403 && bytes.Contains(responseBody, []byte("CloudFront")) {
		return fmt.Errorf("CloudFront 403 error - API endpoint may be incorrect or blocked")
	}

	if resp.StatusCode == 401 {
		return fmt.Errorf("authentication failed - check API key")
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("[Recall.ai] Connection test successful")
		return nil
	}

	return fmt.Errorf("unexpected response: %d %s", resp.StatusCode, string(responseBody))
}

// FormatTranscriptText formats transcript words into readable text
func (r *RecallService) FormatTranscriptText(words []TranscriptWord) string {
	if len(words) == 0 {
		return ""
	}

	var text string
	for i, word := range words {
		if i > 0 {
			text += " "
		}
		text += word.Text
	}

	return text
}

// CreateBotOptions provides configuration options for bot creation
type CreateBotOptions struct {
	LanguageCode string
	WordBoost    []string
	SpeakerCount int
}

// GetDefaultBotOptions returns sensible defaults for interview bots
func GetDefaultBotOptions() *CreateBotOptions {
	return &CreateBotOptions{
		LanguageCode: "en-US", // Changed from "en_us" to match working example
		WordBoost:    []string{"interview", "candidate", "experience", "skills", "technical", "behavioral"},
		SpeakerCount: 2,
	}
}

// ParseWebhookPayload parses and validates webhook payload from Recall.ai
func (r *RecallService) ParseWebhookPayload(body []byte) (*RecallAIWebhookPayload, error) {
	var payload RecallAIWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("failed to parse webhook payload: %w", err)
	}

	// Basic validation
	if payload.Event == "" {
		return nil, fmt.Errorf("webhook payload missing event type")
	}

	if payload.Data.Bot.ID == "" {
		return nil, fmt.Errorf("webhook payload missing bot ID")
	}

	return &payload, nil
}

// FormatTranscriptSegment formats transcript data into readable text
func (r *RecallService) FormatTranscriptSegment(data RecallAITranscriptDataItem, isPartial bool) (string, error) {
	if len(data.Words) == 0 {
		return "", nil
	}

	var words []string
	for _, word := range data.Words {
		words = append(words, word.Text)
	}

	segment := fmt.Sprintf("[%s]: %s", data.Participant.Name, fmt.Sprintf("%s", words))

	if isPartial {
		segment += " [partial]"
	}

	return segment, nil
}

// NewRecallAIService creates a new Recall.ai service instance with default config
func NewRecallAIService() *RecallService {
	// This would typically load from environment or config
	return &RecallService{
		apiKey:     "", // Will be loaded from config
		baseURL:    "https://us-west-2.recall.ai/api/v1",
		webhookURL: "",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}
