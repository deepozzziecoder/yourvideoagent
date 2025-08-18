#!/bin/bash

# Create Trial Package for YourVideoAgent
# Creates a $20 one-time payment for 5 interview sessions

set -e

# Load Stripe API key from environment or use default for production
if [ -z "$STRIPE_API_KEY" ]; then
    export STRIPE_API_KEY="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"
fi

echo "🏗️  Creating Trial Package for YourVideoAgent..."

# Test connection
echo "Testing Stripe connection..."
stripe products list --limit=1 > /dev/null
echo "✅ Stripe connection successful"

echo ""
echo "Creating Trial Package product..."

# Create trial package product
echo "Creating Trial Package..."
stripe products create \
  --name="Trial Package" \
  --description="5 interview sessions to try YourVideoAgent's AI meeting analysis" \
  --metadata.type="trial_package" \
  --metadata.credits="5" \
  --metadata.is_trial="true" > trial_product.json

TRIAL_PRODUCT_ID=$(cat trial_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Trial Package price..."
stripe prices create \
  --product=$TRIAL_PRODUCT_ID \
  --unit-amount=2000 \
  --currency=usd \
  --metadata.credits="5" \
  --metadata.type="trial_package" > trial_price.json

TRIAL_PRICE_ID=$(cat trial_price.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

# Clean up temp files
rm -f trial_product.json trial_price.json

echo ""
echo "✅ Trial Package created successfully!"
echo ""
echo "📋 Trial Package Details:"
echo "   Product ID:  $TRIAL_PRODUCT_ID"
echo "   Price ID:    $TRIAL_PRICE_ID"
echo "   Amount:      \$20.00"
echo "   Credits:     5 interview sessions"

# Create SQL update script for trial package
cat > add_trial_package.sql << EOF
-- Add trial package to credit_packages table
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
    'Trial Package',
    'trial',
    '5 interview sessions to experience our AI meeting analysis',
    5,
    2000,
    '$TRIAL_PRICE_ID',
    true,
    false,
    0
) ON CONFLICT (slug) DO UPDATE SET
    stripe_price_id = EXCLUDED.stripe_price_id,
    updated_at = CURRENT_TIMESTAMP;

-- Verify the insertion
SELECT * FROM credit_packages WHERE slug = 'trial';
EOF

echo ""
echo "💾 Created SQL file: add_trial_package.sql"
echo ""
echo "🚀 To update your production database:"
echo "   scp -i '/Users/joshtheeuf/.ssh/yourfirststore-key' add_trial_package.sql ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com:/tmp/"
echo "   ssh -i '/Users/joshtheeuf/.ssh/yourfirststore-key' ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com 'sudo -u postgres psql yourvideoagent < /tmp/add_trial_package.sql'"

echo ""
echo "📝 Don't forget to:"
echo "   1. Update frontend code to use price ID: $TRIAL_PRICE_ID"
echo "   2. Update handlePlanSelect function to handle trial packages"
echo "   3. Test the trial package checkout flow"
echo ""
echo "🎉 Trial Package setup complete!"
