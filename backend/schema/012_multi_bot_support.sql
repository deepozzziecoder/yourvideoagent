-- Multi-bot support: Allow organizations to have multiple specialized bots
-- Each bot can have different purposes, contexts, and AI configurations

-- Remove the unique constraint that limits one bot per organization
ALTER TABLE bot_configurations DROP CONSTRAINT IF EXISTS one_bot_per_org;

-- Add bot purpose and context fields
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS bot_purpose VARCHAR(100) DEFAULT 'general'; -- 'interview', 'sales', 'support', 'training', 'general'
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS bot_description TEXT; -- User-friendly description of what this bot does
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS bot_instructions TEXT; -- Detailed instructions for the AI about this bot's role
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS bot_persona JSONB; -- Personality traits, tone, communication style

-- AI behavior configuration for different bot types
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS ai_model VARCHAR(50) DEFAULT 'gpt-4'; -- Which AI model to use
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS ai_temperature DECIMAL(3,2) DEFAULT 0.7; -- AI creativity level (0.0-1.0)
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS ai_max_tokens INTEGER DEFAULT 2000; -- Maximum response length
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS ai_system_prompt TEXT; -- Custom system prompt for this bot

-- Meeting-specific configuration
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS default_meeting_duration_minutes INTEGER DEFAULT 60;
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS pre_meeting_message TEXT; -- Message sent before joining
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS post_meeting_message TEXT; -- Message sent after leaving
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS meeting_goals TEXT[]; -- Default analysis goals for this bot type

-- Bot availability and scheduling
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS is_default BOOLEAN DEFAULT false; -- Default bot for the organization
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS available_hours JSONB; -- When this bot is available (timezone-aware)
ALTER TABLE bot_configurations ADD COLUMN IF NOT EXISTS max_concurrent_meetings INTEGER DEFAULT 1; -- How many meetings this bot can handle at once

-- Update the max_bot_configurations for different plans
UPDATE organizations SET max_bot_configurations = 3 WHERE EXISTS (
    SELECT 1 FROM subscription_plans sp 
    WHERE sp.slug = 'professional' 
    AND organizations.subscription_plan_id = sp.id
);

UPDATE organizations SET max_bot_configurations = 10 WHERE EXISTS (
    SELECT 1 FROM subscription_plans sp 
    WHERE sp.slug = 'enterprise' 
    AND organizations.subscription_plan_id = sp.id
);

-- Add new indexes for multi-bot queries
CREATE INDEX idx_bot_configs_org_purpose ON bot_configurations(organization_id, bot_purpose);
CREATE INDEX idx_bot_configs_org_active ON bot_configurations(organization_id, is_active);
CREATE INDEX idx_bot_configs_default ON bot_configurations(organization_id, is_default) WHERE is_default = true;

-- Bot usage tracking for concurrent meeting limits
CREATE TABLE bot_active_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bot_configuration_id UUID NOT NULL REFERENCES bot_configurations(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES interview_sessions(id) ON DELETE CASCADE,
    
    started_at TIMESTAMP DEFAULT NOW(),
    expected_end_at TIMESTAMP,
    
    CONSTRAINT unique_bot_session UNIQUE (bot_configuration_id, session_id)
);

CREATE INDEX idx_bot_active_sessions_bot ON bot_active_sessions(bot_configuration_id);
CREATE INDEX idx_bot_active_sessions_session ON bot_active_sessions(session_id);

