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
	MeetingURL        string             `json:"meeting_url"`
	BotName           string             `json:"bot_name"`
	TranscriptOptions *TranscriptOptions `json:"transcription_options"`
	ChatOptions       *ChatOptions       `json:"chat_options,omitempty"`
	Metadata          map[string]string  `json:"metadata"`
}

type TranscriptOptions struct {
	Provider                *TranscriptProvider `json:"provider"`
	TranscriptOutputOptions *OutputOptions      `json:"transcript_output_options,omitempty"`
}

type TranscriptProvider struct {
	AssemblyAI *AssemblyAIConfig `json:"assembly_ai,omitempty"`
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
	MeetingURL    string            `json:"meeting_url"`
	BotName       string            `json:"bot_name"`
	JoinAt        *time.Time        `json:"join_at"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Metadata      map[string]string `json:"metadata"`
	StatusChanges []StatusChange    `json:"status_changes"`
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
	Bot        BotInfo         `json:"bot"`
	Transcript *TranscriptData `json:"transcript,omitempty"`
}

type BotInfo struct {
	ID       string            `json:"id"`
	Status   string            `json:"status"`
	Metadata map[string]string `json:"metadata"`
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

// CreateBot creates a new Recall.ai bot for meeting transcription
func (r *RecallService) CreateBot(ctx context.Context, meetingURL, sessionID string, options *CreateBotOptions) (*BotResponse, error) {
	log.Printf("[Recall.ai] Creating bot for meeting: %s, session: %s", meetingURL, sessionID)

	// Configure AssemblyAI transcription with optimal settings
	request := CreateBotRequest{
		MeetingURL: meetingURL,
		BotName:    "YourVideoAgent Interview Assistant",
		TranscriptOptions: &TranscriptOptions{
			Provider: &TranscriptProvider{
				AssemblyAI: &AssemblyAIConfig{
					SpeakerLabels: true,
					SpeakerCount:  options.SpeakerCount,
					LanguageCode:  options.LanguageCode,
					WordBoost:     options.WordBoost,
					Redact:        []string{"pii"}, // Redact personally identifiable information
				},
			},
			TranscriptOutputOptions: &OutputOptions{
				OutputType: "both", // Send both live and final transcripts
			},
		},
		ChatOptions: &ChatOptions{
			On: false, // Disable chat interactions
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
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", r.baseURL+"/bots", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+r.apiKey)

	// Send request
	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("recall.ai API error: %d %s", resp.StatusCode, string(responseBody))
	}

	// Parse response
	var botResponse BotResponse
	if err := json.Unmarshal(responseBody, &botResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("[Recall.ai] Bot created successfully: ID=%s, Status=%s", botResponse.ID, botResponse.Status)
	return &botResponse, nil
}

// GetBot retrieves information about a specific bot
func (r *RecallService) GetBot(ctx context.Context, botID string) (*BotResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", r.baseURL+"/bots/"+botID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("recall.ai API error: %d %s", resp.StatusCode, string(responseBody))
	}

	var botResponse BotResponse
	if err := json.Unmarshal(responseBody, &botResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &botResponse, nil
}

// StopBot stops a running bot
func (r *RecallService) StopBot(ctx context.Context, botID string) error {
	log.Printf("[Recall.ai] Stopping bot: %s", botID)

	req, err := http.NewRequestWithContext(ctx, "DELETE", r.baseURL+"/bots/"+botID, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Token "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		responseBody, _ := io.ReadAll(resp.Body)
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
		LanguageCode: "en_us",
		WordBoost:    []string{"interview", "candidate", "experience", "skills", "technical", "behavioral"},
		SpeakerCount: 2,
	}
}
