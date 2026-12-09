# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> **Run on the Platform 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`, one run, one machine; run note):** Part A steps 3 to 6 and the Part B tool and guard worked, after two fixes to the lab files (a registry name the atelet can pull; an `EgressPolicy` for the gateway). The `last_namespace` key and agent-runtime spans were **not** observed; MCP (B1) is design. Part B code added 2026-12-07.
> — kagent v1.0.1 / agentgateway v1.8.1 (revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> What was run: `go build` and `go vet` of `main.go` in a scratch copy (Go 1.27.4, 2026-11-15), `observed locally`. On 2026-12-07 on the Platform (`observed 2026-12-07, kind platform, macOS arm64`): image build and push, apply, Agent `Ready`, a Session, chat, the tool, the guard, suspend and resume, and a durable session. **Not run:** a from-scratch cluster (this one was upgraded), Linux and amd64, `DEMO_TOOLS=off`, the `last_namespace` key itself, agent-runtime spans, MCP.

## Goal

Write the loop yourself (a Go ADK agent), package it as an image, pin it by digest and run it as a kagent `Harness` with `byo: {}`. By the end you can state the `byo` contract and say which parts the platform gives you (`app.New`) and which part is yours (the loop).

## The `byo` contract

| Item | Detail |
|---|---|
| Image | explicit `workload.image` pinned `@sha256:<64 hex>`; CRD pattern rejects tags |
| Command | explicit `workload.command`, non-empty; also `args` optional |
| Bootstrap | the compiler places an immutable bundle in PostgreSQL; the runtime fetches it using `KAGENT_BOOTSTRAP_JSON` and writes `/config` (`config.MaterializeFromBootstrap(ctx, "/config")`). Replaces `MaterializeFromEnv` from alpha14 |
| Config format | `/config/config.json` is ProtoJSON `ADKConfig` `{runtime, agent}`; a BYO root may omit the model; the image must implement the fields it uses |
| A2A | private A2A on `runtime.port` (80); a Go image gets server, TaskStore wrapper and `/readyz` from `app.New` |
| TaskStore | tasks are created and settled through `runtime.control_plane_url`; an upstream A2A server with only an in-memory store is **insufficient** |
| Version match | "Bootstrap requires matching controller and runtime images": build against the **same** kagent as the controller |
| Egress | endpoints must be full DNS names; model calls need an allowed origin: a BYO image has no ModelConfig, so you grant the gateway with an `EgressPolicy` (`observed 2026-12-07`) |
| Env | `Harness.spec.env` takes literals only; no secret-backed env in v1.0.1 |

## Files

| File | Purpose |
|---|---|
| `main.go` | the agent: bootstrap → `llmagent` over an OpenAI-compatible endpoint → `adka2a` executor → `app.New` |
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.9.0`, `a2a-go/v2 v2.8.0` (raised from kagent's `v2.7.0` by ADK v2.9.0), `replace` to a kagent v1.0.1 checkout |
| `Dockerfile` | two stages, both base images pinned by digest |
| `build-push.sh` | `docker buildx build --push` to `REGISTRY` (default `localhost:5001`), prints `IMAGE_REF=<PULL_REGISTRY>/...@sha256:...`; `PULL_REGISTRY` is the name the atelet pulls (see step 3) |
| `harness-and-agent.yaml` | Harness `adk-go-byo` + Agent `adk-go-byo` + an `EgressPolicy` for the gateway (image is a placeholder on purpose) |
| `apply.sh` | renders the placeholders, applies, waits for Ready; optional `AGENT_NAME`, `MODEL_NAME` (default `gpt-oss:120b`), `GATEWAY_URL`, `NS`, `WAIT` |

### Version note

The facts note lists ADK Go `v2.5.0` as "what kagent links". At kagent v1.0.1 `go/go.mod` actually requires `google.golang.org/adk/v2 v2.6.0` and `a2a-go/v2 v2.7.0`. kagent's own managed harness links those. Older text: because `go.mod` replaces `kagent/go` with the checkout, Go's minimal version selection raises ADK Go to `v2.6.0` even if you write `v2.5.0` (the standalone L2.4 stays on `v2.5.0`, which also compiles). Use the version your kagent tag uses; mixing is unsupported.

## Steps

### 1. Get the kagent source at the tag you run

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
```

### 2. Read the code, then compile it

Read `main.go` top to bottom first. Four numbered comments mark the four jobs: bootstrap, **your loop**, sessions, `app.New`.

```bash
ln -s "$KAGENT_SRC" ../_kagent          # go.mod: replace github.com/kagent-dev/kagent/go => ../_kagent/go
go build -o /dev/null . && go vet .
```

**Observed locally (scratch copy, 2026-11-15):** both commands exit 0 with no output. This proves the code compiles against kagent v1.0.1 and ADK Go v2.9.0 (2026-12-07; v2.6.0 on 2026-11-15). It proves nothing about behaviour.

### 3. Build and push; read the digest

```bash
./build-push.sh
```

**Expected:** the script verifies the checkout is at `v1.0.1`, builds for the node architecture, pushes `localhost:5001/day2-adk-byo:l2-3`, and prints

```text
IMAGE_REF=localhost:5001/day2-adk-byo@sha256:<64 hex>
```

Export it: `export IMAGE_REF=localhost:5001/day2-adk-byo@sha256:...`. The tag is only a push handle; the Harness gets the digest. `localhost:5001` resolves inside kind nodes when the registry and a containerd `hosts.toml` mirror exist, as kagent's own `setup-kind.sh` sets them up.

**Update 2026-12-07.** A `byo` image from a different lab, the Day 4 workflow harness (`course/harness/workflow-agent/`, built with ADK Go `v2.9.0`), ran on the Platform with the stock kagent `v1.0.1` controller: Agent `Ready=True`, a Session, three chat turns, suspend and resume (run note). **L2.3 itself ran later that day, below.** How that image reached the atelet: the Platform has no registry, and the Substrate atelet pulls the image itself, inside its own pod, not through the node's containerd. Three image names were tried against a lab registry (`registry:2` in namespace `lab-registry`): `localhost:30500/...` fails (`localhost` is the atelet pod: `connection refused`), `registry.lab-registry.svc.cluster.local[:5000]/...` fails (the atelet speaks plain http only to `localhost` and RFC 1918 addresses: `server gave HTTP response to HTTPS client`, or a 30 s hang on port 443), and the Service **ClusterIP** (`10.96.43.37/...@sha256:...`) works. So `localhost:5001` below is not a usable image name on the Platform as it stands; use a ClusterIP name. This lab's `build-push.sh` has the same `PULL_REGISTRY` variable now (a fix of 2026-12-07).

**Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** `REGISTRY=localhost:30500 PULL_REGISTRY=10.96.43.37 KAGENT_SRC=... ./build-push.sh`, with the push through `kubectl port-forward -n lab-registry svc/registry 30500:80`, took about 50 s for `linux/arm64` and printed `IMAGE_REF=10.96.43.37/day2-adk-byo@sha256:9de46a077a0deddd1d5e513e95c1a41023822a0f0933e9295e77d6294ce451a4`. The `KAGENT_SRC` copy had no git tag, so a scratch `git init` and `git tag -a v1.0.1` satisfied the script's check (a clone of the tag does).

### 4. Declare the Harness and Agent

```bash
./apply.sh
```

`apply.sh` refuses a reference without `@sha256:`. Try the raw file first to see the CRD say no:

```bash
kubectl apply -n kagent -f harness-and-agent.yaml     # expected: rejected, image does not match the digest pattern
```

**Expected after `apply.sh`:** the Agent becomes Ready (golden Actor boots, `/readyz` answers on 8081, snapshot taken; about a minute `[inferred]`), and the script prints `latestSuccessfulRevision` and `workloadImage` equal to your `IMAGE_REF`.

**Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** with `AGENT_NAME=l23-adk-go-byo` (the script renames the Harness, the Agent and the EgressPolicy) the three objects were created; `Accepted`, `ResolvedRefs`, `Compatible` and `EgressPoliciesApplied` were True; `Ready=True` ("ActorTemplate golden snapshot is ready") was there 5 s after the apply, which is not a cold-start measurement; `status.workloadImage` equalled `IMAGE_REF`. The raw file was refused as written above (`spec.workload.image` pattern; the `EgressPolicy` origin placeholder is refused too).

**Why the `EgressPolicy` (a fix to this lab, 2026-12-07).** A `byo` Harness has no ModelConfig, so nothing grants its runtime the gateway origin. The first chat, without the policy, failed with `agent run failed` and, in the worker pod log, `dial tcp: lookup agentgateway-proxy.agentgateway-system.svc.cluster.local on 169.254.17.1:53: no such host`. `harness-and-agent.yaml` now holds an `EgressPolicy` (origin `http://agentgateway-proxy.agentgateway-system.svc.cluster.local`) and `Agent.spec.egressPolicyRefs`; `apply.sh` derives the origin from `GATEWAY_URL`. After it was applied, the same Session answered without a restart.

### 5. Chat (needs the Day 1 gateway)

```bash
kagent agent session create --agent adk-go-byo -n kagent
kagent agent invoke --session <ID> --task "Say hello in one sentence." -n kagent
```

The kagent CLI needs a port-forward to the controller (`kubectl port-forward -n kagent svc/kagent-controller 18083:8083`) and `--api-url http://localhost:18083 --gateway-url http://localhost:18083`, as in `course/Day1/labs/e2e/test-day1-install.sh`, section 6. **Observed 2026-12-07:** the Session was created (state `RUNTIME_STATE_READY`); "Say hello in one sentence." answered "Hello!" (`observed 2026-12-07, kind platform, macOS arm64`).

The agent reads `OPENAI_BASE_URL` from `Harness.spec.env` and holds no key; agentgateway injects it. If `GATEWAY_URL` differs from the default in `apply.sh`, export it first. Without the gateway this step fails at the model call, which is expected; the Ready check in step 4 still counts.

### 6. Break it on purpose: durable or not?

1. `kagent agent invoke --session <ID> --task "My name is Ada."`
2. Wait for the turn to settle and the Actor to suspend (the controller does it; there is no public Session suspend control), or delete the worker pod.
3. `kagent agent invoke --session <ID> --task "What is my name?"`

The compiler sets `session_db_url` for BYO Harnesses too. If it is used, the sqlite session store on `/data` (a DurableDir) survives suspend and the agent remembers. If not, `main.go` logs "no session_db_url" and uses in-memory sessions, and the answer is lost on replacement. **Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`): the durable case.** "My name is Ada." was answered, the Actor was `ACTOR_STATE_SUSPENDED` in `kubectl ate get actors -a kagent` right after the answer, and "What is my name?" in the same Session answered "Your name is Ada." The worker pod log has the line `durable session store` and the ADK sqlite queries (`session/database/service.go`); there was no `no session_db_url`. Read the container log (`kubectl ate logs actor ...` or the worker pod) for the line `durable session store` vs `no session_db_url` (the worker pod log is where the Actor's stdout lands: `kubectl logs -n kagent <worker pod>`).

## Checkpoint

- `go build` and `go vet` pass.
- `IMAGE_REF` ends in `@sha256:` and 64 hex characters.
- Agent `adk-go-byo` `Ready=True` and `status.workloadImage` equals your digest.
- A chat answers through the gateway (this needs the `EgressPolicy`, step 4).
- You can answer: what does `app.New` give a BYO author, and why must the controller and image versions match?

## Part B (code added 2026-12-07; tool and guard run on the Platform 2026-12-07; the state key not observed; MCP stays design)

> **Code exists for the tool, the guard and the state write; the MCP toolset (B1) is design only.** The code is `agent.go` in this folder, built on ADK Go `v2.9.0`. `observed locally` 2026-12-07 (Go 1.27.4): it builds and vets against the kagent v1.0.1 checkout, and `agent_test.go` passes with a scripted fake model. On the Platform it ran once with `gpt-oss:120b` behind the gateway (`observed 2026-12-07, kind platform, macOS arm64`; see B2, B3 and the evidence table). Background: [Lecture](../../Lecture.md) sections 5.2, 5.4 and 5.5.

**Goal.** Extend the Part A agent with the three things block 5 teaches: a tool, one guard in a `before_tool` callback, and State that should survive a suspend.

**Version, once.** kagent v1.0.1's managed harness links ADK Go `v2.6.0`; this lab's own ADK code uses `v2.9.0`. Building `main.go` this way lifts `a2a-go/v2` from `v2.7.0` to `v2.8.0` in the lab's `go.mod`. Whether a `byo` image built so talks correctly to the v1.0.1 controller at run time was `observed` on 2026-12-07 for a different image (the Day 4 workflow harness) and for this lab's image (Part A steps 3 to 6).

### What the code does (`agent.go`)

| Piece | Name in the code | ADK Go API |
|---|---|---|
| function tool | `describe_namespace`, canned data, no cluster access | `functiontool.New` |
| state write | key `last_namespace`, set inside the tool | `ctx.State().Set` |
| before-tool guard | `blockNamespaces`: rejects `kube-system`, `kagent`, `agentgateway-system` by returning a map with `error` | `llmagent.BeforeToolCallback` in `llmagent.Config.BeforeToolCallbacks` |
| switch | `DEMO_TOOLS=off` gives the plain Part A agent | `newLoop` |

`main.go` builds the agent through `newLoop`. Rebuild, push, read the new digest, `./apply.sh` (Part A steps 3 and 4). Offline check: `go test ./...` runs `TestToolRunsAndWritesState`, `TestBeforeToolRejectsBlockedNamespace` and `TestDemoToolsOffGivesPlainAgent` against a scripted fake model.

### B1. Add an MCP toolset (design only: no code)

The Platform has no MCP server for this lab. With any Streamable HTTP MCP server reachable by a **full DNS name**, the change would be:

```go
mcp, _ := mcptoolset.New(mcptoolset.Config{Endpoint: os.Getenv("MCP_URL")}) // MCP_URL: a literal in Harness.spec.env
// llmagent.Config{..., Toolsets: []tool.Toolset{mcp}}
```

Env values are literals only: no token in `Harness.spec.env`. Day 3 puts this hop behind agentgateway with the caller's identity. **Expected (design):** the model's tool list shows the server's tools, and a call is a function-call event followed by a function-response event (lecture 5.4).

### B2. The guard

Ask the agent to describe `default`: the tool runs and answers with the canned summary. Ask for `kube-system`.

**Expected (matches the unit test):** the tool is skipped, the model receives `{"error": "namespace ... is blocked by policy ..."}` as the tool's answer and tells you so. **Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** in a fresh Session, "Describe the namespace default." answered "The default namespace contains three pods, and all of them are currently Ready." (the canned summary "3 pods, all Ready"), and "Describe the namespace kube-system." answered "Access to the kube-system namespace is blocked; please choose a different namespace." That the tool ran is read from the answer: the Actor's stdout has no tool log line and there are no `execute_tool` spans (see the evidence table). Not run: `DEMO_TOOLS=off`. Set `DEMO_TOOLS=off` in `Harness.spec.env` and the agent has no tool at all.

**Say it in one sentence:** the guard stopped the model, not a caller. Anything else in the pod can still do what the tool does. Authorization is the gateway's job (Day 3).

### B3. State that survives a suspend

`describe_namespace` writes `last_namespace`. Two turns on one Session, with the Actor suspended between them (the controller does it at the task boundary); log or ask the agent for the last namespace.

**Expected.** If the compiler's `session_db_url` is used, the value is still there after the suspend, because the sqlite file is on `/data`. If the container log says `no session_db_url`, it is gone: in-memory sessions.

**Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** the session store was sqlite (`durable session store` in the log) and the Actor was suspended between turns (step 6 above, and each turn of the Session of B2 started the Actor again from the snapshot). Asked "What was the last namespace I asked you to describe?", the agent answered "kube-system". That answer can come from the conversation history, so it does **not** show that the key `last_namespace` survived: nothing outside the Actor reads the sqlite file or the State, and this run did not look for another way.

### Part B checkpoint

- `go test ./...` passes; the blocked namespace gets the error map and the allowed one the summary.
- You can say why the guard is not authorization.
- You know whether the session store was durable (the log line) and, honestly, that the `last_namespace` key itself cannot be read from outside the Actor.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `go: ... requires go >= 1.27.5` | upgrade Go; the lab's `go.mod` declares 1.27.5 |
| `replace ../_kagent/go: no such file` | step 2 symlink missing |
| `buildx` cannot find `kagent` context | run `build-push.sh`, not a bare `docker build`; it passes `--build-context kagent=...` |
| Apply rejected: image pattern | a tag was used; use the digest |
| Apply rejected: `BYO harnesses must specify workload.command` | `command` missing |
| `ImagePullBackOff` or Agent not Ready | the atelet cannot pull the image name: `localhost:...` is the atelet pod, a `*.svc.cluster.local` name is tried over https only; use a registry Service ClusterIP (see the Update 2026-12-07 note after Step 1 of the build; the Platform has no registry); architecture mismatch (`PLATFORM=linux/arm64\ | amd64`) |
| Agent not Ready, bootstrap error in logs | image and controller versions differ, or the control-plane origin is not allowed by golden egress |
| Model call fails, worker log `lookup agentgateway-proxy... no such host` | no egress grant for the gateway origin: a `byo` Harness has no ModelConfig; apply the `EgressPolicy` and `egressPolicyRefs` of `harness-and-agent.yaml` (`observed 2026-12-07`) |
| Model call fails, other | gateway URL |
| `Compatible=False` | image not digest-pinned or not resolvable |
