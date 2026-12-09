#!/usr/bin/env bash
# Lab helper (read-only watcher). Usage: observe.sh SESSION_ID
# Every 5 s prints a timestamp, the Session state (kagent API) and the pods in ate-system.
# Platform-managed suspend keeps the Session READY while the Actor is suspended (docs: runtime-and-lifecycle.md),
set -u
SID="${1:?usage: observe.sh SESSION_ID}"
while true; do
  date +%H:%M:%S
  kagent agent session get "$SID" --output-format json | jq -c '.session | {id, state, operation}' 2>&1 | head -n 3
  kubectl get pods -n ate-system --no-headers 2>&1 | head -n 15
  echo ----
  sleep 5
done
