-- Update timestamp function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create updated_at triggers
CREATE TRIGGER update_organizations_updated_at BEFORE UPDATE ON organizations FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_interview_sessions_updated_at BEFORE UPDATE ON interview_sessions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_interview_reports_updated_at BEFORE UPDATE ON interview_reports FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Function to get organization by domain or subdomain
CREATE OR REPLACE FUNCTION get_organization_by_domain(domain_input TEXT)
RETURNS organizations AS $$
DECLARE
    org organizations%ROWTYPE;
BEGIN
    -- Try exact domain match first
    SELECT * INTO org FROM organizations 
    WHERE domain = domain_input AND is_active = TRUE;
    
    IF FOUND THEN
        RETURN org;
    END IF;
    
    -- Try subdomain match
    SELECT * INTO org FROM organizations 
    WHERE subdomain = split_part(domain_input, '.', 1) AND is_active = TRUE;
    
    RETURN org;
END;
$$ LANGUAGE plpgsql;

-- Function to increment monthly interview count
CREATE OR REPLACE FUNCTION increment_organization_interview_count(org_id UUID)
RETURNS BOOLEAN AS $$
DECLARE
    current_count INTEGER;
    max_count INTEGER;
BEGIN
    SELECT interviews_used_this_month, max_monthly_interviews 
    INTO current_count, max_count
    FROM organizations 
    WHERE id = org_id AND is_active = TRUE;
    
    IF NOT FOUND THEN
        RETURN FALSE;
    END IF;
    
    IF current_count >= max_count THEN
        RETURN FALSE; -- Limit exceeded
    END IF;
    
    UPDATE organizations 
    SET interviews_used_this_month = interviews_used_this_month + 1
    WHERE id = org_id;
    
    RETURN TRUE;
END;
$$ LANGUAGE plpgsql;
