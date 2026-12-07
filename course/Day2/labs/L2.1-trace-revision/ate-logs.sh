#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
#
# Read the recent logs of the Substrate components that prepare a golden snapshot.
# Deployment names come from a Helm fullname helper, so they are discovered, not assumed.
# Usage:  ./ate-logs.sh [ate-controller|ate-api-server|atelet]   (default: ate-controller)
set -euo pipefail
COMPONENT="${1:-ate-controller}"
POD="$(kubectl get pods -n ate-system -o name | grep -m1 -- "$COMPONENT" || true)"
[ -n "$POD" ] || { echo "no pod matching $COMPONENT in ate-system; run: kubectl get pods -n ate-system" >&2; exit 1; }
echo "== $POD (last 40 lines, filtered for the agent name if AGENT is set)"
kubectl logs -n ate-system "$POD" --tail=200 | { if [ -n "${AGENT:-}" ]; then grep -i -- "$AGENT" || true; else cat; fi; } | tail -40
