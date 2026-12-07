#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.4 step 3: compare what is deployed with what the export would install. Read-only.
# `helm get values` shows user-supplied values of the live release; the export holds the merged overrides.
set -uo pipefail
echo "== releases";             helm list -A
echo "== live user values (kagent)"
helm get values kagent -n kagent -o yaml > live-kagent-values.yaml && cat live-kagent-values.yaml
echo "== chart versions";       helm list -A -o json | python3 -I -c 'import json,sys;[print(r["name"],r["chart"],r["app_version"]) for r in json.load(sys.stdin)]'
echo "== served API versions of our CRDs (v1alpha3 at GA: fields may still change)"
kubectl get crd | grep -E "api.kagent.dev|ate.dev"
kubectl get crd agents.api.kagent.dev -o jsonpath='{range .spec.versions[*]}{.name} served={.served} storage={.storage}{"\n"}{end}'
echo "== revisions per agent"
kubectl get agents -A -o custom-columns=NS:.metadata.namespace,NAME:.metadata.name,DESIRED:.status.desiredRevision,LATEST:.status.latestSuccessfulRevision
