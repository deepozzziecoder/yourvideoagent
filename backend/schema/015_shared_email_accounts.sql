-- Shared email accounts that can be used by multiple bots with aliases
-- This centralizes email configuration and makes it easier to manage

CREATE TABLE shared_email_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    
    -- Email account details
    email_address VARCHAR(255) NOT NULL,
    email_name VARCHAR(255), -- Display name for the email account
    email_provider VARCHAR(50) NOT NULL, -- 'gmail', 'outlook', 'imap', 'exchange'
    
    -- Encrypted credentials
    email_password_encrypted TEXT NOT NULL,
    
    -- IMAP settings
    imap_host VARCHAR(255) NOT NULL,
    imap_port INTEGER NOT NULL DEFAULT 993,
    imap_use_ssl BOOLEAN NOT NULL DEFAULT true,
    imap_use_starttls BOOLEAN DEFAULT false,
    
    -- SMTP settings  
    smtp_host VARCHAR(255) NOT NULL,
    smtp_port INTEGER NOT NULL DEFAULT 587,
    smtp_use_ssl BOOLEAN DEFAULT false,
    smtp_use_starttls BOOLEAN DEFAULT true,
    
    -- Account status
    is_active BOOLEAN DEFAULT true,
    connection_test_passed BOOLEAN DEFAULT false,
    last_connection_test_at TIMESTAMP,
    last_error TEXT,
    
    -- Audit
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    
    -- Ensure unique email per organization
    CONSTRAINT unique_shared_email_per_org UNIQUE (organization_id, email_address)
);

-- Indexes
CREATE INDEX idx_shared_email_accounts_org ON shared_email_accounts(organization_id);
CREATE INDEX idx_shared_email_accounts_active ON shared_email_accounts(organization_id, is_active) WHERE is_active = true;

-- Update trigger
CREATE OR REPLACE FUNCTION update_shared_email_accounts_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trigger_shared_email_accounts_updated_at
    BEFORE UPDATE ON shared_email_accounts
    FOR EACH ROW
    EXECUTE FUNCTION update_shared_email_accounts_updated_at();

-- Link bot configurations to shared email accounts
ALTER TABLE bot_configurations ADD COLUMN shared_email_account_id UUID REFERENCES shared_email_accounts(id);
CREATE INDEX idx_bot_configs_shared_email_account ON bot_configurations(shared_email_account_id);

-- Comments
COMMENT ON TABLE shared_email_accounts IS 'Centralized email accounts that can be shared by multiple bots using aliases';
COMMENT ON COLUMN shared_email_accounts.email_address IS 'The actual email address (e.g., bot@company.com)';
COMMENT ON COLUMN shared_email_accounts.email_password_encrypted IS 'Encrypted using AES-256, store encryption key in environment variables';
COMMENT ON COLUMN bot_configurations.shared_email_account_id IS 'Reference to shared email account when use_shared_email is true';
