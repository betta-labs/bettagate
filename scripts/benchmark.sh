#!/usr/bin/env bash
# BettaGate Enterprise AI Gateway Performance Benchmark Script
# Uses autocannon or wrk to measure QPS / throughput and P50/P90/P99 latency overhead.

set -e

TARGET_URL="${BG_GATEWAY_URL:-http://localhost:8080/v1/chat/completions}"
API_KEY="${BG_API_KEY:-bg-sk-your-app-api-key}"
CONCURRENCY="${CONCURRENCY:-100}"
DURATION="${DURATION:-30s}"

echo "==============================================================="
echo "BettaGate Enterprise AI Gateway Load Benchmark"
echo "Target URL  : ${TARGET_URL}"
echo "Concurrency : ${CONCURRENCY} connections"
echo "Duration    : ${DURATION}"
echo "==============================================================="

if command -v npx &> /dev/null; then
    echo "Running load test using autocannon..."
    npx -y autocannon \
        -c "${CONCURRENCY}" \
        -d "${DURATION}" \
        -m POST \
        -H "Authorization: Bearer ${API_KEY}" \
        -H "Content-Type: application/json" \
        -b '{"model":"gpt-4o","messages":[{"role":"user","content":"Benchmark ping"}]}' \
        "${TARGET_URL}"
elif command -v wrk &> /dev/null; then
    echo "Running load test using wrk..."
    wrk -t4 -c"${CONCURRENCY}" -d"${DURATION}" -s scripts/wrk_post.lua "${TARGET_URL}"
else
    echo "Error: Neither autocannon (npx) nor wrk is installed."
    echo "Please install autocannon: npm install -g autocannon"
    exit 1
fi
