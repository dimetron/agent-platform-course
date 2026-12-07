# L2.5 Bonus: pi-go v0.4.0 as a `byo` harness (sketch)

> **Status: UNTESTED draft 2026-11-15, sketch, `[UNVERIFIED]`** — kagent v1.0.1 / agentgateway v1.8.1 (ADR-0008 stack, accepted 2026-11-27; revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> Nothing here was built, pushed or applied. It is a map for a stretch exercise, not a graded lab.

## Goal

Run an existing agent you did not write (pi-go, a Go coding agent on ADK Go) under the `byo` contract from L2.3, and fill in a gap checklist: where does a third-party agent differ from the contract?

## Why it is `[UNVERIFIED]`

- pi-go `v0.4.0` as a `byo` Harness on kagent v1.0.1 is listed in the facts note under "Not checked here".
- All pi-go material in the repo (`modules/custom-harness-pi-go/`) was written against kagent alpha13 to rc1. Since alpha17 the runtime to controller calls carry a Substrate Actor JWT; a pi-go image that still sends the old identity header is expected to fail TaskStore calls. Whether v0.4.0 fixes this is not checked. The repo's patch is `modules/custom-harness-pi-go/pi-go-taskstore-actor-jwt.patch`.
- pi-go reaches the model through its own provider code; it can use agentgateway (`internal/provider/agentgateway.go`) but may bypass it by default. That matters for governance (Day 3).

## Sketch

1. Read the release notes of pi-go `v0.4.0` (https://github.com/dimetron/pi-go/releases/tag/v0.4.0). Find: A2A command, TaskStore auth, image publishing.
2. Build or pull the image; push to `localhost:5001`; read the digest (same as L2.3 step 3).
3. Edit `harness-pi-go.yaml`: digest, command. Apply it; wait for Agent Ready.
4. Chat; replace the Actor; observe whether the conversation survives. pi-go's own session store is `events.jsonl` under `PI_SESSIONS_DIR`; point it at `/data/sessions`.
5. Secrets audit: no tokens under `/data`.
6. Fill the checklist.

## Gap checklist (fill in; every row starts `[UNVERIFIED]`)

| Contract item | Pass / fail / unknown | Note |
|---|---|---|
| Digest-pinned image + explicit command | | |
| Bootstrap bundle consumed (`/config`) or ignored | | |
| TaskStore calls succeed under actor JWT | | |
| `/readyz` on 8081 only after A2A listens | | |
| State survives suspend (on `/data`) | | |
| Model traffic goes through agentgateway | | |
| Telemetry reports `kagent.runtime=byo` | | |
| Egress works for the model host | | |

## Evidence table

| Claim | Label | Source |
|---|---|---|
| pi-go v0.4.0 is the latest stable tag | `documented` | PROPOSAL-2026-11-13-crosscutting |
| `byo` contract (image, command, bootstrap, TaskStore) | `observed` | kagent v1.0.1 docs |
| pi-go works under kagent v1.0.1 | `[UNVERIFIED]` | — |
