#!/usr/bin/env bash
set -euo pipefail

echo "Generating code assets (Wire, OpenAPI, etc.)..."
if command -v wire &> /dev/null; then
    wire ./internal/app
fi
