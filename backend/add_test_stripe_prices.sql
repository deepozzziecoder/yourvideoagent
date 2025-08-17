-- Add test Stripe price IDs for development
-- These are test price IDs that can be used with Stripe test keys

-- Update Starter plan with test price IDs
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = 'price_test_starter_monthly',
    stripe_yearly_price_id = 'price_test_starter_yearly',
    yearly_price_cents = 7500 * 10  -- 10x monthly for yearly (with 2 months free)
WHERE slug = 'starter';

-- Update Professional plan with test price IDs  
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = 'price_test_professional_monthly',
    stripe_yearly_price_id = 'price_test_professional_yearly',
    yearly_price_cents = 19900 * 10  -- 10x monthly for yearly (with 2 months free)
WHERE slug = 'professional';

-- Update Enterprise plan with test price IDs
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = 'price_test_enterprise_monthly', 
    stripe_yearly_price_id = 'price_test_enterprise_yearly',
    yearly_price_cents = 49900 * 10  -- 10x monthly for yearly (with 2 months free)
WHERE slug = 'enterprise';

-- Verify the updates
SELECT slug, name, monthly_price_cents, yearly_price_cents, stripe_monthly_price_id, stripe_yearly_price_id 
FROM subscription_plans 
ORDER BY monthly_price_cents;
