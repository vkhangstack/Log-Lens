#!/usr/bin/env bash
# dev.sh — Run loglens in development mode via `go run`.
# All arguments are forwarded directly to the CLI.
#
# Usage:
#   ./scripts/dev.sh view testdata/sample.log
#   ./scripts/dev.sh stats testdata/sample.log
#   ./scripts/dev.sh trace testdata/sample.log --user-id user-abc-123
#   ./scripts/dev.sh follow testdata/sample.log --compact

set -euo pipefail

cd "$(dirname "$0")/.."

if [[ $# -eq 0 ]]; then
  go run . --help
  exit 0
fi

exec go run . "$@"
