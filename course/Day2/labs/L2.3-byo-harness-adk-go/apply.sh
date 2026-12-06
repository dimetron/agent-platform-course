#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
#
# Render harness-and-agent.yaml with the digest-pinned image and apply it.
# Usage:  IMAGE_REF=localhost:5001/day2-adk-byo@sha256:<64 hex> ./apply.sh
set -euo pipefail
: "${IMAGE_REF:?set IMAGE_REF to the digest-pinned reference printed by build-push.sh}"
case "$IMAGE_REF" in *@sha256:*) ;; *) echo "IMAGE_REF must be pinned by digest, not a tag" >&2; exit 1;; esac
HERE="$(cd "$(dirname "$0")" && pwd)"
NS="${NS:-kagent}"
GATEWAY_URL="${GATEWAY_URL:-http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1}"

sed -e "s|REPLACE_IMAGE_REF|$IMAGE_REF|" \
    -e "s|REPLACE_GATEWAY_URL|$GATEWAY_URL|" \
    "$HERE/harness-and-agent.yaml" | kubectl apply -n "$NS" -f -
kubectl wait --for=condition=Ready agent/adk-go-byo -n "$NS" --timeout=300s
kubectl get agent adk-go-byo -n "$NS" \
  -o jsonpath='{.status.latestSuccessfulRevision}{"  "}{.status.workloadImage}{"\n"}'
