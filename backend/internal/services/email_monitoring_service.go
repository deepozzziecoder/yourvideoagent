package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/theeufj/yourvideoagent/internal/database/sqlc"
)

// EmailMonitoringService handles automated email monitoring for bot configurations
type EmailMonitoringService struct {
	encryptionKey    string
	db               *db.Queries
	dbConn           db.DBTX // Raw database connection for direct SQL execution
	jobService       *JobService
	interviewService *InterviewService
	aiService        *AIService
}

type BotConfiguration struct {
	ID                        uuid.UUID  `json:"id"`
	OrganizationID            uuid.UUID  `json:"organization_id"`
	BotEmail                  string     `json:"bot_email"`
	BotName                   string     `json:"bot_name"`
	EmailProvider             string     `json:"email_provider"`
	EmailUsername             string     `json:"email_username"`
	EmailPasswordEncrypted    string     `json:"email_password_encrypted"`
	IMAPHost                  string     `json:"imap_host"`
	IMAPPort                  int32      `json:"imap_port"`
	IMAPUseSSL                bool       `json:"imap_use_ssl"`
	AutoJoinMeetings          bool       `json:"auto_join_meetings"`
	EmailCheckIntervalMinutes int        `json:"email_check_interval_minutes"`
	MeetingURLPatterns        []string   `json:"meeting_url_patterns"`
	SubjectKeywords           []string   `json:"subject_keywords"`
	IsActive                  bool       `json:"is_active"`
	LastEmailCheckAt          *time.Time `json:"last_email_check_at"`
	UseSharedEmail            bool       `json:"use_shared_email"`
	SharedEmailAccountID      *uuid.UUID `json:"shared_email_account_id"`
}

