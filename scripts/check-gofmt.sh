#!/usr/bin/env bash
# Fails when any Go file (outside web/) is not gofmt-formatted.
# Mirrors the CI Gofmt check (.github/workflows/ci.yml).
set -euo pipefail

files=$(find . -name '*.go' -not -path './web/*')
unformatted=$(gofmt -l $files)
if [ -n "$unformatted" ]; then
  echo "Unformatted files (run 'make fmt' to fix):"
  echo "$unformatted"
  exit 1
fi
