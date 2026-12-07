# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> **Part B added 2026-12-07 (ADR-0020): code for the tool, guard and state in `agent.go`; MCP is design; UNTESTED.** Part A below is unchanged.
> **Status: UNTESTED draft 2026-11-15** — kagent v1.0.1 / agentgateway v1.8.1 (ADR-0008 stack, accepted 2026-11-27; revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> What was run: `go build` and `go vet` of `main.go` in a scratch copy (Go 1.27.4, 2026-11-15), `observed locally`. The image build, the registry push, the cluster apply and every chat are **not run**.

## Goal

Write the loop yourself (a Go ADK agent), package it as an image, pin it by digest and run it as a kagent `Harness` with `byo: {}`. By the end you can state the `byo` contract and say which parts the platform gives you (`app.New`) and which part is yours (the loop).

## The `byo` contract (`observed`, kagent v1.0.1 `configuration-and-compilation.md`, `go/core/test/byoa2a/main.go`)

| Item | Detail |
|---|---|
| Image | explicit `workload.image` pinned `@sha256:<64 hex>`; CRD pattern rejects tags |
| Command | explicit `workload.command`, non-empty; also `args` optional |
| Bootstrap | the compiler places an immutable bundle in PostgreSQL; the runtime fetches it using `KAGENT_BOOTSTRAP_JSON` and writes `/config` (`config.MaterializeFromBootstrap(ctx, "/config")`). Replaces `MaterializeFromEnv` from alpha14 |
| Config format | `/config/config.json` is ProtoJSON `ADKConfig` `{runtime, agent}`; a BYO root may omit the model; the image must implement the fields it uses |
| A2A | private A2A on `runtime.port` (80); a Go image gets server, TaskStore wrapper and `/readyz` from `app.New` |
| TaskStore | tasks are created and settled through `runtime.control_plane_url`; an upstream A2A server with only an in-memory store is **insufficient** |
| Version match | "Bootstrap requires matching controller and runtime images": build against the **same** kagent as the controller |
| Egress | endpoints must be full DNS names; model calls need an allowed origin `[UNVERIFIED]` for a BYO image |
| Env | `Harness.spec.env` takes literals only; no secret-backed env in v1.0.1 |

## Files

| File | Purpose |
|---|---|
| `main.go` | the agent: bootstrap → `llmagent` over an OpenAI-compatible endpoint → `adka2a` executor → `app.New` |
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.9.0`, `a2a-go/v2 v2.8.0` (raised from kagent's `v2.7.0` by ADK v2.9.0), `replace` to a kagent v1.0.1 checkout |
| `Dockerfile` | two stages, both base images pinned by digest |
| `build-push.sh` | `docker buildx build --push` to `localhost:5001`, prints `IMAGE_REF=...@sha256:...` |
| `harness-and-agent.yaml` | Harness `adk-go-byo` + Agent `adk-go-byo` (image is a placeholder on purpose) |
| `apply.sh` | renders the placeholders, applies, waits for Ready |

### Version note

The facts note lists ADK Go `v2.5.0` as "what kagent links". At kagent v1.0.1 `go/go.mod` actually requires `google.golang.org/adk/v2 v2.6.0` and `a2a-go/v2 v2.7.0` (`observed` 2026-11-15). kagent's own managed harness links those. The lab code was moved to ADK Go `v2.9.0` on 2026-12-07 (`observed locally`: builds and vets against the v1.0.1 checkout; Go `>= 1.26.10`); whether an image built so talks to the v1.0.1 controller is `[UNVERIFIED]`. Older text: because `go.mod` replaces `kagent/go` with the checkout, Go's minimal version selection raises ADK Go to `v2.6.0` even if you write `v2.5.0` (the standalone L2.4 stays on `v2.5.0`, which also compiles). Use the version your kagent tag uses; mixing is unsupported.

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

Export it: `export IMAGE_REF=localhost:5001/day2-adk-byo@sha256:...`. The tag is only a push handle; the Harness gets the digest. `localhost:5001` resolves inside kind nodes when the registry and a containerd `hosts.toml` mirror exist, as kagent's own `setup-kind.sh` sets them up (`observed`). **Day 2 installs nothing (ADR-0001), and whether the Day 1 Platform provides this registry is `[UNVERIFIED]`**; if it does not, this lab is build-only until the course decides where `byo` images are pushed.

### 4. Declare the Harness and Agent

```bash
./apply.sh
```

`apply.sh` refuses a reference without `@sha256:`. Try the raw file first to see the CRD say no:

```bash
kubectl apply -n kagent -f harness-and-agent.yaml     # expected: rejected, image does not match the digest pattern
```

**Expected after `apply.sh`:** the Agent becomes Ready (golden Actor boots, `/readyz` answers on 8081, snapshot taken; about a minute `[inferred]`), and the script prints `latestSuccessfulRevision` and `workloadImage` equal to your `IMAGE_REF` (`inferred`: the status field is documented as "the image of the desired compiled revision").

### 5. Chat (needs the Day 1 gateway)

```bash
kagent agent session create --agent adk-go-byo -n kagent
kagent agent invoke --session <ID> --task "Say hello in one sentence." -n kagent
```

The agent reads `OPENAI_BASE_URL` from `Harness.spec.env` and holds no key; agentgateway injects it. If `GATEWAY_URL` differs from the default in `apply.sh`, export it first. Without the gateway this step fails at the model call, which is expected; the Ready check in step 4 still counts.

### 6. Break it on purpose: durable or not?

1. `kagent agent invoke --session <ID> --task "My name is Ada."`
2. Wait for the turn to settle and the Actor to suspend (the controller does it; there is no public Session suspend control), or delete the worker pod.
3. `kagent agent invoke --session <ID> --task "What is my name?"`

The compiler sets `session_db_url` for BYO Harnesses too (`observed` in source: `go/core/internal/translator/adkconfig/builder.go:93`). If it is used, the sqlite session store on `/data` (a DurableDir) survives suspend and the agent remembers. If not, `main.go` logs "no session_db_url" and uses in-memory sessions, and the answer is lost on replacement. **Which case you get is `[UNVERIFIED]`**; read the container log (`kubectl ate logs actor ...` or the worker pod) for the line `durable session store` vs `no session_db_url`. Mixing the ADK executor with kagent's TaskStore, HITL and snapshot resume is `[UNVERIFIED]` too.

## Checkpoint

- `go build` and `go vet` pass.
- `IMAGE_REF` ends in `@sha256:` and 64 hex characters.
- Agent `adk-go-byo` `Ready=True` and `status.workloadImage` equals your digest.
- You can answer: what does `app.New` give a BYO author, and why must the controller and image versions match?

## Part B (UNTESTED, added 2026-12-07): a function tool, a before-tool guard, session state; MCP stays design

> **Code exists for the tool, the guard and the state write; the MCP toolset (B1) is design only.** The code is `agent.go` in this folder, built on ADK Go `v2.9.0`. `observed locally` 2026-12-07 (Go 1.27.4): it builds and vets against the kagent v1.0.1 checkout, and `agent_test.go` passes with a scripted fake model. It was **not** run on a cluster and with a real model: everything is UNTESTED (ADR-0020). Background: [Lecture](../../Lecture.md) sections 5.2, 5.4 and 5.5.

**Goal.** Extend the Part A agent with the three things block 5 teaches: a tool, one guard in a `before_tool` callback, and State that should survive a suspend.

**Version, once.** kagent v1.0.1's managed harness links ADK Go `v2.6.0`; this lab's own ADK code uses `v2.9.0`. Building `main.go` this way lifts `a2a-go/v2` from `v2.7.0` to `v2.8.0` in the lab's `go.mod`. Whether a `byo` image built so talks correctly to the v1.0.1 controller at run time is `[UNVERIFIED]`.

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

Env values are literals only: no token in `Harness.spec.env`. Whether egress from a `byo` image to that server is allowed is `[UNVERIFIED]`. Day 3 puts this hop behind agentgateway with the caller's identity. **Expected (design):** the model's tool list shows the server's tools, and a call is a function-call event followed by a function-response event (lecture 5.4).

### B2. The guard

Ask the agent to describe `default`: the tool runs and answers with the canned summary. Ask for `kube-system`.

**Expected (design, matches the unit test):** the tool is skipped, the model receives `{"error": "namespace ... is blocked by policy ..."}` as the tool's answer and tells you so. Set `DEMO_TOOLS=off` in `Harness.spec.env` and the agent has no tool at all.

**Say it in one sentence:** the guard stopped the model, not a caller. Anything else in the pod can still do what the tool does. Authorization is the gateway's job (Day 3).

### B3. State that survives a suspend

`describe_namespace` writes `last_namespace`. Two turns on one Session, with the Actor suspended between them (the controller does it at the task boundary); log or ask the agent for the last namespace.

**Expected (design).** If the compiler's `session_db_url` is used (`observed` in source: `go/core/internal/translator/adkconfig/builder.go:93`), the value is still there after the suspend, because the sqlite file is on `/data`. If the container log says `no session_db_url`, it is gone: in-memory sessions. The value's type after a restore from sqlite is `[UNVERIFIED]`. A key with the `user:` prefix would be per Session unless the call carries an authenticated user name (`observed`: `server/adka2a/v2/metadata.go`), `[UNVERIFIED]` in behaviour.

### Part B checkpoint

- `go test ./...` passes; the blocked namespace gets the error map and the allowed one the summary.
- You can say why the guard is not authorization.
- You know whether `last_namespace` survived the suspend, and which log line told you.

### Part B evidence

| Claim | Label | Source | Run result |
|---|---|---|---|
| `agent.go` builds and vets against kagent v1.0.1 with ADK Go v2.9.0; `agent_test.go` passes with a fake model | `observed locally` | 2026-12-07, Go 1.27.4 | pass (scratch) |
| A `before_tool` result skips the tool; the model sees the error as the result | `observed` in source and in the unit test | `internal/llminternal/base_flow.go` `callTool` (v2.9.0) | `[ ]` on a cluster |
| An image built with ADK v2.9.0 and a2a-go v2.8.0 works with the v1.0.1 controller | `[UNVERIFIED]` | none | `[ ]` |
| State survives suspend with the compiler's `session_db_url` | `[UNVERIFIED]` | `builder.go:93` (URL set), no run | `[ ]` |
| MCP tools reach the model from a `byo` image through egress | `[UNVERIFIED]` | none, no code | `[ ]` |

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `go: ... requires go >= 1.27.3` | upgrade Go; kagent v1.0.1 declares 1.27.3 |
| `replace ../_kagent/go: no such file` | step 2 symlink missing |
| `buildx` cannot find `kagent` context | run `build-push.sh`, not a bare `docker build`; it passes `--build-context kagent=...` |
| Apply rejected: image pattern | a tag was used; use the digest |
| Apply rejected: `BYO harnesses must specify workload.command` | `command` missing |
| `ImagePullBackOff` or Agent not Ready | node cannot reach `localhost:5001`; check that the Platform provides the registry and its `hosts.toml` mirror (kagent's `setup-kind.sh` writes one; the Platform may not); architecture mismatch (`PLATFORM=linux/arm64\|amd64`) |
| Agent not Ready, bootstrap error in logs | image and controller versions differ, or the control-plane origin is not allowed by golden egress |
| Model call fails | gateway URL, or egress for the gateway host not allowed to a BYO image `[UNVERIFIED]` |
| `Compatible=False` | image not digest-pinned or not resolvable |

## Evidence table

| Claim | Label | Source | Run result |
|---|---|---|---|
| `main.go` compiles against kagent v1.0.1 + ADK Go v2.9.0 | `observed locally` | `go build`, `go vet` 2026-12-07 (v2.6.0 on 2026-11-15) | pass (scratch) |
| `byo` CRD rules (digest + command) | `observed` | `harness_types.go` | `[ ]` |
| Base image digests | `observed` | `docker buildx imagetools inspect` 2026-11-15 | `[ ]` re-read when rebuilding |
| Image runs, `/readyz`, golden snapshot | `[UNVERIFIED]` | — | `[ ]` |
| Durable sessions for a BYO ADK-executor agent | `[UNVERIFIED]` | — | `[ ]` |
| Gateway egress from a BYO image | `[UNVERIFIED]` | — | `[ ]` |
