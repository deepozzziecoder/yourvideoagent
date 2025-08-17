#!/bin/bash

# Test script for bot alias system
BASE_URL="https://1f62f1746ec2.ngrok-free.app"

echo "🧪 Testing Bot Alias System"
echo "================================"

# 1. Test creating a bot with shared email
echo "1. Creating bot with shared email alias..."
curl -X POST "${BASE_URL}/api/bot-configurations" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "bot_name": "Support Assistant",
    "bot_display_name": "AI Support Bot", 
    "bot_purpose": "support",
    "bot_alias": "support",
    "shared_email_address": "bot@yourdomain.com",
    "use_shared_email": true,
    "email_provider": "gmail",
    "email_username": "bot@yourdomain.com",
    "email_password": "your_app_password",
    "imap_host": "imap.gmail.com",
    "imap_port": 993,
    "imap_use_ssl": true,
    "smtp_host": "smtp.gmail.com", 
    "smtp_port": 587,
    "smtp_use_ssl": false,
    "auto_join_meetings": true,
    "email_check_interval_minutes": 5
  }'

echo -e "\n\n2. Getting all bots to verify creation..."
curl -X GET "${BASE_URL}/api/bot-configurations" \
  -H "Authorization: Bearer YOUR_TOKEN"

echo -e "\n\n3. Testing bot alias lookup..."
# This would be used internally when an email arrives at bot+support@yourdomain.com
curl -X GET "${BASE_URL}/api/bot-configurations/alias/support" \
  -H "Authorization: Bearer YOUR_TOKEN"

echo -e "\n\nTesting complete!"
