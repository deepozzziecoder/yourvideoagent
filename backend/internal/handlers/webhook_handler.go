package handlers

import (
	"context"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/theeufj/yourvideoagent/internal/services"
)

type WebhookHandler struct {
	webhookService *services.WebhookService
}

func NewWebhookHandler(webhookService *services.WebhookService) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
	}
}

// HandleRecallWebhook processes incoming webhooks from Recall.ai
func (h *WebhookHandler) HandleRecallWebhook(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	requestID := r.Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = startTime.Format("20060102150405")
	}

	log.Printf("[Webhook:%s] Received Recall.ai webhook: %s %s", requestID, r.Method, r.URL.Path)

	// Only accept POST requests
	if r.Method != http.MethodPost {
		log.Printf("[Webhook:%s] Invalid method: %s", requestID, r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[Webhook:%s] Failed to read request body: %v", requestID, err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("[Webhook:%s] Received payload: %d bytes", requestID, len(body))

	// Process webhook asynchronously to avoid blocking Recall.ai
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()

		if err := h.webhookService.ProcessWebhook(ctx, body); err != nil {
			log.Printf("[Webhook:%s] Failed to process webhook: %v", requestID, err)
			// In production, you might want to retry failed webhooks
			// or send alerts for persistent failures
		} else {
			processingTime := time.Since(startTime)
			log.Printf("[Webhook:%s] Webhook processed successfully in %v", requestID, processingTime)
		}
	}()

	// Respond immediately to Recall.ai
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))

	log.Printf("[Webhook:%s] Webhook acknowledged", requestID)
}

// HandleWebhookHealth provides a health check endpoint for webhooks
func (h *WebhookHandler) HandleWebhookHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","service":"yourvideoagent-webhook","timestamp":"` +
		time.Now().UTC().Format(time.RFC3339) + `"}`))
}
