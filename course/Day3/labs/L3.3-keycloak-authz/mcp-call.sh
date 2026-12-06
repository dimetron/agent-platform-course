#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# Minimal MCP-over-HTTP caller. Usage: ./mcp-call.sh URL TOKEN METHOD [PARAMS_JSON]
# Does initialize (+ notifications/initialized) first and passes Mcp-Session-Id when the server returns one.
set -euo pipefail
URL="$1"; TOKEN="$2"; METHOD="$3"; PARAMS="${4:-{\}}"
H=(-H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -H "Authorization: Bearer $TOKEN")
INIT='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"mcp-call.sh","version":"0"}}}'
HDRS=$(mktemp); trap 'rm -f "$HDRS"' EXIT
CODE=$(curl -sS -o /dev/null -D "$HDRS" -w '%{http_code}' -X POST "$URL" "${H[@]}" -d "$INIT" || true)
if [[ "$CODE" != "200" ]]; then echo "initialize -> HTTP $CODE"; exit 1; fi
SID=$(grep -i '^mcp-session-id:' "$HDRS" | awk '{print $2}' | tr -d '\r' || true)
[[ -n "$SID" ]] && H+=(-H "Mcp-Session-Id: $SID")
curl -sS -o /dev/null -X POST "$URL" "${H[@]}" -d '{"jsonrpc":"2.0","method":"notifications/initialized"}' || true
curl -sS -w '\nHTTP %{http_code}\n' -X POST "$URL" "${H[@]}" -d "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"$METHOD\",\"params\":$PARAMS}"