type DetectedMeeting struct {
	Subject       string     `json:"subject"`
	SenderEmail   string     `json:"sender_email"`
	SenderName    string     `json:"sender_name"`
	MeetingURL    string     `json:"meeting_url"`
	StartTime     *time.Time `json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	MeetingType   string     `json:"meeting_type"`
	AnalysisGoals []string   `json:"analysis_goals"`
	MessageID     string     `json:"message_id"`
	ReceivedAt    time.Time  `json:"received_at"`
}

type EmailProcessingResult struct {
	MessageProcessed bool             `json:"message_processed"`
	MeetingDetected  bool             `json:"meeting_detected"`
	DetectedMeeting  *DetectedMeeting `json:"detected_meeting,omitempty"`
	SessionCreated   bool             `json:"session_created"`
	SessionID        *uuid.UUID       `json:"session_id,omitempty"`
	ProcessingErrors []string         `json:"processing_errors,omitempty"`
}

type ParsedEmail struct {
	MessageID   string
	Subject     string
	SenderEmail string
	SenderName  string
	Body        string
	ReceivedAt  time.Time
}

type MeetingTypePattern struct {
	PatternName     string   `json:"pattern_name"`
	SubjectPatterns []string `json:"subject_patterns"`
	SenderPatterns  []string `json:"sender_patterns"`
	Keywords        []string `json:"keywords"`
	MeetingType     string   `json:"meeting_type"`
	AnalysisGoals   []string `json:"analysis_goals"`
	Priority        int      `json:"priority"`
}

func NewEmailMonitoringService(encryptionKey string, database *db.Queries, dbConn db.DBTX, jobService *JobService, interviewService *InterviewService, aiService *AIService) *EmailMonitoringService {
	return &EmailMonitoringService{
		encryptionKey:    encryptionKey,
		db:               database,
		dbConn:           dbConn,
		jobService:       jobService,
		interviewService: interviewService,
		aiService:        aiService,
	}
}

// StartMonitoring begins monitoring all active bot configurations
func (s *EmailMonitoringService) StartMonitoring() {
	log.Println("📧 Starting email monitoring service...")
	log.Println("⏰ Email monitoring will check every 1 minute for active bot configurations")

	ticker := time.NewTicker(1 * time.Minute) // Check every minute
	defer ticker.Stop()

	for range ticker.C {
		log.Println("⏰ Email monitoring ticker fired - starting check cycle")
		s.checkAllBotEmails()
	}
}

// checkAllBotEmails checks emails for all active bot configurations
func (s *EmailMonitoringService) checkAllBotEmails() {
	log.Println("📧 Checking emails for all active bot configurations...")

	configs, err := s.getActiveBotConfigurations()
	if err != nil {
		log.Printf("❌ Error fetching bot configurations: %v", err)
		return
	}

	log.Printf("📋 Found %d active bot configurations", len(configs))

	if len(configs) == 0 {
		log.Println("ℹ️  No active bot configurations found to monitor")
		return
	}

	checkedCount := 0
	for _, config := range configs {
		log.Printf("🔍 Evaluating bot: %s (email: %s)", config.BotName, config.BotEmail)

		// Check if it's time to check this bot's email
		if s.shouldCheckEmail(config) {
			log.Printf("✅ Time to check emails for bot: %s", config.BotName)
			checkedCount++
			go s.checkBotEmail(config) // Run in goroutine for parallel processing
		} else {
			var lastCheck string
			if config.LastEmailCheckAt != nil {
				lastCheck = config.LastEmailCheckAt.Format("15:04:05")
			} else {
				lastCheck = "never"
			}
			log.Printf("⏭️  Skipping bot %s (last checked: %s, interval: %d minutes)",
				config.BotName, lastCheck, config.EmailCheckIntervalMinutes)
		}
	}

	log.Printf("📧 Email monitoring cycle complete: checked %d/%d bots", checkedCount, len(configs))
}

// shouldCheckEmail determines if enough time has passed to check email again
func (s *EmailMonitoringService) shouldCheckEmail(config BotConfiguration) bool {
	if config.LastEmailCheckAt == nil {
		return true // Never checked before
	}

	interval := time.Duration(config.EmailCheckIntervalMinutes) * time.Minute
	return time.Since(*config.LastEmailCheckAt) >= interval
}

// checkBotEmail connects to email provider and processes new emails
func (s *EmailMonitoringService) checkBotEmail(config BotConfiguration) {
	log.Printf("Checking emails for bot: %s", config.BotEmail)

	// Update last check time
	s.updateLastCheckTime(config.ID)

	// Connect to email provider (IMAP/POP3/API)
	emails, err := s.fetchNewEmails(config)
	if err != nil {
		s.logError(config.ID, "Failed to fetch emails", err)
		return
	}

	if len(emails) == 0 {
		log.Printf("No new emails found for %s", config.BotEmail)
		return
	}

	// Process each email
	for _, email := range emails {
		s.processEmail(config, email)
	}
}

// fetchNewEmails retrieves new emails from the configured email provider
func (s *EmailMonitoringService) fetchNewEmails(config BotConfiguration) ([]ParsedEmail, error) {
	switch config.EmailProvider {
	case "imap", "gmail", "outlook":
		return s.fetchEmailsViaIMAP(config)
	default:
		return nil, fmt.Errorf("unsupported email provider: %s", config.EmailProvider)
	}
}

// fetchEmailsViaIMAP connects to IMAP server and fetches new emails
func (s *EmailMonitoringService) fetchEmailsViaIMAP(config BotConfiguration) ([]ParsedEmail, error) {
	// Connect to IMAP server
	imapClient, err := s.connectToIMAP(config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to IMAP: %w", err)
	}
	defer imapClient.Logout()

	// Select INBOX
	_, err = imapClient.Select("INBOX", false)
	if err != nil {
		return nil, fmt.Errorf("failed to select INBOX: %w", err)
	}

	// Search for recent emails (both read and unread)
	criteria := imap.NewSearchCriteria()
	criteria.Since = time.Now().Add(-24 * time.Hour) // Last 24 hours (increased from 1 hour)
	// Remove the unread filter to catch all recent emails
	// criteria.WithoutFlags = []string{imap.SeenFlag}

	log.Printf("🔍 Searching emails since: %s", criteria.Since.Format(time.RFC3339))

	uids, err := imapClient.Search(criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search emails: %w", err)
	}

	if len(uids) == 0 {
		return []ParsedEmail{}, nil
	}

	// Fetch email content
	seqset := new(imap.SeqSet)
	seqset.AddNum(uids...)

	messages := make(chan *imap.Message, len(uids))
	done := make(chan error, 1)

	go func() {
		done <- imapClient.Fetch(seqset, []imap.FetchItem{
			imap.FetchEnvelope,
			imap.FetchBodyStructure,
			"BODY[]", // Fetch the entire message body
		}, messages)
	}()

	var emails []ParsedEmail
	for msg := range messages {
		parsedEmail, err := s.parseIMAPMessage(msg)
		if err != nil {
			log.Printf("Failed to parse email: %v", err)
			continue
		}
		emails = append(emails, parsedEmail)
	}

	if err := <-done; err != nil {
		return nil, fmt.Errorf("failed to fetch emails: %w", err)
	}

	return emails, nil
}

// connectToIMAP establishes connection to IMAP server
func (s *EmailMonitoringService) connectToIMAP(config BotConfiguration) (*client.Client, error) {
	var imapHost string
	var imapPort int32
	var imapUseSSL bool
	var emailUsername, encryptedPassword string

	// Check if bot uses shared email account
	if config.UseSharedEmail && config.SharedEmailAccountID != nil {
		log.Printf("🔗 Bot %s uses shared email account, fetching credentials...", config.BotName)

		// Convert UUID to pgtype.UUID
		var pgSharedID pgtype.UUID
		pgSharedID.Bytes = *config.SharedEmailAccountID
		pgSharedID.Valid = true

		// Get shared email account details
		sharedAccount, err := s.db.GetSharedEmailAccountByID(context.Background(), pgSharedID)
		if err != nil {
			return nil, fmt.Errorf("failed to get shared email account: %w", err)
		}

		imapHost = sharedAccount.ImapHost
		imapPort = sharedAccount.ImapPort
		imapUseSSL = sharedAccount.ImapUseSsl
		emailUsername = sharedAccount.EmailAddress
		encryptedPassword = sharedAccount.EmailPasswordEncrypted

		log.Printf("📧 Using shared email credentials for %s", emailUsername)
	} else if config.UseSharedEmail && config.SharedEmailAccountID == nil {
		// Bot is configured to use shared email but no account is linked
		return nil, fmt.Errorf("bot %s is configured to use shared email but no shared email account is linked", config.BotName)
	} else {
		// Use bot's own email credentials
		log.Printf("📧 Using bot's own email credentials for %s", config.EmailUsername)
		imapHost = config.IMAPHost
		imapPort = config.IMAPPort
		imapUseSSL = config.IMAPUseSSL
		emailUsername = config.EmailUsername
		encryptedPassword = config.EmailPasswordEncrypted
	}

	// Validate required fields
	if imapHost == "" {
		return nil, fmt.Errorf("IMAP host is empty for bot %s", config.BotName)
	}
	if emailUsername == "" {
		return nil, fmt.Errorf("email username is empty for bot %s", config.BotName)
	}
	if encryptedPassword == "" {
		return nil, fmt.Errorf("encrypted password is empty for bot %s", config.BotName)
	}

	address := fmt.Sprintf("%s:%d", imapHost, imapPort)

	var c *client.Client
	var err error

	if imapUseSSL {
		// Connect with TLS
		tlsConfig := &tls.Config{ServerName: imapHost}
		c, err = client.DialTLS(address, tlsConfig)
	} else {
		// Connect without TLS
		c, err = client.Dial(address)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to IMAP server %s: %w", address, err)
	}

	// Decrypt password
	password, err := s.decryptPassword(encryptedPassword)
	if err != nil {
		c.Logout()
		return nil, fmt.Errorf("failed to decrypt password for %s: %w", emailUsername, err)
	}

	// Login
	if err := c.Login(emailUsername, password); err != nil {
		c.Logout()
		return nil, fmt.Errorf("IMAP login failed for %s: %w", emailUsername, err)
	}

	return c, nil
}

// parseIMAPMessage extracts relevant information from IMAP message
func (s *EmailMonitoringService) parseIMAPMessage(msg *imap.Message) (ParsedEmail, error) {
	if msg == nil || msg.Envelope == nil {
		return ParsedEmail{}, fmt.Errorf("empty message or envelope")
	}

	envelope := msg.Envelope

	var senderEmail, senderName string
	if len(envelope.From) > 0 {
		senderEmail = envelope.From[0].Address()
		senderName = envelope.From[0].PersonalName
	}

	// Extract email body
	body, err := s.extractEmailBody(msg)
	if err != nil {
		log.Printf("Failed to extract email body: %v", err)
		body = "" // Continue with empty body
	}

	return ParsedEmail{
		MessageID:   envelope.MessageId,
		Subject:     envelope.Subject,
		SenderEmail: senderEmail,
		SenderName:  senderName,
		Body:        body,
		ReceivedAt:  envelope.Date,
	}, nil
}

// extractEmailBody extracts text content from email message
func (s *EmailMonitoringService) extractEmailBody(msg *imap.Message) (string, error) {
	// Try to get the full message body (BODY[])
	bodySection := &imap.BodySectionName{}
	if fullBody := msg.GetBody(bodySection); fullBody != nil {
		content, err := io.ReadAll(fullBody)
		if err != nil {
			return "", fmt.Errorf("failed to read full body content: %w", err)
		}

		if len(content) > 0 {
			// For simple messages, return the content as-is
			// For multipart messages, we'll extract text parts
			bodyStr := string(content)

			// Basic extraction of text content from multipart messages
			textContent := s.extractTextFromMIME(bodyStr)
			if textContent != "" {
				return textContent, nil
			}

			// If no text extraction worked, return the raw body
			return bodyStr, nil
		}
	}

	return "", fmt.Errorf("no body content available")
}

// extractTextFromMIME extracts readable text content from MIME message body
func (s *EmailMonitoringService) extractTextFromMIME(body string) string {
	// Look for text/plain content
	if textStart := regexp.MustCompile(`(?i)content-type:\s*text/plain`).FindStringIndex(body); textStart != nil {
		// Find the start of the content (after headers)
		contentStart := strings.Index(body[textStart[1]:], "\r\n\r\n")
		if contentStart == -1 {
			contentStart = strings.Index(body[textStart[1]:], "\n\n")
		}
		if contentStart != -1 {
			contentStart += textStart[1]

			// Find the end of this MIME part (boundary or end of message)
			var contentEnd int
			if boundaryMatch := regexp.MustCompile(`--[a-zA-Z0-9_-]+`).FindStringIndex(body[contentStart:]); boundaryMatch != nil {
				contentEnd = contentStart + boundaryMatch[0]
			} else {
				contentEnd = len(body)
			}

			if contentEnd > contentStart {
				textContent := strings.TrimSpace(body[contentStart:contentEnd])

				// Check if content is base64 encoded
				if s.isBase64Encoded(textContent) {

					if decodedContent, err := s.decodeContent([]byte(textContent), "base64"); err == nil {
						textContent = string(decodedContent)

					} else {
						log.Printf("❌ Failed to decode base64 content: %v", err)
					}
				}

				if len(textContent) > 10 { // Minimum length check
					return textContent
				}
			}
		}
	}

	// Fallback: look for text/html and strip HTML tags
	if htmlStart := regexp.MustCompile(`(?i)content-type:\s*text/html`).FindStringIndex(body); htmlStart != nil {
		contentStart := strings.Index(body[htmlStart[1]:], "\r\n\r\n")
		if contentStart == -1 {
			contentStart = strings.Index(body[htmlStart[1]:], "\n\n")
		}
		if contentStart != -1 {
			contentStart += htmlStart[1]

			var contentEnd int
			if boundaryMatch := regexp.MustCompile(`--[a-zA-Z0-9_-]+`).FindStringIndex(body[contentStart:]); boundaryMatch != nil {
				contentEnd = contentStart + boundaryMatch[0]
			} else {
				contentEnd = len(body)
			}

			if contentEnd > contentStart {
				htmlContent := body[contentStart:contentEnd]

				// Check if content is base64 encoded
				if s.isBase64Encoded(htmlContent) {
					log.Printf("🔍 Detected base64 encoded HTML content, decoding...")
					if decodedContent, err := s.decodeContent([]byte(htmlContent), "base64"); err == nil {
						htmlContent = string(decodedContent)
						log.Printf("✅ Successfully decoded base64 HTML content (length: %d)", len(htmlContent))
					} else {
						log.Printf("❌ Failed to decode base64 HTML content: %v", err)
					}
				}

				// Basic HTML tag removal
				textContent := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(htmlContent, "")
				textContent = strings.TrimSpace(textContent)
				if len(textContent) > 10 {
					return textContent
				}
			}
		}
	}

	// Check if the entire body might be base64 encoded
	if s.isBase64Encoded(body) {
		log.Printf("🔍 Entire email body appears to be base64 encoded, attempting to decode...")
		if decodedContent, err := s.decodeContent([]byte(body), "base64"); err == nil {
			decodedBody := string(decodedContent)
			log.Printf("✅ Successfully decoded entire email body (length: %d)", len(decodedBody))

			// Try to extract meeting URLs from decoded content
			urls := s.ExtractMeetingURLs(decodedBody)
			if len(urls) > 0 {
				log.Printf("✅ Found meeting URLs in decoded content: %v", urls)
				return decodedBody
			}

			// Return decoded content even if no URLs found
			if len(decodedBody) > 10 {
				return decodedBody
			}
		} else {
			log.Printf("❌ Failed to decode entire email body: %v", err)
		}
	}

	// Last resort: look for any readable content patterns
	// Look for URLs, meeting links, etc.
	urlPattern := regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\[\]]+`)
	if urls := urlPattern.FindAllString(body, -1); len(urls) > 0 {
		return strings.Join(urls, "\n")
	}

	return ""
}

