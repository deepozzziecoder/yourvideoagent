-- Add API key management for organizations
-- This enables organizations to use the API programmatically

-- API Keys table for organizations
CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL, -- User-friendly name like "Production API", "Dev Environment"
    key_hash VARCHAR(255) NOT NULL UNIQUE, -- bcrypt hash of the actual key
    key_prefix VARCHAR(16) NOT NULL, -- First 8 chars for identification (yvai_abc12345)
    
    -- Permissions and limits
    scopes TEXT[] DEFAULT '{}', -- ['sessions:read', 'sessions:write', 'insights:read', etc.]
    rate_limit_per_minute INTEGER DEFAULT 100,
    rate_limit_per_hour INTEGER DEFAULT 1000,
    rate_limit_per_day INTEGER DEFAULT 10000,
    
    -- Status and tracking
    is_active BOOLEAN DEFAULT true,
    last_used_at TIMESTAMP,
    usage_count BIGINT DEFAULT 0,
    expires_at TIMESTAMP,
    
    -- Audit
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    
    CONSTRAINT api_keys_name_org_unique UNIQUE (organization_id, name)
);

-- Indexes for performance
CREATE INDEX idx_api_keys_organization ON api_keys(organization_id);
CREATE INDEX idx_api_keys_hash ON api_keys(key_hash);
CREATE INDEX idx_api_keys_prefix ON api_keys(key_prefix);
CREATE INDEX idx_api_keys_active ON api_keys(is_active) WHERE is_active = true;

-- API usage tracking for billing and analytics
CREATE TABLE api_usage_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    api_key_id UUID NOT NULL REFERENCES api_keys(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    
    -- Request details
    endpoint VARCHAR(255) NOT NULL,
    method VARCHAR(10) NOT NULL,
    status_code INTEGER NOT NULL,
    response_time_ms INTEGER,
    
    -- Usage tracking
    credits_consumed INTEGER DEFAULT 0,
    tokens_used INTEGER DEFAULT 0,
    
    -- Request metadata
    user_agent TEXT,
    ip_address INET,
    request_size_bytes INTEGER,
    response_size_bytes INTEGER,
    
    created_at TIMESTAMP DEFAULT NOW()
);

-- Partition by month for performance
CREATE INDEX idx_api_usage_logs_created_at ON api_usage_logs(created_at);
CREATE INDEX idx_api_usage_logs_org_date ON api_usage_logs(organization_id, created_at);
CREATE INDEX idx_api_usage_logs_key_date ON api_usage_logs(api_key_id, created_at);

-- Rate limiting tracking (in-memory cache in production, but DB backup)
CREATE TABLE api_rate_limits (
    api_key_id UUID NOT NULL REFERENCES api_keys(id) ON DELETE CASCADE,
    window_type VARCHAR(10) NOT NULL, -- 'minute', 'hour', 'day'
    window_start TIMESTAMP NOT NULL,
    request_count INTEGER DEFAULT 0,
    
    PRIMARY KEY (api_key_id, window_type, window_start)
);

-- Cleanup old rate limit data (use with cron job)
CREATE INDEX idx_rate_limits_window_start ON api_rate_limits(window_start);

-- Add API capabilities to organizations
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS api_enabled BOOLEAN DEFAULT false;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS max_api_keys INTEGER DEFAULT 5;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS api_rate_limit_multiplier DECIMAL(3,2) DEFAULT 1.0;

-- Update organization plans to include API access
UPDATE subscription_plans 
SET features = features || '["API access"]'
WHERE slug IN ('professional', 'enterprise');

-- Add API key creation trigger
CREATE OR REPLACE FUNCTION update_api_key_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trigger_api_keys_updated_at
    BEFORE UPDATE ON api_keys
    FOR EACH ROW
    EXECUTE FUNCTION update_api_key_updated_at();

-- Sample API scopes (extend as needed)
COMMENT ON COLUMN api_keys.scopes IS 'Possible scopes: sessions:read, sessions:write, sessions:delete, insights:read, transcripts:read, webhooks:manage, bot:control, analytics:read';

-- Indexes for rate limiting queries
CREATE UNIQUE INDEX idx_rate_limits_unique ON api_rate_limits(api_key_id, window_type, window_start);
