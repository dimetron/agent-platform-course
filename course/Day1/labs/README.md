# Day 1 labs — index

**Status: L1.1 PARTLY TESTED 2026-12-06 (Local deploy); every other lab UNTESTED.** What to install first: [PREREQUISITES](../PREREQUISITES.md). Rewritten 2026-11-27 to match ADR-0001, 0002, 0003, 0008 (as amended) and 0009. Pins: kagent `v1.0.1` / fork `kagent-dev/substrate v1.0.0` / agentgateway `v1.7.0`; kind `v0.33.0` with node `v1.37.0` (fallback kind `v0.31.0` + node `v1.35.0` + Pod Certificate feature gates, never run). The lock file `course/platform/platform-lock.json` pins the rest of what is built.
Ukrainian: [README.uk.md](README.uk.md). Lecture: [../Lecture.md](../Lecture.md). Slide and diagram changes: [../SLIDE-TODO-2026-11-27.md](../SLIDE-TODO-2026-11-27.md).

> **Partly built.** The Platform repo seed, the lock file, the bootstrap command and the Substrate bootstrap Job exist in `course/platform/` and ran once (2026-12-04). The dev container, the adapters and six Platform components do not exist. Some lab folders still hold 2026-11-15 helper scripts that encode the old design (`L1.1-kind-cluster/create-cluster.sh`, `L1.2-kagent-install/install.sh`, `L1.3-agentgateway/kubernetes/install.sh`). Where a step needs something that does not exist it is written as `[UNVERIFIED]`. An "expected output" is `inferred` unless it says `observed`.

## Update 2026-12-06 — Gitea, Keycloak, SSO and one address for every UI

**Status now: L1.1 is PARTLY TESTED (Local deploy, macOS arm64), with identity included. Every other lab is UNTESTED.** Record: [DRY-RUN-GA-2026-12-06](../../../research/dry-runs/DRY-RUN-GA-2026-12-06.md). This block replaces the "Not built" line of the 2026-12-04 block below for Keycloak.

- **New in the Platform:** Gitea (the Platform repo ArgoCD reads on Day 1), Keycloak through its operator with the realm `platform`, SSO for ArgoCD (through Dex), the kagent UI and the agentgateway UI (through oauth2-proxy), and the Gateway `platform-ingress`.
- **One address pattern:** `http://<name>.localhost:8080` for `argocd`, `kagent`, `agentgateway`, `keycloak`, `gitea`. No port-forward. One user, `learner`; the password is in the cluster (`task password`).
- **New required tools:** Go (the agents are written in Go with ADK) and `kubectl-ate`. Optional: Task, for `task up`, `task status`, `task urls`, `task push`, `task test`. The full list is in [PREREQUISITES](../PREREQUISITES.md).
- **Proved by one run from scratch:** 20 Applications Synced and Healthy, the three sign-ins, a test Agent Ready, a Session created. 44 checkpoints passed, 1 skipped.
- **Not proved:** a model call (no key in the run), so L1.3 traffic, L1.4 chat and trace, and L1.5 are still UNTESTED. The Codespace was not run.
- **Not built:** cert-manager, the OTel Collector, Langfuse, agentevals, the CI runner, keycloak-config-cli, the dev container.
- **The model is Ollama Cloud** (`gpt-oss:120b`) through the gateway; the key is `OLLAMA_API_KEY`. Text below and in L1.3 and L1.4 that names OpenAI and `OPENAI_API_KEY` is out of date. A call with a key was not run.
- **Know this for Day 3:** the kagent **controller** still accepts unauthenticated calls; SSO protects the UI path only.

## Update 2026-12-04 — what now exists and what a run proved

**Status now: L1.1 is PARTLY TESTED (Local deploy, macOS arm64). Every other lab is UNTESTED.** Record: [DRY-RUN-GA-2026-12-04](../../../research/dry-runs/DRY-RUN-GA-2026-12-04.md).

