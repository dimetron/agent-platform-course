#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L3.1 checks. BASE defaults to the standalone listener; for Kubernetes mode port-forward first:
#   kubectl -n agentgateway-system port-forward deployment/agentgateway-proxy 4000:80
set -euo pipefail
BASE="${BASE:-http://localhost:4000}"
chat() { # $1 = model name, $2 = extra curl args
  curl -sS -m 60 -w '\nHTTP %{http_code}\n' "$BASE/v1/chat/completions" \
    -H 'content-type: application/json' $2 \
    -d "{\"model\":\"$1\",\"messages\":[{\"role\":\"user\",\"content\":\"Reply with the single word: pong\"}]}"
}
echo "== 1. alias smart (gateway-aliases.yaml) or any model name (gateway-failover.yaml)"
chat smart
echo "== 2. see which backend answered (Kubernetes mode, response header transformation is optional)"
chat smart "-i" | head -20
echo "== 3. break the primary, then repeat step 1 three or more times"
echo "   standalone: restart with a wrong OPENAI_API_KEY    Kubernetes: kubectl -n agentgateway-system create secret generic openai-secret --from-literal=Authorization=wrong --dry-run=client -o yaml | kubectl apply -f -"