// isBase64Encoded checks if content is likely base64 encoded
func (s *EmailMonitoringService) isBase64Encoded(content string) bool {
	// Remove whitespace
	cleaned := regexp.MustCompile(`\s`).ReplaceAllString(content, "")

	// Check if it looks like base64 (only valid base64 characters)
	if matched, _ := regexp.MatchString(`^[A-Za-z0-9+/]*={0,2}$`, cleaned); !matched {
		return false
	}

	// Check length (base64 strings are multiples of 4)
	if len(cleaned)%4 != 0 {
		return false
	}

	// Minimum length check
	if len(cleaned) < 16 {
		return false
	}

	// Try to decode a small sample to verify
	sample := cleaned
	if len(sample) > 100 {
		sample = sample[:100]
	}

	if _, err := base64.StdEncoding.DecodeString(sample); err != nil {
		return false
	}

	return true
}

// findTextPart recursively finds the first text/plain or text/html part
func (s *EmailMonitoringService) findTextPart(bs *imap.BodyStructure, result **imap.BodyStructure) {
	if *result != nil {
		return // Already found
	}

	if bs.MIMEType == "text" && (bs.MIMESubType == "plain" || bs.MIMESubType == "html") {
		*result = bs
		return
	}

	// Search in parts for multipart messages
	for _, part := range bs.Parts {
		s.findTextPart(part, result)
	}
}

// decodeContent decodes email content based on encoding
func (s *EmailMonitoringService) decodeContent(content []byte, encoding string) ([]byte, error) {
	switch strings.ToLower(encoding) {
	case "base64":
		dst := make([]byte, base64.StdEncoding.DecodedLen(len(content)))
		n, err := base64.StdEncoding.Decode(dst, content)
		if err != nil {
			return nil, err
		}
		return dst[:n], nil
	case "quoted-printable":
		// For simplicity, return as-is. In production, implement proper QP decoding
		return content, nil
	default:
		return content, nil
	}
}

