-- Bot configuration for white-label email management
-- Allows organizations to configure their own bot email addresses

-- Bot configurations for organizations
CREATE TABLE bot_configurations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    
    -- Bot identity
    bot_email VARCHAR(255) NOT NULL UNIQUE,
    bot_name VARCHAR(255) NOT NULL,
    bot_display_name VARCHAR(255), -- "AI Assistant", "Meeting Bot", etc.
    bot_avatar_url TEXT,
    bot_signature TEXT, -- Email signature for the bot
    
    -- Email provider settings
    email_provider VARCHAR(50) NOT NULL, -- 'gmail', 'outlook', 'imap', 'exchange'
    email_username VARCHAR(255) NOT NULL,
    email_password_encrypted TEXT NOT NULL, -- AES-256 encrypted
    
    -- IMAP/POP3 settings
    imap_host VARCHAR(255),
    imap_port INTEGER DEFAULT 993,
    imap_use_ssl BOOLEAN DEFAULT true,
    imap_use_starttls BOOLEAN DEFAULT false,
    
    -- SMTP settings for sending emails
    smtp_host VARCHAR(255),
    smtp_port INTEGER DEFAULT 587,
    smtp_use_ssl BOOLEAN DEFAULT false,
    smtp_use_starttls BOOLEAN DEFAULT true,
    
    -- Calendar integration
    calendar_provider VARCHAR(50), -- 'google', 'outlook', 'exchange'
    calendar_credentials_encrypted TEXT, -- OAuth tokens, etc.
    calendar_calendar_id VARCHAR(255), -- Primary calendar ID
    
    -- Monitoring settings
    email_check_interval_minutes INTEGER DEFAULT 5,
    last_email_check_at TIMESTAMP,
    last_successful_check_at TIMESTAMP,
    
    -- Bot behavior settings
    auto_join_meetings BOOLEAN DEFAULT true,
    auto_leave_after_minutes INTEGER DEFAULT 5, -- Leave if no one joins
    join_early_minutes INTEGER DEFAULT 2, -- Join 2 minutes early
    
    -- Meeting detection settings
    meeting_url_patterns TEXT[] DEFAULT '{}', -- Custom URL patterns to detect
    subject_keywords TEXT[] DEFAULT '{}', -- Keywords that indicate meetings
    
    -- Status and health
    is_active BOOLEAN DEFAULT true,
    status VARCHAR(50) DEFAULT 'active', -- 'active', 'error', 'disabled', 'testing'
    last_error TEXT,
    last_error_at TIMESTAMP,
    connection_test_passed BOOLEAN DEFAULT false,
    
    -- Audit
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    
    CONSTRAINT one_bot_per_org UNIQUE (organization_id)
);

-- Indexes
CREATE INDEX idx_bot_configs_organization ON bot_configurations(organization_id);
CREATE INDEX idx_bot_configs_email ON bot_configurations(bot_email);
CREATE INDEX idx_bot_configs_active ON bot_configurations(is_active) WHERE is_active = true;

-- Email monitoring log
CREATE TABLE email_monitoring_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bot_configuration_id UUID NOT NULL REFERENCES bot_configurations(id) ON DELETE CASCADE,
    
    -- Email details
    message_id VARCHAR(255),
    subject TEXT,
    sender_email VARCHAR(255),
    sender_name VARCHAR(255),
    received_at TIMESTAMP,
    
    -- Processing status
    status VARCHAR(50) NOT NULL, -- 'processed', 'ignored', 'error', 'pending'
    processing_result JSONB, -- Store parsed meeting details
    
    -- Meeting detection
    meeting_detected BOOLEAN DEFAULT false,
    meeting_url TEXT,
    meeting_start_time TIMESTAMP,
    meeting_end_time TIMESTAMP,
    meeting_type VARCHAR(100), -- 'interview', 'standup', 'demo', etc.
    
    -- Session creation
    session_created BOOLEAN DEFAULT false,
    session_id UUID REFERENCES interview_sessions(id),
    
    -- Error handling
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes for email monitoring
CREATE INDEX idx_email_logs_bot_config ON email_monitoring_logs(bot_configuration_id);
CREATE INDEX idx_email_logs_message_id ON email_monitoring_logs(message_id);
CREATE INDEX idx_email_logs_status ON email_monitoring_logs(status);
CREATE INDEX idx_email_logs_meeting_time ON email_monitoring_logs(meeting_start_time);
CREATE INDEX idx_email_logs_created_at ON email_monitoring_logs(created_at);

