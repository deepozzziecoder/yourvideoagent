#!/bin/bash

# Setup Production Stripe Products and Prices
# This script creates products and prices in Stripe production environment

set -e

# Configuration
STRIPE_SECRET_KEY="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"
SERVER="ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com"
SSH_KEY="/Users/joshtheeuf/.ssh/yourfirststore-key"

echo "🏗️  Setting up Stripe products in PRODUCTION environment"
echo "⚠️   This will create real products and prices in Stripe Live mode"
read -p "Are you sure you want to continue? (yes/no): " confirm

if [ "$confirm" != "yes" ]; then
    echo "Operation cancelled."
    exit 1
fi

# Check if Stripe CLI is installed
if ! command -v stripe &> /dev/null; then
    echo "❌ Stripe CLI is not installed. Please install it first:"
    echo "   https://stripe.com/docs/stripe-cli"
    echo "   Or run: brew install stripe/stripe-cli/stripe"
    exit 1
fi

echo "🔧 Configuring Stripe CLI for production..."
# Set the API key for this session
export STRIPE_API_KEY=$STRIPE_SECRET_KEY

echo "📦 Creating Stripe products and prices..."

# Create Starter Plan Product
echo "Creating Starter plan..."
echo "Running: stripe products create --name='Starter Plan' --description='Perfect for small teams getting started with AI interviews'"

# First, let's see what the raw output looks like
STRIPE_OUTPUT=$(stripe products create \
    --name="Starter Plan" \
    --description="Perfect for small teams getting started with AI interviews" \
    --metadata="slug=starter" \
    --api-key=$STRIPE_SECRET_KEY 2>&1)

echo "Raw Stripe CLI output:"
echo "$STRIPE_OUTPUT"

# Try to parse the ID
STARTER_PRODUCT=$(echo "$STRIPE_OUTPUT" | grep -o '"id": *"[^"]*"' | head -1 | sed 's/"id": *"\([^"]*\)"/\1/')

if [ -z "$STARTER_PRODUCT" ]; then
    echo "❌ Failed to create Starter product or parse response"
    echo "Full output: $STRIPE_OUTPUT"
    exit 1
fi

echo "✅ Starter product created: $STARTER_PRODUCT"