// encryptPassword encrypts password using AES-256-GCM
func (s *EmailMonitoringService) encryptPassword(password string) (string, error) {
	key := []byte(s.encryptionKey)

	// Ensure key is 32 bytes for AES-256
	if len(key) < 32 {
		// Pad with zeros
		key = append(key, make([]byte, 32-len(key))...)
	} else if len(key) > 32 {
		key = key[:32]
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(password), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decryptPassword decrypts password using AES-256-GCM
func (s *EmailMonitoringService) decryptPassword(encryptedPassword string) (string, error) {
	if encryptedPassword == "" {
		return "", fmt.Errorf("encrypted password is empty")
	}

	// Check if the encrypted password looks like valid base64
	if _, err := base64.StdEncoding.DecodeString(encryptedPassword); err != nil {
		return "", fmt.Errorf("invalid base64 encrypted password: %w", err)
	}

	key := []byte(s.encryptionKey)

	// Ensure key is 32 bytes for AES-256
	if len(key) < 32 {
		// Pad with zeros
		key = append(key, make([]byte, 32-len(key))...)
	} else if len(key) > 32 {
		key = key[:32]
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedPassword)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short: got %d bytes, need at least %d", len(ciphertext), nonceSize)
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// TestEmailConnection tests the email connection for a bot configuration
func (s *EmailMonitoringService) TestEmailConnection(config BotConfiguration) error {
	log.Printf("Testing email connection for %s", config.BotEmail)

	// Try to connect and login
	imapClient, err := s.connectToIMAP(config)
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	defer imapClient.Logout()

	// Try to select INBOX
	_, err = imapClient.Select("INBOX", true) // Read-only
	if err != nil {
		return fmt.Errorf("failed to access INBOX: %w", err)
	}

	log.Printf("Email connection test successful for %s", config.BotEmail)
	return nil
} // processEmail processes a single email and detects meetings
func (s *EmailMonitoringService) processEmail(config BotConfiguration, email ParsedEmail) {
	// Check if this email was already processed
	var pgBotID pgtype.UUID
	pgBotID.Bytes = config.ID
	pgBotID.Valid = true

	var messageID pgtype.Text
	messageID.String = email.MessageID
	messageID.Valid = true

	existingLog, err := s.db.CheckEmailAlreadyProcessed(context.Background(), db.CheckEmailAlreadyProcessedParams{
		BotConfigurationID: pgBotID,
		MessageID:          messageID,
	})

	if err == nil && existingLog.Valid {
		return
	}

	// Detect meeting
	detectedMeeting := s.detectMeeting(config, email)

	// Log email processing
	result := EmailProcessingResult{
		MessageProcessed: true,
		MeetingDetected:  detectedMeeting != nil,
		DetectedMeeting:  detectedMeeting,
	}

	if detectedMeeting != nil {
		// Create session for detected meeting
		sessionID, err := s.createSessionFromMeeting(config, *detectedMeeting)
		if err != nil {
			result.ProcessingErrors = append(result.ProcessingErrors, err.Error())
		} else {
			result.SessionCreated = true
			result.SessionID = &sessionID
		}
	}

	// Store processing log
	s.logEmailProcessing(config.ID, email, result)
}

// detectMeeting analyzes email content to detect meeting information
func (s *EmailMonitoringService) detectMeeting(config BotConfiguration, email ParsedEmail) *DetectedMeeting {
	log.Printf("🔍 Detecting meeting in email: Subject='%s', From='%s'", email.Subject, email.SenderEmail)

	// Check if subject contains meeting keywords
	hasKeywords := s.containsMeetingKeywords(config.SubjectKeywords, email.Subject)
	log.Printf("🔍 Meeting keywords check: %t (subject: '%s')", hasKeywords, email.Subject)

	if !hasKeywords {
		log.Printf("❌ No meeting keywords found in subject: '%s'", email.Subject)
		return nil
	}

	// First try the improved regex extraction (more reliable)
	meetingURL := s.extractMeetingURL(config.MeetingURLPatterns, email.Body)
	log.Printf("🔍 Regex meeting URL extraction: found='%s'", meetingURL)

	var aiMeetingInfo *AIMeetingInfo
	// Only use AI if regex fails to find a URL
	if meetingURL == "" {
		log.Printf("🤖 Regex failed, using AI to analyze email content for meeting details...")
		aiMeetingInfo = s.analyzeEmailWithAI(email)
		if aiMeetingInfo != nil {
			meetingURL = aiMeetingInfo.MeetingURL
			log.Printf("🤖 AI found meeting URL: '%s'", meetingURL)

			// Validate AI-extracted URL with regex as a sanity check
			if meetingURL != "" {
				validURLs := s.ExtractMeetingURLs(meetingURL)
				if len(validURLs) == 0 {
					log.Printf("⚠️ AI extracted URL doesn't match known patterns, searching email body directly")
					// Search the email body for any URLs matching our patterns
					foundURLs := s.ExtractMeetingURLs(email.Body)
					if len(foundURLs) > 0 {
						meetingURL = foundURLs[0]
						log.Printf("🔧 Found valid URL in email body: '%s'", meetingURL)
					}
				}
			}
		}
	}

	// For calendar invitations without URLs, we can still create a meeting session
	if meetingURL == "" && aiMeetingInfo != nil && aiMeetingInfo.IsMeeting && aiMeetingInfo.Confidence > 0.7 {
		log.Printf("📅 Calendar invitation detected without meeting URL - creating session anyway")
		meetingURL = "calendar://" + email.Subject // Use a special URL format for calendar invitations
	}

	if meetingURL == "" {
		log.Printf("❌ No meeting URL found in email body (tried regex and AI)")
		log.Printf("🔍 Email body preview: %s", email.Body[:min(200, len(email.Body))])
		return nil // No meeting URL found
	}

	log.Printf("✅ Meeting detected! Subject='%s', URL='%s'", email.Subject, meetingURL)

	// Detect meeting type and analysis goals
	meetingType, analysisGoals := s.detectMeetingType(config.OrganizationID, email.Subject, email.Body)

	// Parse meeting times from email content - use advanced parsing
	startTime, endTime := s.parseMeetingTimesAdvanced(email.Subject, email.Body)

	return &DetectedMeeting{
		Subject:       email.Subject,
		SenderEmail:   email.SenderEmail,
		SenderName:    email.SenderName,
		MeetingURL:    meetingURL,
		StartTime:     startTime,
		EndTime:       endTime,
		MeetingType:   meetingType,
		AnalysisGoals: analysisGoals,
		MessageID:     email.MessageID,
		ReceivedAt:    email.ReceivedAt,
	}
}

// AI Meeting Analysis Result
type AIMeetingInfo struct {
	MeetingURL  string     `json:"meeting_url"`
	StartTime   *time.Time `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
	IsMeeting   bool       `json:"is_meeting"`
	Confidence  float64    `json:"confidence"`
	Platform    string     `json:"platform"`
	Description string     `json:"description"`
}

// analyzeEmailWithAI uses Gemini AI to analyze email content for meeting information
func (s *EmailMonitoringService) analyzeEmailWithAI(email ParsedEmail) *AIMeetingInfo {
	if s.aiService == nil {
		log.Printf("⚠️ AI service not available for email analysis")
		return nil
	}

	// Log the email content being analyzed (reduced verbosity)
	log.Printf("🤖 Analyzing email with AI: Subject='%s', From='%s'", email.Subject, email.SenderEmail)

	// Create a comprehensive prompt for meeting detection
	prompt := fmt.Sprintf(`
Analyze this email and extract meeting information. Return JSON format only.

Email Details:
Subject: %s
From: %s <%s>
Body: %s

CRITICAL INSTRUCTIONS FOR URL EXTRACTION:
1. Look for URLs starting with "https://meet.google.com/" in the email body
2. Copy the EXACT URL character by character - do not modify or interpret
3. Include the complete URL with all query parameters (like ?authuser=0)
4. Google Meet IDs follow the pattern: xxx-xxxx-xxx (3 letters, dash, 4 letters, dash, 3 letters)
5. Double-check each character - pay special attention to similar looking letters:
   - 'q' vs 'y' vs 'g'
   - 'j' vs 'i' vs 'l'
   - 'n' vs 'm' vs 'u'
   - 'c' vs 'e' vs 'o'
   - 'z' vs 's'

Please analyze if this email contains meeting or calendar invitation information and extract:
1. meeting_url: The EXACT video conference link as it appears in the email body
2. start_time: Meeting start time (ISO 8601 format if found)
3. end_time: Meeting end time (ISO 8601 format if found)  
4. is_meeting: true if this appears to be a meeting/calendar invitation
5. confidence: confidence score 0.0-1.0
6. platform: detected meeting platform (zoom, teams, google_meet, webex, calendar, etc.)
7. description: brief description of what was found

Look for:
- Video conference URLs in any format
- Calendar invitation patterns
- Meeting scheduling language
- Time references
- Platform-specific patterns

Return ONLY valid JSON in this exact format (NO markdown, NO code blocks):
{
  "meeting_url": "extracted_url_or_empty_string",
  "start_time": "2024-01-01T10:00:00Z_or_null",
  "end_time": "2024-01-01T11:00:00Z_or_null",
  "is_meeting": true_or_false,
  "confidence": 0.0_to_1.0,
  "platform": "platform_name_or_empty",
  "description": "what_was_detected"
}`, email.Subject, email.SenderName, email.SenderEmail, email.Body)

	ctx := context.Background()
	response, err := s.aiService.AnalyzeText(ctx, prompt)
	if err != nil {
		log.Printf("❌ AI analysis failed: %v", err)
		return nil
	}

	log.Printf("🤖 AI Response: %s", response)

	// Clean up the response - remove markdown code blocks if present
	cleanResponse := response
	if strings.Contains(response, "```json") {
		// Extract JSON from markdown code blocks
		start := strings.Index(response, "```json")
		if start != -1 {
			start += 7 // Skip past "```json"
			end := strings.Index(response[start:], "```")
			if end != -1 {
				cleanResponse = strings.TrimSpace(response[start : start+end])
			}
		}
	} else if strings.Contains(response, "```") {
		// Extract content from generic code blocks
		start := strings.Index(response, "```")
		if start != -1 {
			start += 3 // Skip past "```"
			end := strings.Index(response[start:], "```")
			if end != -1 {
				cleanResponse = strings.TrimSpace(response[start : start+end])
			}
		}
	}

	log.Printf("🤖 Cleaned AI Response: %s", cleanResponse)

	// Parse JSON response
	var meetingInfo AIMeetingInfo
	if err := json.Unmarshal([]byte(cleanResponse), &meetingInfo); err != nil {
		log.Printf("❌ Failed to parse AI response as JSON: %v", err)
		// Try to extract just the URL using a fallback regex on the AI response
		urlRegex := regexp.MustCompile(`"meeting_url":\s*"([^"]*)"`)
		if matches := urlRegex.FindStringSubmatch(cleanResponse); len(matches) > 1 && matches[1] != "" {
			return &AIMeetingInfo{
				MeetingURL:  matches[1],
				IsMeeting:   true,
				Confidence:  0.8,
				Platform:    "ai_extracted",
				Description: "URL extracted from AI response",
			}
		}
		return nil
	}

	if meetingInfo.IsMeeting && meetingInfo.Confidence > 0.5 {
		// Validate and potentially correct the meeting URL
		correctedURL := s.validateAndCorrectMeetingURL(meetingInfo.MeetingURL, email.Body)
		if correctedURL != meetingInfo.MeetingURL {
			log.Printf("🔧 URL corrected: '%s' -> '%s'", meetingInfo.MeetingURL, correctedURL)
			meetingInfo.MeetingURL = correctedURL
		}

		log.Printf("✅ AI detected meeting: URL='%s', Platform='%s', Confidence=%.2f",
			meetingInfo.MeetingURL, meetingInfo.Platform, meetingInfo.Confidence)
		return &meetingInfo
	}

	log.Printf("🤖 AI analysis: not confident enough (confidence=%.2f) or not a meeting", meetingInfo.Confidence)
	return nil
}

// containsMeetingKeywords checks if subject contains meeting-related keywords
func (s *EmailMonitoringService) containsMeetingKeywords(keywords []string, subject string) bool {
	if len(keywords) == 0 {
		// Default keywords if none configured
		keywords = []string{"meeting", "call", "interview", "demo", "sync", "standup", "conference", "invitation", "invite", "calendar"}
	}

	subjectLower := strings.ToLower(subject)
	for _, keyword := range keywords {
		if strings.Contains(subjectLower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// Supported meeting platforms
var meetingURLPatterns = []string{
	`https://meet\.google\.com/[a-zA-Z0-9\-]+(?:\?[^\s]*)?`,
	`https://zoom\.us/j/[0-9]+(?:\?[^\s]*)?`,
	`https://teams\.microsoft\.com/l/meetup-join/[a-zA-Z0-9%]+`,
	`https://[\w-]+\.zoom\.us/j/\d{9,11}(?:\?[^\s]*)?`,
	`https://[\w-]+\.webex\.com/[^\s]+`,
	`https://[\w-]+\.gotomeeting\.com/[^\s]+`,
}

// ExtractMeetingURLs finds all meeting URLs in email content
func (s *EmailMonitoringService) ExtractMeetingURLs(emailBody string) []string {
	var urls []string
	for _, pattern := range meetingURLPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			log.Printf("❌ Invalid regex pattern: %s - %v", pattern, err)
			continue
		}
		found := re.FindAllString(emailBody, -1)
		urls = append(urls, found...)
	}
	return urls
}

// ExtractMeetingURLFromICS extracts meeting URLs from ICS calendar content
func (s *EmailMonitoringService) ExtractMeetingURLFromICS(icsContent string) string {
	log.Printf("🔍 Extracting meeting URL from ICS content (length: %d)", len(icsContent))

	// Look for LOCATION field which often contains the meeting URL
	locationRegex := regexp.MustCompile(`(?i)LOCATION:(.*)`)
	if matches := locationRegex.FindStringSubmatch(icsContent); len(matches) > 1 {
		location := strings.TrimSpace(matches[1])
		log.Printf("🔍 Found LOCATION field: %s", location)

		// Check if location contains a meeting URL
		urls := s.ExtractMeetingURLs(location)
		if len(urls) > 0 {
			log.Printf("✅ Found meeting URL in LOCATION: %s", urls[0])
			return urls[0]
		}
	}

	// Look for DESCRIPTION field
	descRegex := regexp.MustCompile(`(?i)DESCRIPTION:(.*)`)
	if matches := descRegex.FindStringSubmatch(icsContent); len(matches) > 1 {
		description := strings.TrimSpace(matches[1])
		log.Printf("🔍 Found DESCRIPTION field: %s", description[:min(200, len(description))])

		// Extract URLs from description
		urls := s.ExtractMeetingURLs(description)
		if len(urls) > 0 {
			log.Printf("✅ Found meeting URL in DESCRIPTION: %s", urls[0])
			return urls[0]
		}
	}

	// Look for URL field (non-standard but sometimes used)
	urlRegex := regexp.MustCompile(`(?i)URL:(.*)`)
	if matches := urlRegex.FindStringSubmatch(icsContent); len(matches) > 1 {
		url := strings.TrimSpace(matches[1])
		log.Printf("🔍 Found URL field: %s", url)

		urls := s.ExtractMeetingURLs(url)
		if len(urls) > 0 {
			log.Printf("✅ Found meeting URL in URL field: %s", urls[0])
			return urls[0]
		}
	}

	// Search the entire ICS content for any meeting URLs
	urls := s.ExtractMeetingURLs(icsContent)
	if len(urls) > 0 {
		log.Printf("✅ Found meeting URL in ICS content: %s", urls[0])
		return urls[0]
	}

	log.Printf("❌ No meeting URL found in ICS content")
	return ""
}

// extractMeetingURL finds the first meeting URL in email content (for backwards compatibility)
func (s *EmailMonitoringService) extractMeetingURL(patterns []string, body string) string {
	log.Printf("🔍 Extracting meeting URL from body (length: %d chars)", len(body))

	// First check if this looks like ICS content
	if strings.Contains(body, "BEGIN:VCALENDAR") || strings.Contains(body, "BEGIN:VEVENT") {
		log.Printf("🔍 Detected ICS calendar content, extracting from ICS...")
		icsURL := s.ExtractMeetingURLFromICS(body)
		if icsURL != "" {
			log.Printf("✅ Found meeting URL in ICS content: %s", icsURL)
			return icsURL
		}
	}

	// Use the new extraction method for regular content
	urls := s.ExtractMeetingURLs(body)
	if len(urls) > 0 {
		log.Printf("✅ Found meeting URL with regex patterns: %s", urls[0])
		return urls[0]
	}

	log.Printf("❌ No meeting URL found with regex patterns")
	return ""
}

// detectMeetingType determines meeting type and analysis goals
func (s *EmailMonitoringService) detectMeetingType(orgID uuid.UUID, subject, body string) (string, []string) {
	// Get meeting type patterns for organization
	patterns, err := s.getMeetingTypePatterns(orgID)
	if err != nil {
		// Use default patterns
		return s.getDefaultMeetingType(subject), s.getDefaultAnalysisGoals("general")
	}

	// Check patterns in priority order
	for _, pattern := range patterns {
		if s.matchesPattern(pattern, subject, body) {
			return pattern.MeetingType, pattern.AnalysisGoals
		}
	}

	// Fallback to default
	return s.getDefaultMeetingType(subject), s.getDefaultAnalysisGoals("general")
}

// matchesPattern checks if email matches the pattern criteria
func (s *EmailMonitoringService) matchesPattern(pattern MeetingTypePattern, subject, body string) bool {
	subjectLower := strings.ToLower(subject)
	bodyLower := strings.ToLower(body)

	// Check subject patterns
	for _, subjectPattern := range pattern.SubjectPatterns {
		re, err := regexp.Compile(strings.ToLower(subjectPattern))
		if err != nil {
			continue
		}
		if re.MatchString(subjectLower) {
			return true
		}
	}

	// Check keywords in body
	for _, keyword := range pattern.Keywords {
		if strings.Contains(bodyLower, strings.ToLower(keyword)) {
			return true
		}
	}

	return false
}

func (s *EmailMonitoringService) getDefaultMeetingType(subject string) string {
	subjectLower := strings.ToLower(subject)
	if strings.Contains(subjectLower, "interview") {
		return "interview"
	}
	if strings.Contains(subjectLower, "standup") || strings.Contains(subjectLower, "sync") {
		return "team_meeting"
	}
	if strings.Contains(subjectLower, "sales") || strings.Contains(subjectLower, "demo") {
		return "sales_call"
	}
	return "general_meeting"
}

func (s *EmailMonitoringService) getDefaultAnalysisGoals(meetingType string) []string {
	switch meetingType {
	case "interview":
		return []string{"communication_assessment", "technical_competency"}
	case "team_meeting":
		return []string{"collaboration_effectiveness", "participation_levels"}
	case "sales_call":
		return []string{"rapport_building", "objection_handling"}
	default:
		return []string{"general_insights", "action_items"}
	}
}

func (s *EmailMonitoringService) parseMeetingTimes(body string) (*time.Time, *time.Time) {
	// Parse meeting start/end times from email content
	// This would involve sophisticated parsing of various date/time formats
	// Common patterns include:
	// - "Monday, December 23, 2024 at 2:00 PM"
	// - "Dec 23 2:00 PM - 3:00 PM"
	// - ISO format dates
	// - Calendar invite ics parsing
	return nil, nil
}

// parseMeetingTimesAdvanced uses multiple strategies to extract meeting times
func (s *EmailMonitoringService) parseMeetingTimesAdvanced(subject, body string) (*time.Time, *time.Time) {
	// Strategy 1: Parse from subject line (common in calendar invitations)
	if startTime, endTime := s.parseTimeFromSubject(subject); startTime != nil {
		return startTime, endTime
	}

	// Strategy 2: Parse from email body using regex patterns
	if startTime, endTime := s.parseTimeFromBody(body); startTime != nil {
		return startTime, endTime
	}

	// Strategy 3: Use AI to extract time information
	if startTime, endTime := s.parseTimeWithAI(subject, body); startTime != nil {
		return startTime, endTime
	}

	return nil, nil
}

// parseTimeFromSubject extracts time from calendar invitation subjects
func (s *EmailMonitoringService) parseTimeFromSubject(subject string) (*time.Time, *time.Time) {
	// Match patterns like: "Meeting @ Sat 16 Aug 2025 2:10pm - 3:10pm (AEST)"
	timeRegex := regexp.MustCompile(`(\w+\s+\d{1,2}\s+\w+\s+\d{4})\s+(\d{1,2}):(\d{2})(am|pm)\s*-\s*(\d{1,2}):(\d{2})(am|pm)\s*\((\w+)\)`)
	matches := timeRegex.FindStringSubmatch(subject)

	if len(matches) >= 9 {
		dateStr := matches[1]   // "Sat 16 Aug 2025"
		startHour := matches[2] // "2"
		startMin := matches[3]  // "10"
		startAmPm := matches[4] // "pm"
		endHour := matches[5]   // "3"
		endMin := matches[6]    // "10"
		endAmPm := matches[7]   // "pm"
		timezone := matches[8]  // "AEST"

		// Parse the date and times
		startTime, err := s.parseDateTime(dateStr, startHour, startMin, startAmPm, timezone)
		if err != nil {
			log.Printf("Failed to parse start time: %v", err)
			return nil, nil
		}

		endTime, err := s.parseDateTime(dateStr, endHour, endMin, endAmPm, timezone)
		if err != nil {
			log.Printf("Failed to parse end time: %v", err)
			return startTime, nil
		}

		return startTime, endTime
	}

	return nil, nil
}

// parseTimeFromBody extracts time from email body content
func (s *EmailMonitoringService) parseTimeFromBody(body string) (*time.Time, *time.Time) {
	// Common patterns in email bodies:
	// "When: Monday, August 16, 2025 2:10 PM - 3:10 PM"
	// "Date: Aug 16, 2025\nTime: 2:10 PM - 3:10 PM"
	// "Start: 2025-08-16T14:10:00+10:00"

	// Pattern 1: ISO format timestamps
	isoRegex := regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}[+\-]\d{2}:\d{2})`)
	isoMatches := isoRegex.FindAllString(body, 2)
	if len(isoMatches) >= 1 {
		startTime, err := time.Parse(time.RFC3339, isoMatches[0])
		if err == nil {
			var endTime *time.Time
			if len(isoMatches) >= 2 {
				if et, err := time.Parse(time.RFC3339, isoMatches[1]); err == nil {
					endTime = &et
				}
			}
			return &startTime, endTime
		}
	}

	// Pattern 2: "When:" format
	whenRegex := regexp.MustCompile(`(?i)when:\s*([^,]+,\s*\w+\s+\d{1,2},\s*\d{4})\s+(\d{1,2}):(\d{2})\s*(AM|PM)\s*-\s*(\d{1,2}):(\d{2})\s*(AM|PM)`)
	whenMatches := whenRegex.FindStringSubmatch(body)
	if len(whenMatches) >= 8 {
		// Parse the structured date/time format
		// This would need more sophisticated date parsing
		// For now, return nil and let AI handle it
	}

	return nil, nil
}

// parseTimeWithAI uses AI to extract meeting times from email content
func (s *EmailMonitoringService) parseTimeWithAI(subject, body string) (*time.Time, *time.Time) {
	if s.aiService == nil {
		return nil, nil
	}

	prompt := fmt.Sprintf(`
Extract meeting start and end times from this email. Return only JSON format.

Subject: %s
Body: %s

Extract:
1. start_time: Meeting start time in ISO 8601 format (YYYY-MM-DDTHH:mm:ssZ)
2. end_time: Meeting end time in ISO 8601 format (YYYY-MM-DDTHH:mm:ssZ)
3. confidence: Confidence score 0.0-1.0 for the extracted times

Return ONLY valid JSON:
{
  "start_time": "2025-08-16T14:10:00+10:00",
  "end_time": "2025-08-16T15:10:00+10:00", 
  "confidence": 0.9
}

If no times found, return:
{
  "start_time": null,
  "end_time": null,
  "confidence": 0.0
}`, subject, body)

	ctx := context.Background()
	response, err := s.aiService.AnalyzeText(ctx, prompt)
	if err != nil {
		log.Printf("AI time extraction failed: %v", err)
		return nil, nil
	}

	// Parse AI response
	type AITimeInfo struct {
		StartTime  *string `json:"start_time"`
		EndTime    *string `json:"end_time"`
		Confidence float64 `json:"confidence"`
	}

	// Clean response
	cleanResponse := strings.TrimSpace(response)
	if strings.Contains(cleanResponse, "```json") {
		start := strings.Index(cleanResponse, "```json") + 7
		end := strings.Index(cleanResponse[start:], "```")
		if end != -1 {
			cleanResponse = strings.TrimSpace(cleanResponse[start : start+end])
		}
	}

	var timeInfo AITimeInfo
	if err := json.Unmarshal([]byte(cleanResponse), &timeInfo); err != nil {
		log.Printf("Failed to parse AI time response: %v", err)
		return nil, nil
	}

	if timeInfo.Confidence < 0.6 {
		log.Printf("AI time extraction confidence too low: %.2f", timeInfo.Confidence)
		return nil, nil
	}

	var startTime, endTime *time.Time

	if timeInfo.StartTime != nil && *timeInfo.StartTime != "" {
		if st, err := time.Parse(time.RFC3339, *timeInfo.StartTime); err == nil {
			startTime = &st
		}
	}

	if timeInfo.EndTime != nil && *timeInfo.EndTime != "" {
		if et, err := time.Parse(time.RFC3339, *timeInfo.EndTime); err == nil {
			endTime = &et
		}
	}

	if startTime != nil {
		log.Printf("AI extracted meeting times: start=%s, end=%v, confidence=%.2f",
			startTime.Format(time.RFC3339), endTime, timeInfo.Confidence)
	}

	return startTime, endTime
}

