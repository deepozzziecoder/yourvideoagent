-- Add credits and billing tables for subscription + usage model

-- Add credits columns to organizations table
ALTER TABLE organizations 
ADD COLUMN interview_credits INTEGER DEFAULT 0,
ADD COLUMN bonus_credits INTEGER DEFAULT 0,
ADD COLUMN credits_reset_date TIMESTAMPTZ,
ADD COLUMN subscription_status VARCHAR(50) DEFAULT 'active',
ADD COLUMN stripe_customer_id VARCHAR(255),
ADD COLUMN stripe_subscription_id VARCHAR(255),
ADD COLUMN billing_email VARCHAR(255);

-- Credits transactions table to track credit usage and purchases
CREATE TABLE credit_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    
    -- Transaction details
    transaction_type VARCHAR(50) NOT NULL, -- 'purchase', 'usage', 'refund', 'bonus', 'subscription_renewal'
    amount INTEGER NOT NULL, -- Positive for credits added, negative for credits used
    description TEXT,
    
    -- Related entities
    interview_session_id UUID REFERENCES interview_sessions(id) ON DELETE SET NULL,
    stripe_payment_intent_id VARCHAR(255),
    stripe_invoice_id VARCHAR(255),
    
    -- Balances after transaction
    credits_balance_after INTEGER NOT NULL,
    bonus_credits_balance_after INTEGER DEFAULT 0,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Email notifications table to track sent emails
CREATE TABLE email_notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    
    -- Email details
    email_type VARCHAR(100) NOT NULL, -- 'welcome', 'payment_receipt', 'low_credits', 'admin_new_user', etc.
    recipient_email VARCHAR(255) NOT NULL,
    subject VARCHAR(500) NOT NULL,
    
    -- Content
    html_content TEXT,
    text_content TEXT,
    
    -- Sending details
    ses_message_id VARCHAR(255),
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'sent', 'delivered', 'bounced', 'complained'
    
    -- Error handling
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    
    -- Metadata
    template_data JSONB DEFAULT '{}',
    
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Subscription plans table
CREATE TABLE subscription_plans (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Plan details
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    
    -- Pricing
    monthly_price_cents INTEGER NOT NULL,
    yearly_price_cents INTEGER,
    stripe_monthly_price_id VARCHAR(255),
    stripe_yearly_price_id VARCHAR(255),
    
    -- Credits included
    monthly_interview_credits INTEGER NOT NULL,
    
    -- Features
    features JSONB DEFAULT '[]',
    max_team_members INTEGER,
    storage_gb INTEGER,
    
    -- Plan properties
    is_active BOOLEAN DEFAULT TRUE,
    is_featured BOOLEAN DEFAULT FALSE,
    sort_order INTEGER DEFAULT 0,
    
    -- Limits and restrictions
    api_rate_limit INTEGER DEFAULT 1000, -- requests per hour
    webhook_endpoints_limit INTEGER DEFAULT 5,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Insert the new pricing plans
INSERT INTO subscription_plans (name, slug, description, monthly_price_cents, monthly_interview_credits, features, is_featured, sort_order) VALUES
('Starter', 'starter', 'Perfect for small teams getting started with AI interviews', 7500, 15, 
 '["15 interviews/month", "Basic AI insights", "Email support", "5GB storage", "Standard integrations"]', 
 false, 1),
 
('Professional', 'professional', 'Advanced features for growing companies', 19900, 50, 
 '["50 interviews/month", "Advanced AI insights", "Priority support", "50GB storage", "Custom integrations", "Team collaboration", "API access"]', 
 true, 2),
 
('Enterprise', 'enterprise', 'Unlimited scale with premium support', 49900, 200, 
 '["200 interviews/month", "Custom AI models", "Dedicated support", "Unlimited storage", "White-label solution", "SSO integration", "Custom deployment"]', 
 false, 3);

-- Credit packages for additional purchases
CREATE TABLE credit_packages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Package details
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    
    -- Credits and pricing
    credits_amount INTEGER NOT NULL,
    price_cents INTEGER NOT NULL,
    stripe_price_id VARCHAR(255),
    
    -- Package properties
    is_active BOOLEAN DEFAULT TRUE,
    is_bonus BOOLEAN DEFAULT FALSE, -- If true, these are bonus credits that expire
    expires_days INTEGER, -- Days until credits expire (null = never)
    
    -- Display
    popular BOOLEAN DEFAULT FALSE,
    sort_order INTEGER DEFAULT 0,
    
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Insert credit packages
INSERT INTO credit_packages (name, slug, description, credits_amount, price_cents, sort_order) VALUES
('Small Pack', 'small', '10 additional interviews', 10, 2500, 1),
('Medium Pack', 'medium', '25 additional interviews', 25, 5000, 2),
('Large Pack', 'large', '50 additional interviews', 50, 8500, 3),
('Bulk Pack', 'bulk', '100 additional interviews', 100, 15000, 4);

-- Add indexes for performance
CREATE INDEX idx_credit_transactions_org_type ON credit_transactions(organization_id, transaction_type);
CREATE INDEX idx_credit_transactions_created_at ON credit_transactions(created_at);
CREATE INDEX idx_email_notifications_status ON email_notifications(status);
CREATE INDEX idx_email_notifications_type_org ON email_notifications(email_type, organization_id);
CREATE INDEX idx_organizations_stripe_customer ON organizations(stripe_customer_id);

-- Add triggers to automatically deduct credits when interview starts
CREATE OR REPLACE FUNCTION deduct_interview_credit()
RETURNS TRIGGER AS $$
BEGIN
    -- Only deduct credit when status changes to 'active' (interview starts)
    IF NEW.status = 'active' AND (OLD.status IS NULL OR OLD.status != 'active') THEN
        -- Check if organization has credits
        IF (SELECT interview_credits FROM organizations WHERE id = NEW.organization_id) > 0 THEN
            -- Deduct credit and log transaction
            UPDATE organizations 
            SET interview_credits = interview_credits - 1,
                interviews_used_this_month = interviews_used_this_month + 1
            WHERE id = NEW.organization_id;
            
            -- Log the credit usage
            INSERT INTO credit_transactions (
                organization_id, 
                transaction_type, 
                amount, 
                description, 
                interview_session_id,
                credits_balance_after
            ) VALUES (
                NEW.organization_id,
                'usage',
                -1,
                'Interview credit used for session: ' || NEW.title,
                NEW.id,
                (SELECT interview_credits FROM organizations WHERE id = NEW.organization_id)
            );
        ELSE
            -- No credits available, fail the interview start
            RAISE EXCEPTION 'Insufficient interview credits. Please purchase more credits or upgrade your plan.';
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_deduct_interview_credit
    AFTER UPDATE ON interview_sessions
    FOR EACH ROW
    EXECUTE FUNCTION deduct_interview_credit();