- **Exists:** the Platform repo seed [`course/platform/`](../../platform/README.md) (lock file, kind config, bootstrap, app-of-apps) and the install test [`e2e/test-day1-install.sh`](e2e/test-day1-install.sh). `L1.0-tools/check-tools.sh` is updated for the Production install.
- **Proved by one run:** cluster on Kubernetes 1.37 without feature gates, ArgoCD, 16 Applications Synced and Healthy, Substrate, two CloudNativePG databases, kagent, the gateway objects, a test Agent Ready and a Session created.
- **Not proved:** a model call (no key in the run), so L1.3 traffic, L1.4 chat and trace, and L1.5 are UNTESTED. The Codespace was not run.
- **Not built:** Keycloak, cert-manager, the OTel Collector, Langfuse, agentevals, the CI runner, the dev container. Text below that says the Platform repo "does not exist" is out of date; text about these six components is still the target design.

### The install test

```bash
cd course/Day1/labs/e2e
./test-day1-install.sh                              # fresh cluster "platform-e2e", deleted at the end
CLUSTER=platform REUSE=1 ./test-day1-install.sh     # check the cluster you built in L1.1
OPENAI_API_KEY=... KAGENT_CLI=/path/to/kagent-v1.0.1 ./test-day1-install.sh   # also the chat checkpoint (never run)
```

It writes one ledger line per checkpoint (`PASS`, `FAIL`, `SKIP`, `INFO`) and an evidence folder, and exits non-zero on any `FAIL`. A `SKIP` is not a pass.

## What Day 1 is now

Day 1 installs the **whole Platform** through the ArgoCD **Production install** from the learner's own **Platform repo**, in the first 20–30 minutes from Codespace prebuilds (ADR-0001, 0002). Components: kind, ArgoCD, cert-manager (for the Langfuse ClickHouse operator, not for Substrate), kagent, Agent Substrate with gVisor, agentgateway, Keycloak (operator) with SSO, CNPG PostgreSQL, the S3 store, the OTel Collector, Langfuse, agentevals and a self-hosted CI runner. Days 2–4 install nothing. `kagent install` is the **Simple install**: shown briefly and the fallback when the sync fails.

## Labs (IDs and folders are unchanged; roles changed)

| Lab | Role now | Needs | Code on disk (state) |
|---|---|---|---|
| [L1.0 tools](L1.0-tools/README.md) | Learner environment ready: Codespace from prebuild, or Local deploy tools | [PREREQUISITES](../PREREQUISITES.md) | `check-tools.sh` (updated 2026-12-06) |
| [L1.1 kind cluster](L1.1-kind-cluster/README.md) | **Role changed:** cluster + `proxy_arp` + ArgoCD bootstrap + **Production install** + SSO login | L1.0 | `kind-config.yaml`, `create-cluster.sh` (old design, stale) |
| [L1.2 kagent install](L1.2-kagent-install/README.md) | **Role changed:** the **Simple install**, the fallback; content kept | L1.0 + a kind cluster, `OPENAI_API_KEY` | `install.sh`, `verify.sh` (still valid for this role) |
| [L1.3 agentgateway](L1.3-agentgateway/README.md) | **Role changed:** verify the Platform's gateway; standalone mode is a side exercise | L1.1 (or L1.0 for standalone) | `standalone/`, `kubernetes/` (imperative; superseded for Kubernetes mode) |
| [L1.4 hello agent](L1.4-hello-agent/README.md) | hello `Agent` through the gateway, then its Langfuse trace | L1.1 + L1.3 | `hello.yaml`, `chat.sh` |
| [L1.5 suspend and resume](L1.5-suspend-resume/README.md) | observe **Suspend** and resume; what survives | L1.4 | `observe.sh` |
| [L1.6 ADK Go hello](L1.6-adk-go-hello/README.md) | optional: the same agent in ADK Go | L1.0, a reachable gateway | `main.go`, `go.mod` |

Rename proposals are in `SLIDE-TODO-2026-11-27.md`, not on disk.

## Prerequisites

