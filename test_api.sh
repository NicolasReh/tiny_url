#!/bin/bash

echo "🧪 Testing TinyURL Service API"
echo "================================"

BASE_URL="http://localhost:3000"
API_KEY="your-secret-api-key-here"

echo ""
echo "1. Testing health endpoint..."
curl -s "$BASE_URL/health" | jq '.'

echo ""
echo "2. Creating short URL..."
RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/shorten" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"url": "https://www.google.com/search?q=golang+fiber+framework"}')

echo "$RESPONSE" | jq '.'

SHORT_CODE=$(echo "$RESPONSE" | jq -r '.short_code')

if [ "$SHORT_CODE" != "null" ] && [ "$SHORT_CODE" != "" ]; then
  echo ""
  echo "3. Testing redirect (should redirect to Google)..."
  echo "Short code: $SHORT_CODE"
  echo "Try: curl -L $BASE_URL/$SHORT_CODE"
  
  echo ""
  echo "4. Getting URL statistics..."
  curl -s "$BASE_URL/api/v1/stats/$SHORT_CODE" | jq '.'
  
  echo ""
  echo "5. Testing soft delete..."
  curl -s -X DELETE "$BASE_URL/api/v1/delete/$SHORT_CODE" \
    -H "Authorization: Bearer $API_KEY" | jq '.'
  
  echo ""
  echo "6. Verifying URL is deleted (should return 404)..."
  curl -s "$BASE_URL/api/v1/stats/$SHORT_CODE" | jq '.'
  
  echo ""
  echo "7. Testing redirect after delete (should return 404)..."
  curl -s "$BASE_URL/$SHORT_CODE" | jq '.'
else
  echo "❌ Error: Could not create short URL"
fi

echo ""
echo "✅ Tests completed!" 