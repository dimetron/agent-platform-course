#!/usr/bin/env bash
# Demo D7: one JSON-RPC call to kagent's own MCP endpoint, the answer as JSON.
#   ./mcp.sh tools/list
#   ./mcp.sh tools/call '{"name":"list_agents","arguments":{"namespace":"kagent"}}'
# MCP_URL defaults to http://localhost:8083/mcp (kubectl -n kagent port-forward svc/kagent-controller 8083).
set -euo pipefail
method="${1:?method, for example tools/list}"; params="${2:-}"
curl -sS --max-time 180 "${MCP_URL:-http://localhost:8083/mcp}" \
  -H 'content-type: application/json' -H 'accept: application/json, text/event-stream' \
  -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"$method\"${params:+,\"params\":$params}}" | sed 's/^data: //' | grep '^{'
