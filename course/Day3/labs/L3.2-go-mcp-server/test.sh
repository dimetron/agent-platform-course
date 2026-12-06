#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# L3.2 checkpoint script. Part 1 needs only Go; part 2 needs the cluster objects from k8s/.
set -euo pipefail
cd "$(dirname "$0")"

echo "== 1. local build and run (no cluster)"
go vet ./...
BIN="${TMPDIR:-/tmp}/course-tools-mcp"
go build -o "$BIN" .
export MCP_AUTH_TOKEN=local-dev-token-0123456789
LISTEN_ADDR=127.0.0.1:18080 "$BIN" & PID=$!
trap 'kill $PID 2>/dev/null || true' EXIT
sleep 1
call() { curl -s -X POST http://127.0.0.1:18080/mcp -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' "${@:2}" -d "$1"; echo; }
echo "-- without token: expect HTTP 401"
curl -s -o /dev/null -w '%{http_code}\n' -X POST http://127.0.0.1:18080/mcp -d '{}'
echo "-- tools/list with token: expect echo, get-sum, purge-cache"
call '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' -H "Authorization: Bearer $MCP_AUTH_TOKEN" | grep -o '"name":"[a-z-]*"' | sort -u
echo "-- tools/call get-sum 2+3: expect sum 5"
call '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get-sum","arguments":{"a":2,"b":3}}}' -H "Authorization: Bearer $MCP_AUTH_TOKEN"
kill $PID; trap - EXIT

if [[ "${CLUSTER:-}" == "1" ]]; then
  echo "== 2. cluster checks"
  kubectl -n kagent rollout status deploy/course-tools-mcp --timeout=120s
  kubectl -n kagent get remotemcpserver course-tools -o jsonpath='{.status.discoveredTools[*].name}{"\n"}'   # expect: echo get-sum purge-cache
  kubectl -n kagent get agent tools-demo
fi
