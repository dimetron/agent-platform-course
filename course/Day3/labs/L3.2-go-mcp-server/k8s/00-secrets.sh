#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Two Secrets from ONE random token. Nothing is written to disk.
#   course-tools-token : raw token, mounted as MCP_AUTH_TOKEN into the MCP server pod.
#   course-tools-auth  : the full header value "Bearer <token>", read by RemoteMCPServer.headersFrom.
# kagent compiles a Secret-backed header into a Substrate egress binding: the Actor never holds the value (credential-injection.md).
# DEV ONLY: a static shared token. L3.3 replaces it with a Keycloak-issued JWT checked at the gateway.
set -euo pipefail
NS=kagent
TOKEN="${MCP_AUTH_TOKEN:-$(openssl rand -hex 24)}"
kubectl -n "$NS" create secret generic course-tools-token --from-literal=MCP_AUTH_TOKEN="$TOKEN" --dry-run=client -o yaml | kubectl apply -f -
kubectl -n "$NS" create secret generic course-tools-auth  --from-literal=Authorization="Bearer $TOKEN" --dry-run=client -o yaml | kubectl apply -f -
echo "secrets created in $NS (token not printed)"
