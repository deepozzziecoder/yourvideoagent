#!/bin/bash

# Test script for Recall.ai Bot Creation
# This script calls the Recall.ai API directly to create a bot for a Google Meet

set -e  # Exit on any error

echo "🤖 Testing Recall.ai Bot Creation"
echo "=================================="

# Configuration
MEETING_URL="https://meet.google.com/ymm-dqrx-gax"
SESSION_ID="test-session-$(date +%s)"

# Load environment variables
if [ -f "backend/.env" ]; then
    echo "📁 Loading environment from backend/cmd/server/.env..."
    set -a  # automatically export all variables
    source backend/cmd/server/.env
    set +a  # turn off automatic export
else
    echo "❌ No .env file found in backend/ directory"
    exit 1
fi

# Check if RECALL_API_KEY is set
if [ -z "$RECALL_API_KEY" ]; then
    echo "❌ RECALL_API_KEY environment variable is not set"
    exit 1
fi

echo "✅ RECALL_API_KEY found: ${RECALL_API_KEY:0:10}..."
echo "🔗 Meeting URL: $MEETING_URL"
echo "🆔 Session ID: $SESSION_ID"
echo ""

# Test 1: Check Recall.ai API connectivity
echo "🔌 Test 1: Testing Recall.ai API connectivity..."

# Use the correct endpoint provided by Recall.ai documentation
API_ENDPOINT="https://us-west-2.recall.ai/api/v1/bot/"

echo "🔍 Testing endpoint: $API_ENDPOINT"
response=$(curl -s -w "%{http_code}" -o /tmp/recall_test.json \
    -H "Authorization: Token $RECALL_API_KEY" \
    -H "Content-Type: application/json" \
    "$API_ENDPOINT")

http_code="${response: -3}"
echo "   HTTP Response: $http_code"

if [ "$http_code" -eq 200 ] || [ "$http_code" -eq 405 ]; then
    echo "✅ Recall.ai API endpoint is accessible (GET might not be allowed, but endpoint exists)"
elif [ "$http_code" -eq 401 ]; then
    echo "❌ Authentication failed - check your RECALL_API_KEY"
    cat /tmp/recall_test.json
    exit 1
else
    echo "⚠️  Unexpected response code: $http_code"
    echo "Response:"
    cat /tmp/recall_test.json
fi

# Test 2: Create bot payload
echo ""
echo "🚀 Test 2: Creating bot for Google Meet..."

# Create the JSON payload for bot creation
cat > /tmp/bot_payload.json << EOF
{
    "meeting_url": "$MEETING_URL",
    "bot_name": "YourVideoAgent Bot",
    "recording_config": {
        "override_recording_start_delay_seconds": 0
    }
}
EOF

echo "📋 Bot payload:"
cat /tmp/bot_payload.json | jq '.' 2>/dev/null || cat /tmp/bot_payload.json
echo ""

# Test 3: Send bot creation request
echo "📡 Test 3: Sending bot creation request..."
echo "🎯 Using endpoint: $API_ENDPOINT"

response=$(curl -s -w "%{http_code}" -o /tmp/bot_response.json \
    -X POST \
    -H "Authorization: Token $RECALL_API_KEY" \
    -H "Content-Type: application/json" \
    -d @/tmp/bot_payload.json \
    "$API_ENDPOINT")

http_code="${response: -3}"
echo "📊 HTTP Response Code: $http_code"

if [ "$http_code" -eq 201 ] || [ "$http_code" -eq 200 ]; then
    echo "✅ Bot creation successful!"
    
    # Parse response
    if command -v jq >/dev/null 2>&1; then
        BOT_ID=$(cat /tmp/bot_response.json | jq -r '.id')
        BOT_STATUS=$(cat /tmp/bot_response.json | jq -r '.status')
        
        echo "🆔 Bot ID: $BOT_ID"
        echo "📊 Bot Status: $BOT_STATUS"
        echo ""
        echo "📋 Full Response:"
        cat /tmp/bot_response.json | jq '.'
    else
        echo "📋 Raw Response (install jq for pretty formatting):"
        cat /tmp/bot_response.json
        
        # Try to extract bot ID without jq
        BOT_ID=$(grep -o '"id":"[^"]*"' /tmp/bot_response.json | cut -d'"' -f4)
        echo "🆔 Bot ID: $BOT_ID"
    fi
    
    # Test 4: Monitor bot status
    if [ ! -z "$BOT_ID" ] && [ "$BOT_ID" != "null" ]; then
        echo ""
        echo "👀 Test 4: Monitoring bot status..."
        for i in {1..6}; do
            echo "🔍 Status check $i/6..."
            
            # Use the correct endpoint for getting bot status
            STATUS_ENDPOINT="https://us-west-2.recall.ai/api/v1/bot/$BOT_ID"
            status_response=$(curl -s -w "%{http_code}" -o /tmp/bot_status.json \
                -H "Authorization: Token $RECALL_API_KEY" \
                "$STATUS_ENDPOINT")
            
            status_code="${status_response: -3}"
            if [ "$status_code" -eq 200 ]; then
                if command -v jq >/dev/null 2>&1; then
                    current_status=$(cat /tmp/bot_status.json | jq -r '.status')
                    echo "📊 Current Status: $current_status"
                    
                    if [ "$current_status" = "in_call" ] || [ "$current_status" = "in_meeting" ]; then
                        echo "🎉 Bot successfully joined the meeting!"
                        break
                    fi
                else
                    echo "📊 Status response:"
                    cat /tmp/bot_status.json
                fi
            else
                echo "❌ Status check failed with code: $status_code"
            fi
            
            if [ $i -lt 6 ]; then
                echo "⏳ Waiting 10 seconds..."
                sleep 10
            fi
        done
    fi
    
else
    echo "❌ Bot creation failed with HTTP code: $http_code"
    echo "Response:"
    cat /tmp/bot_response.json
    exit 1
fi

echo ""
echo "🎉 Test Complete!"
echo "💡 Check your Google Meet at $MEETING_URL to see if the bot joined!"

# Cleanup
rm -f /tmp/recall_test.json /tmp/bot_payload.json /tmp/bot_response.json /tmp/bot_status.json
