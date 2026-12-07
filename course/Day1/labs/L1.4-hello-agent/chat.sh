#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Lab helper: create a Session for the hello agent and send two tasks.
# --output-format json is the CLI's persistent output flag (observed: go/core/cli/internal/output/output.go);
# the JSON path .session.id follows proto CreateSessionResponse{session{id}} (inferred).
set -euo pipefail
NS=kagent
kubectl wait --for=condition=Ready agent/hello -n "$NS" --timeout=300s   # Ready = golden snapshot exists (observed in docs)
SID="$(kagent agent session create --agent hello -n "$NS" --output-format json | jq -r '.session.id')"
echo "SESSION_ID=$SID"
kagent agent invoke --session "$SID" --task "Hi! What are you?" --stream
kagent agent invoke --session "$SID" --task "Remember the word 'pelican'." --stream
echo "Keep SESSION_ID=$SID for L1.5"
