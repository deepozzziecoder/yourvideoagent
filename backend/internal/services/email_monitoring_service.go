package services

import (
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
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/google/uuid"
)

// EmailMonitoringService handles automated email monitoring for bot configurations
type EmailMonitoringService struct {
	encryptionKey string
	// In a real implementation, this would have database connections
	// db       *sqlc.Queries
	// aiService *AIService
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
	IMAPPort                  int        `json:"imap_port"`
	IMAPUseSSL                bool       `json:"imap_use_ssl"`
	AutoJoinMeetings          bool       `json:"auto_join_meetings"`
	EmailCheckIntervalMinutes int        `json:"email_check_interval_minutes"`
	MeetingURLPatterns        []string   `json:"meeting_url_patterns"`
	SubjectKeywords           []string   `json:"subject_keywords"`
	IsActive                  bool       `json:"is_active"`
	LastEmailCheckAt          *time.Time `json:"last_email_check_at"`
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

func NewEmailMonitoringService(encryptionKey string) *EmailMonitoringService {
	return &EmailMonitoringService{
		encryptionKey: encryptionKey,
	}
}

// StartMonitoring begins monitoring all active bot configurations
func (s *EmailMonitoringService) StartMonitoring() {
	log.Println("Starting email monitoring service...")

	ticker := time.NewTicker(1 * time.Minute) // Check every minute
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.checkAllBotEmails()
		}
	}
}

// checkAllBotEmails checks emails for all active bot configurations
func (s *EmailMonitoringService) checkAllBotEmails() {
	configs, err := s.getActiveBotConfigurations()
	if err != nil {
		log.Printf("Error fetching bot configurations: %v", err)
		return
	}

	for _, config := range configs {
		// Check if it's time to check this bot's email
		if s.shouldCheckEmail(config) {
			go s.checkBotEmail(config) // Run in goroutine for parallel processing
		}
	}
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

	log.Printf("Found %d new emails for %s", len(emails), config.BotEmail)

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

	// Search for recent unread emails
	criteria := imap.NewSearchCriteria()
	criteria.Since = time.Now().Add(-1 * time.Hour) // Last hour
	criteria.WithoutFlags = []string{imap.SeenFlag}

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
			imap.FetchBody,
			imap.FetchBodyStructure,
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
	address := fmt.Sprintf("%s:%d", config.IMAPHost, config.IMAPPort)

	var c *client.Client
	var err error

	if config.IMAPUseSSL {
		// Connect with TLS
		tlsConfig := &tls.Config{ServerName: config.IMAPHost}
		c, err = client.DialTLS(address, tlsConfig)
	} else {
		// Connect without TLS
		c, err = client.Dial(address)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to IMAP server: %w", err)
	}

	// Decrypt password
	password, err := s.decryptPassword(config.EmailPasswordEncrypted)
	if err != nil {
		c.Logout()
		return nil, fmt.Errorf("failed to decrypt password: %w", err)
	}

	// Login
	if err := c.Login(config.EmailUsername, password); err != nil {
		c.Logout()
		return nil, fmt.Errorf("IMAP login failed: %w", err)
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
	if msg.BodyStructure == nil {
		return "", fmt.Errorf("no body structure available")
	}

	// Look for text/plain or text/html parts
	var bodyPart *imap.BodyStructure
	s.findTextPart(msg.BodyStructure, &bodyPart)

	if bodyPart == nil {
		return "", fmt.Errorf("no text content found")
	}

	// Get the body section for this part
	section := &imap.BodySectionName{}
	if bodyPart != msg.BodyStructure {
		// This is a multipart message, we need to specify the section
		section.Specifier = imap.TextSpecifier
	}

	body := msg.GetBody(section)
	if body == nil {
		return "", fmt.Errorf("no body content available")
	}

	// Read the content
	content, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("failed to read body content: %w", err)
	}

	// Decode if needed
	if bodyPart.Encoding != "" {
		content, err = s.decodeContent(content, bodyPart.Encoding)
		if err != nil {
			log.Printf("Failed to decode content: %v", err)
			// Continue with undecoded content
		}
	}

	return string(content), nil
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
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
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
	// Check if subject contains meeting keywords
	if !s.containsMeetingKeywords(config.SubjectKeywords, email.Subject) {
		return nil
	}

	// Extract meeting URL
	meetingURL := s.extractMeetingURL(config.MeetingURLPatterns, email.Body)
	if meetingURL == "" {
		return nil // No meeting URL found
	}

	// Detect meeting type and analysis goals
	meetingType, analysisGoals := s.detectMeetingType(config.OrganizationID, email.Subject, email.Body)

	// Parse meeting times from email content
	startTime, endTime := s.parseMeetingTimes(email.Body)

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

// containsMeetingKeywords checks if subject contains meeting-related keywords
func (s *EmailMonitoringService) containsMeetingKeywords(keywords []string, subject string) bool {
	if len(keywords) == 0 {
		// Default keywords if none configured
		keywords = []string{"meeting", "call", "interview", "demo", "sync", "standup", "conference"}
	}

	subjectLower := strings.ToLower(subject)
	for _, keyword := range keywords {
		if strings.Contains(subjectLower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// extractMeetingURL finds meeting URLs in email content
func (s *EmailMonitoringService) extractMeetingURL(patterns []string, body string) string {
	if len(patterns) == 0 {
		// Default patterns for common meeting platforms
		patterns = []string{
			`https://.*\.zoom\.us/j/[0-9]+`,
			`https://meet\.google\.com/[a-z-]+`,
			`https://.*\.webex\.com/.*`,
			`https://teams\.microsoft\.com/.*`,
			`https://.*\.gotomeeting\.com/.*`,
		}
	}

	for _, pattern := range patterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue // Skip invalid regex
		}

		if match := re.FindString(body); match != "" {
			return match
		}
	}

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

// Placeholder implementations for database operations

func (s *EmailMonitoringService) getActiveBotConfigurations() ([]BotConfiguration, error) {
	// Query database for active bot configurations
	// SELECT * FROM bot_configurations WHERE is_active = true
	return []BotConfiguration{}, nil
}

func (s *EmailMonitoringService) updateLastCheckTime(botID uuid.UUID) error {
	// UPDATE bot_configurations SET last_email_check_at = NOW() WHERE id = $1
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
	// Create a new session based on detected meeting
	sessionID := uuid.New()

	// This would involve:
	// 1. INSERT INTO interview_sessions (id, organization_id, meeting_url, scheduled_time, meeting_type)
	// 2. Schedule bot to join meeting using websocket service
	// 3. Set up AI analysis parameters based on meeting type and goals

	log.Printf("Created session %s for meeting: %s", sessionID, meeting.Subject)
	return sessionID, nil
}

func (s *EmailMonitoringService) logEmailProcessing(botID uuid.UUID, email ParsedEmail, result EmailProcessingResult) {
	// INSERT INTO email_monitoring_logs
	// (bot_configuration_id, message_id, subject, sender_email, status, processing_result, meeting_detected)
	// VALUES ($1, $2, $3, $4, $5, $6, $7)

	resultJSON, _ := json.Marshal(result)
	log.Printf("Processed email %s for bot %s: %s", email.MessageID, botID, string(resultJSON))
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
