#!/bin/bash

# Clean up yearly pricing and hardcoded price IDs
# This script removes yearly billing support and updates hardcoded price IDs

set -e

echo "🧹 Cleaning up yearly pricing and hardcoded price IDs..."

# 1. First, let's create a SQL script to remove yearly pricing from database
cat > remove_yearly_pricing.sql << 'EOF'
-- Remove yearly pricing support and update with production price IDs

-- Remove yearly pricing columns from subscription_plans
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

-- Update credit packages with production price IDs
UPDATE credit_packages 
SET stripe_price_id = 'price_1Rx56KENIiMIEcZBAmIWOL33'
WHERE slug = 'small';

UPDATE credit_packages 
SET stripe_price_id = 'price_1Rx56LENIiMIEcZB5VJqMN2T'
WHERE slug = 'medium';

UPDATE credit_packages 
SET stripe_price_id = 'price_1Rx56MENIiMIEcZBtyUkOp4R'
WHERE slug = 'large';

-- Verify the updates
SELECT 'Subscription Plans:' as table_name;
SELECT slug, name, monthly_price_cents, stripe_monthly_price_id
FROM subscription_plans 
ORDER BY monthly_price_cents;

SELECT 'Credit Packages:' as table_name;
SELECT slug, name, price_cents, stripe_price_id
FROM credit_packages
ORDER BY price_cents;
EOF

echo "💾 Created SQL cleanup script: remove_yearly_pricing.sql"

# 2. Show the files that need to be updated
echo ""
echo "📋 Files that need manual updates to remove yearly pricing:"
echo ""
echo "Backend files to update:"
echo "  - backend/internal/services/auth_service.go (remove yearly billing logic)"
echo "  - backend/internal/handlers/auth_handler.go (remove yearly validation)"
echo "  - backend/internal/handlers/stripe_handler.go (update hardcoded price IDs)"
echo "  - backend/internal/services/billing_service.go (remove yearly fields)"
echo ""
echo "Database schema files:"
echo "  - backend/schema/007_credits_and_billing.sql (remove yearly_price_cents, stripe_yearly_price_id)"
echo ""
echo "Frontend files (if any yearly options exist):"
echo "  - Check frontend/src/**/* for any yearly billing toggles"
echo ""

# 3. Show current hardcoded price IDs that need updating
echo "❌ Hardcoded price IDs found that need updating:"
echo "   In stripe_handler.go:"
echo "     - price_1Rvsq4E0n991lkICx8pZhedG (old Starter) → price_1Rx56EENIiMIEcZBVnJ6QYSJ"
echo "     - price_1RvsqUE0n991lkIC4Q576ys2 (old Professional) → price_1Rx56GENIiMIEcZBttFV5nGq"
echo ""

# 4. Upload and run the SQL
read -p "Would you like to update the production database now? (yes/no): " update_db

if [ "$update_db" = "yes" ]; then
    echo "📤 Uploading SQL file to server..."
    scp -i "/Users/joshtheeuf/.ssh/yourfirststore-key" remove_yearly_pricing.sql ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com:/tmp/
    
    echo "🗄️  Updating production database..."
    ssh -i "/Users/joshtheeuf/.ssh/yourfirststore-key" ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com "sudo -u postgres psql yourvideoagent < /tmp/remove_yearly_pricing.sql"
    
    echo "✅ Database updated successfully!"
fi

echo ""
echo "🎯 Next steps:"
echo "1. Update hardcoded price IDs in stripe_handler.go"
echo "2. Remove yearly billing logic from auth services"  
echo "3. Remove yearly fields from database schema"
echo "4. Test the subscription flow"
echo ""
echo "🚨 Important: The yearly prices we created in Stripe should be archived/deactivated"
