#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# L4.1 step 2: generate Langfuse headless-init credentials and the collector's Basic auth header.
# Nothing is written to disk; values live in two Kubernetes Secrets. Do not echo them.
set -euo pipefail

PK="pk-lf-$(openssl rand -hex 12)"
SK="sk-lf-$(openssl rand -hex 12)"
ADMIN_PW="$(openssl rand -hex 12)"

kubectl create namespace langfuse --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace observability --dry-run=client -o yaml | kubectl apply -f -

kubectl -n langfuse create secret generic langfuse-init \
  --from-literal=org-id=course --from-literal=project-id=course-day4 \
  --from-literal=public-key="$PK" --from-literal=secret-key="$SK" \
  --from-literal=user-email="${LANGFUSE_ADMIN_EMAIL:-student@example.com}" \
  --from-literal=user-password="$ADMIN_PW" \
  --dry-run=client -o yaml | kubectl apply -f -

# Langfuse OTLP ingest takes HTTP Basic auth: base64("pk:sk").
AUTH="Basic $(printf '%s:%s' "$PK" "$SK" | base64 | tr -d '\n')"
kubectl -n observability create secret generic otlp-langfuse \
  --from-literal=authorization="$AUTH" --dry-run=client -o yaml | kubectl apply -f -

echo "secrets created: langfuse/langfuse-init, observability/otlp-langfuse"
echo "UI login: \$LANGFUSE_ADMIN_EMAIL (default student@example.com); read the password with:"
echo "  kubectl -n langfuse get secret langfuse-init -o jsonpath='{.data.user-password}' | base64 -d"
