package models

import (
	"time"

	"github.com/google/uuid"
)

// Organization represents a client organization with white-label support
type Organization struct {
	ID   uuid.UUID `json:"id" db:"id"`
	Name string    `json:"name" db:"name"`
	Slug string    `json:"slug" db:"slug"`

	// White-label configuration
	Domain         *string `json:"domain,omitempty" db:"domain"`
	Subdomain      *string `json:"subdomain,omitempty" db:"subdomain"`
	BrandName      *string `json:"brand_name,omitempty" db:"brand_name"`
	LogoURL        *string `json:"logo_url,omitempty" db:"logo_url"`
	PrimaryColor   string  `json:"primary_color" db:"primary_color"`
	SecondaryColor string  `json:"secondary_color" db:"secondary_color"`
	CustomCSS      *string `json:"custom_css,omitempty" db:"custom_css"`

	// Subscription and limits
	PlanType                string `json:"plan_type" db:"plan_type"`
	MaxMonthlyInterviews    int    `json:"max_monthly_interviews" db:"max_monthly_interviews"`
	InterviewsUsedThisMonth int    `json:"interviews_used_this_month" db:"interviews_used_this_month"`

	// Status
	IsActive    bool       `json:"is_active" db:"is_active"`
	TrialEndsAt *time.Time `json:"trial_ends_at,omitempty" db:"trial_ends_at"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// User represents an organization member
type User struct {
	ID             uuid.UUID `json:"id" db:"id"`
	OrganizationID uuid.UUID `json:"organization_id" db:"organization_id"`

	Email        string  `json:"email" db:"email"`
	PasswordHash *string `json:"-" db:"password_hash"`
	Name         string  `json:"name" db:"name"`
	Role         string  `json:"role" db:"role"`

	// Authentication
	EmailVerified          bool       `json:"email_verified" db:"email_verified"`
	EmailVerificationToken *string    `json:"-" db:"email_verification_token"`
	PasswordResetToken     *string    `json:"-" db:"password_reset_token"`
	PasswordResetExpires   *time.Time `json:"-" db:"password_reset_expires"`

	// Preferences
	Preferences map[string]interface{} `json:"preferences" db:"preferences"`

	// Status
	IsActive    bool       `json:"is_active" db:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Related data (populated by joins)
	Organization *Organization `json:"organization,omitempty"`
}

// InterviewSession represents an interview session
type InterviewSession struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	OrganizationID uuid.UUID  `json:"organization_id" db:"organization_id"`
	UserID         *uuid.UUID `json:"user_id,omitempty" db:"user_id"`

	// Session identification
	InterviewID string  `json:"interview_id" db:"interview_id"`
	Title       *string `json:"title,omitempty" db:"title"`
	Description *string `json:"description,omitempty" db:"description"`

	// Meeting details
	MeetingURL      string  `json:"meeting_url" db:"meeting_url"`
	MeetingPlatform *string `json:"meeting_platform,omitempty" db:"meeting_platform"`
	MeetingID       *string `json:"meeting_id,omitempty" db:"meeting_id"`

	// Recall.ai bot information
	RecallBotID        *string    `json:"recall_bot_id,omitempty" db:"recall_bot_id"`
	RecallBotStatus    string     `json:"recall_bot_status" db:"recall_bot_status"`
	RecallBotJoinTime  *time.Time `json:"recall_bot_join_time,omitempty" db:"recall_bot_join_time"`
	RecallBotLeaveTime *time.Time `json:"recall_bot_leave_time,omitempty" db:"recall_bot_leave_time"`

	// Transcription configuration
	TranscriptionProvider string `json:"transcription_provider" db:"transcription_provider"`
	LanguageCode          string `json:"language_code" db:"language_code"`

	// Scheduling
	ScheduledStartTime *time.Time `json:"scheduled_start_time,omitempty" db:"scheduled_start_time"`
	ScheduledEndTime   *time.Time `json:"scheduled_end_time,omitempty" db:"scheduled_end_time"`
	ActualStartTime    *time.Time `json:"actual_start_time,omitempty" db:"actual_start_time"`
	ActualEndTime      *time.Time `json:"actual_end_time,omitempty" db:"actual_end_time"`

	// Status tracking
	Status string `json:"status" db:"status"`

	// Security and access
	SecurityToken *string `json:"-" db:"security_token"`
	PublicAccess  bool    `json:"public_access" db:"public_access"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata" db:"metadata"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Related data (populated by joins)
	Organization *Organization `json:"organization,omitempty"`
	User         *User         `json:"user,omitempty"`
}

// InterviewTranscript represents a transcript segment
type InterviewTranscript struct {
	ID                 uuid.UUID `json:"id" db:"id"`
	InterviewSessionID uuid.UUID `json:"interview_session_id" db:"interview_session_id"`

	// Speaker information
	SpeakerID    *string `json:"speaker_id,omitempty" db:"speaker_id"`
	SpeakerName  *string `json:"speaker_name,omitempty" db:"speaker_name"`
	SpeakerEmail *string `json:"speaker_email,omitempty" db:"speaker_email"`
	IsHost       bool    `json:"is_host" db:"is_host"`

	// Transcript content
	Content         string  `json:"content" db:"content"`
	OriginalContent *string `json:"original_content,omitempty" db:"original_content"`

	// Timing information
	StartTimeMs    *int64 `json:"start_time_ms,omitempty" db:"start_time_ms"`
	EndTimeMs      *int64 `json:"end_time_ms,omitempty" db:"end_time_ms"`
	SequenceNumber int    `json:"sequence_number" db:"sequence_number"`

	// Quality metrics
	ConfidenceScore *float64 `json:"confidence_score,omitempty" db:"confidence_score"`
	WordCount       *int     `json:"word_count,omitempty" db:"word_count"`

	// Processing information
	IsFinal   bool   `json:"is_final" db:"is_final"`
	IsPartial bool   `json:"is_partial" db:"is_partial"`
	Source    string `json:"source" db:"source"`

	// Language and detection
	LanguageCode       *string  `json:"language_code,omitempty" db:"language_code"`
	LanguageConfidence *float64 `json:"language_confidence,omitempty" db:"language_confidence"`

	// Webhook and processing metadata
	WebhookID   *string   `json:"webhook_id,omitempty" db:"webhook_id"`
	ProcessedAt time.Time `json:"processed_at" db:"processed_at"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`

	// Related data (populated by joins)
	InterviewSession *InterviewSession `json:"interview_session,omitempty"`
}

// InterviewInsight represents AI-generated insights
type InterviewInsight struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	InterviewSessionID uuid.UUID  `json:"interview_session_id" db:"interview_session_id"`
	TranscriptID       *uuid.UUID `json:"transcript_id,omitempty" db:"transcript_id"`

	// Insight classification
	InsightType string  `json:"insight_type" db:"insight_type"`
	Category    *string `json:"category,omitempty" db:"category"`
	Priority    int     `json:"priority" db:"priority"`

	// Content
	Title   *string `json:"title,omitempty" db:"title"`
	Content string  `json:"content" db:"content"`
	Summary *string `json:"summary,omitempty" db:"summary"`

	// Scoring and confidence
	ConfidenceScore *float64 `json:"confidence_score,omitempty" db:"confidence_score"`
	RelevanceScore  *float64 `json:"relevance_score,omitempty" db:"relevance_score"`

	// AI processing information
	AIModel          string `json:"ai_model" db:"ai_model"`
	ProcessingTimeMs *int   `json:"processing_time_ms,omitempty" db:"processing_time_ms"`

	// Context and metadata
	Context map[string]interface{} `json:"context" db:"context"`
	Tags    []string               `json:"tags" db:"tags"`

	// Status
	IsReviewed bool       `json:"is_reviewed" db:"is_reviewed"`
	ReviewedBy *uuid.UUID `json:"reviewed_by,omitempty" db:"reviewed_by"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty" db:"reviewed_at"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`

	// Related data (populated by joins)
	InterviewSession *InterviewSession    `json:"interview_session,omitempty"`
	Transcript       *InterviewTranscript `json:"transcript,omitempty"`
	ReviewedByUser   *User                `json:"reviewed_by_user,omitempty"`
}