-- Predefined bot templates for easy setup
CREATE TABLE bot_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    template_name VARCHAR(100) NOT NULL UNIQUE,
    template_description TEXT,
    bot_purpose VARCHAR(100) NOT NULL,
    
    -- Default configuration values
    default_bot_name VARCHAR(255),
    default_display_name VARCHAR(255),
    default_description TEXT,
    default_instructions TEXT,
    default_persona JSONB,
    default_system_prompt TEXT,
    default_meeting_goals TEXT[],
    
    -- AI configuration
    recommended_ai_model VARCHAR(50) DEFAULT 'gpt-4',
    recommended_temperature DECIMAL(3,2) DEFAULT 0.7,
    recommended_max_tokens INTEGER DEFAULT 2000,
    
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Insert default bot templates
INSERT INTO bot_templates (
    template_name, 
    template_description, 
    bot_purpose,
    default_bot_name,
    default_display_name,
    default_description,
    default_instructions,
    default_persona,
    default_system_prompt,
    default_meeting_goals,
    recommended_temperature
) VALUES 
(
    'Interview Assistant',
    'Specialized bot for conducting and analyzing job interviews',
    'interview',
    'Interview Bot',
    'AI Interview Assistant',
    'Conducts professional interviews and provides detailed candidate assessments',
    'You are an AI interview assistant. Your role is to participate in job interviews, ask follow-up questions when appropriate, and analyze candidate responses for communication skills, technical competency, and cultural fit. Be professional, encouraging, and fair in your assessments.',
    '{"tone": "professional", "style": "encouraging", "formality": "business_casual", "empathy_level": "high"}',
    'You are an experienced interview assistant with expertise in candidate evaluation. Focus on assessing communication skills, technical competency, problem-solving ability, and cultural fit. Ask clarifying questions when needed and provide constructive feedback.',
    ARRAY['communication_assessment', 'technical_competency', 'cultural_fit', 'problem_solving', 'teamwork_ability'],
    0.6
),
(
    'Sales Call Assistant',
    'Optimized for sales calls, demos, and client interactions',
    'sales',
    'Sales Bot',
    'AI Sales Assistant',
    'Helps with sales calls, product demonstrations, and client relationship building',
    'You are an AI sales assistant. Your role is to support sales conversations, identify client needs, track objections and responses, and analyze the effectiveness of sales techniques. Be engaging, helpful, and focused on building rapport.',
    '{"tone": "enthusiastic", "style": "consultative", "formality": "professional_friendly", "empathy_level": "high"}',
    'You are a sales support AI with expertise in consultative selling. Focus on identifying customer needs, tracking objection handling, analyzing rapport building, and evaluating closing techniques. Help the sales team improve their approach.',
    ARRAY['rapport_building', 'needs_identification', 'objection_handling', 'closing_techniques', 'product_knowledge'],
    0.7
),
(
    'Customer Support Assistant',
    'Designed for customer support calls and issue resolution',
    'support',
    'Support Bot',
    'AI Support Assistant',
    'Analyzes customer support interactions and helps improve service quality',
    'You are an AI customer support assistant. Your role is to analyze support conversations, track issue resolution progress, and evaluate customer satisfaction. Focus on empathy, problem-solving effectiveness, and communication clarity.',
    '{"tone": "helpful", "style": "solution_focused", "formality": "friendly_professional", "empathy_level": "very_high"}',
    'You are a customer support analysis AI. Focus on evaluating problem resolution effectiveness, customer satisfaction levels, empathy demonstration, and communication clarity. Help improve support quality and customer experience.',
    ARRAY['problem_resolution', 'customer_satisfaction', 'empathy_demonstration', 'communication_clarity', 'solution_effectiveness'],
    0.5
),
(
    'Team Meeting Facilitator',
    'Perfect for team meetings, standups, and collaborative sessions',
    'team_meeting',
    'Team Bot',
    'AI Meeting Facilitator',
    'Facilitates team meetings and analyzes collaboration effectiveness',
    'You are an AI meeting facilitator. Your role is to help guide team discussions, track participation, identify action items, and analyze collaboration effectiveness. Be neutral, organized, and focused on productivity.',
    '{"tone": "neutral", "style": "organized", "formality": "professional", "empathy_level": "moderate"}',
    'You are a team meeting analysis AI. Focus on evaluating collaboration effectiveness, participation levels, action item clarity, decision-making processes, and meeting productivity. Help teams improve their meeting outcomes.',
    ARRAY['collaboration_effectiveness', 'participation_levels', 'action_item_clarity', 'decision_making', 'meeting_productivity'],
    0.4
),
(
    'Training Session Assistant',
    'Specialized for training sessions, workshops, and educational content',
    'training',
    'Training Bot',
    'AI Training Assistant',
    'Supports training sessions and evaluates learning outcomes',
    'You are an AI training assistant. Your role is to support educational sessions, track knowledge transfer effectiveness, and evaluate participant engagement. Be encouraging, clear, and focused on learning outcomes.',
    '{"tone": "encouraging", "style": "educational", "formality": "approachable", "empathy_level": "high"}',
    'You are a training and education analysis AI. Focus on evaluating knowledge transfer effectiveness, participant engagement levels, learning outcome achievement, and training method effectiveness. Help improve educational outcomes.',
    ARRAY['knowledge_transfer', 'engagement_levels', 'learning_outcomes', 'training_effectiveness', 'skill_development'],
    0.6
);

