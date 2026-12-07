#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.1 checkpoint helper: is each hop of the signal path alive? Read-only.
set -uo pipefail
echo "== langfuse pods";            kubectl -n langfuse get pods
echo "== collector";                kubectl -n observability get pods,svc
echo "== collector log (spans seen, last 20 lines of the debug exporter)"
kubectl -n observability logs statefulset/kagent-otel-opentelemetry-collector --tail=20 || true
echo "== kagent runtime telemetry reached agents (desired == latest means the new revision is ready)"
kubectl get agents -A -o custom-columns=NS:.metadata.namespace,NAME:.metadata.name,DESIRED:.status.desiredRevision,LATEST:.status.latestSuccessfulRevision
echo "== ingest probe (HTTP 200 expected, shape [UNVERIFIED]); needs port-forward svc/langfuse-web 3000:3000"
PKSK="$(kubectl -n observability get secret otlp-langfuse -o jsonpath='{.data.authorization}' | base64 -d)"
curl -s -o /dev/null -w "HTTP %{http_code}\n" -H "authorization: $PKSK" -H 'x-langfuse-ingestion-version: 4' \
  -H 'content-type: application/json' -d '{"resourceSpans":[]}' http://localhost:3000/api/public/otel/v1/traces || true
