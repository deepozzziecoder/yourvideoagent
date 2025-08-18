-- Add starter pack to credit_packages table
INSERT INTO credit_packages (
    name, 
    slug, 
    description, 
    credits_amount, 
    price_cents, 
    stripe_price_id,
    is_active,
    is_bonus,
    sort_order
) VALUES (
    'Starter Pack',
    'starter',
    '5 interview sessions to experience our AI meeting analysis',
    5,
    2000,
    'price_1Rx6sBENIiMIEcZBl6uTFAab',
    true,
    false,
    0
) ON CONFLICT (slug) DO UPDATE SET
    stripe_price_id = EXCLUDED.stripe_price_id,
    updated_at = CURRENT_TIMESTAMP;

-- Verify the insertion
SELECT * FROM credit_packages WHERE slug = 'starter';
