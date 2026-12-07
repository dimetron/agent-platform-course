#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Secret `kagent-oidc` for oauth2-proxy: client-id, client-secret (from Keycloak), cookie-secret (32 random bytes, base64).
set -euo pipefail
SECRET=$(kubectl -n keycloak get secret keycloak-lab -o jsonpath='{.data.kagent-ui-secret}' | base64 -d)
kubectl -n kagent create secret generic kagent-oidc \
  --from-literal=client-id=kagent-ui --from-literal=client-secret="$SECRET" \
  --from-literal=cookie-secret="$(openssl rand -base64 32 | tr -d '\n')" \
  --dry-run=client -o yaml | kubectl apply -f -
echo "kagent-oidc written in namespace kagent"
