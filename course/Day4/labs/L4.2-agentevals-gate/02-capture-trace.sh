#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.2 step 2: run the agent through the CLI, then copy the collector's OTLP JSON file out as a trace fixture.
# Usage: OUT=traces/golden.jsonl ./02-capture-trace.sh      (kagent-controller must be port-forwarded to :8083)
# CLI flags observed in kagent v1.0.1 source: `agent session create --agent NAME -n NS`, `agent invoke --session ID --task`.
set -euo pipefail
OUT="${OUT:-traces/candidate.jsonl}"
mkdir -p "$(dirname "$OUT")"
POD=kagent-otel-opentelemetry-collector-0

session="$(kagent agent session create --agent ops-agent -n kagent -o json | jq -r .session.id)"   # output shape [UNVERIFIED]
kagent agent invoke --session "$session" --task "What is 17 plus 25?"
kagent agent invoke --session "$session" --task "Now add 10 to that."
sleep 10                                                    # batch export interval
kubectl -n observability cp "$POD:/var/lib/otelcol/queue/evals-traces.jsonl" "$OUT"
wc -l "$OUT"
