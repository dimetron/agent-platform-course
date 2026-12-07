#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Install Keycloak 26.8.2 on kind with the `course` realm. All secrets are generated here, kept only in the cluster.
set -euo pipefail
cd "$(dirname "$0")"
kubectl get ns keycloak >/dev/null 2>&1 || kubectl create ns keycloak
if ! kubectl -n keycloak get secret keycloak-lab >/dev/null 2>&1; then
  r() { openssl rand -hex 16; }
  kubectl -n keycloak create secret generic keycloak-lab \
    --from-literal=admin-password="$(r)" --from-literal=alice-password="$(r)" --from-literal=bob-password="$(r)" \
    --from-literal=agent-svc-secret="$(r)" --from-literal=kagent-ui-secret="$(r)"
fi
kubectl -n keycloak create configmap realm-course --from-file=realm-course.json --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f 10-keycloak.yaml
kubectl -n keycloak rollout status deploy/keycloak --timeout=300s
cat <<MSG
Keycloak is up. Next:
  1) echo '127.0.0.1 keycloak.keycloak.svc.cluster.local' | sudo tee -a /etc/hosts      (so the browser and your shell use the same issuer URL)
  2) kubectl -n keycloak port-forward svc/keycloak 8080:8080
  3) ../get-token.sh alice | cut -d. -f2 | base64 -d 2>/dev/null | jq '{iss,aud,realm_access}'
Note: --import-realm skips a realm that already exists; edit the JSON, then delete the deployment's data (pod restart) to re-import.
MSG