// parseDateTime helper function to parse date/time components
func (s *EmailMonitoringService) parseDateTime(dateStr, hour, minute, ampm, timezone string) (*time.Time, error) {
	// Convert 12-hour to 24-hour format
	hourInt, err := strconv.Atoi(hour)
	if err != nil {
		return nil, err
	}

	if strings.ToLower(ampm) == "pm" && hourInt != 12 {
		hourInt += 12
	} else if strings.ToLower(ampm) == "am" && hourInt == 12 {
		hourInt = 0
	}

	// Parse the date part: "Sat 16 Aug 2025"
	dateParts := strings.Fields(dateStr)
	if len(dateParts) < 4 {
		return nil, fmt.Errorf("invalid date format: %s", dateStr)
	}

	day := dateParts[1]
	month := dateParts[2]
	year := dateParts[3]

	// Convert month name to number
	monthMap := map[string]string{
		"Jan": "01", "Feb": "02", "Mar": "03", "Apr": "04",
		"May": "05", "Jun": "06", "Jul": "07", "Aug": "08",
		"Sep": "09", "Oct": "10", "Nov": "11", "Dec": "12",
	}

	monthNum, exists := monthMap[month]
	if !exists {
		return nil, fmt.Errorf("unknown month: %s", month)
	}

	// Format: 2025-08-16 14:10:00
	timeStr := fmt.Sprintf("%s-%s-%02s %02d:%s:00", year, monthNum, day, hourInt, minute)

	// Parse with timezone consideration
	var loc *time.Location
	switch timezone {
	case "AEST", "AEDT":
		loc, _ = time.LoadLocation("Australia/Sydney")
	case "EST":
		loc, _ = time.LoadLocation("America/New_York")
	case "PST", "PDT":
		loc, _ = time.LoadLocation("America/Los_Angeles")
	case "UTC":
		loc = time.UTC
	default:
		loc = time.Local
	}

	parsedTime, err := time.ParseInLocation("2006-01-02 15:04:05", timeStr, loc)
	if err != nil {
		return nil, err
	}

	return &parsedTime, nil
}

