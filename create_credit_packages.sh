#!/bin/bash

# Create just the credit packages for production
set -e
export STRIPE_API_KEY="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"

echo "🎯 Creating credit packages only..."

# Create credit packages
echo "Creating Small Credit Pack..."
stripe products create --name="Small Credit Pack" --description="10 additional interviews" > small_product.json
SMALL_ID=$(cat small_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

stripe prices create --product=$SMALL_ID --unit-amount=2500 --currency=usd > small_price.json
SMALL_PRICE=$(cat small_price.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Medium Credit Pack..."
stripe products create --name="Medium Credit Pack" --description="25 additional interviews" > medium_product.json
MEDIUM_ID=$(cat medium_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

stripe prices create --product=$MEDIUM_ID --unit-amount=5000 --currency=usd > medium_price.json
MEDIUM_PRICE=$(cat medium_price.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

echo "Creating Large Credit Pack..."
stripe products create --name="Large Credit Pack" --description="50 additional interviews" > large_product.json
LARGE_ID=$(cat large_product.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

stripe prices create --product=$LARGE_ID --unit-amount=8500 --currency=usd > large_price.json
LARGE_PRICE=$(cat large_price.json | grep '"id":' | head -1 | sed 's/.*"id": *"\([^"]*\)".*/\1/')

# Clean up temp files
rm -f *.json

echo ""
echo "✅ Credit packages created:"
echo "   Small Pack:  $SMALL_PRICE"
echo "   Medium Pack: $MEDIUM_PRICE" 
echo "   Large Pack:  $LARGE_PRICE"

# Update the cleanup script with correct price IDs
cat > update_credit_packages.sql << EOF
-- Update credit packages with production price IDs
UPDATE credit_packages 
SET stripe_price_id = '$SMALL_PRICE'
WHERE slug = 'small';

UPDATE credit_packages 
SET stripe_price_id = '$MEDIUM_PRICE'
WHERE slug = 'medium';

UPDATE credit_packages 
SET stripe_price_id = '$LARGE_PRICE'
WHERE slug = 'large';

-- Verify updates
SELECT slug, name, price_cents, stripe_price_id
FROM credit_packages
ORDER BY price_cents;
EOF

echo "💾 Created SQL file: update_credit_packages.sql"
echo ""
echo "🚀 To update your production database:"
echo "   scp -i '/Users/joshtheeuf/.ssh/yourfirststore-key' update_credit_packages.sql ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com:/tmp/"
echo "   ssh -i '/Users/joshtheeuf/.ssh/yourfirststore-key' ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com 'sudo -u postgres psql yourvideoagent < /tmp/update_credit_packages.sql'"
