#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L3.5 curl examples. A2A v1 JSON-RPC over HTTP; method names SendMessage / GetTask (kagent a2a-transports.md, a2a-go v2.7.0).
# Wire body produced by the a2a-go v2.7.0 types (we marshalled SendMessageRequest locally): message{messageId, role: ROLE_USER, parts:[{text}]}.
# NOT run against a gateway: the whole path is [UNVERIFIED].
# Env: GW (default http://localhost:3001), AGENT (namespace/name, default kagent/tools-demo), TOKEN (from ../L3.3-keycloak-authz/get-token.sh alice)
set -euo pipefail
GW="${GW:-http://localhost:3001}"; AGENT="${AGENT:-kagent/tools-demo}"; : "${TOKEN:?export TOKEN first}"

echo "== 1. Agent Card (no session is created)"
curl -sS "$GW/agents/$AGENT/.well-known/agent-card.json" -H "Authorization: Bearer $TOKEN" -H 'A2A-Version: 1.0' | jq '{name, supportedInterfaces}'

echo "== 2. SendMessage: omitting contextId creates a new Session"
curl -sS "$GW/agents/$AGENT" -H "Authorization: Bearer $TOKEN" -H 'A2A-Version: 1.0' -H 'Content-Type: application/json' -d '{
  "jsonrpc": "2.0", "id": "1", "method": "SendMessage",
  "params": { "message": { "messageId": "m-001", "role": "ROLE_USER", "parts": [ { "text": "Use get-sum to add 2 and 3." } ] } }
}' | jq .

echo "== 3. no token: expect 401 from the gateway"
curl -sS -o /dev/null -w '%{http_code}\n' "$GW/agents/$AGENT" -H 'A2A-Version: 1.0' -H 'Content-Type: application/json' -d '{}'
echo "(GetTask: same envelope, method GetTask, params {\"id\": \"<task id from step 2>\"})"
