#!/bin/bash

# Simple Stripe Product Setup for Production
# Creates the basic subscription plans and prices

set -e
export STRIPE_API_KEY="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"

echo "🏗️  Creating Stripe products for YourVideoAgent..."

# Test connection
echo "Testing Stripe connection..."
stripe products list --limit=1 > /dev/null
echo "✅ Stripe connection successful"

echo ""
echo "Creating subscription plans..."

# Create products and get their IDs
echo "Creating Starter Plan..."
stripe products create --name="Starter Plan" --description="Perfect for small teams" > starter_product.json
STARTER_ID=$(cat starter_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Professional Plan..."
stripe products create --name="Professional Plan" --description="Advanced features for growing companies" > pro_product.json
PRO_ID=$(cat pro_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Enterprise Plan..."
stripe products create --name="Enterprise Plan" --description="Unlimited scale with premium support" > enterprise_product.json
ENTERPRISE_ID=$(cat enterprise_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo ""
echo "Creating prices..."

# Create prices for each plan
echo "Creating Starter prices..."
stripe prices create --product=$STARTER_ID --unit-amount=7500 --currency=usd --recurring.interval=month > starter_monthly.json
STARTER_MONTHLY=$(cat starter_monthly.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

stripe prices create --product=$STARTER_ID --unit-amount=75000 --currency=usd --recurring.interval=year > starter_yearly.json
STARTER_YEARLY=$(cat starter_yearly.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Professional prices..."
stripe prices create --product=$PRO_ID --unit-amount=19900 --currency=usd --recurring.interval=month > pro_monthly.json
PRO_MONTHLY=$(cat pro_monthly.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

stripe prices create --product=$PRO_ID --unit-amount=199000 --currency=usd --recurring.interval=year > pro_yearly.json
PRO_YEARLY=$(cat pro_yearly.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Enterprise prices..."
stripe prices create --product=$ENTERPRISE_ID --unit-amount=49900 --currency=usd --recurring.interval=month > enterprise_monthly.json
ENTERPRISE_MONTHLY=$(cat enterprise_monthly.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

stripe prices create --product=$ENTERPRISE_ID --unit-amount=499000 --currency=usd --recurring.interval=year > enterprise_yearly.json
ENTERPRISE_YEARLY=$(cat enterprise_yearly.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

# Clean up temp files
rm -f *.json

echo ""
echo "✅ All products and prices created successfully!"
echo ""
echo "📋 Price IDs:"
echo "   Starter Monthly:      $STARTER_MONTHLY"
echo "   Starter Yearly:       $STARTER_YEARLY"
echo "   Professional Monthly: $PRO_MONTHLY"
echo "   Professional Yearly:  $PRO_YEARLY"
echo "   Enterprise Monthly:   $ENTERPRISE_MONTHLY"
echo "   Enterprise Yearly:    $ENTERPRISE_YEARLY"

# Create SQL update script
cat > update_stripe_prices.sql << EOF
-- Update subscription plans with production Stripe price IDs
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = '$STARTER_MONTHLY',
    stripe_yearly_price_id = '$STARTER_YEARLY'
WHERE slug = 'starter';

UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = '$PRO_MONTHLY',
    stripe_yearly_price_id = '$PRO_YEARLY'
WHERE slug = 'professional';

UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = '$ENTERPRISE_MONTHLY', 
    stripe_yearly_price_id = '$ENTERPRISE_YEARLY'
WHERE slug = 'enterprise';

-- Verify updates
SELECT slug, name, monthly_price_cents, stripe_monthly_price_id, stripe_yearly_price_id 
FROM subscription_plans 
ORDER BY monthly_price_cents;
EOF

echo ""
echo "💾 Created SQL file: update_stripe_prices.sql"
echo ""
echo "🚀 To update your production database:"
echo "   scp -i '/Users/joshtheeuf/.ssh/yourfirststore-key' update_stripe_prices.sql ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com:/tmp/"
echo "   ssh -i '/Users/joshtheeuf/.ssh/yourfirststore-key' ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com 'sudo -u postgres psql yourvideoagent < /tmp/update_stripe_prices.sql'"
echo ""
echo "🎉 Stripe setup complete!"
