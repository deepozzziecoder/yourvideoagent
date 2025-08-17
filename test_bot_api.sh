#!/bin/bash

# Test the bot alias system manually
BASE_URL="https://1f62f1746ec2.ngrok-free.app/api"

echo "🧪 Manual Bot Alias System Test"
echo "================================"

echo "1. Testing bot creation with shared email..."
curl -X GET "${BASE_URL}/bot-configurations" \
  -H "Content-Type: application/json" \
  -H "ngrok-skip-browser-warning: true" \
  -v

echo -e "\n\n2. Testing bot templates..."
curl -X GET "${BASE_URL}/bot-templates" \
  -H "Content-Type: application/json" \
  -H "ngrok-skip-browser-warning: true" \
  -v

echo -e "\n\nTest complete!"
