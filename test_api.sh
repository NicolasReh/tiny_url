#!/bin/bash

echo "🧪 Testing TinyURL Service API"
echo "================================"

BASE_URL="http://localhost:3000"

echo ""
echo "1. Testing health endpoint..."
curl -s "$BASE_URL/health" | jq '.'

echo ""
echo "2. Creating short URL..."
RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/shorten" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.google.com/search?q=golang+fiber+framework"}')

echo "$RESPONSE" | jq '.'

# Extract short code for next tests
SHORT_CODE=$(echo "$RESPONSE" | jq -r '.short_code')

if [ "$SHORT_CODE" != "null" ] && [ "$SHORT_CODE" != "" ]; then
  echo ""
  echo "3. Testing redirect (should redirect to Google)..."
  echo "Short code: $SHORT_CODE"
  echo "Try: curl -L $BASE_URL/$SHORT_CODE"
  
  echo ""
  echo "4. Getting URL statistics..."
  curl -s "$BASE_URL/api/v1/stats/$SHORT_CODE" | jq '.'
else
  echo "❌ Error: Could not create short URL"
fi

echo ""
echo "✅ Tests completed!" 