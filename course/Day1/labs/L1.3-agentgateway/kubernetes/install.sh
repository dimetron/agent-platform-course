#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Lab helper: agentgateway v1.8.1 in Kubernetes mode (Gateway API CRDs + two Helm charts).
# [UNVERIFIED] chart version spelling v1.7.0 on oci://cr.agentgateway.dev (stamped at release; v1.6.0 answered both v1.6.0 and 1.6.0).
set -euo pipefail
: "${OPENAI_API_KEY:?export OPENAI_API_KEY first}"
AGW_VERSION="v1.7.0"
GWAPI_VERSION="1.7.0"   # the Platform lock pins 1.7.0 with agentgateway v1.8.1; this script itself is [UNVERIFIED]; taken from the 2026-10-24 note

kubectl config use-context kind-kagent
kubectl apply --server-side --force-conflicts \
  -f "https://github.com/kubernetes-sigs/gateway-api/releases/download/v${GWAPI_VERSION}/standard-install.yaml"

helm upgrade -i agentgateway-crds oci://cr.agentgateway.dev/charts/agentgateway-crds \
  --create-namespace --namespace agentgateway-system --version "$AGW_VERSION"
helm upgrade -i agentgateway oci://cr.agentgateway.dev/charts/agentgateway \
  --namespace agentgateway-system --version "$AGW_VERSION" --wait

# The provider key lives only in this Secret; the key name is "Authorization".
kubectl create secret generic openai-secret -n agentgateway-system \
  --from-literal=Authorization="${OPENAI_API_KEY}" --dry-run=client -o yaml | kubectl apply -f -

kubectl apply -f "$(dirname "$0")/gateway.yaml"
kubectl get svc,gateway,httproute -n agentgateway-system
