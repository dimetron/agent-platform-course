#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Create provider Secrets from environment variables. Values never touch a file or the repo.
# Secret key `Authorization` is the default key AgentgatewayBackend `auth.secretRef` reads (v1.7.0 types).
set -euo pipefail
: "${OPENAI_API_KEY:?export OPENAI_API_KEY first}"
: "${ANTHROPIC_API_KEY:?export ANTHROPIC_API_KEY first}"
NS=agentgateway-system
kubectl -n "$NS" create secret generic openai-secret    --from-literal=Authorization="$OPENAI_API_KEY"    --dry-run=client -o yaml | kubectl apply -f -
kubectl -n "$NS" create secret generic anthropic-secret --from-literal=Authorization="$ANTHROPIC_API_KEY" --dry-run=client -o yaml | kubectl apply -f -