// InterviewReport represents a generated interview report
type InterviewReport struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	InterviewSessionID uuid.UUID  `json:"interview_session_id" db:"interview_session_id"`
	GeneratedBy        *uuid.UUID `json:"generated_by,omitempty" db:"generated_by"`

	// Report metadata
	ReportType string  `json:"report_type" db:"report_type"`
	Title      *string `json:"title,omitempty" db:"title"`

	// Report content (structured as JSONB for flexibility)
	Content map[string]interface{} `json:"content" db:"content"`

	// Summary and scoring
	ExecutiveSummary *string  `json:"executive_summary,omitempty" db:"executive_summary"`
	OverallScore     *float64 `json:"overall_score,omitempty" db:"overall_score"`

	// Structured assessments
	Strengths       []map[string]interface{} `json:"strengths" db:"strengths"`
	Weaknesses      []map[string]interface{} `json:"weaknesses" db:"weaknesses"`
	Recommendations []map[string]interface{} `json:"recommendations" db:"recommendations"`

	// File exports
	PDFURL         *string    `json:"pdf_url,omitempty" db:"pdf_url"`
	PDFGeneratedAt *time.Time `json:"pdf_generated_at,omitempty" db:"pdf_generated_at"`

	// AI generation details
	AIModel          *string `json:"ai_model,omitempty" db:"ai_model"`
	GenerationTimeMs *int    `json:"generation_time_ms,omitempty" db:"generation_time_ms"`

	// Version control
	Version   int  `json:"version" db:"version"`
	IsCurrent bool `json:"is_current" db:"is_current"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Related data (populated by joins)
	InterviewSession *InterviewSession `json:"interview_session,omitempty"`
	GeneratedByUser  *User             `json:"generated_by_user,omitempty"`
}

// Status constants
const (
	// Interview Session Status
	SessionStatusPending   = "pending"
	SessionStatusActive    = "active"
	SessionStatusCompleted = "completed"
	SessionStatusFailed    = "failed"
	SessionStatusCancelled = "cancelled"

	// Recall Bot Status
	BotStatusPending   = "pending"
	BotStatusJoining   = "joining"
	BotStatusConnected = "connected"
	BotStatusRecording = "recording"
	BotStatusLeft      = "left"
	BotStatusFailed    = "failed"

	// User Roles
	RoleAdmin  = "admin"
	RoleMember = "member"
	RoleViewer = "viewer"

	// Plan Types
	PlanBasic      = "basic"
	PlanPro        = "pro"
	PlanEnterprise = "enterprise"

	// Insight Types
	InsightTypeQuestionSuggestion = "question_suggestion"
	InsightTypeResponseAnalysis   = "response_analysis"
	InsightTypeBehavioralNote     = "behavioral_note"
	InsightTypeFlowRecommendation = "flow_recommendation"

	// Report Types
	ReportTypeComprehensive = "comprehensive"
	ReportTypeQuick         = "quick"
	ReportTypeCustom        = "custom"
)
