-- Organizations indexes
CREATE INDEX idx_organizations_domain ON organizations(domain) WHERE domain IS NOT NULL;
CREATE INDEX idx_organizations_subdomain ON organizations(subdomain) WHERE subdomain IS NOT NULL;
CREATE INDEX idx_organizations_active ON organizations(is_active) WHERE is_active = TRUE;

-- Users indexes
CREATE INDEX idx_users_organization_id ON users(organization_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_active ON users(organization_id, is_active) WHERE is_active = TRUE;

-- Interview sessions indexes
CREATE INDEX idx_interview_sessions_organization_id ON interview_sessions(organization_id);
CREATE INDEX idx_interview_sessions_user_id ON interview_sessions(user_id);
CREATE INDEX idx_interview_sessions_interview_id ON interview_sessions(interview_id);
CREATE INDEX idx_interview_sessions_recall_bot_id ON interview_sessions(recall_bot_id) WHERE recall_bot_id IS NOT NULL;
CREATE INDEX idx_interview_sessions_status ON interview_sessions(organization_id, status);
CREATE INDEX idx_interview_sessions_scheduled ON interview_sessions(scheduled_start_time) WHERE scheduled_start_time IS NOT NULL;

-- Transcripts indexes (optimized for real-time queries)
CREATE INDEX idx_interview_transcripts_session_id ON interview_transcripts(interview_session_id);
CREATE INDEX idx_interview_transcripts_sequence ON interview_transcripts(interview_session_id, sequence_number);
CREATE INDEX idx_interview_transcripts_speaker ON interview_transcripts(interview_session_id, speaker_id);
CREATE INDEX idx_interview_transcripts_final ON interview_transcripts(interview_session_id, is_final) WHERE is_final = TRUE;
CREATE INDEX idx_interview_transcripts_created ON interview_transcripts(interview_session_id, created_at);

-- Insights indexes
CREATE INDEX idx_interview_insights_session_id ON interview_insights(interview_session_id);
CREATE INDEX idx_interview_insights_transcript_id ON interview_insights(transcript_id);
CREATE INDEX idx_interview_insights_type ON interview_insights(interview_session_id, insight_type);
CREATE INDEX idx_interview_insights_priority ON interview_insights(interview_session_id, priority);

-- Reports indexes
CREATE INDEX idx_interview_reports_session_id ON interview_reports(interview_session_id);
CREATE INDEX idx_interview_reports_current ON interview_reports(interview_session_id, is_current) WHERE is_current = TRUE;
