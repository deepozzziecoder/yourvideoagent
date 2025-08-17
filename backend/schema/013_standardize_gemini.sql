-- Update AI model defaults to use Gemini for all bots
-- This migration standardizes on Gemini as the AI model

-- Update the default AI model for the column
ALTER TABLE bot_configurations ALTER COLUMN ai_model SET DEFAULT 'gemini-pro';

-- Update all existing bot configurations to use Gemini
UPDATE bot_configurations SET ai_model = 'gemini-pro' WHERE ai_model IS NULL OR ai_model = '';
UPDATE bot_configurations SET ai_model = 'gemini-pro' WHERE ai_model IN ('gpt-4', 'gpt-3.5-turbo', 'claude-3');

-- Update bot templates to use Gemini
UPDATE bot_templates SET recommended_ai_model = 'gemini-pro' WHERE recommended_ai_model IS NULL OR recommended_ai_model = '';
UPDATE bot_templates SET recommended_ai_model = 'gemini-pro' WHERE recommended_ai_model IN ('gpt-4', 'gpt-3.5-turbo', 'claude-3');

-- Add a comment to document this decision
COMMENT ON COLUMN bot_configurations.ai_model IS 'AI model used for this bot - standardized on Gemini Pro for all organizations';
COMMENT ON COLUMN bot_templates.recommended_ai_model IS 'Recommended AI model for bots created from this template - standardized on Gemini Pro';

-- Add a check constraint to ensure only Gemini models are used (optional, can be enabled later)
-- ALTER TABLE bot_configurations ADD CONSTRAINT check_ai_model_gemini CHECK (ai_model LIKE 'gemini%');
-- ALTER TABLE bot_templates ADD CONSTRAINT check_template_ai_model_gemini CHECK (recommended_ai_model LIKE 'gemini%');
