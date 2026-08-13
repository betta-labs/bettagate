#!/usr/bin/env bash
# Quickstart cURL commands for BettaGate Enterprise AI Gateway

GATEWAY_URL="${BG_GATEWAY_URL:-http://localhost:8080/v1}"
API_KEY="${BG_API_KEY:-bg-sk-your-app-api-key}"

echo "1. List Available Models (/v1/models):"
curl -s "${GATEWAY_URL}/models" \
  -H "Authorization: Bearer ${API_KEY}" | jq .

echo ""
echo "2. Non-Streaming Chat Completion (/v1/chat/completions):"
curl -s "${GATEWAY_URL}/chat/completions" \
  -H "Authorization: Bearer ${API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o",
    "messages": [
      {"role": "system", "content": "You are a helpful assistant."},
      {"role": "user", "content": "What is BettaGate?"}
    ]
  }' | jq .

echo ""
echo "3. Streaming SSE Chat Completion (/v1/chat/completions):"
curl -N "${GATEWAY_URL}/chat/completions" \
  -H "Authorization: Bearer ${API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "deepseek-chat",
    "stream": true,
    "messages": [
      {"role": "user", "content": "Count from 1 to 3."}
    ]
  }'

echo ""
echo "4. Text Embeddings (/v1/embeddings):"
curl -s "${GATEWAY_URL}/embeddings" \
  -H "Authorization: Bearer ${API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "text-embedding-3-small",
    "input": "BettaGate enterprise AI gateway"
  }' | jq .
