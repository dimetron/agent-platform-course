# Day 2 labs: Substrate internals, own harness on ADK Go, workflows

> **Status: UNTESTED draft 2026-11-15, revised 2026-11-27** to match ADR-0001, 0008, 0010, 0017. Stack per ADR-0008 (accepted): kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1, kind v0.33.0 + node v1.37.0 (fallback kind v0.31.0 + node v1.35.0). The pins were amended on 2026-12-07 (ADR-0008); `AGENTS.md` and the lock file carry them.
> Ukrainian: [README.uk.md](README.uk.md). Lecture: [../Lecture.md](../Lecture.md). Deck: [../slides.html](../slides.html).
> Evidence labels: `documented`, `observed` (read in source or in a registry), `inferred`, `[UNVERIFIED]`. Nothing here ran on a cluster. Output blocks are labelled **expected** and are not recordings, except where a block says "observed locally".

`platform.sh`, `versions.env`, checker scripts and CI do **not** exist. Nothing below calls them. The **course adapters for the book's chapters do not exist either** ("not built; UNTESTED", see L2.1).

## Update 2026-12-07 — Part B of L2.3 and L2.4 (ADR-0020)

[ADR-0020](../../../docs/adr/0020-adk-workflows-thread-days-2-to-4.md) puts an ADK block in every Day. Two labs get a **Part B**, described as **partly code, partly design** (`UNTESTED`): the lab code uses ADK Go `v2.9.0`, while kagent v1.0.1's managed harness links `v2.6.0`:

- **L2.3 Part B:** code (`agent.go`) for a function tool, one `before_tool` guard and a state write; the MCP toolset is design.
- **L2.4 Part B:** code for an LLM node (`CLASSIFIER=llm`) that replaces `classify`; the iterative refinement loop and the tool node are design. It is the only Day 2 step that needs a model for a local run.

Part A of both is unchanged. Lecture sections 5 and 8 are the background.

## Update 2026-12-04 — what the first recorded run changes for Day 2

Day 1's Production install ran once on the target pin (Local deploy, macOS arm64): DRY-RUN-GA-2026-12-04. **No Day 2 lab was run; every lab here stays UNTESTED.** What the run adds:

- **The Platform these labs run on now exists** as [`course/platform/`](../../platform/README.md): Substrate, two CloudNativePG databases, kagent with the WorkerPool `kagent-default` and the Harnesses `kagent-default`, `codex-default`, `claude-default`, and the gateway. Namespaces: `kagent`, `ate-system`, `podcertificate-controller-system`.
- **The Agent conditions, as seen** on a test Agent: `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready`, with the Ready message "ActorTemplate golden snapshot is ready" (19 s on a warm cluster). Use these names in L2.1.
- **Substrate's view, as seen** with `kubectl ate` `v1.0.0`: `get actor-templates -a kagent` and `get actors -a kagent` work without a token and print a warning that you act as the shared identity `system:serviceaccount:ate-system:ate-client`. A Session's Actor is named `session-<session id>` and its template `kagent/<agent>-<revision prefix>`.
- **Suspend is fast:** a new Session with no turn was `ACTOR_STATE_SUSPENDED` 6 seconds after creation (seen once).
- **Open for `byo` labs (L2.3, L2.5):** the Platform has no local image registry. The book's setup uses a `kind-registry` container; the Platform repo does not create one yet.
- **Not in the Platform yet:** Langfuse, so no trace step of Day 2 can work.

## Lab index

