#!/bin/bash

# Test script to create a bot with shared email
# Make sure your backend is running on port 8080

echo "Testing shared email bot creation..."

curl -X POST http://localhost:8080/api/bot-config \
  -H "Content-Type: application/json" \
  -d '{
    "bot_name": "Support Bot",
    "bot_display_name": "Customer Support Assistant", 
    "bot_alias": "support",
    "use_shared_email": true,
    "shared_email_address": "bot@test.com",
    "email_password": "test-password",
    "email_provider": "gmail",
    "bot_instructions": "You are a customer support assistant.",
    "is_active": true
  }' \
  | jq .

echo -e "\n\nTesting bot retrieval..."
curl -X GET http://localhost:8080/api/bot-config | jq .