# Create Starter Prices
STARTER_MONTHLY=$(stripe prices create \
    --product=$STARTER_PRODUCT \
    --unit-amount=7500 \
    --currency=usd \
    --recurring="interval=month" \
    --metadata="plan=starter,billing=monthly" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

STARTER_YEARLY=$(stripe prices create \
    --product=$STARTER_PRODUCT \
    --unit-amount=75000 \
    --currency=usd \
    --recurring="interval=year" \
    --metadata="plan=starter,billing=yearly" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

echo "✅ Starter prices created: Monthly=$STARTER_MONTHLY, Yearly=$STARTER_YEARLY"

# Create Professional Plan Product
echo "Creating Professional plan..."
PROFESSIONAL_PRODUCT=$(stripe products create \
    --name="Professional Plan" \
    --description="Advanced features for growing companies" \
    --metadata="slug=professional" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

# Create Professional Prices
PROFESSIONAL_MONTHLY=$(stripe prices create \
    --product=$PROFESSIONAL_PRODUCT \
    --unit-amount=19900 \
    --currency=usd \
    --recurring="interval=month" \
    --metadata="plan=professional,billing=monthly" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

PROFESSIONAL_YEARLY=$(stripe prices create \
    --product=$PROFESSIONAL_PRODUCT \
    --unit-amount=199000 \
    --currency=usd \
    --recurring="interval=year" \
    --metadata="plan=professional,billing=yearly" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

echo "✅ Professional prices created: Monthly=$PROFESSIONAL_MONTHLY, Yearly=$PROFESSIONAL_YEARLY"

# Create Enterprise Plan Product
echo "Creating Enterprise plan..."
ENTERPRISE_PRODUCT=$(stripe products create \
    --name="Enterprise Plan" \
    --description="Unlimited scale with premium support" \
    --metadata="slug=enterprise" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

# Create Enterprise Prices
ENTERPRISE_MONTHLY=$(stripe prices create \
    --product=$ENTERPRISE_PRODUCT \
    --unit-amount=49900 \
    --currency=usd \
    --recurring="interval=month" \
    --metadata="plan=enterprise,billing=monthly" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

ENTERPRISE_YEARLY=$(stripe prices create \
    --product=$ENTERPRISE_PRODUCT \
    --unit-amount=499000 \
    --currency=usd \
    --recurring="interval=year" \
    --metadata="plan=enterprise,billing=yearly" \
    --api-key=$STRIPE_SECRET_KEY \
    --format=json | jq -r '.id')

echo "✅ Enterprise prices created: Monthly=$ENTERPRISE_MONTHLY, Yearly=$ENTERPRISE_YEARLY"

# Create Credit Packages Products
echo "Creating credit packages..."

# Small Pack
SMALL_PACK_PRODUCT=$(stripe products create 
    --name="Small Credit Pack" 
    --description="10 additional interviews" 
    --metadata="slug=small" 
    --api-key=$STRIPE_SECRET_KEY 
    --format=json | jq -r '.id')

SMALL_PACK_PRICE=$(stripe prices create 
    --product=$SMALL_PACK_PRODUCT 
    --unit-amount=2500 
    --currency=usd 
    --metadata="credits=10" 
    --api-key=$STRIPE_SECRET_KEY 
    --format=json | jq -r '.id')

# Medium Pack
MEDIUM_PACK_PRODUCT=$(stripe products create 
    --name="Medium Credit Pack" 
    --description="25 additional interviews" 
    --metadata="slug=medium" 
    --api-key=$STRIPE_SECRET_KEY 
    --format=json | jq -r '.id')

MEDIUM_PACK_PRICE=$(stripe prices create 
    --product=$MEDIUM_PACK_PRODUCT 
    --unit-amount=5000 
    --currency=usd 
    --metadata="credits=25" 
    --api-key=$STRIPE_SECRET_KEY 
    --format=json | jq -r '.id')

# Large Pack
LARGE_PACK_PRODUCT=$(stripe products create 
    --name="Large Credit Pack" 
    --description="50 additional interviews" 
    --metadata="slug=large" 
    --api-key=$STRIPE_SECRET_KEY 
    --format=json | jq -r '.id')

LARGE_PACK_PRICE=$(stripe prices create 
    --product=$LARGE_PACK_PRODUCT 
    --unit-amount=8500 
    --currency=usd 
    --metadata="credits=50" 
    --api-key=$STRIPE_SECRET_KEY 
    --format=json | jq -r '.id')

echo "✅ Credit packages created: Small=$SMALL_PACK_PRICE, Medium=$MEDIUM_PACK_PRICE, Large=$LARGE_PACK_PRICE"

echo ""
echo "✅ Stripe products and prices created successfully!"
echo ""
echo "📋 Price IDs created:"
echo "   Starter Monthly:      $STARTER_MONTHLY"
echo "   Starter Yearly:       $STARTER_YEARLY"
echo "   Professional Monthly: $PROFESSIONAL_MONTHLY"
echo "   Professional Yearly:  $PROFESSIONAL_YEARLY"
echo "   Enterprise Monthly:   $ENTERPRISE_MONTHLY"
echo "   Enterprise Yearly:    $ENTERPRISE_YEARLY"
echo ""
echo "   Small Pack:           $SMALL_PACK_PRICE"
echo "   Medium Pack:          $MEDIUM_PACK_PRICE"
echo "   Large Pack:           $LARGE_PACK_PRICE"
echo ""

# Create SQL script to update database
cat > add_production_stripe_prices.sql << EOF
-- Update production Stripe price IDs
-- Generated by setup_production_stripe.sh on $(date)

-- Update Starter plan with production price IDs
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = '$STARTER_MONTHLY',
    stripe_yearly_price_id = '$STARTER_YEARLY'
WHERE slug = 'starter';

-- Update Professional plan with production price IDs  
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = '$PROFESSIONAL_MONTHLY',
    stripe_yearly_price_id = '$PROFESSIONAL_YEARLY'
WHERE slug = 'professional';

-- Update Enterprise plan with production price IDs
UPDATE subscription_plans 
SET 
    stripe_monthly_price_id = '$ENTERPRISE_MONTHLY', 
    stripe_yearly_price_id = '$ENTERPRISE_YEARLY'
WHERE slug = 'enterprise';

-- Update credit packages with production price IDs
UPDATE credit_packages 
SET stripe_price_id = '$SMALL_PACK_PRICE'
WHERE slug = 'small';

UPDATE credit_packages 
SET stripe_price_id = '$MEDIUM_PACK_PRICE'
WHERE slug = 'medium';

UPDATE credit_packages 
SET stripe_price_id = '$LARGE_PACK_PRICE'
WHERE slug = 'large';

-- Verify the updates
SELECT 'Subscription Plans:' as table_name;
SELECT slug, name, monthly_price_cents, yearly_price_cents, stripe_monthly_price_id, stripe_yearly_price_id 
FROM subscription_plans 
ORDER BY monthly_price_cents;

SELECT 'Credit Packages:' as table_name;
SELECT slug, name, price_cents, stripe_price_id
FROM credit_packages
ORDER BY price_cents;
EOF

echo "💾 Created SQL file: add_production_stripe_prices.sql"
echo ""
echo "🚀 Next steps:"
echo "   1. Copy the SQL file to your server and run it:"
echo "      scp -i $SSH_KEY add_production_stripe_prices.sql $SERVER:/tmp/"
echo "      ssh -i $SSH_KEY $SERVER 'sudo -u postgres psql yourvideoagent < /tmp/add_production_stripe_prices.sql'"
echo ""
echo "   2. Or run the SQL directly on your production database"
echo ""
echo "   3. Set up Stripe webhook endpoint at: https://yourvideoagent.com/api/stripe/webhook"
echo "   4. Update STRIPE_WEBHOOK_SECRET in your backend .env with the webhook secret"

# Optionally upload and run the SQL automatically
read -p "Would you like to automatically update the production database? (yes/no): " update_db

if [ "$update_db" = "yes" ]; then
    echo "📤 Uploading SQL file to server..."
    scp -i "$SSH_KEY" add_production_stripe_prices.sql $SERVER:/tmp/
    
    echo "🗄️  Updating production database..."
    ssh -i "$SSH_KEY" $SERVER "sudo -u postgres psql yourvideoagent < /tmp/add_production_stripe_prices.sql"
    
    echo "✅ Database updated successfully!"
fi

echo ""
echo "🎉 Production Stripe setup complete!"