| Lab | Title | Needs a cluster | Time | Notes |
|---|---|---|---|---|
| [L2.1](L2.1-trace-revision/README.md) | **Book chapters 3-5** (WorkerPool, ActorTemplate, golden Tag; capacity, router, 503, parking; snapshot fidelity, Suspend, Pause, forks) through adapters, then the same objects under a kagent Agent | yes | about 90 min `[UNVERIFIED]` | replaces the old trace-only L2.1 (ADR-0017). Part A is **not runnable until the adapters are built**; part B (the trace scripts) is |
| [L2.2](L2.2-harness-and-template/README.md) | A custom `Harness` and a shared `AgentTemplate`; sessions pinned to revisions | yes | 45 min | course-authored, kept |
| [L2.3](L2.3-byo-harness-adk-go/README.md) | A `byo` harness in ADK Go: build, digest-pin, deploy | yes + registry | 60-90 min, plus Part B (code and design) | course-authored, kept; chat needs the Day 1 gateway; Ready check does not. **Part B (added 2026-12-07, UNTESTED, design only):** MCP toolset, a `before_tool` guard, session state |
| [L2.4](L2.4-workflow-graph/README.md) | ADK Go workflow graph: routing + parallel + HITL, run locally. **Preview** | **no** (Part B needs a model for a local run) | 30 min, plus Part B (code and design) | course-authored, kept; accepted inside the fixed Day, preview status. **Part B (added 2026-12-07, UNTESTED, design only):** LLM node replaces `classify`, a refinement loop, an optional tool node |
| [L2.5](L2.5-pi-go-byo/README.md) | Bonus: pi-go as `byo` (sketch) | yes | open | course-authored, kept; `[UNVERIFIED]` sketch, not a lab to grade |

L2.4 Part A and the Go build in L2.3 work without a cluster; do them first if the cluster is not ready. Order before Day 3: L2.1, L2.2, L2.3 (Part A, then read Part B), L2.4 (Part A, then read Part B). L2.5 is optional.

## Day 2 start state (everything is already running, ADR-0001)

Day 2 installs nothing. The start state is what Day 1 left, installed through ArgoCD from your Platform repo:

| Item | How to check | Source |
|---|---|---|
| Platform pods Ready: kagent, Substrate (`ate-system`: `ate-api-server`, `ate-controller`, `atelet`, `atenet-router`, `atenet-egress`), agentgateway, the shared S3 store | `kubectl get pods -n ate-system` and `-n kagent` | ADR-0001, ADR-0009 |
| kagent v1.0.1 with fork v1.0.1. Whether this pair runs on node v1.37.0 is not yet observed; the fallback is the book's kind v0.31.0 + node v1.35.0 | `kubectl get nodes -o wide`, `kagent version` | ADR-0008 amendment, `[UNVERIFIED]` |
| Snapshots in the shared S3 store, bucket `ate-snapshots` (RustFS is the leading candidate) | the store's own tooling; no course command chosen yet | ADR-0010, `[UNVERIFIED]` |
| WorkerPool `kagent-default` and Harnesses `kagent-default`, `codex-default`, `claude-default` | `kubectl get workerpools.ate.dev,harnesses -n kagent` | `observed` kagent `configuration-and-compilation.md`; whether the Argo-installed Platform creates the same objects is `[UNVERIFIED]` |
| ModelConfig `default-model-config` | `kubectl get modelconfig -n kagent` | `observed` |
| (L2.3 chat only) agentgateway from Day 1, reachable by a full DNS name | `kubectl get svc -A \| grep agentgateway` | Day 1 |
| (L2.1 part A) a `kubectl-ate` that reports fork v1.0.1 and a credential plus access policy | `kubectl ate --help`, `kubectl ate get atespaces` | `[UNVERIFIED]` on the Argo-installed Platform |

There is **no skip-ahead install** on Day 2. If a Day 1 checkpoint failed, repair it against Day 1's checkpoints. The old path (clone kagent, `setup-kind.sh`, `kagent install`) is removed because it builds a second cluster.

### The book, by reference (ADR-0017)

