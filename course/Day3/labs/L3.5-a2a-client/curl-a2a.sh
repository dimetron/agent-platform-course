#!/usr/bin/env bash
# L3.5 curl examples. A2A v1 JSON-RPC over HTTP; method names SendMessage / GetTask (kagent a2a-transports.md, a2a-go v2.7.0).
# Wire body produced by the a2a-go v2.7.0 types (we marshalled SendMessageRequest locally): message{messageId, role: ROLE_USER, parts:[{text}]}.
# Ran 2026-12-13 straight at the kagent controller (GW=http://localhost:8083 behind kubectl port-forward): the Platform
# has no A2A route on agentgateway, and the controller in insecure mode checks no token. Through a gateway: not run.
# Env: GW (default http://localhost:8083), AGENT (namespace/name, default kagent/tools-demo), TOKEN (from ../L3.3-keycloak-authz/get-token.sh alice)
set -euo pipefail
GW="${GW:-http://localhost:8083}"; AGENT="${AGENT:-kagent/tools-demo}"; : "${TOKEN:?export TOKEN first}"
# VKEY: a virtual key of the Platform's gateway (header x-api-key), needed when GW is the gateway and not the controller.
K=(); [ -z "${VKEY:-}" ] || K=(-H "x-api-key: $VKEY")

echo "== 1. Agent Card (no session is created)"
curl -sS "$GW/agents/$AGENT/.well-known/agent-card.json" "${K[@]}" -H "Authorization: Bearer $TOKEN" -H 'A2A-Version: 1.0' | jq '{name, interfaces: [.supportedInterfaces[] | "\(.protocolBinding) \(.url)"]}'

# The messageId is new at every run: kagent answers a repeated id with the task it already has.
echo "== 2. SendMessage: omitting contextId creates a new Session"
curl -sS "$GW/agents/$AGENT" "${K[@]}" -H "Authorization: Bearer $TOKEN" -H 'A2A-Version: 1.0' -H 'Content-Type: application/json' -d '{
  "jsonrpc": "2.0", "id": "1", "method": "SendMessage",
  "params": { "message": { "messageId": "m-'"$(date +%s)"'", "role": "ROLE_USER", "parts": [ { "text": "'"${TEXT:-Use get-sum to add 2 and 3.}"'" } ] } }
}' | jq '.result.task | {id, state: .status.state, parts: [.artifacts[]?.parts[]? | (.text // .data)]}'

echo "== 3. no token: a gateway with a JWT policy answers 401; the controller in insecure mode asks for none"
curl -sS -o /dev/null -w 'HTTP %{http_code}\n' "$GW/agents/$AGENT/.well-known/agent-card.json" "${K[@]}" -H 'A2A-Version: 1.0'
echo "(GetTask: same envelope, method GetTask, params {\"id\": \"<task id from step 2>\"})"
