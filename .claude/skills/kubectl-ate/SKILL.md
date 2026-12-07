---
name: kubectl-ate
description: Inspect Agent Substrate Actors, workers, actor templates, snapshot tags and logs from the terminal with the pinned kubectl-ate v1.0.0 CLI. Use when inspecting Substrate actors, workers, worker pools, snapshots or sessions from the terminal, debugging a Substrate Actor, or writing a lab or slide that uses `kubectl ate`.
---

# kubectl ate

`kubectl ate` is the Agent Substrate CLI plugin. It talks to the Substrate API (`ate-api-server`), not to the Kubernetes API. Actors, workers and actor templates are **not CRDs**: they live in the control plane's PostgreSQL, so `kubectl get actor` returns nothing. `kubectl get workerpool` works (pools are CRDs).

Details and the upstream summary: `references/kubectl-ate.md`. Binding rules: `AGENTS.md` (pin: fork `kagent-dev/substrate` `v1.0.0`; evidence labels).

## Install

```bash
course/platform/bootstrap/install-kubectl-ate.sh   # to ~/.local/bin; INSTALL_DIR=... to change
kubectl ate --version   # kubectl-ate version v1.0.0 commit=563df06f... (observed 2026-12-07)
```

The script reads the version and per-platform SHA-256 from `course/platform/platform-lock.json` (`kubectlAte`), downloads `kubectl-ate-<os>-<arch>` from the fork release, and refuses a checksum mismatch. Never install an unpinned build. The binary named `kubectl-ate` on `PATH` is what makes `kubectl ate` work.

## Authentication in this Platform

- It reads `~/.kube/config` (or `--context kind-platform`), finds the `ate-api-server` pods and opens a temporary port-forward. It also reads the CA for `ate-api-server` from the cluster, so a kubeconfig is required. `--endpoint host:port` skips the tunnel.
- Without `--token-file` it sends a token for the shared ServiceAccount `ate-system:ate-client` and prints `Warning: no --token-file given; acting as the shared identity ...`. `observed` 2026-12-07. This is expected in the course; the warning goes to stderr. For acting as yourself see the upstream Authentication Guide (`documented`; not run here).
- Never print or paste a token. Pass `--token-file <path>` or `-` for stdin.

## Commands

Fork `v1.0.0` = what the installed binary lists in `--help` (`observed` 2026-12-07) and what the fork tag's reference documents.

| Command | What it shows | Read-only | At fork v1.0.0 | Evidence |
|---|---|---|---|---|
| `get actors -A` / `-a <atespace>` | Actors: STATE, TEMPLATE, WORKER POD, VERSION | yes | yes | observed |
| `get actor <name> -a <as> -o yaml` | one Actor, its `status.snapshots` | yes | yes | observed |
| `get workers` (`-n`, `-a`, `-l`, `--sandbox-class`) | workers: POOL, STATE, ACTORS alloc/cap, CPU, MEMORY, POD | yes | yes | observed (no filters run) |
| `top worker` | live CPU/memory of worker pods, STATUS FREE/busy | yes | yes (`top workers` in docs) | observed |
| `get atespaces` | atespaces | yes | yes | observed |
| `get actor-templates -A` | templates, GOLDEN TAG, ERROR | yes | yes | observed |
| `get tags -A` | snapshot tags: SCOPE, STATE, SNAPSHOT URI, FIDELITY | yes | yes | observed |
| `get egress-policy <actor> -a <as>` | an Actor's egress rules | yes | yes | documented (help seen, not run) |
| `get access-policy -a <as>` / `--global` | access policy | yes | in `--help` only; not in the reference | observed help only |
| `logs actor <name> -a <as> [-f] [-c] [--source]` | logs; only while RUNNING | yes | yes | documented (help seen, not run) |
| `proxy actor <name> -a <as> [L:R]` | local port forward to an Actor | no, opens a tunnel; needs SPIFFE allow | yes | documented |
| `create/update/delete actor|tag|actor-template|atespace|egress-policy` | change state | **no** | yes | documented |
| `suspend / resume / revert actor` | change an Actor's lifecycle | **no** | yes | documented |
| `admin make-ca-pool, make-jwt-pool, list/add/activate/remove-jwt-key` | Platform bootstrap secrets | `list-jwt-keys` only | yes | documented |
| `get workerpools` | not a `kubectl ate` command: use `kubectl get workerpools -A` | yes | n/a | observed |

Global flags: `--context`, `--kubeconfig`, `--endpoint`, `--token-file`, `-o table|json|yaml`, `--preview`, `--trace`, `-v`. `get actors` needs `-a <atespace>` or `-A`; there is no default atespace.

## Recipes

Actors in this Platform: one per kagent Session, atespace `kagent`, names `session-<uuid>`, template `kagent/<agent>-<hash>`.

- **Is the Actor idle or running?** `kubectl ate get actors -A`. `ACTOR_STATE_SUSPENDED` with `WORKER POD <none>` is the normal state between turns (`observed`: all four Actors were suspended 2026-12-07). `RUNNING` means a worker hosts it. Other states: RESUMING, SUSPENDING, CRASHED, DELETING, REVERTING (`documented`). "Suspended after idle" is the design, not a fault; the Session stays `READY`.
- **Did it move or change?** `VERSION` rises on every resume, suspend and checkpoint. Compare before and after a turn.
- **Golden snapshot.** `get actor-templates -A`: an empty GOLDEN TAG means the golden build is still running; `ERROR` means it failed, then `-o yaml`. `get tags -A` should show the tag `Ready` (`observed`: `TAG_SCOPE_PUBLISHED`, `SNAPSHOT_FIDELITY_VOLUMES`). An Agent that is `Ready` only proves the snapshot exists.
- **Worker capacity.** `get workers`: `ACTORS allocated/capacity`, such as `0/1000` (`observed`). `STATE` ACTIVE is schedulable; UNAVAILABLE or DRAINING means not ready or terminating. Full pool: allocated equals capacity, new resumes wait.
- **Pool wiring.** `kubectl get workerpools -A` (DESIRED, READY, SANDBOXCONFIG, RESOLVED); then `get workers` for the same pool name.
- **Logs.** `logs actor NAME -a kagent` works only while RUNNING; history across worker moves needs a log backend. `-c _sandbox` is for runsc (gVisor) diagnostics (`observed` in `--help`).
- **Trace one call.** Add `--trace`; needs the Jaeger in `otel-system`, which the course Platform does not install: `[UNVERIFIED]` here.
- **Empty list?** Check `-A` or the right `-a`, and `--context`. A `kubectl get actor` is always empty by design.

Do not run suspend, resume, revert or delete on a learner's Actors unless the lab says so. Prefer the read-only rows above in demos.

## Upstream main vs the fork tag

Upstream `main` (commit `90c70ed99d806e449f2061c81c67e1be0adc6e67`, read 2026-12-07) adds **CSI drivers**, **external volume classes** and **external volumes** (`get/create/update/delete csi-driver`, `external-volume-class`, `get external-volume`, needing the `ExternalVolumes` preview gate and `--preview`), and mentions them in `delete atespace`. It also links a Network Egress guide. The installed `v1.0.0` binary lists none of these. Do not use them in the course. Everything else in the two references is identical.

## Writing for learners

Use only the `observed` and `documented` rows. Label anything not run `[UNVERIFIED]`. Name the pin, never `latest`. Update EN and `.uk.md` together.
