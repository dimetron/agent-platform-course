#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.4 step 4: what to save BEFORE changing anything. Declarative state only; the database is the open question.
# [UNVERIFIED] bundled PostgreSQL pod/Service names and credentials: the bundled database is for development only
# (postgres:18-alpine, not for production). Course rule: after a version move, plan on a FRESH database.
set -euo pipefail
out="backup-$(date +%Y%m%d-%H%M)"; mkdir -p "$out"
for kind in agents agenttemplates harnesses modelconfigs modelproviderconfigs remotemcpservers sandboxtemplates egresspolicies; do
  kubectl get "$kind.api.kagent.dev" -A -o yaml > "$out/$kind.yaml" 2>/dev/null || echo "skip $kind"
done
helm list -A -o yaml > "$out/helm-releases.yaml"
for rel in kagent; do helm get values "$rel" -n kagent -o yaml > "$out/values-$rel.yaml"; done
kubectl -n kagent get secrets -o name > "$out/secret-names.txt"        # names only; never export secret values
echo "saved to $out (no secret values). Database dump: use pg_dump against YOUR database; bundled one: [UNVERIFIED] steps."
