#!/usr/bin/env bash
# L3.3 checkpoint on the Platform: who sees which tool, and what a refused call looks like.
# Needs gateway/mcp-authz.k8s.yaml applied and the MCP server of L3.2 running. Prints no secret.
# Ran 2026-12-13 on an existing cluster; the expected lines below are what that run printed.
#   CLUSTER=demo ./test.sh        another cluster name (default: platform)
set -uo pipefail
cd "$(dirname "$0")"
CLUSTER="${CLUSTER:-platform}"; CTX="kind-$CLUSTER"; export CLUSTER
kubectl --context "$CTX" -n agentgateway-system port-forward svc/agentgateway-proxy 18090:8080 >/dev/null 2>&1 & pf=$!
trap 'kill $pf 2>/dev/null' EXIT; sleep 3
U=http://127.0.0.1:18090/mcp/course-tools
# Every route of agentgateway-proxy asks for a virtual key; "mcp" is the one the RemoteMCPServers use.
VK="$(kubectl --context "$CTX" -n kagent get secret agentgateway-virtual-keys -o jsonpath='{.data.mcp}' | base64 -d)"
INIT='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"l3.3","version":"0"}}}'
SID=""
call() { # JWT BODY [curl args]: one JSON-RPC request with the virtual key, the token and the MCP session
  local jwt="$1" body="$2"; shift 2
  local a=(-s --max-time 15 -H 'content-type: application/json' -H 'accept: application/json, text/event-stream' -H "x-api-key: $VK")
  [[ -z "$jwt" ]] || a+=(-H "authorization: Bearer $jwt")
  [[ -z "$SID" ]] || a+=(-H "mcp-session-id: $SID")
  curl "${a[@]}" "$@" -d "$body" "$U"
}
json() { sed 's/^data: //' | grep '^{'; }
echo "== no virtual key: expect 401 from the gateway"
curl -s -o /dev/null -w '   HTTP %{http_code}\n' --max-time 10 -H 'content-type: application/json' -d "$INIT" "$U"
echo "== virtual key, no Keycloak token: expect 401 'authentication failed'"
SID=""; call "" "$INIT" -w '   HTTP %{http_code}\n'; echo
for who in bob alice; do
  jwt="$(./get-token.sh "$who")" || exit 1
  SID=""; SID="$(call "$jwt" "$INIT" -D - -o /dev/null | tr -d '\r' | awk 'tolower($1) == "mcp-session-id:" {print $2}')"
  call "$jwt" '{"jsonrpc":"2.0","method":"notifications/initialized"}' >/dev/null
  echo "== $who (roles in the token: $(jq -Rr 'split(".")[1] | gsub("-"; "+") | gsub("_"; "/") | @base64d | fromjson | [.realm_access.roles[] | select(startswith("mcp-"))] | join(", ")' <<<"$jwt" 2>/dev/null))"
  echo "   tools/list:  $(call "$jwt" '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' | json | jq -c '[.result.tools[].name]')"
  echo "   get-sum 2+3: $(call "$jwt" '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get-sum","arguments":{"a":2,"b":3}}}' | json | jq -c '.result.structuredContent // .error')"
  echo "   purge-cache: $(call "$jwt" '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"purge-cache","arguments":{"scope":"reports"}}}' | json | jq -c '.result.structuredContent // .error')"
done
# Expected (2026-12-13):
#   bob   tools/list ["echo","get-sum"]                 get-sum {"sum":5}   purge-cache {"code":-32602,"message":"unknown resource"}
#   alice tools/list ["echo","get-sum","purge-cache"]   get-sum {"sum":5}   purge-cache {"purged":"reports"}
