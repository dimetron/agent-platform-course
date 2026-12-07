#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L3.4: drive a standalone sandbox with the kagent CLI. Commands and flags observed in kagent v1.0.1
# go/core/cli/internal/commands/sandbox/*.go: templates, create TEMPLATE --request-id ID [--name] [--ttl], list, exec ID -- CMD,
# upload/download, suspend/resume/delete ID. The create output format is [UNVERIFIED]: copy the sandbox ID from it by hand.
set -euo pipefail
NS=kagent
PROBE='import urllib.request,sys
try:
    print("pypi status", urllib.request.urlopen("https://pypi.org/simple/", timeout=15).status)
except Exception as e:
    print("blocked or failed:", type(e).__name__, e); sys.exit(1)'

kubectl -n "$NS" get sandboxtemplate py-tools
kagent sandbox templates -n "$NS"
kagent sandbox create py-tools -n "$NS" --request-id "l34-$(date +%s)" --name l34 --ttl 30m
read -r -p "Sandbox ID from the output above: " ID

echo "== 1. no egress policy yet: expect 'blocked or failed'"
kagent sandbox exec "$ID" -n "$NS" -- python -c "$PROBE" || true

echo "== 2. attach the policy to the template, make a NEW sandbox (new revision) and repeat"
kubectl apply -f 10-egresspolicy-pypi.yaml -f 21-sandboxtemplate-with-egress.yaml
kubectl -n "$NS" wait --for=condition=Ready sandboxtemplate/py-tools --timeout=300s
kagent sandbox create py-tools -n "$NS" --request-id "l34b-$(date +%s)" --name l34b --ttl 30m
read -r -p "Second sandbox ID: " ID2
kagent sandbox exec "$ID2" -n "$NS" -- python -c "$PROBE"

echo "== 3. file round trip"
echo 'hello from the laptop' > "${TMPDIR:-/tmp}/l34.txt"
kagent sandbox upload "$ID2" -n "$NS" "${TMPDIR:-/tmp}/l34.txt" /data/workspace/l34.txt
kagent sandbox exec "$ID2" -n "$NS" -- cat /data/workspace/l34.txt
echo "== cleanup"
kagent sandbox delete "$ID" -n "$NS"; kagent sandbox delete "$ID2" -n "$NS"
