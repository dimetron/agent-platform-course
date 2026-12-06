#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
#
# Show that Sessions stay pinned to the revision they were created on after the AgentTemplate is edited.
# Usage:  ./pin-revisions.sh        (needs the kagent CLI, kubectl, jq; both Agents Ready)
# Output formats are [UNVERIFIED]. The Session JSON field is preparedRevision (proto Session.prepared_revision).
set -euo pipefail
NS="${NS:-kagent}"
rev() { kubectl get agent "$1" -n "$NS" -o jsonpath='{.status.latestSuccessfulRevision}'; }
sess_rev() { kagent agent session get "$1" -n "$NS" -o json | jq -r '.session.preparedRevision'; }
new_session() { kagent agent session create --agent "$1" -n "$NS" -o json | jq -r '.session.id'; }

echo "== before the edit"
echo "support-a latestSuccessfulRevision: $(rev support-a)"
S1="$(new_session support-a)"
echo "session S1 ($S1) preparedRevision: $(sess_rev "$S1")"

echo "== edit the shared AgentTemplate (prompt marker [v1] -> [v2])"
kubectl patch agenttemplate support-persona -n "$NS" --type merge -p \
  '{"spec":{"systemPrompt":"You are a support assistant. Reply in at most two sentences and end every reply with \"[v2]\".\n"}}'

echo "== wait for the new revision on both Agents (golden snapshot takes about a minute)"
OLD="$(rev support-a)"
for i in $(seq 1 40); do
  [ "$(rev support-a)" != "$OLD" ] && [ "$(rev support-b)" != "" ] && break
  sleep 5
done
echo "support-a latestSuccessfulRevision: $(rev support-a)"
echo "support-b latestSuccessfulRevision: $(rev support-b)"

echo "== S1 is still pinned; a new session S2 gets the new revision"
echo "S1 preparedRevision: $(sess_rev "$S1")"
S2="$(new_session support-a)"
echo "S2 ($S2) preparedRevision: $(sess_rev "$S2")"
echo "S1 session id: $S1"
echo "S2 session id: $S2"
echo "Now ask both: kagent agent invoke --session <ID> --task 'say hi' -n $NS   (expect [v1] on S1, [v2] on S2)"
