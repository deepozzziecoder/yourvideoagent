-- Super Admin functionality for cross-organization visibility
-- This schema adds support for super admin users who can view and manage all organizations

-- Add super admin fields to users table
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_super_admin BOOLEAN DEFAULT FALSE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS super_admin_permissions JSONB DEFAULT '[]';

-- Update the super admin user
UPDATE users 
SET is_super_admin = TRUE, 
    super_admin_permissions = '[
        "view_all_organizations",
        "manage_all_organizations", 
        "view_all_interviews",
        "manage_all_interviews",
        "view_system_analytics",
        "manage_billing",
        "manage_users",
        "access_admin_panel"
    ]'::jsonb
WHERE email = 'theeufj@gmail.com';

-- Create system-wide analytics view for super admin
CREATE OR REPLACE VIEW system_analytics AS
SELECT 
    -- Organization metrics
    COUNT(DISTINCT o.id) as total_organizations,
    COUNT(DISTINCT CASE WHEN o.is_active THEN o.id END) as active_organizations,
    COUNT(DISTINCT u.id) as total_users,
    COUNT(DISTINCT CASE WHEN u.is_active THEN u.id END) as active_users,
    
    -- Interview metrics
    COUNT(DISTINCT i.id) as total_interviews,
    COUNT(DISTINCT CASE WHEN i.status = 'completed' THEN i.id END) as completed_interviews,
    COUNT(DISTINCT CASE WHEN i.status = 'active' THEN i.id END) as active_interviews,
    COUNT(DISTINCT CASE WHEN i.created_at >= CURRENT_DATE - INTERVAL '30 days' THEN i.id END) as interviews_last_30_days,
    
    -- Billing metrics
    SUM(o.interview_credits) as total_credits_available,
    SUM(o.interviews_used_this_month) as credits_used_this_month,
    COUNT(DISTINCT CASE WHEN o.plan_type = 'starter' THEN o.id END) as starter_plans,
    COUNT(DISTINCT CASE WHEN o.plan_type = 'professional' THEN o.id END) as professional_plans,
    COUNT(DISTINCT CASE WHEN o.plan_type = 'enterprise' THEN o.id END) as enterprise_plans,
    
    -- Bot configuration metrics
    COUNT(DISTINCT bc.id) as total_bot_configurations,
    COUNT(DISTINCT CASE WHEN bc.is_active THEN bc.id END) as active_bot_configurations,
    
    -- Email monitoring metrics
    COUNT(DISTINCT eml.id) as total_emails_processed,
    COUNT(DISTINCT CASE WHEN eml.meeting_detected THEN eml.id END) as meetings_detected_via_email

FROM organizations o
LEFT JOIN users u ON o.id = u.organization_id
LEFT JOIN interview_sessions i ON o.id = i.organization_id
LEFT JOIN bot_configurations bc ON o.id = bc.organization_id
LEFT JOIN email_monitoring_logs eml ON bc.id = eml.bot_configuration_id;

-- Create organization overview for super admin
CREATE OR REPLACE VIEW organization_overview AS
SELECT 
    o.id,
    o.name,
    o.slug,
    o.domain,
    o.plan_type,
    o.is_active,
    o.created_at,
    o.interview_credits,
    o.interviews_used_this_month,
    o.max_monthly_interviews,
    
    -- User counts
    COUNT(DISTINCT u.id) as total_users,
    COUNT(DISTINCT CASE WHEN u.is_active THEN u.id END) as active_users,
    
    -- Interview counts
    COUNT(DISTINCT i.id) as total_interviews,
    COUNT(DISTINCT CASE WHEN i.status = 'completed' THEN i.id END) as completed_interviews,
    COUNT(DISTINCT CASE WHEN i.created_at >= CURRENT_DATE - INTERVAL '30 days' THEN i.id END) as recent_interviews,
    
    -- Bot configuration status
    bc.is_active as bot_configured,
    bc.status as bot_status,
    bc.last_email_check_at as bot_last_check,
    
    -- Billing info
    o.stripe_customer_id,
    o.subscription_status

FROM organizations o
LEFT JOIN users u ON o.id = u.organization_id
LEFT JOIN interview_sessions i ON o.id = i.organization_id
LEFT JOIN bot_configurations bc ON o.id = bc.organization_id
GROUP BY o.id, o.name, o.slug, o.domain, o.plan_type, o.is_active, o.created_at, 
         o.interview_credits, o.interviews_used_this_month, o.max_monthly_interviews,
         bc.is_active, bc.status, bc.last_email_check_at, o.stripe_customer_id, o.subscription_status
