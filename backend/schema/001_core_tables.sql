-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Organizations/Clients table (White-label support)
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    
    -- White-label configuration
    domain VARCHAR(255) UNIQUE,
    subdomain VARCHAR(100) UNIQUE,
    brand_name VARCHAR(255),
    logo_url TEXT,
    primary_color VARCHAR(7) DEFAULT '#3B82F6',
    secondary_color VARCHAR(7) DEFAULT '#1E40AF',
    custom_css TEXT,
    
    -- Subscription and limits
    plan_type VARCHAR(50) DEFAULT 'basic',
    max_monthly_interviews INTEGER DEFAULT 50,
    interviews_used_this_month INTEGER DEFAULT 0,
    
    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    trial_ends_at TIMESTAMPTZ,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Users table (Organization members)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'member', -- admin, member, viewer
    
    -- Authentication
    email_verified BOOLEAN DEFAULT FALSE,
    email_verification_token VARCHAR(255),
    password_reset_token VARCHAR(255),
    password_reset_expires TIMESTAMPTZ,
    
    -- Preferences
    preferences JSONB DEFAULT '{}',
    
    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Interview Sessions table
CREATE TABLE interview_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Session identification
    interview_id VARCHAR(255) UNIQUE NOT NULL,
    title VARCHAR(500),
    description TEXT,
    
    -- Meeting details
    meeting_url TEXT NOT NULL,
    meeting_platform VARCHAR(100),
    meeting_id VARCHAR(255),
    
    -- Recall.ai bot information
    recall_bot_id VARCHAR(255),
    recall_bot_status VARCHAR(50) DEFAULT 'pending',
    recall_bot_join_time TIMESTAMPTZ,
    recall_bot_leave_time TIMESTAMPTZ,
    
    -- Transcription configuration
    transcription_provider VARCHAR(100) DEFAULT 'assembly_ai_v3_streaming',
    language_code VARCHAR(10) DEFAULT 'en-US',
    
    -- Scheduling
    scheduled_start_time TIMESTAMPTZ,
    scheduled_end_time TIMESTAMPTZ,
    actual_start_time TIMESTAMPTZ,
    actual_end_time TIMESTAMPTZ,
    
    -- Status tracking
    status VARCHAR(50) DEFAULT 'pending', -- pending, active, completed, failed, cancelled
    
    -- Security and access
    security_token VARCHAR(255),
    public_access BOOLEAN DEFAULT FALSE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Interview Transcripts table (optimized for real-time inserts)
CREATE TABLE interview_transcripts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    interview_session_id UUID REFERENCES interview_sessions(id) ON DELETE CASCADE,
    
    -- Speaker information
    speaker_id VARCHAR(255),
    speaker_name VARCHAR(255),
    speaker_email VARCHAR(255),
    is_host BOOLEAN DEFAULT FALSE,
    
    -- Transcript content
    content TEXT NOT NULL,
    original_content TEXT, -- Before any processing
    
    -- Timing information
    start_time_ms BIGINT, -- Milliseconds from interview start
    end_time_ms BIGINT,
    sequence_number INTEGER NOT NULL,
    
    -- Quality metrics
    confidence_score DECIMAL(5,4), -- 0.0000 to 1.0000
    word_count INTEGER,
    
    -- Processing information
    is_final BOOLEAN DEFAULT FALSE,
    is_partial BOOLEAN DEFAULT TRUE,
    source VARCHAR(50) DEFAULT 'recall_ai', -- recall_ai, manual, imported
    
    -- Language and detection
    language_code VARCHAR(10),
    language_confidence DECIMAL(5,4),
    
    -- Webhook and processing metadata
    webhook_id VARCHAR(255),
    processed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- AI Analysis and Insights table
CREATE TABLE interview_insights (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    interview_session_id UUID REFERENCES interview_sessions(id) ON DELETE CASCADE,
    transcript_id UUID REFERENCES interview_transcripts(id) ON DELETE CASCADE,
    
    -- Insight classification
    insight_type VARCHAR(100) NOT NULL, -- question_suggestion, response_analysis, behavioral_note, etc.
    category VARCHAR(100), -- technical, behavioral, communication, etc.
    priority INTEGER DEFAULT 5, -- 1-10 priority scale
    
    -- Content
    title VARCHAR(500),
    content TEXT NOT NULL,
    summary TEXT,
    
    -- Scoring and confidence
    confidence_score DECIMAL(5,4),
    relevance_score DECIMAL(5,4),
    
    -- AI processing information
    ai_model VARCHAR(100) DEFAULT 'gemini-pro',
    processing_time_ms INTEGER,
    
    -- Context and metadata
    context JSONB DEFAULT '{}',
    tags TEXT[],
    
    -- Status
    is_reviewed BOOLEAN DEFAULT FALSE,
    reviewed_by UUID REFERENCES users(id),
    reviewed_at TIMESTAMPTZ,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Interview Reports table
CREATE TABLE interview_reports (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    interview_session_id UUID REFERENCES interview_sessions(id) ON DELETE CASCADE,
    generated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Report metadata
    report_type VARCHAR(100) DEFAULT 'comprehensive',
    title VARCHAR(500),
    
    -- Report content (structured as JSONB for flexibility)
    content JSONB NOT NULL,
    
    -- Summary and scoring
    executive_summary TEXT,
    overall_score DECIMAL(3,1), -- 0.0 to 10.0
    
    -- Structured assessments
    strengths JSONB DEFAULT '[]',
    weaknesses JSONB DEFAULT '[]',
    recommendations JSONB DEFAULT '[]',
    
    -- File exports
    pdf_url TEXT,
    pdf_generated_at TIMESTAMPTZ,
    
    -- AI generation details
    ai_model VARCHAR(100),
    generation_time_ms INTEGER,
    
    -- Version control
    version INTEGER DEFAULT 1,
    is_current BOOLEAN DEFAULT TRUE,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
