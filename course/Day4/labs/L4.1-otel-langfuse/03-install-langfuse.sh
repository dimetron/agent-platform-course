#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# L4.1 step 3: install Langfuse (chart 2.2.4, app image 4.80.0). Run 01 and 02 first.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"

helm install langfuse oci://ghcr.io/langfuse/langfuse-k8s/charts/langfuse --version 2.2.4 \
  --namespace langfuse -f "$here/langfuse-values.yaml" --wait --timeout 15m
kubectl -n langfuse get pods
echo "UI: kubectl -n langfuse port-forward svc/langfuse-web 3000:3000   then http://localhost:3000"
