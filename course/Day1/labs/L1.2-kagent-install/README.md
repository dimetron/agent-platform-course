# L1.2 — The Simple install (`kagent install`): the fallback

**Status: UNTESTED, updated 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md).

> **Role changed.** The content of this lab is kept unchanged for a new role: it is the **Simple install** (ADR-0002). It is shown briefly in the lecture and is the **fallback when the Production install sync fails** ([L1.1](../L1.1-kind-cluster/README.md)). It is never used for daily use. It replaces only kagent, Substrate and its database (a bundled PostgreSQL, `postgres:18-alpine`, "not for production", ADR-0005). ArgoCD keeps syncing every other Application (Keycloak, CNPG, the S3 store, the Collector, Langfuse, agentevals, the runner) from the same Platform repo (ADR-0019). Do **not** run it while ArgoCD still syncs its own kagent and Substrate Applications (`inferred`: two Substrate installs would collide; `[UNVERIFIED]`).
> Homework: rebuild the Production install before Day 3. Wiring kagent to Keycloak with the same values on either path is `[UNVERIFIED]`.

## Goal
Install kagent and Substrate with one command (the Simple install) and name every piece it created.

## What `kagent install` does (observed)
CRDs, Pod Certificate prerequisites, a bundled PostgreSQL (`postgres:18-alpine`, not for production), `substrate-atelet`, then `substrate` in `ate-system`, then kagent in `kagent`. It also creates a WorkerPool, the Harnesses `kagent-default`, `codex-default`, `claude-default`, and the ModelConfig `default-model-config` (`gpt-5-mini`, `openAI.apiFormat: responses`). Plain `helm install` of the kagent chart does **not** install Substrate or PostgreSQL: the Production install provides them (Substrate bootstrapped by ArgoCD, ADR-0009; PostgreSQL by CNPG, ADR-0005).

## Steps
0. Needs a kind cluster: the L1.1 fallback cluster (node `v1.35.0` with the gates, `observed` in `kind-config.yaml`) or a fresh one. Whether `kagent install` works on node `v1.37.0` is `[UNVERIFIED]`. `proxy_arp=1` on each node applies here too (ADR-0009, `inferred`).
1. `export OPENAI_API_KEY=...` (in your shell only).
2. Optional preview: `kagent install --dry-run --output-dir ./kagent-install-preview` (the directory must not exist).
3. Install: `./install.sh` (installs the CLI at `v1.0.1` if missing, then `kagent install --provider OpenAI`).
4. Verify: `./verify.sh`.
5. Open the UI: `kagent dashboard` and find Agents, Models, Sessions.

## Expected output (inferred)
```
--- pods ate-system ---   substrate / atelet pods Running
--- pods kagent ---       kagent-controller, kagent-ui, postgres ... Running
--- Harnesses ---         kagent-default  codex-default  claude-default
--- default-model-config ---   gpt-5-mini  responses
```

## Checkpoint
Screenshot or paste of `./verify.sh`: both namespaces exist, a WorkerPool is listed, three Harnesses and `default-model-config` exist, the UI opens.

## Troubleshooting
| Symptom | Fix |
|---|---|
| Install waits on pods | `kubectl get pods -A`, then `kubectl describe` the Pending one; usually memory or image pull |
| `kagent: no such flag --provider` | CLI older than the cluster target; reinstall `v1.0.1` |
| Stuck mid-install | `kagent uninstall --delete-worker-pools`, or recreate the cluster |
| Need support data | `kagent bug-report` (observed command) |

## Evidence
| Item | Status |
|---|---|
| Install sequence and flags (`--provider`, `--profile minimal`, `--dry-run`, `--output-dir`, `--skip-database-setup`) | observed (`install.go`, `docs/architecture/installation.md`) |
| Default Harnesses and `default-model-config` | observed (`configuration-and-compilation.md`) |
| `--provider OpenAI` (allowed values from `config.proto`); API key read from the environment, variable name [UNVERIFIED] (expected `OPENAI_API_KEY`) | observed / [UNVERIFIED] |
| Install succeeds on kind with 8 GB RAM | [UNVERIFIED] |
| Install run | not run: UNTESTED |
