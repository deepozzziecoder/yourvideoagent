-- Simple bot alias system for shared email addresses
-- Allows multiple bots to share one email account using aliases like bot+support@domain.com

-- Add alias support to existing bot_configurations table
ALTER TABLE bot_configurations ADD COLUMN bot_alias VARCHAR(100);
ALTER TABLE bot_configurations ADD COLUMN shared_email_address VARCHAR(255);
ALTER TABLE bot_configurations ADD COLUMN use_shared_email BOOLEAN DEFAULT false;

-- Remove the unique constraint on organization_id to allow multiple bots per org
ALTER TABLE bot_configurations DROP CONSTRAINT IF EXISTS one_bot_per_org;

-- Add new constraint: either unique email OR unique alias within an organization
CREATE UNIQUE INDEX idx_bot_configs_unique_alias 
ON bot_configurations(organization_id, bot_alias) 
WHERE bot_alias IS NOT NULL AND use_shared_email = true;

-- Add index for alias lookups
CREATE INDEX idx_bot_configs_alias ON bot_configurations(bot_alias) WHERE bot_alias IS NOT NULL;

-- Update email monitoring logs to track which alias was used
ALTER TABLE email_monitoring_logs ADD COLUMN resolved_alias VARCHAR(100);
CREATE INDEX idx_email_logs_alias ON email_monitoring_logs(resolved_alias);

-- Add a simple function to extract alias from email
CREATE OR REPLACE FUNCTION extract_email_alias(email_address TEXT)
RETURNS TEXT AS $$
BEGIN
    -- Extract alias from email like bot+support@domain.com -> support
    IF email_address ~ '^[^+]+\+([^@]+)@' THEN
        RETURN substring(email_address FROM '^[^+]+\+([^@]+)@');
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Comments
COMMENT ON COLUMN bot_configurations.bot_alias IS 'Alias name for shared email routing (e.g., "support" for bot+support@domain.com)';
COMMENT ON COLUMN bot_configurations.shared_email_address IS 'The shared email address when use_shared_email is true';
COMMENT ON COLUMN bot_configurations.use_shared_email IS 'Whether this bot uses shared email with alias routing';