// Placeholder implementations for database operations

func (s *EmailMonitoringService) getActiveBotConfigurations() ([]BotConfiguration, error) {
	log.Println("🔍 Querying database for active bot configurations...")

	// Query database for active bot configurations
	dbConfigs, err := s.db.GetActiveBotConfigurations(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to query active bot configurations: %w", err)
	}

	log.Printf("📊 Database returned %d bot configurations", len(dbConfigs))

	// Convert DB models to service models
	var configs []BotConfiguration
	for _, dbConfig := range dbConfigs {
		config := BotConfiguration{
			ID:                        dbConfig.ID.Bytes,
			OrganizationID:            dbConfig.OrganizationID.Bytes,
			BotEmail:                  dbConfig.BotEmail,
			BotName:                   dbConfig.BotName,
			EmailProvider:             dbConfig.EmailProvider,
			EmailUsername:             dbConfig.EmailUsername,
			EmailPasswordEncrypted:    dbConfig.EmailPasswordEncrypted,
			IMAPHost:                  dbConfig.ImapHost.String,
			IMAPPort:                  dbConfig.ImapPort.Int32,
			IMAPUseSSL:                dbConfig.ImapUseSsl.Bool,
			AutoJoinMeetings:          dbConfig.AutoJoinMeetings.Bool,
			EmailCheckIntervalMinutes: int(dbConfig.EmailCheckIntervalMinutes.Int32),
			IsActive:                  dbConfig.IsActive.Bool,
			UseSharedEmail:            dbConfig.UseSharedEmail.Bool,
		}

		// Handle SharedEmailAccountID (nullable field)
		if dbConfig.SharedEmailAccountID.Valid {
			sharedID := uuid.UUID(dbConfig.SharedEmailAccountID.Bytes)
			config.SharedEmailAccountID = &sharedID
		}

		// Convert meeting URL patterns from database array
		if len(dbConfig.MeetingUrlPatterns) > 0 {
			config.MeetingURLPatterns = dbConfig.MeetingUrlPatterns
		} else {
			config.MeetingURLPatterns = []string{}
		}

		// Convert subject keywords from database array
		if len(dbConfig.SubjectKeywords) > 0 {
			config.SubjectKeywords = dbConfig.SubjectKeywords
		} else {
			config.SubjectKeywords = []string{}
		}

		// Convert last email check time
		if dbConfig.LastEmailCheckAt.Valid {
			config.LastEmailCheckAt = &dbConfig.LastEmailCheckAt.Time
		}

		configs = append(configs, config)
	}

	log.Printf("📋 Returning %d active bot configurations", len(configs))
	return configs, nil
}