L2.1 uses `solo-io/substrate-book-src` (https://github.com/solo-io/substrate-book-src), the examples for Christian Posta's *Agent Substrate* book. Licence: **Apache-2.0**. The course links to it and copies nothing. Pinned commit: `e655c83`. Learners clone it themselves, outside this repo:

```bash
git clone https://github.com/solo-io/substrate-book-src "$HOME/src/substrate-book-src"
git -C "$HOME/src/substrate-book-src" checkout e655c83
```

Never run its `scripts/setup-kind.sh`. Details, the adapter override list and the checkpoints are in [L2.1](L2.1-trace-revision/README.md).

## Install: tools for Day 2

| Tool | Why | Check |
|---|---|---|
| Go `1.27.3` or newer | kagent v1.0.1 `go/go.mod` declares `go 1.27.3`; the BYO image compiles against it | `go version` |
| Docker with `buildx` | L2.3 builds one image and pushes it to the local registry | `docker buildx version` |
| `ko` | optional alternative to Docker. **Not required and not used in the labs.** If you use it, you must still push to the registry and read the **digest**, because a `byo` image must be digest-pinned | `ko version` |
| kubectl / jq / git | inspection, scripts, cloning the book (kind itself is Day 1; v0.33.0 per ADR-0008) | `kubectl version --client` |
| kagent CLI v1.0.1 | `agent session create`, `agent invoke` (not `install`: Day 2 installs nothing) | `kagent version` |
| `kubectl ate` | read Actors and ActorTemplates (they are not CRDs). Build from the fork: `git clone --depth 1 --branch v1.0.0 https://github.com/kagent-dev/substrate && cd substrate && go install ./cmd/kubectl-ate`. Needs a credential (`--token-file`) and an access policy, see the fork's `docs/guides/authentication.md`: `[UNVERIFIED]` on the Argo-installed Platform. **Required for L2.1 part A**, optional elsewhere | `kubectl ate --help` |

Every lab uses environment variables for secrets (`OPENAI_API_KEY`). No file in this directory holds a key.

### Why a local registry and not `kind load`

A `byo` Harness must reference `image@sha256:<digest>`. `kind load docker-image` copies an image into the node's containerd under a tag; the manifest digest that the Harness needs is not guaranteed to exist there `[inferred]`. A registry returns a real manifest digest on push, which is what `build-push.sh` reads. The scripts assume a registry at `localhost:5001` (the kind registry from kagent's own `setup-kind.sh`). **Whether the Day 1 Platform provides that registry, and which one learners push to, is not decided** (`[UNVERIFIED]`); until it is, treat L2.3 as build-only. If you only have `kind load`, also treat L2.3 as build-only.

## Cleanup

```bash
kubectl delete -n kagent agent adk-go-byo support-a support-b pi-go --ignore-not-found
kubectl delete -n kagent harness adk-go-byo day2-kagent pi-go --ignore-not-found
kubectl delete -n kagent agenttemplate support-persona --ignore-not-found
kubectl delete -n kagent workerpools.ate.dev day2-pool --ignore-not-found
rm -f course/Day2/labs/_kagent        # only if build-push.sh created the symlink
# Book objects (L2.1 part A): the book's own teardown-example.sh is not run (it assumes its own cluster); the adapter's teardown is not built.
# Do NOT delete the kind cluster or the registry: the cluster is the shared Platform that Days 3 and 4 use.
```

Deleting a Harness that Agents still reference leaves those Agents not Ready; delete Agents first (the order above).

## Evidence summary for Day 2

| Claim used in the labs | Label | Source |
|---|---|---|
| `Agent` = template + `harnessRef`; Harness never embedded | `observed` | kagent v1.0.1 `go/api/v1alpha3/agent_types.go` |
| `byo` needs digest-pinned `workload.image` and `workload.command` | `observed` | `harness_types.go` CEL rules |
| Harness has no status; the Agent reports revisions, `workloadImage`, conditions | `observed` | `configuration-and-compilation.md`, `agent_types.go` |
| Substrate 7 Actor states (enum); a separate Pause command not found, but the glossary defines Pause as a local-snapshot operation: unresolved | `observed` (states), `[UNVERIFIED]` (Pause) | fork v1.0.1 `api/ateapi/v1/ateapi.proto` L880-887; `GLOSSARY.md` |
| Manifests decode strictly into the v1.0.1 Go types | `observed locally` 2026-11-15 | scratch test in `$TMPDIR`; CEL rules and admission **not** exercised |
| `go build` / `go vet` of L2.3, `go test` and a console run of L2.4 | `observed locally` 2026-11-15 | scratch copies, Go 1.27.4, see each lab |
| Book chapters 3-5: objects, commands, checkpoints | `documented` (book README and verifier, commit `e655c83`); chapter 4 and 5 commands `inferred` | `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md` |
| Book adapters | not built; UNTESTED | — |
| Book labs run against an existing Substrate as shipped | no (hard-wired cluster, names, images, platform values) | deep dive section 5, `observed` in code |
| Part B of L2.3 and L2.4: steps and expected results | design, `UNTESTED`; LLM node, tool, guard and state are code with offline tests (`observed locally`); loop, tool node and MCP are design; names read in ADK Go `v2.9.0` and kagent `v1.0.1` source | 2026-12-07; no cluster run |
| Everything that needs a cluster | `[UNVERIFIED]` | no cluster in this session |
