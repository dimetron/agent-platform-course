#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
#
# Create a second WorkerPool, day2-pool, by copying the spec of the pool 'kagent install' made.
# Why a copy: workerImage and the worker ServiceAccount are install-specific; copying avoids guessing them.
# Needs: kubectl, jq. Placement labels kagent.dev/worker-pool-{name,namespace} must name THIS pool
# (observed in helm/kagent/templates/substrate-workerpool.yaml). Whether a second pool schedules
# without further operator setup is [UNVERIFIED].
set -euo pipefail
NS="${NS:-kagent}"
SRC="${SRC:-kagent-default}"
DST="${DST:-day2-pool}"

kubectl get workerpools.ate.dev "$SRC" -n "$NS" -o json | jq --arg dst "$DST" --arg ns "$NS" '
  {apiVersion, kind,
   metadata: {name: $dst, namespace: $ns,
              labels: ((.metadata.labels // {}) + {"kagent.dev/worker-pool-name": $dst, "kagent.dev/worker-pool-namespace": $ns})},
   spec: (.spec | .replicas = 1)}' | kubectl apply -f -

kubectl get workerpools.ate.dev -n "$NS"