-- Bot health checks
CREATE TABLE bot_health_checks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bot_configuration_id UUID NOT NULL REFERENCES bot_configurations(id) ON DELETE CASCADE,
    
    check_type VARCHAR(50) NOT NULL, -- 'email_connection', 'calendar_sync', 'meeting_join'
    status VARCHAR(20) NOT NULL, -- 'pass', 'fail', 'warning'
    response_time_ms INTEGER,
    error_message TEXT,
    details JSONB,
    
    created_at TIMESTAMP DEFAULT NOW()
);

-- Index for health checks
CREATE INDEX idx_bot_health_bot_config ON bot_health_checks(bot_configuration_id, created_at);

-- Auto-detected meeting types for context analysis
CREATE TABLE meeting_type_patterns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    
    pattern_name VARCHAR(100) NOT NULL,
    subject_patterns TEXT[] NOT NULL, -- Regex patterns for subject lines
    sender_patterns TEXT[] DEFAULT '{}', -- Email domain patterns
    keywords TEXT[] DEFAULT '{}', -- Keywords in body
    
    -- AI analysis configuration
    meeting_type VARCHAR(100) NOT NULL, -- maps to AI analysis types
    analysis_goals TEXT[] DEFAULT '{}',
    custom_prompts JSONB,
    
    is_active BOOLEAN DEFAULT true,
    priority INTEGER DEFAULT 0, -- Higher priority patterns checked first
    
    created_at TIMESTAMP DEFAULT NOW(),
    
    CONSTRAINT meeting_patterns_org_name_unique UNIQUE (organization_id, pattern_name)
);

-- Default meeting patterns for new organizations
INSERT INTO meeting_type_patterns (organization_id, pattern_name, subject_patterns, meeting_type, analysis_goals) VALUES
(NULL, 'Interview', 
 ARRAY['.*interview.*', '.*candidate.*', '.*hiring.*', '.*screening.*'], 
 'interview', 
 ARRAY['communication_assessment', 'technical_competency', 'cultural_fit']),
 
(NULL, 'Team Standup', 
 ARRAY['.*standup.*', '.*daily.*', '.*scrum.*', '.*team sync.*'], 
 'team_meeting', 
 ARRAY['collaboration_effectiveness', 'participation_levels', 'action_item_clarity']),
 
(NULL, 'Sales Call', 
 ARRAY['.*sales.*', '.*demo.*', '.*proposal.*', '.*client call.*'], 
 'sales_call', 
 ARRAY['rapport_building', 'objection_handling', 'closing_techniques']),
 
(NULL, 'Support Call', 
 ARRAY['.*support.*', '.*help.*', '.*issue.*', '.*troubleshoot.*'], 
 'customer_support', 
 ARRAY['problem_resolution', 'customer_satisfaction', 'empathy_demonstration']),
 
(NULL, 'Training Session', 
 ARRAY['.*training.*', '.*onboarding.*', '.*education.*', '.*workshop.*'], 
 'training', 
 ARRAY['knowledge_transfer', 'engagement_levels', 'learning_outcomes']);

-- Update trigger for bot configurations
CREATE OR REPLACE FUNCTION update_bot_config_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trigger_bot_configs_updated_at
    BEFORE UPDATE ON bot_configurations
    FOR EACH ROW
    EXECUTE FUNCTION update_bot_config_updated_at();

-- Add bot configuration capability to organization features
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS bot_email_enabled BOOLEAN DEFAULT false;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS max_bot_configurations INTEGER DEFAULT 1;

-- Enable bot email for professional and enterprise plans
UPDATE subscription_plans 
SET features = features || '["Bot email configuration"]'
WHERE slug IN ('professional', 'enterprise');

-- Comments for documentation
COMMENT ON TABLE bot_configurations IS 'Stores white-label bot email configurations for organizations';
COMMENT ON COLUMN bot_configurations.email_password_encrypted IS 'Encrypted using AES-256, store encryption key in environment variables';
COMMENT ON COLUMN bot_configurations.meeting_url_patterns IS 'Regex patterns to detect meeting URLs in email content';
COMMENT ON TABLE email_monitoring_logs IS 'Logs all emails processed by the email monitoring service';
COMMENT ON TABLE meeting_type_patterns IS 'Configurable patterns to detect meeting types and assign analysis goals';
