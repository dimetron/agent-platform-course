#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.1 step 4: reference collector from kagent v1.0.1 + the Langfuse overlay.
# KAGENT_SRC: a checkout of kagent-dev/kagent at tag v1.0.1 (for examples/observability/collector-values.yaml).
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
: "${KAGENT_SRC:?clone https://github.com/kagent-dev/kagent at tag v1.0.1 and export KAGENT_SRC=<path>}"

helm upgrade --install kagent-otel opentelemetry-collector \
  --repo https://open-telemetry.github.io/opentelemetry-helm-charts --version 0.175.1 \
  --namespace observability --create-namespace \
  -f "$KAGENT_SRC/examples/observability/collector-values.yaml" \
  -f "$here/collector-langfuse-overlay.yaml" ${EXTRA_COLLECTOR_VALUES:+-f "$EXTRA_COLLECTOR_VALUES"} --wait

kubectl -n observability get pods,svc
# Service: kagent-otel-opentelemetry-collector.observability (OTLP gRPC 4317, HTTP 4318)
