#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Lab helper: curl test against the standalone gateway on localhost:4000. No key is sent by the client.
set -euo pipefail
BASE="${GATEWAY_URL:-http://localhost:4000}"
curl -sS "$BASE/v1/chat/completions" \
  -H 'content-type: application/json' \
  -d '{"model":"gpt-4.1-mini","messages":[{"role":"user","content":"Say hello in five words."}]}' \
  | jq -r '.choices[0].message.content // .'
