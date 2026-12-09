#!/usr/bin/env bash
# Lab helper: runs the agentgateway v1.8.1 standalone binary with config.yaml.
# The binary path comes from AGW_BIN so no install location is assumed.
set -euo pipefail
: "${OPENAI_API_KEY:?export OPENAI_API_KEY first}"
: "${AGW_BIN:?set AGW_BIN to the agentgateway v1.8.1 binary}"
HERE="$(cd "$(dirname "$0")" && pwd)"
exec "$AGW_BIN" -f "$HERE/config.yaml"
