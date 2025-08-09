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
  echo "URL: $BASE_URL/$SHORT_CODE"
  REDIRECT_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" -L "$BASE_URL/$SHORT_CODE")
  echo "Redirect status: $REDIRECT_RESPONSE"
  
  echo ""
  echo "4. Verifying URL works before delete..."
  BEFORE_DELETE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/$SHORT_CODE")
  echo "Status before delete: $BEFORE_DELETE (should be 301 - redirect)"
  
  echo ""
  echo "5. Testing soft delete..."
  curl -s -X DELETE "$BASE_URL/api/v1/delete/$SHORT_CODE" \
    -H "Authorization: Bearer $API_KEY" | jq '.'
  
  echo ""
  echo "6. Verifying URL is deleted (should return 404)..."
  AFTER_DELETE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/$SHORT_CODE")
  echo "Status after delete: $AFTER_DELETE (should be 404 - not found)"
  
  if [ "$AFTER_DELETE" = "404" ]; then
    echo "✅ Soft delete working correctly!"
  else
    echo "❌ Soft delete verification failed - expected 404, got $AFTER_DELETE"
  fi

  echo ""
  echo "7. Testing domain whitelist (should return 403)..."
  DENY_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/shorten" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $API_KEY" \
    -d '{"url": "https://notallowed-domain.xyz/path"}')
  echo "Status for not allowed domain: $DENY_STATUS (expected 403)"
  if [ "$DENY_STATUS" = "403" ]; then
    echo "✅ Domain whitelist working correctly!"
  else
    echo "❌ Domain whitelist failed - expected 403, got $DENY_STATUS"
  fi
else
  echo "❌ Error: Could not create short URL"
fi

echo ""
echo "✅ Tests completed!" 