func (s *EmailMonitoringService) updateLastCheckTime(botID uuid.UUID) error {
	log.Printf("📝 Updating last check time for bot: %s", botID)

	// Convert UUID to pgtype.UUID
	var pgBotID pgtype.UUID
	pgBotID.Bytes = botID
	pgBotID.Valid = true

	// Execute SQL directly due to sqlc struct generation issue
	// The SQL expects: id ($1), success_boolean ($2)
	_, err := s.dbConn.Exec(context.Background(),
		`UPDATE bot_configurations SET
			last_email_check_at = NOW(),
			last_successful_check_at = CASE WHEN $2 THEN NOW() ELSE last_successful_check_at END,
			updated_at = NOW()
		WHERE id = $1`,
		pgBotID, true) // Pass boolean true for successful check

	if err != nil {
		log.Printf("❌ Failed to update last check time for bot %s: %v", botID, err)
		return fmt.Errorf("failed to update last check time: %w", err)
	}

	log.Printf("✅ Updated last check time for bot: %s", botID)
	return nil
}

func (s *EmailMonitoringService) logError(botID uuid.UUID, message string, err error) {
	log.Printf("Bot %s error: %s - %v", botID, message, err)
	// INSERT INTO bot_health_checks (bot_configuration_id, check_type, status, error_message)
	// VALUES ($1, 'email_connection', 'fail', $2)
}

func (s *EmailMonitoringService) getMeetingTypePatterns(orgID uuid.UUID) ([]MeetingTypePattern, error) {
	// SELECT * FROM meeting_type_patterns
	// WHERE (organization_id = $1 OR organization_id IS NULL)
	// ORDER BY priority DESC, organization_id DESC
	return []MeetingTypePattern{}, nil
}

