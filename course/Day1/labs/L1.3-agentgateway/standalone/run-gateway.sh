#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# Lab helper: runs the agentgateway v1.7.0 standalone binary with config.yaml.
# [UNVERIFIED] how to obtain the binary: README lists the two candidate routes (release asset, build from tag).
# The binary path comes from AGW_BIN so no install location is assumed.
set -euo pipefail
: "${OPENAI_API_KEY:?export OPENAI_API_KEY first}"
: "${AGW_BIN:?set AGW_BIN to the agentgateway v1.7.0 binary}"
HERE="$(cd "$(dirname "$0")" && pwd)"
exec "$AGW_BIN" -f "$HERE/config.yaml"   # [UNVERIFIED] flag spelling: check "$AGW_BIN --help"
