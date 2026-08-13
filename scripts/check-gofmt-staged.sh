#!/usr/bin/env bash
# Pre-commit check: fails when any staged Go file (outside web/) is not
# gofmt-formatted. Only touches staged files so WIP changes stay out of scope.
set -euo pipefail

files=$(git diff --cached --name-only --diff-filter=ACMR -- '*.go' | grep -v '^web/' || true)
if [ -z "$files" ]; then
  exit 0
fi

unformatted=$(gofmt -l $files)
if [ -n "$unformatted" ]; then
  echo "Unformatted staged files (run 'gofmt -w <file>' then re-add):"
  echo "$unformatted"
  exit 1
fi
