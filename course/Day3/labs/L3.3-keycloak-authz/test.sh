#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L3.3 checkpoint. Prereqs: Keycloak port-forward on localhost:8080 and the gateway reachable at $GW.
#   kubectl -n agentgateway-system port-forward deployment/agentgateway-proxy 8088:80   -> GW=http://localhost:8088/mcp   (Kubernetes variant)
#   or the standalone gateway                                                            -> GW=http://localhost:3000/mcp
set -uo pipefail
cd "$(dirname "$0")"
GW="${GW:-http://localhost:8088/mcp}"
ALICE=$(./get-token.sh alice); BOB=$(./get-token.sh bob)
call() { ./mcp-call.sh "$GW" "$1" "$2" "${3:-}"; }
echo "== no token: expect 401";            curl -s -o /dev/null -w '%{http_code}\n' -X POST "$GW" -d '{}'
echo "== bob tools/list: expect echo, get-sum (no purge-cache)";   call "$BOB"   tools/list | grep -o '"name":"[a-z-]*"' | sort -u
echo "== alice tools/list: expect all three";                      call "$ALICE" tools/list | grep -o '"name":"[a-z-]*"' | sort -u
echo "== bob get-sum 2+3: expect 5";       call "$BOB"   tools/call '{"name":"get-sum","arguments":{"a":2,"b":3}}'
echo "== bob purge-cache: expect DENIED (record the exact response: it is [UNVERIFIED])"
call "$BOB" tools/call '{"name":"purge-cache","arguments":{"scope":"reports"}}'
echo "== alice purge-cache: expect success"
call "$ALICE" tools/call '{"name":"purge-cache","arguments":{"scope":"reports"}}'
