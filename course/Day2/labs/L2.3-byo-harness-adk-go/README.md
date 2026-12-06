# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> **Status: UNTESTED draft 2026-11-15** — kagent v1.0.1 / agentgateway v1.7.0 (ADR-0008 stack, accepted 2026-11-27; revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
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
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.6.0`, `a2a-go/v2 v2.7.0`, `replace` to a kagent v1.0.1 checkout |
| `Dockerfile` | two stages, both base images pinned by digest |
| `build-push.sh` | `docker buildx build --push` to `localhost:5001`, prints `IMAGE_REF=...@sha256:...` |
| `harness-and-agent.yaml` | Harness `adk-go-byo` + Agent `adk-go-byo` (image is a placeholder on purpose) |
| `apply.sh` | renders the placeholders, applies, waits for Ready |

### Version note

The facts note lists ADK Go `v2.5.0` as "what kagent links". At kagent v1.0.1 `go/go.mod` actually requires `google.golang.org/adk/v2 v2.6.0` and `a2a-go/v2 v2.7.0` (`observed` 2026-11-15). This lab uses those: because `go.mod` replaces `kagent/go` with the checkout, Go's minimal version selection raises ADK Go to `v2.6.0` even if you write `v2.5.0` (the standalone L2.4 stays on `v2.5.0`, which also compiles). Use the version your kagent tag uses; mixing is unsupported.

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

**Observed locally (scratch copy, 2026-11-15):** both commands exit 0 with no output. This proves the code compiles against kagent v1.0.1 and ADK Go v2.6.0. It proves nothing about behaviour.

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

If `ADKAgentConfig.session_db_url` is set by the compiler for a BYO Harness, the sqlite session store on `/data` (a DurableDir) survives suspend and the agent remembers. If not, `main.go` logs "no session_db_url" and uses in-memory sessions, and the answer is lost on replacement. **Which case you get is `[UNVERIFIED]`**; read the container log (`kubectl ate logs actor ...` or the worker pod) for the line `durable session store` vs `no session_db_url`. Mixing the ADK executor with kagent's TaskStore, HITL and snapshot resume is `[UNVERIFIED]` too.

## Checkpoint

- `go build` and `go vet` pass.
- `IMAGE_REF` ends in `@sha256:` and 64 hex characters.
- Agent `adk-go-byo` `Ready=True` and `status.workloadImage` equals your digest.
- You can answer: what does `app.New` give a BYO author, and why must the controller and image versions match?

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
| `main.go` compiles against kagent v1.0.1 + ADK Go v2.6.0 | `observed locally` | `go build`, `go vet` 2026-11-15 | pass (scratch) |
| `byo` CRD rules (digest + command) | `observed` | `harness_types.go` | `[ ]` |
| Base image digests | `observed` | `docker buildx imagetools inspect` 2026-11-15 | `[ ]` re-read when rebuilding |
| Image runs, `/readyz`, golden snapshot | `[UNVERIFIED]` | — | `[ ]` |
| Durable sessions for a BYO ADK-executor agent | `[UNVERIFIED]` | — | `[ ]` |
| Gateway egress from a BYO image | `[UNVERIFIED]` | — | `[ ]` |