- **Codespace:** a GitHub account and Codespaces quota. The machine size goes into the listing only after a recorded dry run has measured the full Platform; 8-core is the working assumption, about 15 hours a month of free personal quota (ADR-0003, `documented`). The dev container does not exist yet.
- **Local deploy:** Docker running, macOS (arm64/amd64) or Linux. Windows: WSL2 `[UNVERIFIED]`. The whole Platform is far heavier than the old `kagent install` stack; the numbers (RAM, CPUs, disk) are **`[UNVERIFIED]`: not measured**. Langfuse (ClickHouse, Valkey) is the heaviest part (ADR-0006).
- A GitHub account for the Platform repo and the self-hosted runner. Registering a runner needs a token made by hand per learner (ADR-0015).
- An OpenAI API key in `OPENAI_API_KEY` (or the form the Platform repo expects, `[UNVERIFIED]`). Never paste it into a file or a manifest that is committed to Git.
- Internet access: images from ghcr.io, charts from OCI registries, Go modules.
- Both environments are reached on **localhost only**. Tailscale is an Add-on and is not used on Day 1 (ADR-0003).

## One consolidated install section

Versions are pinned. The "latest" shortcut of any installer is never used. In a Codespace these tools come from the dev container (`[UNVERIFIED]`: does not exist). For a Local deploy:

| Tool | Target | Evidence |
|---|---|---|
| Docker | current Docker Desktop / Engine | `[UNVERIFIED]` |
| kind | `v0.33.0` (fallback `v0.31.0`) | `documented` (ADR-0008); kagent v1.0.1 on this combination is `[UNVERIFIED]` |
| kubectl | `v1.37.x` for node `v1.37.0` (`v1.35.x` for the fallback) | `inferred` (within one minor of the node); exact patch `[UNVERIFIED]` |
| helm | `v3.18.x` | `[UNVERIFIED]` (old CI-era number); the lock file will decide |
| git, a GitHub account | any recent | needed for the Platform repo |
| kagent CLI | `v1.0.1`; **only a client** in the Production install, and the installer in the Simple install | `documented` |
| `kubectl-ate` | `v1.0.0`; installed by `course/platform/bootstrap/install-kubectl-ate.sh` with a checksum. Also used by the bootstrap Job | `observed` 2026-12-06 (darwin-arm64) |
| Go | `>= 1.26.6`; **required**: the agents of this course are written in Go with ADK | `observed` in `go.mod`; the host ran `1.27.4` |
| Task | `v3.54.0`, optional: short names for the scripts (`course/platform/Taskfile.yml`) | `observed` 2026-12-06 |
| jq, curl | any recent | |

Install commands for kind and kubectl at the new versions were not checked; use the release pages for `v0.33.0` / `v1.37.0` (`[UNVERIFIED]` URLs). Details: [L1.0](L1.0-tools/README.md).

## Skip-ahead path

A failed lab must not block the next one. With one cluster built on Day 1 (ADR-0001) the rule is "fall back, do not skip".

| If this fails | Do this |
|---|---|
| L1.0 (Codespace does not start, Local tools missing) | Pair with a neighbour for L1.1 to L1.5; the instructor helps with the environment after the break |
| L1.1 (cluster, ArgoCD or a sync wave) | Time-box the diagnosis. Then recreate a kind cluster and do **L1.2, the Simple install**, so L1.4 and L1.5 still work. The fallback replaces only kagent, Substrate and its database; ArgoCD keeps syncing every other Application (ADR-0019). Homework: rebuild the Production install before Day 3. Wiring kagent to Keycloak with the same values is `[UNVERIFIED]` |
| L1.2 | Instructor demo of L1.4 and L1.5 on the shared screen; L1.3 standalone and L1.6 need only Docker, Go and a key |
| L1.3 | L1.4 can point `ModelConfig` straight at OpenAI: drop `baseUrl`, add `apiKeySecret` (see L1.4 fallback) |
| L1.4 | L1.5 needs a working Agent; watch the instructor demo, then do L1.6 |
| L1.6 | Optional; Day 2 starts from a working L1.4 |

## Cleanup

- Local deploy: `kind delete cluster --name <name>` removes everything (the cluster name is set by the template, `[UNVERIFIED]`; the old labs used `kagent`).
- Codespace: stop it when idle (it stops by itself); delete it to free quota. It is never the always-on target (ADR-0003).
- Simple install: `kagent uninstall --delete-worker-pools` (`observed` flag in v1.0.1), or delete the cluster.
- Stop any standalone gateway (Ctrl-C) and unset `OPENAI_API_KEY` in shells you no longer need.