ORDER BY o.created_at DESC;

-- Function to check if user is super admin
CREATE OR REPLACE FUNCTION is_super_admin(user_email TEXT)
RETURNS BOOLEAN AS $$
BEGIN
    RETURN EXISTS (
        SELECT 1 FROM users 
        WHERE email = user_email 
        AND is_super_admin = TRUE 
        AND is_active = TRUE
    );
END;
$$ LANGUAGE plpgsql;

-- Function to get super admin permissions
CREATE OR REPLACE FUNCTION get_super_admin_permissions(user_email TEXT)
RETURNS JSONB AS $$
DECLARE
    permissions JSONB;
BEGIN
    SELECT super_admin_permissions INTO permissions
    FROM users 
    WHERE email = user_email 
    AND is_super_admin = TRUE 
    AND is_active = TRUE;
    
    RETURN COALESCE(permissions, '[]'::jsonb);
END;
$$ LANGUAGE plpgsql;

-- Create audit log for super admin actions
CREATE TABLE super_admin_audit_log (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    super_admin_user_id UUID REFERENCES users(id),
    
    -- Action details
    action VARCHAR(100) NOT NULL, -- 'view_organization', 'modify_organization', 'view_interview', etc.
    target_type VARCHAR(50) NOT NULL, -- 'organization', 'user', 'interview', 'system'
    target_id UUID, -- ID of the target entity
    target_organization_id UUID REFERENCES organizations(id),
    
    -- Action context
    details JSONB DEFAULT '{}',
    ip_address INET,
    user_agent TEXT,
    
    -- Result
    success BOOLEAN NOT NULL DEFAULT TRUE,
    error_message TEXT,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for super admin audit log
CREATE INDEX idx_super_admin_audit_user ON super_admin_audit_log(super_admin_user_id);
CREATE INDEX idx_super_admin_audit_action ON super_admin_audit_log(action);
CREATE INDEX idx_super_admin_audit_target ON super_admin_audit_log(target_type, target_id);
CREATE INDEX idx_super_admin_audit_created_at ON super_admin_audit_log(created_at);

-- Function to log super admin actions
CREATE OR REPLACE FUNCTION log_super_admin_action(
    p_user_email TEXT,
    p_action VARCHAR(100),
    p_target_type VARCHAR(50),
    p_target_id UUID DEFAULT NULL,
    p_target_organization_id UUID DEFAULT NULL,
    p_details JSONB DEFAULT '{}',
    p_ip_address INET DEFAULT NULL,
    p_user_agent TEXT DEFAULT NULL
) RETURNS UUID AS $$
DECLARE
    user_id UUID;
    log_id UUID;
BEGIN
    -- Get super admin user ID
    SELECT id INTO user_id FROM users WHERE email = p_user_email AND is_super_admin = TRUE;
    
    IF user_id IS NULL THEN
        RAISE EXCEPTION 'User % is not a super admin', p_user_email;
    END IF;
    
    -- Insert audit log
    INSERT INTO super_admin_audit_log (
        super_admin_user_id,
        action,
        target_type,
        target_id,
        target_organization_id,
        details,
        ip_address,
        user_agent
    ) VALUES (
        user_id,
        p_action,
        p_target_type,
        p_target_id,
        p_target_organization_id,
        p_details,
        p_ip_address,
        p_user_agent
    ) RETURNING id INTO log_id;
    
    RETURN log_id;
END;
$$ LANGUAGE plpgsql;

-- Add index for super admin queries
CREATE INDEX idx_users_super_admin ON users(is_super_admin) WHERE is_super_admin = TRUE;
CREATE INDEX idx_users_email_super_admin ON users(email, is_super_admin);

-- Grant the super admin organization unlimited resources
UPDATE organizations 
SET max_monthly_interviews = 999999,
    interview_credits = 999999,
    plan_type = 'super_admin'
WHERE slug = 'super-admin';

-- Comments for documentation
COMMENT ON COLUMN users.is_super_admin IS 'Flag indicating if user has super admin privileges across all organizations';
COMMENT ON COLUMN users.super_admin_permissions IS 'JSON array of specific super admin permissions';
COMMENT ON VIEW system_analytics IS 'System-wide analytics view for super admin dashboard';
COMMENT ON VIEW organization_overview IS 'Overview of all organizations for super admin management';
COMMENT ON TABLE super_admin_audit_log IS 'Audit log for all super admin actions across the system';
