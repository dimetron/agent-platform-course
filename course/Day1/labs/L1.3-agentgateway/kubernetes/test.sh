#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Lab helper: port-forwards the in-cluster gateway and sends one chat request without a client key.
set -euo pipefail
kubectl -n agentgateway-system port-forward svc/agentgateway-proxy 8090:80 >/dev/null &
PF=$!; trap 'kill $PF' EXIT; sleep 3
curl -sS http://localhost:8090/v1/chat/completions -H 'content-type: application/json' \
  -d '{"model":"gpt-4.1-mini","messages":[{"role":"user","content":"Say hello in five words."}]}' \
  | jq -r '.choices[0].message.content // .'
