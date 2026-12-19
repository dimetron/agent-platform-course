#!/usr/bin/env bash
# L3.1 checkpoint: a few chat calls, one line each: the HTTP status and the model that answered.
#   ./test.sh                 parts A and B: the standalone gateway on localhost:4000, model "smart"
#   ./test.sh platform        part C: the route /failover on the Platform's gateway (it opens a port-forward
#                             and sends the gateway's virtual key "default")
#   MODEL=anthropic/claude-haiku-5-5 CALLS=1 ./test.sh
# To break the primary: standalone, restart with a wrong OPENAI_API_KEY; Kubernetes:
#   kubectl -n agentgateway-system create secret generic openai-secret --from-literal=Authorization=wrong --dry-run=client -o yaml | kubectl apply -f -
# Ran 2026-12-13 in both forms: three 401 from OpenAI, then 200 from the Anthropic fallback.
set -uo pipefail
MODEL="${MODEL:-smart}"; CALLS="${CALLS:-6}"; BASE="${BASE:-http://localhost:4000}"; KEY=""
if [[ "${1:-}" == platform ]]; then
  CTX="kind-${CLUSTER:-platform}"
  kubectl --context "$CTX" -n agentgateway-system port-forward svc/agentgateway-proxy 14080:80 >/dev/null 2>&1 & pf=$!
  trap 'kill $pf 2>/dev/null' EXIT; sleep 3
  BASE=http://127.0.0.1:14080/failover
  KEY="$(kubectl --context "$CTX" -n kagent get secret agentgateway-virtual-keys -o jsonpath='{.data.default}' | base64 -d)"
fi
for i in $(seq 1 "$CALLS"); do
  out="$(curl -sS -m 60 -w '\n%{http_code}' "$BASE/v1/chat/completions" -H 'content-type: application/json' ${KEY:+-H "x-api-key: $KEY"} \
    -d "{\"model\":\"$MODEL\",\"max_tokens\":20,\"messages\":[{\"role\":\"user\",\"content\":\"Reply with the single word: pong\"}]}")"
  code="${out##*$'\n'}"; body="${out%$'\n'*}"
  echo "call $i: HTTP $code  $(jq -r '"model=\(.model // "-")  \(.choices[0].message.content // (.error.message // "" | .[0:48]))"' <<<"$body" 2>/dev/null)"
done
