#!/usr/bin/env bash
set -euo pipefail

echo "Starting BettaGate development server..."
go run ./cmd/bettagate/main.go
