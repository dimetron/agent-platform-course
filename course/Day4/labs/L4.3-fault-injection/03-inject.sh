#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.3: switch the chaos-agent to a fault, invoke it, and show the signals. Usage: ./03-inject.sh chaos-503
# Needs: kagent-controller port-forwarded to :8083 for the CLI; gateway running with gateway-faults.config.yaml.
set -uo pipefail
MC="${1:?model config name: chaos-503 | chaos-401 | chaos-429 | chaos-delay | missing-key | default-model-config}"

kubectl -n kagent create secret generic gateway-dummy-key --from-literal=OPENAI_API_KEY=unused \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl -n kagent patch agent chaos-agent --type=merge \
  -p "{\"spec\":{\"template\":{\"inline\":{\"modelConfig\":{\"name\":\"$MC\"}}}}}"

echo "== conditions (Accepted / ResolvedRefs / Compatible / Ready) and revisions"
kubectl -n kagent get agent chaos-agent -o jsonpath='{range .status.conditions[*]}{.type}={.status} {.reason}{"\n"}{end}'
kubectl -n kagent get agent chaos-agent -o custom-columns=DESIRED:.status.desiredRevision,LATEST:.status.latestSuccessfulRevision

echo "== wait for the new revision to be ready (up to 3 min), then invoke"
for i in $(seq 1 36); do
  d=$(kubectl -n kagent get agent chaos-agent -o jsonpath='{.status.desiredRevision}')
  l=$(kubectl -n kagent get agent chaos-agent -o jsonpath='{.status.latestSuccessfulRevision}')
  [ -n "$d" ] && [ "$d" = "$l" ] && break; sleep 5
done
REQ="chaos-$(date +%s)"                      # keep the request id if you retry the same create (lifecycle-retries.md)
session="$(kagent agent session create --agent chaos-agent -n kagent --request-id "$REQ" -o json | jq -r .session.id)"
time kagent agent invoke --session "$session" --task "Say hello."
echo "session=$session  (find it in Langfuse by gen_ai.conversation.id)"
