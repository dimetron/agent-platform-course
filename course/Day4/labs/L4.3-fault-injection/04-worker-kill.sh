#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.3: kill the worker pod that hosts an actor, then read the signals. Destructive for running sessions only.
# [UNVERIFIED] worker pod names/namespace/labels at this stack: list first, then pick one.
set -uo pipefail
kubectl get pods -A | grep -i worker
echo "Pick the worker pod hosting your actor, then:  kubectl -n <ns> delete pod <worker-pod>"
echo "Then watch:  kubectl -n kagent get agent chaos-agent -w   and   kubectl -n ate-system get pods -w"
echo "A crashed runtime shows as Session state FAILED, operation REVERT, reason RuntimeCrashed (docs/lifecycle-retries.md);"
echo "recover by calling RevertSession (API, retried against the same Session ID) or delete the Session and start another."