func (s *EmailMonitoringService) createSessionFromMeeting(config BotConfiguration, meeting DetectedMeeting) (uuid.UUID, error) {
	// Create a new interview session
	sessionID := uuid.New()

	// Convert UUIDs to pgtype.UUID
	var pgSessionID, pgOrgID, pgBotConfigID pgtype.UUID
	pgSessionID.Bytes = sessionID
	pgSessionID.Valid = true
	pgOrgID.Bytes = config.OrganizationID
	pgOrgID.Valid = true
	pgBotConfigID.Bytes = config.ID
	pgBotConfigID.Valid = true

	// Generate interview ID
	interviewID := fmt.Sprintf("email_%d", time.Now().Unix())

	// Set up session parameters
	var scheduledStart, scheduledEnd pgtype.Timestamptz
	if meeting.StartTime != nil {
		scheduledStart.Time = *meeting.StartTime
		scheduledStart.Valid = true
	}
	if meeting.EndTime != nil {
		scheduledEnd.Time = *meeting.EndTime
		scheduledEnd.Valid = true
	}

	// Create the session in database
	_, err := s.db.CreateInterviewSession(context.Background(), db.CreateInterviewSessionParams{
		ID:                    pgSessionID,
		OrganizationID:        pgOrgID,
		UserID:                pgtype.UUID{Valid: false}, // No specific user - detected from email
		InterviewID:           interviewID,
		Title:                 pgtype.Text{String: meeting.Subject, Valid: true},
		Description:           pgtype.Text{String: fmt.Sprintf("Auto-detected meeting from email: %s", meeting.SenderEmail), Valid: true},
		MeetingUrl:            meeting.MeetingURL,
		MeetingPlatform:       pgtype.Text{String: s.detectMeetingPlatform(meeting.Subject, meeting.MeetingURL), Valid: true},
		MeetingID:             pgtype.Text{String: "", Valid: false},
		RecallBotID:           pgtype.Text{Valid: false},
		RecallBotStatus:       pgtype.Text{String: "pending", Valid: true},
		RecallBotJoinTime:     pgtype.Timestamptz{Valid: false},
		RecallBotLeaveTime:    pgtype.Timestamptz{Valid: false},
		TranscriptionProvider: pgtype.Text{String: "assembly_ai_v3_streaming", Valid: true},
		LanguageCode:          pgtype.Text{String: "en-US", Valid: true},
		ScheduledStartTime:    scheduledStart,
		ScheduledEndTime:      scheduledEnd,
		ActualStartTime:       pgtype.Timestamptz{Valid: false},
		ActualEndTime:         pgtype.Timestamptz{Valid: false},
		Status:                pgtype.Text{String: "scheduled", Valid: true},
		SecurityToken:         pgtype.Text{String: uuid.New().String(), Valid: true},
		PublicAccess:          pgtype.Bool{Bool: false, Valid: true},
		BotConfigurationID:    pgBotConfigID, // Now properly set!
		Metadata: []byte(fmt.Sprintf(`{
			"source": "email_detection",
			"sender_email": "%s",
			"sender_name": "%s",
			"message_id": "%s",
			"meeting_type": "%s",
			"analysis_goals": %s,
			"bot_configuration_id": "%s"
		}`, meeting.SenderEmail, meeting.SenderName, meeting.MessageID, meeting.MeetingType,
			fmt.Sprintf(`["%s"]`, strings.Join(meeting.AnalysisGoals, `","`)), config.ID)),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create interview session: %w", err)
	}

	log.Printf("Created session %s for meeting: %s", sessionID, meeting.Subject)

	// Schedule bot invitation if meeting has a start time
	if meeting.StartTime != nil && s.jobService != nil {
		err = s.jobService.QueueBotInvitation(
			context.Background(),
			sessionID,
			config.OrganizationID,
			meeting.MeetingURL,
			meeting.Subject,
			*meeting.StartTime,
		)
		if err != nil {
			log.Printf("Failed to schedule bot invitation for session %s: %v", sessionID, err)
			// Don't fail the entire operation - session is still created
		} else {
			log.Printf("Scheduled bot invitation for session %s at %s", sessionID, meeting.StartTime.Format(time.RFC3339))
		}
	} else if s.jobService != nil {
		// If no start time, schedule immediate invitation (for ongoing meetings)
		err = s.jobService.QueueImmediateBotInvitation(
			context.Background(),
			sessionID,
			config.OrganizationID,
			meeting.MeetingURL,
			meeting.Subject,
		)
		if err != nil {
			log.Printf("Failed to queue immediate bot invitation for session %s: %v", sessionID, err)
		} else {
			log.Printf("Queued immediate bot invitation for session %s", sessionID)
		}
	}

	return sessionID, nil
}

// detectMeetingPlatform detects the meeting platform from email content
func (ems *EmailMonitoringService) detectMeetingPlatform(subject, body string) string {
	subjectLower := strings.ToLower(subject)
	bodyLower := strings.ToLower(body)

	if strings.Contains(subjectLower, "zoom") || strings.Contains(bodyLower, "zoom.us") {
		return "zoom"
	}
	if strings.Contains(subjectLower, "teams") || strings.Contains(bodyLower, "teams.microsoft.com") {
		return "teams"
	}
	if strings.Contains(subjectLower, "meet") || strings.Contains(bodyLower, "meet.google.com") {
		return "google_meet"
	}
	if strings.Contains(subjectLower, "webex") || strings.Contains(bodyLower, "webex.com") {
		return "webex"
	}
	if strings.Contains(subjectLower, "gotomeeting") || strings.Contains(bodyLower, "gotomeeting.com") {
		return "gotomeeting"
	}

	// Default to generic if no specific platform detected
	return "generic"
}

// validateAndCorrectMeetingURL validates and attempts to correct meeting URLs
func (s *EmailMonitoringService) validateAndCorrectMeetingURL(extractedURL, emailBody string) string {
	if extractedURL == "" {
		return extractedURL
	}

	log.Printf("🔍 Validating extracted URL: '%s'", extractedURL)

	// For Google Meet URLs, validate the meeting ID format
	if strings.Contains(extractedURL, "meet.google.com") {
		// Try multiple regex patterns to find the actual meeting URL in the email body
		patterns := []string{
			// Standard format with optional query parameters
			`https://meet\.google\.com/([a-z]{3}-[a-z]{4}-[a-z]{3})(?:\?[^\s]*)?`,
			// More flexible format allowing for character variations
			`https://meet\.google\.com/([a-z]{2,4}-[a-z]{3,5}-[a-z]{2,4})(?:\?[^\s]*)?`,
			// Very flexible format for OCR errors
			`https://meet\.google\.com/([a-z0-9]{2,4}-[a-z0-9]{3,5}-[a-z0-9]{2,4})(?:\?[^\s]*)?`,
			// Catch any meet.google.com URL
			`https://meet\.google\.com/[^\s\)]+`,
		}

		var bestMatch string
		var bestMatchConfidence float64 = 0.0

		for _, pattern := range patterns {
			regex, err := regexp.Compile(pattern)
			if err != nil {
				log.Printf("❌ Invalid regex pattern: %s", pattern)
				continue
			}

			matches := regex.FindAllString(emailBody, -1)
			for _, match := range matches {
				log.Printf("🔍 Found potential URL with pattern '%s': '%s'", pattern, match)

				// Calculate confidence based on URL completeness and format
				confidence := s.calculateURLConfidence(match)
				log.Printf("🔍 URL confidence: %.2f", confidence)

				if confidence > bestMatchConfidence {
					bestMatch = match
					bestMatchConfidence = confidence
					log.Printf("🏆 New best match: '%s' (confidence: %.2f)", bestMatch, bestMatchConfidence)
				}
			}
		}

		if bestMatch != "" && bestMatch != extractedURL {
			log.Printf("🔧 Correcting Google Meet URL: '%s' -> '%s'", extractedURL, bestMatch)
			return bestMatch
		} else if bestMatch != "" {
			log.Printf("✅ Original URL validated: '%s'", extractedURL)
		} else {
			log.Printf("⚠️ No alternative URL found in email body")
		}
	}

	// For Zoom URLs, validate the meeting ID format
	if strings.Contains(extractedURL, "zoom.us") {
		zoomRegex := regexp.MustCompile(`https://[^\s]*zoom\.us/j/\d{9,11}(?:\?[^\s]*)?`)
		if matches := zoomRegex.FindAllString(emailBody, -1); len(matches) > 0 {
			bestMatch := matches[0] // Take the first complete match
			if bestMatch != extractedURL {
				log.Printf("� Correcting Zoom URL: '%s' -> '%s'", extractedURL, bestMatch)
				return bestMatch
			}
		}
	}

	return extractedURL
}

// calculateURLConfidence calculates confidence score for a meeting URL (0.0 to 1.0)
func (s *EmailMonitoringService) calculateURLConfidence(url string) float64 {
	confidence := 0.0

	// Base confidence for being a valid URL
	if strings.HasPrefix(url, "https://") {
		confidence += 0.3
	}

	// Google Meet specific scoring
	if strings.Contains(url, "meet.google.com") {
		confidence += 0.4

		// Extract the meeting ID part
		parts := strings.Split(url, "/")
		if len(parts) >= 4 {
			meetingID := parts[3]
			// Remove query parameters
			if queryIndex := strings.Index(meetingID, "?"); queryIndex != -1 {
				meetingID = meetingID[:queryIndex]
			}

			// Check if it follows the standard xxx-xxxx-xxx pattern
			if matched, _ := regexp.MatchString(`^[a-z]{3}-[a-z]{4}-[a-z]{3}$`, meetingID); matched {
				confidence += 0.3 // Perfect format
			} else if matched, _ := regexp.MatchString(`^[a-z]{2,4}-[a-z]{3,5}-[a-z]{2,4}$`, meetingID); matched {
				confidence += 0.2 // Close format
			} else {
				confidence += 0.1 // Some format
			}
		}

		// Bonus for having query parameters (more complete URL)
		if strings.Contains(url, "?") {
			confidence += 0.1
		}
	}

	return confidence
} // calculateStringSimilarity calculates similarity between two strings (0.0 to 1.0)
func (s *EmailMonitoringService) calculateStringSimilarity(str1, str2 string) float64 {
	if str1 == str2 {
		return 1.0
	}

	if len(str1) == 0 || len(str2) == 0 {
		return 0.0
	}

	// Simple character-level similarity
	maxLen := len(str1)
	if len(str2) > maxLen {
		maxLen = len(str2)
	}

	matches := 0
	minLen := len(str1)
	if len(str2) < minLen {
		minLen = len(str2)
	}

	for i := 0; i < minLen; i++ {
		if str1[i] == str2[i] {
			matches++
		}
	}

	return float64(matches) / float64(maxLen)
}

func (s *EmailMonitoringService) logEmailProcessing(botID uuid.UUID, email ParsedEmail, result EmailProcessingResult) {
	// Prepare database parameters
	var pgBotID pgtype.UUID
	pgBotID.Bytes = botID
	pgBotID.Valid = true

	var messageID pgtype.Text
	messageID.String = email.MessageID
	messageID.Valid = true

	var subject pgtype.Text
	subject.String = email.Subject
	subject.Valid = true

	var senderEmail pgtype.Text
	senderEmail.String = email.SenderEmail
	senderEmail.Valid = true

	var senderName pgtype.Text
	senderName.String = email.SenderName
	senderName.Valid = true

	var receivedAt pgtype.Timestamp
	receivedAt.Time = email.ReceivedAt
	receivedAt.Valid = true

	var status string
	if len(result.ProcessingErrors) > 0 {
		status = "error"
	} else {
		status = "processed"
	}

	// Convert result to JSON
	resultJSON, _ := json.Marshal(result)

	var meetingURL pgtype.Text
	var meetingStartTime, meetingEndTime pgtype.Timestamp
	var meetingType pgtype.Text
	var sessionID pgtype.UUID

	if result.DetectedMeeting != nil {
		meetingURL.String = result.DetectedMeeting.MeetingURL
		meetingURL.Valid = true

		if result.DetectedMeeting.StartTime != nil {
			meetingStartTime.Time = *result.DetectedMeeting.StartTime
			meetingStartTime.Valid = true
		}

		if result.DetectedMeeting.EndTime != nil {
			meetingEndTime.Time = *result.DetectedMeeting.EndTime
			meetingEndTime.Valid = true
		}

		meetingType.String = result.DetectedMeeting.MeetingType
		meetingType.Valid = true
	}

	if result.SessionID != nil {
		sessionID.Bytes = *result.SessionID
		sessionID.Valid = true
	}

	var errorMessage pgtype.Text
	if len(result.ProcessingErrors) > 0 {
		errorMessage.String = strings.Join(result.ProcessingErrors, "; ")
		errorMessage.Valid = true
	}

	// Create the log entry
	_, err := s.db.CreateEmailMonitoringLog(context.Background(), db.CreateEmailMonitoringLogParams{
		BotConfigurationID: pgBotID,
		MessageID:          messageID,
		Subject:            subject,
		SenderEmail:        senderEmail,
		SenderName:         senderName,
		ReceivedAt:         receivedAt,
		Status:             status,
		ProcessingResult:   resultJSON,
		MeetingDetected:    pgtype.Bool{Bool: result.MeetingDetected, Valid: true},
		MeetingUrl:         meetingURL,
		MeetingStartTime:   meetingStartTime,
		MeetingEndTime:     meetingEndTime,
		MeetingType:        meetingType,
		SessionCreated:     pgtype.Bool{Bool: result.SessionCreated, Valid: true},
		SessionID:          sessionID,
		ErrorMessage:       errorMessage,
		RetryCount:         pgtype.Int4{Int32: 0, Valid: true},
	})

	if err != nil {
		log.Printf("❌ Failed to log email processing for %s: %v", email.MessageID, err)
	} else {
		log.Printf("📝 Logged email processing for %s", email.MessageID)
	}
}

// GetEmailStats returns statistics about email processing for a bot
func (s *EmailMonitoringService) GetEmailStats(botID uuid.UUID, days int) (map[string]interface{}, error) {
	// Query email_monitoring_logs for statistics
	stats := map[string]interface{}{
		"emails_processed":  0,
		"meetings_detected": 0,
		"sessions_created":  0,
		"last_check":        nil,
		"health_status":     "healthy",
	}
	return stats, nil
}
