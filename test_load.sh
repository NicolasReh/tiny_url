#!/usr/bin/env bash
set -euo pipefail

# Configuration via environment variables with defaults
API_BASE_URL="${API_BASE_URL:-http://127.0.0.1:3000}"
SHORTEN_ENDPOINT="${SHORTEN_ENDPOINT:-/api/v1/shorten}"
TARGET_URL="${TARGET_URL:-http://localhost:8080}"
API_KEY="${API_KEY:-your-secret-api-key-here}"

# Load parameters for hey (defaults match the requested values)
HEY_METHOD="${HEY_METHOD:-GET}"
QPS="${QPS:-100}"
DURATION="${DURATION:-1m}"
CONCURRENCY="${CONCURRENCY:-5}"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Error: '$1' is required but not installed or not in PATH." >&2
    exit 1
  fi
}

require_cmd curl
require_cmd jq
require_cmd hey

echo "Creating short_url for: ${TARGET_URL}"
create_resp=$(curl -s -X POST "${API_BASE_URL}${SHORTEN_ENDPOINT}" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${API_KEY}" \
  -d "{\"url\": \"${TARGET_URL}\"}")

# JSON response validation
if ! echo "${create_resp}" | jq -e . >/dev/null 2>&1; then
  echo "Error: response is not valid JSON:" >&2
  echo "${create_resp}" >&2
  exit 1
fi

short_code=$(echo "${create_resp}" | jq -r '.short_code // empty')
short_url=$(echo "${create_resp}" | jq -r '.short_url // empty')
original_url=$(echo "${create_resp}" | jq -r '.original_url // empty')

if [[ -z "${short_code}" ]]; then
  echo "Error: could not extract 'short_code' from the response:" >&2
  echo "${create_resp}" >&2
  exit 1
fi

echo "short_url: ${short_url:-N/A}"
echo "original_url: ${original_url:-N/A}"
echo "short_code: ${short_code}"

target_url_for_hey="${API_BASE_URL}/${short_code}"

echo "Running load test with hey: ${HEY_METHOD} ${target_url_for_hey} (q=${QPS}, z=${DURATION}, c=${CONCURRENCY})"
hey -m "${HEY_METHOD}" -q "${QPS}" -z "${DURATION}" -c "${CONCURRENCY}" "${target_url_for_hey}"