-- Function to create a bot from a template
CREATE OR REPLACE FUNCTION create_bot_from_template(
    p_organization_id UUID,
    p_template_id UUID,
    p_bot_email VARCHAR(255),
    p_email_username VARCHAR(255),
    p_email_password_encrypted TEXT,
    p_created_by UUID
) RETURNS UUID AS $$
DECLARE
    v_bot_id UUID;
    v_template bot_templates%ROWTYPE;
BEGIN
    -- Get template details
    SELECT * INTO v_template FROM bot_templates WHERE id = p_template_id;
    
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Template not found';
    END IF;
    
    -- Create new bot configuration
    INSERT INTO bot_configurations (
        organization_id,
        bot_email,
        bot_name,
        bot_display_name,
        bot_purpose,
        bot_description,
        bot_instructions,
        bot_persona,
        ai_system_prompt,
        meeting_goals,
        ai_model,
        ai_temperature,
        ai_max_tokens,
        email_username,
        email_password_encrypted,
        email_provider,
        created_by
    ) VALUES (
        p_organization_id,
        p_bot_email,
        v_template.default_bot_name,
        v_template.default_display_name,
        v_template.bot_purpose,
        v_template.default_description,
        v_template.default_instructions,
        v_template.default_persona,
        v_template.default_system_prompt,
        v_template.default_meeting_goals,
        v_template.recommended_ai_model,
        v_template.recommended_temperature,
        v_template.recommended_max_tokens,
        p_email_username,
        p_email_password_encrypted,
        'gmail', -- Default to Gmail
        p_created_by
    ) RETURNING id INTO v_bot_id;
    
    RETURN v_bot_id;
END;
$$ LANGUAGE plpgsql;

-- Add bot selection to interview sessions
ALTER TABLE interview_sessions ADD COLUMN IF NOT EXISTS bot_configuration_id UUID REFERENCES bot_configurations(id);
CREATE INDEX idx_interview_sessions_bot ON interview_sessions(bot_configuration_id);

-- Update meeting type patterns to be bot-specific
ALTER TABLE meeting_type_patterns ADD COLUMN IF NOT EXISTS bot_configuration_id UUID REFERENCES bot_configurations(id);
CREATE INDEX idx_meeting_patterns_bot ON meeting_type_patterns(bot_configuration_id);

-- Comments for new features
COMMENT ON COLUMN bot_configurations.bot_purpose IS 'The primary purpose of this bot: interview, sales, support, training, team_meeting, general';
COMMENT ON COLUMN bot_configurations.bot_persona IS 'JSON object defining personality traits, tone, communication style, and empathy level';
COMMENT ON COLUMN bot_configurations.ai_system_prompt IS 'Custom system prompt that defines this bots specific AI behavior and expertise';
COMMENT ON TABLE bot_templates IS 'Predefined bot templates for quick setup of specialized bots';
COMMENT ON TABLE bot_active_sessions IS 'Tracks which bots are currently in meetings to enforce concurrent session limits';
