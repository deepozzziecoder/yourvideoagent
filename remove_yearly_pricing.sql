-- Remove yearly pricing support from database
-- This script removes yearly pricing columns and updates with production monthly price IDs

-- Clear yearly pricing fields
UPDATE subscription_plans 
SET 
    yearly_price_cents = NULL,
    stripe_yearly_price_id = NULL;

-- Update with correct production monthly price IDs
UPDATE subscription_plans 
SET stripe_monthly_price_id = 'price_1Rx56EENIiMIEcZBVnJ6QYSJ'
WHERE slug = 'starter';

UPDATE subscription_plans 
SET stripe_monthly_price_id = 'price_1Rx56GENIiMIEcZBttFV5nGq'
WHERE slug = 'professional';

UPDATE subscription_plans 
SET stripe_monthly_price_id = 'price_1Rx56IENIiMIEcZBdn1TeMAJ'
WHERE slug = 'enterprise';

-- Verify the updates
SELECT 'Updated Subscription Plans:' as status;
SELECT slug, name, monthly_price_cents, stripe_monthly_price_id, yearly_price_cents, stripe_yearly_price_id
FROM subscription_plans 
ORDER BY monthly_price_cents;
