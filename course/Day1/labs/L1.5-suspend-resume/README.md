# L1.5 — Observe idle suspend and resume

**Status: UNTESTED, updated 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md).

> **Role: unchanged.** Only the plumbing under it changed: conversation history now lives in a CNPG `Cluster` (ADR-0005), and snapshots go to the Platform's S3 store, bucket `ate-snapshots` (ADR-0010). The kagent docs quoted below describe kagent `v1.0.1`; that they hold for a Platform installed through ArgoCD with an external database is `[UNVERIFIED]`. Use the term **Suspend** for the Substrate operation; **Pause** is a different, local snapshot operation (GLOSSARY).

## Goal
See that a session's sandbox is suspended when a turn ends and resumed on the next message, and learn what survives: **conversation and durable data yes, process memory no**.

## What the docs say (observed in v1.0.1 `docs/architecture/runtime-and-lifecycle.md`)
- "Idle" is a task boundary, not a timer. After a turn ends (terminal or input-required), a lifecycle worker suspends the Actor and records a durable snapshot (`VOLUMES`).
- The Session stays logically `READY`; Substrate ingress resumes the Actor on the next interaction. There are no public Session suspend/resume commands.
- Conversation history lives in PostgreSQL (CNPG in the Production install, bundled in the Simple install), not in the process. `sessions.idleTtl` (default 7 days) deletes abandoned sessions; it is **not** the suspend timer.
- Suspension may take a few seconds after the answer; a new turn arriving first can supersede it.

## Steps
1. Use the `SESSION_ID` from L1.4. In a second terminal: `./observe.sh <SESSION_ID>` (read-only).
2. Send: `kagent agent invoke --session <ID> --task "What word did I ask you to remember?" --stream`
3. After the answer, watch the observer for 30 to 60 seconds. Note any change in pods or Actor state.
4. Wait a minute, then ask again: `... --task "Repeat it, and say what time it is for you."` and note the first-token latency (resume cost).
5. Reflect: which parts came from PostgreSQL (history) and what would be lost if the agent had kept state only in a Go variable?

## Expected output (inferred)
The agent answers "pelican" after the pause. The observer may show a pod/Actor state change; the Session state alone stays `RUNTIME_STATE_READY`. The second call is slower than the first.

## Checkpoint
A written note (3 lines): what you observed after the turn, the resume latency you measured, and one example of state that would survive and one that would not.

## Troubleshooting
| Symptom | Fix |
|---|---|
| Nothing changes in pods | Actor state may not be a pod; this is why the lab is "observe". Try `kubectl get -A` on the Substrate CRDs you find: [UNVERIFIED] resource names |
| Agent forgets "pelican" | Different session ID, or the history did not persist: record it as a finding, do not hide it |
| Very fast second call | Suspend may not have run yet; wait longer and repeat |

## Evidence
| Item | Status |
|---|---|
| Auto-suspend at task boundary, resume by Substrate ingress, Session stays READY | observed (docs, v1.0.1) |
| Snapshot fidelity `VOLUMES` for idle suspend | observed (docs) |
| "Process memory does not survive" | inferred from snapshot fidelity; [UNVERIFIED] by experiment |
| Resume latency | [UNVERIFIED]: no number is claimed |
| How to see the Actor state from kubectl | [UNVERIFIED] |
| Run | not run: UNTESTED |
