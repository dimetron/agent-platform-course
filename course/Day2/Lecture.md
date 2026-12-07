# Day 2 — Substrate internals, your own harness on ADK Go, workflows

**Course:** Enterprise Agent Platform on Kubernetes and Agent Substrate (FWDays Academy). **Mentor:** Дмитро Рашко, Platform Architect.
**Ukrainian:** [Lecture.uk.md](Lecture.uk.md). **Deck:** [slides.html](slides.html). **Labs:** [labs/README.md](labs/README.md).

> **Status: UNTESTED draft 2026-11-15, revised 2026-11-27** to match ADR-0001, 0008, 0010 and 0017 (ADRs override older text). Nothing here ran on a cluster. The only runs are local Go builds and tests listed in the labs. Times are Europe/Prague.
> Evidence labels: `documented`, `observed` (read in source), `inferred`, `[UNVERIFIED]`. Only a recorded run changes UNTESTED to TESTED.
> **Revised 2026-12-07 (ADR-0020):** retimed to the table below (total still 180); new block 5, ADK agent internals; the Workflows block gains an LLM node, a tool node and four patterns. Everything added is UNTESTED.

## Update 2026-12-04 — what the first recorded run changes for Day 2

Day 1's Production install ran once on the target pin (Local deploy, macOS arm64): DRY-RUN-GA-2026-12-04. **No Day 2 lab was run; every lab here stays UNTESTED.** What the run adds:

- **The Platform these labs run on now exists** as [`course/platform/`](../platform/README.md): Substrate, two CloudNativePG databases, kagent with the WorkerPool `kagent-default` and the Harnesses `kagent-default`, `codex-default`, `claude-default`, and the gateway. Namespaces: `kagent`, `ate-system`, `podcertificate-controller-system`.
- **The Agent conditions, as seen** on a test Agent: `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready`, with the Ready message "ActorTemplate golden snapshot is ready" (19 s on a warm cluster). Use these names in L2.1.
- **Substrate's view, as seen** with `kubectl ate` `v1.0.0`: `get actor-templates -a kagent` and `get actors -a kagent` work without a token and print a warning that you act as the shared identity `system:serviceaccount:ate-system:ate-client`. A Session's Actor is named `session-<session id>` and its template `kagent/<agent>-<revision prefix>`.
- **Suspend is fast:** a new Session with no turn was `ACTOR_STATE_SUSPENDED` 6 seconds after creation (seen once).
- **Open for `byo` labs (L2.3, L2.5):** the Platform has no local image registry. The book's setup uses a `kind-registry` container; the Platform repo does not create one yet.
- **Not in the Platform yet:** Langfuse, so no trace step of Day 2 can work.

## Update 2026-12-07 — ADR-0020 puts ADK in every Day

[ADR-0020](../../docs/adr/0020-adk-workflows-thread-days-2-to-4.md) (accepted 2026-12-07): an audit found about 50 of 720 live minutes on ADK. Day 2 now carries two full ADK blocks. What changed (total stays 180):

- **New block 5, ADK agent internals (30 min):** the Runner loop and Events, Session and State, the model call, tools, callbacks, telemetry, platform vs you own. Section 5.
- **Block 8, ADK Workflows, grows from 25 to 30 min:** an LLM node, a tool node, four patterns by who decides the next step, "Where this goes next". Section 8.
- **Shrunk:** compilation pipeline 20 to 15, Substrate objects 40 to 30, isolation classes plus sessions 20 to 10, harness types and the `byo` contract 25 to 15, shared vs isolated 10 to 5. Wrap-up grows from 5 to 10.
- **Nothing was deleted.** What no longer fits live sits under a **Reading, not shown live** heading in the same section. It is pre-reading, sent before the session.
- **Versions, once:** kagent v1.0.1's managed harness links ADK Go `v2.6.0`; the course's own ADK code (L2.3, L2.4) uses `v2.9.0`. Whether a `byo` image built with `v2.9.0` (which lifts `a2a-go` to `v2.8.0`) talks correctly to the v1.0.1 controller is `[UNVERIFIED]`.
- **Evidence:** every ADK Go name in sections 5 and 8 was read in the `v2.9.0` source on 2026-12-07 (`observed`). Lab code now exists for L2.3 Part B (function tool, guard, state: `agent.go`) and L2.4 Part B (`CLASSIFIER=llm`); both built and passed offline tests locally (`observed locally`), not on a cluster or with a real model. The MCP toolset, the refinement loop and the tool node are design only. All of it is UNTESTED.

## Stack (ADR-0008, accepted 2026-11-27)

ADR-0008 (accepted 2026-11-27) fixes the GA stack. It was amended on 2026-12-07 (fork `v1.0.1`, agentgateway `v1.8.1`); `AGENTS.md` and the lock file carry the same pins. Sources: `docs/adr/0008-ga-stack-pin.md`, `research/notes/GA-STACK-FACTS-2026-11-15.md`.

| Component | Version | Note |
|---|---|---|
| kagent | `v1.0.1` | CRDs `api.kagent.dev/v1alpha3` (GA release, alpha API version) |
| Substrate fork `kagent-dev/substrate` | `v1.0.0` | what kagent v1.0.1 pins (`go.mod` replace); 7 Actor states |
| agentgateway | `v1.8.1` | Day 1 and Day 3; here only as the model hop |
| kind | `v0.33.0`, node `kindest/node:v1.37.0` | ADR-0008 amendment. **Fallback** if the first dry run fails on 1.37: kind `v0.31.0` + node `v1.35.0` (the book's validated pair). Whether 1.37 still needs the Pod Certificate feature gates is `[UNVERIFIED]` |
| Substrate book examples | `solo-io/substrate-book-src` at commit `e655c83`, Apache-2.0 | ADR-0017. Tracks fork v1.0.0. Used through course adapters (section 3.1), never through its `setup-kind.sh` <!-- pin:evidence --> |
| S3 store | bucket `ate-snapshots`, RustFS leading candidate | ADR-0010. One store for Substrate snapshots and Langfuse. RustFS maturity `[UNVERIFIED]` |
| ADK Go | the course's own ADK code (L2.3, L2.4, Day 1 L1.6) uses `v2.9.0` since 2026-12-07; kagent v1.0.1's managed harness links `v2.6.0` | the lock-file pin is `v2.6.0` (kagent `go/go.mod`, `observed`). A `byo` image built with `v2.9.0` lifts `a2a-go` to `v2.8.0`: whether it talks to the v1.0.1 controller is `[UNVERIFIED]`. Go `>= 1.26.10` |
| Go toolchain | `1.27.3`+ | declared by kagent v1.0.1 `go/go.mod` |
| pi-go | `v0.4.0` | L2.5 sketch only, `[UNVERIFIED]` on this stack |
| Workflows module (M-W) | **preview** | accepted inside the fixed Day 2; PROPOSAL-2026-11-04 is the background; ADK workflow API and `adk.declarative/v0.2` may still change |

## Outcomes

After Day 2 a learner can:

1. Create, resume, suspend, fork and recover **Actors** on raw Substrate with the book's deterministic agent (Book chapters 3-5): WorkerPool, ActorTemplate, golden Tag, capacity, 503 and request parking, MEMORY fidelity vs VOLUMES fidelity, Tag forks.
2. Show the same Substrate objects under a kagent `Agent`: Agent → template + `harnessRef` → revision → ActorTemplate → golden snapshot; a kagent Session runs as one Actor.
3. Describe Substrate's model: WorkerPools, Actor states, Suspend vs Pause, snapshot fidelity, `DurableDir`, density through oversubscription, snapshots in the shared S3 store.
4. Choose between gVisor and microVM sandbox classes and say what each means for snapshots (theory).
5. Explain checkpoints, forks and why Sessions stay pinned to a revision.
6. **Say what happens inside one turn of an ADK Go agent (v2.9.0):** the Runner loop and Events, Session and State scopes, the model call through the gateway, tools, callbacks as the place for guards, where telemetry spans come from, and what the Platform gives a `byo` agent versus what you own.
7. Name the four harness types and state the `byo` contract; build and deploy a custom ADK Go agent as `byo` (digest-pinned).
8. Build an ADK Go workflow graph with routing, parallel fan-out, a join, an LLM node, a tool node and a HITL step; name four patterns by who decides the next step; name the validator rules (preview).
9. Say why the managed kagent harness does not run a graph yet, and how Shared subagents differ from the deferred Dedicated ones.

## Timing (about 3 h live; labs are homework)

| # | Block | Min | Content |
|---|---|---|---|
| 1 | Recap, Q&A on the install, and where Day 2 starts | 10 | who had trouble installing the Platform after Day 1; the Platform that is already running (ADR-0001), stack table, what is UNTESTED |
| 2 | Compilation pipeline | 15 (was 20) | Agent → revision → golden snapshot; Demo 1 |
| 3 | Substrate objects: Book chapters 3-5, then the same under kagent | 30 (was 40) | WorkerPool, ActorTemplate, golden Tag; capacity, router, 503; Actor states, Suspend, MEMORY vs VOLUMES fidelity |
| 4 | Isolation classes; sessions, checkpoints, forks | 10 (was 10+10) | gVisor vs microVM (theory); pinned revisions, VOLUMES fidelity forks |
| — | Break | 10 | |
| 5 | **NEW: ADK agent internals** | 30 | Runner loop and Events; Session, State, session service; the model call; tools; callbacks; telemetry; Platform vs you own |
| 6 | Harness types and the `byo` contract | 15 (was 25) | contract table, version match |
| 7 | Custom ADK Go agent as `byo` | 15 | code walk of L2.3 |
| 8 | ADK Workflows in Go (preview); Demo 2 | 30 (was 25) | nodes, routes, HITL, validator; LLM node and tool node; four patterns; where this goes next |
| 9 | Shared vs Isolated subagents; why no graph on the managed harness | 5 (was 10) | |
| 10 | Wrap-up, checkpoint, homework, Q&A | 10 (was 5) | |
| | **Total** | **180** | |

Live ADK time: blocks 5, 7 and 8 are 75 of the 180 minutes. The Substrate blocks (2, 3, 4) are 55, with the 10-minute recap 65.

## 1. Recap and starting state

Everything is already running (ADR-0001). Day 1 installed the whole Platform through ArgoCD from the learner's Platform repo: kind, cert-manager, kagent, Agent Substrate with gVisor, agentgateway, Keycloak, PostgreSQL (CNPG), the shared S3 store, the OTel Collector, Langfuse, agentevals and the CI runner. **Day 2 installs nothing.** It goes deeper into the Substrate and harness Layer that is already there. There is no skip-ahead path: a Day 1 failure is fixed on Day 1's checkpoints, not by a second install on Day 2 (the old `kagent install` skip-ahead is gone).

The model of the platform for today, in one line: **kagent decides what an agent is (compilation); Substrate decides where and how it runs (Actors on Workers)**; PostgreSQL holds Session and task history; the shared S3 store (bucket `ate-snapshots`) holds the snapshots (ADR-0010).

Recorded on Kubernetes 1.37 (ADR-0008 amendment), no feature gates: kagent `v1.0.1` with fork `v1.0.0` from scratch (2026-12-04, 2026-12-06) and with fork `v1.0.1` on an upgraded cluster, not from scratch (2026-12-07). The 1.35.0 fallback was not needed. <!-- pin:evidence -->

## 2. The compilation pipeline: Agent to golden snapshot (15 min)

Three public resources, all `api.kagent.dev/v1alpha3` (`observed`):

| Resource | Owner | Says |
|---|---|---|
| `Harness` | platform team | which runtime variant (`kagent`, `codex`, `claude`, `byo`), workload image/command, env literals, `substrate.workerPoolRef`, `substrate.snapshotPolicy.location` |
| `AgentTemplate` | agent author | model, prompt, tools, skills, plugins, Shared subagents; no runtime status |
| `Agent` | pairs both | `template` (`inline` or `ref`) + `harnessRef`; owns status |

A Harness is **never embedded** in an Agent, so platform owners control runtime policy separately from authors. The resource boundary is not authorization: use RBAC for who may create Harnesses and admission policy to allow-list `harnessRef` values (`documented`).

```mermaid
flowchart TD
    A[Agent] --> T[template: inline or ref]
    A --> H[harnessRef]
    T --> RESOLVE[resolve template tree and references]
    H --> RESOLVE
    RESOLVE --> INPUTS[build explicit inputs]
    INPUTS --> REGISTRY{runtime type}
    REGISTRY --> K[kagent compiler]
    REGISTRY --> X[Codex compiler]
    REGISTRY --> C[Claude compiler]
    REGISTRY --> B[BYO compiler]
    K --> POOL[resolve WorkerPool sandbox class]
    X --> POOL
    C --> POOL
    B --> POOL
    POOL --> REV[immutable revision and digest]
    REV --> ATE[ate-api ActorTemplate]
    ATE --> BUNDLE[bootstrap bundle in PostgreSQL]
    BUNDLE --> GOLDEN[golden Actor boots, snapshot]
    GOLDEN -->|ready| LATEST[latestSuccessfulRevision]
    RESOLVE -->|error| STATUS[Agent status]
    ATE -->|error| STATUS
```

*Diagram: the prepared revision pipeline, `observed` in kagent v1.0.1 `docs/architecture/configuration-and-compilation.md`.*

Points to teach:

- **Revision** is immutable and hashed: workload, config, Agent Card, capacity, snapshot, provenance, inferred egress. Command and args are part of identity. The sandbox class is part of the digest, so a MicroVM revision cannot be confused with a gVisor one.
- **ActorTemplate** lives in Substrate (ate-api, gRPC, PostgreSQL), **not** a CRD. `kubectl get actortemplate` returns nothing; `kubectl ate get actor-templates` does.
- **Golden snapshot**: the golden Actor boots, loads config, becomes ready, and is snapshotted. New Actors start from that snapshot (fast resume, no cold boot per Session).

#### Reading, not shown live

- **Bootstrap bundle** (compiled config + Agent Card, 256 KiB max) is stored per revision. The runtime fetches it during golden initialization with a separate `kagent-bootstrap` JWT audience and saves it at `/data/kagent/bootstrap/bundle.pb` before reporting ready. New Sessions inherit it through the snapshot.
- **Failure keeps the last good revision:** a failed compile leaves `latestSuccessfulRevision` untouched; fresh Sessions use it; existing Sessions keep theirs. `desiredRevision` is empty when compilation failed.
- Where to look when an Agent is stuck: `Agent.status.conditions` (`Accepted`, `ResolvedRefs`, `Compatible`, `Ready`), `warnings`, `workloadImage`; then ate-system pods.

### Demo 1 — read the chain (cluster, 5 min)

| | |
|---|---|
| Command | `cd labs/L2.1-trace-revision && AGENT=assistant NS=kagent ./trace-agent.sh` |
| Expected (`[UNVERIFIED]` format) | conditions `Accepted/ResolvedRefs/Compatible/Ready = True`; `desiredRevision` equal to `latestSuccessfulRevision`; `workloadImage=...@sha256:...`; Harness `kagent-default` → WorkerPool `kagent-default` → class `gvisor`, config `gvisor-default` |
| Timebox | 5 min including questions |
| Fallback | no cluster: show the Mermaid above and `kubectl explain agent.status` output from a screenshot; or run L2.4 (Demo 2) first |

## 3. Substrate runtime model (30 min)

**Live:** the 3.1 chapter table and the "adapters are not built" warning, 3.2, then the Actor states, Suspend at a task boundary and snapshot fidelity from 3.3. **Reading, not shown live:** the adapter override list and the S3 listing in 3.1, and the moving parts, WorkerPools and density in 3.3.

### 3.1 Book chapters 3-5: the Substrate objects, with a deterministic agent

**Credit.** These chapters come from `solo-io/substrate-book-src` (https://github.com/solo-io/substrate-book-src), the examples that go with Christian Posta's *Agent Substrate* book. Licence: Apache-2.0. The course reuses it by reference at commit `e655c83` (ADR-0017): learners clone it, nothing is copied into this repo. Say the credit out loud and keep the link on the slide.

**How it is used.** Learners clone the book at `e655c83` and run chapters 3-5 through **course adapters** against the Substrate their Platform already runs. They **never run the book's `setup-kind.sh`**: it builds a second, imperative kind cluster, which ADR-0001 and ADR-0002 rule out. These chapters **replace lab L2.1**.

**The agent.** The book's "Repo Workbench" is a deterministic 7-step repo-repair state machine with no LLM, so learners watch the Substrate objects, not model behaviour (`observed`, book `README.md`, `workbench/server.py`). Each Actor is one repository run: workflow position in process memory, a private repo in a `DurableDir`.

| Book chapter | Objects | What to show | Checkpoints the book's own verifier asserts (`documented`; not re-run by us) |
|---|---|---|---|
| 3: Worker, template, Actors | WorkerPool `generic-worker`, ActorTemplate `repo-workbench`, golden Tag, Actors `repo-workbench-N` | `kubectl ate create actor`, suspend, resume, durable file survives | new Actors start `SUSPENDED` with no Worker assignment; after resume state is step 0; a second Actor reuses the same Worker; suspend then resume keeps step, transcript and files; replaying a stale step returns HTTP 409 |
| 4: capacity, router, 503, parking | Worker capacity (960 Mi in the book's lab), one 512 MiB Actor fills it | resume a second Actor; request it through the router | direct resume fails `ResourceExhausted`; the router request returns **503** after the parking budget (5 s in the book's lab, 60 s release default); a parked request succeeds once the first Actor suspends (30 s budget, test-only); deleting the Worker pod gives `CRASHED`, then `revert` and `resume` return to the last saved step |
| 5: snapshot fidelity, Suspend, Pause, forks | ActorTemplate `preferredFidelity`, snapshot objects in bucket `ate-snapshots`, Tag `step-6-review` | MEMORY fidelity vs VOLUMES fidelity; `suspend --mode async` vs `--mode sync`; create a Tag from an Actor and fork a new Actor from it | MEMORY fidelity snapshot is 12 objects; async suspend leaves a local snapshot with the durable copy `PENDING` and survives an atelet restart; with VOLUMES fidelity the step resets to 0 but the repaired file stays (that is the `DurableDir`); an Actor forked from the Tag resumes at step 6; deleting the fork deletes its snapshot |

Evidence note: the chapter text of the book is not in the repo. Chapter 3 commands are printed in the book README (`observed`); chapter 4 and 5 commands are reconstructed from the verifier `tests/verify_chapters.py` (`inferred`). Numbers such as 960 Mi are the book lab's values on its own install and will differ on ours until an adapter run measures them (`[UNVERIFIED]`).

**Adapters: not built, so nothing in this table can be run today (UNTESTED).** The ten overrides are below.

#### Reading, not shown live (3.1)

**Snapshots on our Platform.** Snapshots go to the shared S3 store, bucket `ate-snapshots` (ADR-0010; RustFS is the leading candidate, `[UNVERIFIED]` maturity). The book verifier lists snapshot objects by `kubectl exec` into `deploy/rustfs`, so the Chapter 5 object check needs an adapter that lists the shared store instead. How is not decided; no command is written here.

**The adapters: not built; UNTESTED.** As shipped, the book cannot run against an existing Substrate. The overrides an adapter needs (from `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md` section 5.2, `observed` in book code, the fixes `inferred`):

1. **Context.** `lib.sh:13-14` assigns `KUBECTL_CONTEXT=kind-${KIND_CLUSTER_NAME}` unconditionally; make it an input. Drop the `startswith("kind-")` assertion in the verifier if the Learner environment context differs.
2. **CLI and version gate.** `ensure_cli` requires a `kubectl-ate` reporting `v1.0.0` or commit `563df06...`; the Platform's CLI must satisfy it or the gate is relaxed. The webapp image needs the Linux binary.
3. **Lock and digests.** Point `SUBSTRATE_RUNTIME_LOCK` at the course lock file (ADR-0008 amendment) or skip the exact-digest assertions.
4. **Platform values, not adapter work.** They belong in the Platform repo's Substrate values: `atenetRouter.ingressAllowedSPIFFEIDs` must include the book webapp's SPIFFE ID, or the browser path to Actors gets no response; `atenetRouter.requestParking.budget` (the book lab uses 5 s) or stop asserting it; for Chapter 6 on Day 3, `credentialProvider.namespacePolicies`. The `ate-api-authentication` `jwtProviders` entry (audience `api.ate-system.svc`) must accept the webapp's ServiceAccount token.
5. **Names.** Atespace and namespace `book-workbench`, WorkerPool `generic-worker`, template `repo-workbench`: change only on a collision.
6. **Images.** The book publishes none. The course builds and pushes the agent, webapp and source-control images by digest, so no local registry or node mirror is needed.
7. **Cluster-scoped RBAC.** The ClusterRole/Binding and the Role in `ate-system` in `platform.yaml.tmpl` belong in the Platform repo (ArgoCD), not in an imperative apply.
8. **Chapter 4 and 5 assertions.** Make Worker count and capacity, the router ConfigMap name, the S3 listing and the `gs://ate-snapshots/atespaces/book-workbench/` prefix inputs. Do not patch the router ConfigMap (ArgoCD self-heal reverts it); treat the parking-success case as an offline or instructor variant.
9. **Never run `verify_chapters.py` or the Worker-deleting steps on the shared Platform.** Worker loss is for a disposable Local deploy only.
10. **Teardown** deletes the ClusterRole/Binding and the `ate-system` Role by name; it must match whatever the Platform repo created.

Open: whether a Substrate installed through the course's ArgoCD apps keeps the object names the book scripts hard-code (`ate-api-server`, `atenet-router-agentgateway-config`, `deploy/rustfs`, `ate-client`) is `[UNVERIFIED]`. So is CNPG against the book's `verify-full` pod-certificate database connection (ADR-0005 risk).

### 3.2 The same objects under a kagent Agent

After the book's agent, repeat the pattern with an `Agent` (L2.1 part B, scripts in `labs/L2.1-trace-revision/`). A kagent `Agent` compiles to a revision, an ActorTemplate (in ate-api, not a CRD) and a golden snapshot; a **kagent Session runs as one Actor**. Three differences to say out loud:

- Same objects, other owner: the book makes the ActorTemplate by hand; kagent compiles it from `Agent` + `Harness`.
- Fidelity: the book's template uses MEMORY fidelity; kagent templates and Sessions use VOLUMES fidelity (`documented`, section below). Running processes do not survive Suspend; `/data` does.
- Fork: the book forks an Actor from a Substrate Tag at the Substrate layer (MEMORY fidelity resumed at step 6 in the book's verifier); kagent's Session fork works only from VOLUMES fidelity checkpoints (section 4.2). Whether the two layers agree on your cluster is `[UNVERIFIED]`.

### 3.3 Actor states, Suspend and fidelity

**Actor lifecycle (fork v1.0.0, seven states):** the proto lists `RESUMING`, `RUNNING`, `SUSPENDING`, `SUSPENDED`, `CRASHED`, `DELETING`, `REVERTING` (`observed`, `api/ateapi/v1/ateapi.proto` L880-887). **Suspend vs Pause** (course glossary, book terms): **Suspend** saves an Actor to a snapshot and frees its Worker; **Pause** is an operation that takes a local snapshot on the same Worker and is **not an Actor state**. The book's chapter 5 behaviour that matches "local snapshot" is `suspend --mode async` (local checkpoint now, durable copy pending). **Conflict, unresolved:** my earlier reading of fork v1.0.0 found no Pause state or RPC (the states above are the whole enum; the RPC list was not rechecked), and the book mentions Pause only in its alpha-era records (`UPGRADE.md` L48-50, `docs/validation-kagent-alpha3.md` L26, L33: local Pause snapshots recorded through `locality`), not in `docs/validation-kagent-v1.0.0.md` or `tests/verify_chapters.py` (`observed`, 2026-11-27). So whether a separate Pause command exists at v1.0.0 is `[UNVERIFIED]`; teach the glossary meaning, show only `suspend --mode async` and `--mode sync`, and do not demo a `pause` command. <!-- pin:evidence -->

```mermaid
stateDiagram-v2
    [*] --> SUSPENDED : CreateActor
    SUSPENDED --> RESUMING : ResumeActor (assign a worker)
    RESUMING --> RUNNING : restored
    RUNNING --> SUSPENDING : SuspendActor
    SUSPENDING --> SUSPENDED : snapshot taken
    RUNNING --> CRASHED : worker lost or runtime error
    RESUMING --> CRASHED
    SUSPENDING --> CRASHED
    CRASHED --> REVERTING : RevertActor
    RUNNING --> REVERTING : RevertActor
    REVERTING --> SUSPENDED : back to last durable snapshot
    SUSPENDED --> DELETING : DeleteActor
    CRASHED --> DELETING : DeleteActor
    DELETING --> [*]
```

*Diagram: Actor states and operations at fork v1.0.0. States `observed`; the edges for `CRASHED` and `REVERTING` are `documented` in `docs/concepts/architecture.md` (revert from RUNNING, CRASHED, or SUSPENDED with a node-local snapshot) and in the alpha-era lifecycle note (`FLOW-ACTOR-LIFECYCLE`), so edge details at v1.0.0 are `inferred`.* <!-- pin:evidence -->

Facts about the operations:

- A new Session creates its Actor **suspended**; the first message resumes it (`documented`, kagent `runtime-and-lifecycle.md`).
- `SuspendActor` by default keeps the snapshot on the worker's node and uploads it in the background; `--mode=sync` waits for storage (`documented`, `kubectl ate` reference). `RevertActor` discards live or crashed state and returns to the last durable snapshot.
- **Suspend in kagent happens at a task boundary.** The runtime acknowledges the final task update, then the Session lifecycle worker suspends the Actor and records the snapshot. This is not an idle timer. The Session stays logically `READY` while the Actor is suspended, and Substrate ingress resumes it for the next authorized message. There are no public Session suspend/resume controls (standalone Sandboxes keep explicit ones). `INPUT_REQUIRED` and `AUTH_REQUIRED` turns suspend too.
- `config.sessions.idleTtl` (default `604800s`, seven days) is a different thing: it **deletes** Sessions with no task activity. `0s` disables it.

**Snapshot fidelity** (cumulative layers, `documented`):

| Fidelity | Holds | Notes |
|---|---|---|
| VOLUMES fidelity (`VOLUMES`) | contents of `DurableDir` volumes | cheapest; resume cold-boots containers; process memory is lost |
| ROOTFS fidelity (`ROOTFS`) | VOLUMES + container rootfs writes since boot | |
| MEMORY fidelity (`MEMORY`) | ROOTFS + process tree and RAM | Substrate default; tied to the template and sandbox runtime version; the book's `repo-workbench` template uses it |

Write "MEMORY fidelity" and "VOLUMES fidelity" on slides and in speech. Plain "memory" is reserved for the three kinds of agent memory (Session history, Agent memory, Knowledge store, see `GLOSSARY.md`). The book shows two fidelities (MEMORY and VOLUMES); `ROOTFS` is from the fork docs only.

**What kagent uses:** kagent templates and Sessions use VOLUMES fidelity snapshots for suspension (`documented`, `persistence-checkpoints-and-forks.md`). Consequence: **running processes do not survive suspend; the durable directory does.** `/data` is the `DurableDir` (session sqlite at `/data/sessions.db`, the bootstrap bundle). Design agents so that state lives on `/data` or in PostgreSQL, not in process memory. (Alpha14-era notes said "DATA snapshots"; v1.0.1 docs say VOLUMES fidelity.) Snapshot objects land in the shared S3 store, bucket `ate-snapshots` (ADR-0010).

#### Reading, not shown live (3.3)

**Idea:** agents idle most of the time. Substrate maps many Actors onto fewer pre-started workers by suspending idle Actors and resuming them on events (`documented`, fork `docs/concepts/architecture.md`). Claimed numbers are the project's: "10x+ higher density than standard containers", resume under 500 ms, over 500 activations per second. Treat them as vendor claims; we did not measure them (`[UNVERIFIED]`).

**Moving parts** (names from the fork docs; detail in `research/internals-daily/00-COMPONENT-MAP.md`):

| Part | Role |
|---|---|
| `ate-api-server` | gRPC control plane, state in PostgreSQL (Actors, ActorTemplates, Tags, Workers) |
| `ate-controller` | reconciles Worker records with pods |
| `atelet` | node agent; drives the sandbox runtime (checkpoint/restore) |
| `WorkerPool` (`ate.dev/v1`, CRD) | N pre-started worker pods of one sandbox class |
| `SandboxConfig` (CRD, cluster) | versioned sandbox binaries/assets (`gvisor-default`, `microvm`) |
| `atenet` router and egress | ingress to Actors; egress policy and credential injection |

**WorkerPools.** A pool selects a sandbox class (`gvisor` or `microvm`) and resolves a `SandboxConfig`. Kagent's Harness points at a pool by name (`substrate.workerPoolRef`). A pool is platform capacity, not an Agent property; use a separate pool when existing revisions must keep a previous runtime (`documented`).

**Density and oversubscription.** Capacity is workers × per-worker limits, not Actors. `kubectl ate get workers` shows `ACTORS allocated/capacity`, CPU millicores and memory per worker. The compiler resolves `runtimeDefaults.cpu` and `.memory` (default 1 CPU, 1 GiB, both required by Substrate) into each revision. Oversubscription works because most Actors are suspended; a burst of simultaneously active Actors is where it breaks, and `request parking` holds requests while an Actor resumes (`documented`, `docs/concepts/request-parking.md`). Sizing numbers for your workload are `[UNVERIFIED]` until measured.

## 4. Isolation classes, then sessions, checkpoints and forks (10 min)

### 4.1 Isolation classes: gVisor vs microVM (theory)

| | gVisor (`ateworker-gvisor`) | microVM (`ateworker-microvm`) |
|---|---|---|
| Isolation | user-space kernel (`runsc`, Sentry) intercepts syscalls | Kata guest on Cloud Hypervisor: own guest kernel |
| Suspend/resume | native `runsc` checkpoint/restore | memory-only VM snapshot, restored with `userfaultfd` demand paging |
| `DurableDir` | inside the Sentry filesystem, saved as `fs/` and `rootfs/` bundles | host directory shared over virtio-fs, archived as tar |
| Min memory | none enforced by worker | 128 MiB, VMM and `virtiofsd` overhead extra |
| Host needs | gVisor assets via `SandboxConfig` | KVM (nested on VM hosts), runtime assets, device plugin |
| kind default | yes (`KIND_SANDBOX_CLASS=gvisor`) | `setup-microvm.sh`, KVM required |

Source: fork `docs/reference/sandbox-classes.md`, `docs/concepts/architecture.md`; kagent `configuration-and-compilation.md` (`documented`). Selecting `microvm` in a pool does not install its prerequisites. Choice is a trade of syscall-compat and startup cost against isolation strength; we do not benchmark it in this course (`[UNVERIFIED]` for any number). Kind on a laptop or in a Codespace has no KVM, so microVM stays theory today (ADR-0003 context).

### 4.2 Sessions, checkpoints and forks

The Substrate Tag fork you saw in Book chapter 5 is the layer underneath; a checkpoint is kagent's name for a Tag plus Session metadata.

- A **Session** is PostgreSQL state: it pins **one prepared revision** and names one Actor. It is not a Kubernetes resource. `Session.id` equals the public A2A context ID.
- Edit an Agent or AgentTemplate and a **new** revision is prepared; existing Sessions keep their pinned revision; new Sessions use the latest successful one. This is what L2.2 shows.
- **Checkpoint:** a named immutable boundary after a task reaches a terminal state, backed by a Substrate `Tag` (a copied snapshot in independent storage, the shared S3 store). Creation returns `FailedPrecondition` until the snapshot is durable. `INPUT_REQUIRED`/`AUTH_REQUIRED` tasks are not checkpointable.
- **Fork:** a new Session from a checkpoint with new session, context and task IDs; history is copied up to the cutoff. Only VOLUMES fidelity checkpoints can be forked; MEMORY fidelity and ROOTFS fidelity return `FAILED_PRECONDITION`. Forks cold-boot.
- Source Sessions may be deleted while their checkpoints remain; a checkpoint referenced by a fork cannot be deleted.
- CLI: `kagent agent session create|get|list|delete`, `kagent agent invoke --session ID --task ...`. Checkpoint tools are exposed through the `kagent-api` RemoteMCPServer (`documented`, facts note).

```mermaid
flowchart TD
    AGENT[Agent definition] --> REV[runtime revision]
    REV --> SESSION[Session pins revision]
    SESSION --> CONTEXT[A2A context + history]
    CONTEXT --> EVENT[append-only task events]
    CONTEXT --> CHECKPOINT[checkpoint boundary]
    CHECKPOINT --> TAG[Substrate Tag: copied snapshot]
    CHECKPOINT --> FORK[forked Session: new IDs, history copied to cutoff]
```

*Diagram: from Agent to fork, `observed` in `persistence-checkpoints-and-forks.md`.*

#### Reading, not shown live (4)

**Further reading, cite only (ADR-0017).** Michael Levan's `Agentic-AI-The-Hard-Way` (https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way, folder `isolated-agent-substrate/`) has labs on topics the book lacks: `microvm.md` (gVisor vs micro-VM), `multiplexing.md` and `worker-packing.md` (more Actors than Pods), `cost-comparison.md` (Deployment per agent vs Actor per agent). The repo has **no licence**, so the course links to it and copies nothing. The author says the labs were checked against source and **not run end to end** (`documented`); we have not run them either (`UNTESTED`). `multiplexing.md` puts an API key as a literal env value in templates: do not copy that pattern. Notes: `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.

Note: the alpha14 demo README said upstream docs contradicted each other about forks. At v1.0.1 `persistence-checkpoints-and-forks.md` describes forks explicitly; whether forks **work** on your cluster is `[UNVERIFIED]` until run.

## 5. ADK agent internals: one turn of an ADK Go agent (30 min)

**Version and evidence.** The course's own ADK Go code (the L2.3 and L2.4 labs) uses ADK Go `v2.9.0`, the newest tag; the managed `kagent` harness of kagent v1.0.1 links `v2.6.0` (`go/go.mod`, `observed`). Every package, type and field named below was read in the `v2.9.0` tag of `google/adk-go` on 2026-12-07 (`observed`); paths are relative to that tree, and line numbers are left out because they moved between `v2.6.0` and `v2.9.0`. What `v2.7+` changed that touches this section: Go `>= 1.26.10`; spans follow the OpenTelemetry GenAI semantic conventions v2 by default (`ADK_TELEMETRY_SCHEMA_VERSION_OPT_IN=otel_semconv_1_36` restores the old schema); one run is capped at 500 model calls (`RunConfig.MaxLLMCalls`, env `ADK_MAX_LLM_CALLS`). Nothing in this section was run, with or without a model: UNTESTED. Code blocks are sketches and were not compiled. The explanations are adapted from the mentor's own course (Sources) and rewritten in English; each name was re-checked against `v2.9.0`.

**Why here.** Block 7 calls the loop "yours" in the `byo` contract. This block says what that loop does in one turn, so the L2.3 code, the L2.4 graph and Day 3's guards all read against one picture.

### 5.1 The Runner loop and Events (6 min)

```mermaid
sequenceDiagram
    participant C as caller (A2A executor)
    participant R as runner.Runner
    participant S as session.Service
    participant F as LLM flow (llmagent)
    participant M as model.LLM
    participant T as tool.Tool
    C->>R: Run(ctx, userID, sessionID, msg, cfg)
    R->>S: Get (or Create), append the user event
    loop until a final response
        F->>M: GenerateContent(LLMRequest)
        M-->>F: LLMResponse
        F-->>R: model event (text or function calls)
        F->>T: Run(ctx, args), once per function call
        T-->>F: result map
        F-->>R: function-response event
        R->>S: AppendEvent for each event
    end
    R-->>C: iter.Seq2 of events, then the final one
```

*Diagram: one turn, `observed` in `runner/runner.go`, `runner/run_node.go` and `internal/llminternal/base_flow.go` (v2.9.0).*

| Name | Where (v2.9.0) | What it does |
|---|---|---|
| `runner.New(runner.Config{...})` | `runner/runner.go` | `Config` has `AppName`, `Agent`, `SessionService`; optional `ArtifactService`, `MemoryService`, `PluginConfig`, `AutoCreateSession`, `Compaction` |
| `(*Runner).Run(ctx, userID, sessionID, msg, cfg, opts...)` | `runner/runner.go` | returns `iter.Seq2[*session.Event, error]`. A missing Session is an error unless `AutoCreateSession` is set (`getOrCreateSession`) |
| the LLM flow: `Flow.Run`, `runOneStep` | `internal/llminternal/base_flow.go` | one step = build the request, call the model, yield the model event, run the function calls, yield the function-response event. `Run` repeats steps until the last event is a final response |
| `Event.IsFinalResponse()` | `session/session.go` | true when the event has no function calls, no function responses and is not partial (or when `SkipSummarization` or a long-running tool ID is set) |
| `session.Event` | `session/session.go` | embeds `model.LLMResponse`; adds `ID`, `Timestamp`, `InvocationID`, `Author`, `Branch`, `Actions` (`StateDelta`, `ArtifactDelta`, `TransferToAgent`, `SkipSummarization`, ...), `Routes`, `Output`, `RequestedInput`, `NodeInfo` |

```go
r, _ := runner.New(runner.Config{AppName: "app", Agent: root, SessionService: svc})
for ev, err := range r.Run(ctx, userID, sessionID, msg, agent.RunConfig{}) { // msg is a *genai.Content
    if err != nil { break }
    fmt.Println(ev.Author, ev.IsFinalResponse())
}
```

Points to teach:

- **An Event is the unit of everything:** the user message, a model reply (text or function calls), a tool result, a state change, a graph route, a request for human input. If it happened in the turn, it is an event in the Session.
- **A turn ends at the first final response.** A model reply with function calls is not final: the flow runs the tools and asks the model again.
- **Partial events are for the screen.** With streaming on, partial events are forwarded to the caller but the in-memory service's `AppendEvent` returns without storing them (`session/inmemory.go`). The database service was not checked.
- **The A2A executor is a caller of `Run`.** `adka2a` maps the A2A context ID to the ADK session ID and uses `A2A_USER_<contextID>` as the user ID unless the call carries an authenticated user name (`observed`: `server/adka2a/v2/metadata.go`). Since kagent's `Session.id` equals the A2A context ID, **one kagent Session is one ADK Session** in a `byo` agent `inferred`; whether kagent passes a user name to the executor is `[UNVERIFIED]`.
- In v2.9.0 an `llmagent` root runs through the node runtime (`runner/run_node.go`), and a root `llmagent` must be in chat mode.

### 5.2 Session, State and the session service (6 min)

`session.Session` has `ID()`, `AppName()`, `UserID()`, `State()`, `Events()` and `LastUpdateTime()`: an event log plus a State for one conversation (`session/session.go`). State keys have a **scope by prefix**:

| Key | Scope | Stored? |
|---|---|---|
| `name` (no prefix) | this Session | yes |
| `user:name` (`KeyPrefixUser`) | all Sessions of one user in one app | yes |
| `app:name` (`KeyPrefixApp`) | all users of the app | yes |
| `temp:name` (`KeyPrefixTemp`) | this invocation only | no: stripped before the event is stored (`trimTempDeltaState`, `session/inmemory.go`) |

Prefixes are single-level and do not compose (`session/session.go`).

**A state change is a `state_delta` on an event.** `Event.Actions.StateDelta` carries the change. In a tool or a callback, `ctx.State().Set(k, v)` writes into the current event's `StateDelta` and into the live session state (`agent/common_context.go`); `llmagent.Config.OutputKey` stores the agent's reply under a key. The session service applies the delta when it appends the event (`AppendEvent`). So state is event-sourced: replay the events and you get the state back.

```go
_ = ctx.State().Set("user:preferred_lang", "uk") // user scope: kept
_ = ctx.State().Set("temp:draft", "...")         // this invocation only
v, err := ctx.State().Get("user:preferred_lang") // session.ErrStateKeyNotExist if absent
```

**The session service decides what survives.** The interface (`session/service.go`) is `Create`, `Get`, `List`, `Delete`, `AppendEvent`:

| Service | Storage | What survives |
|---|---|---|
| `session.InMemoryService()` | process memory | nothing across a restart; and kagent suspends at VOLUMES fidelity, which drops process memory (section 3.3) |
| `database.NewSessionService(dialector)` (`session/database/service.go`) | SQL through GORM: sessions, events, app state, user state tables | as much as its database |
| kagent `session.NewService(url)` (`go/adk/pkg/session/local.go:71`) | the same GORM service on a sqlite file; the Go runtime strips the driver part of `sqlite+aiosqlite:////data/sessions.db` | `/data` is a `DurableDir`, so it survives Suspend; the compiler sets this URL for `byo` too (section 7) |

Two different "sessions". The **ADK Session** is events plus State in the Actor's sqlite file. The **kagent Session** is PostgreSQL state: it pins one prepared revision, names one Actor and equals the A2A context ID (section 4.2). Session history is one of the three kinds of agent memory in `GLOSSARY.md`.

### 5.3 The model call (3 min)

- `model.LLM` is two methods: `Name()` and `GenerateContent(ctx, *LLMRequest, stream bool) iter.Seq2[*LLMResponse, error]` (`model/llm.go`). `LLMRequest` has `Model`, `Contents`, `Config`, `Tools`. The provider is behind that interface, so swapping it changes nothing above it.
- `openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{BaseURL: ..., API: openaimodel.APIChatCompletions})` (`model/openaimodel/openaimodel.go`). Empty `APIKey` and `BaseURL` fall back to `OPENAI_API_KEY` and `OPENAI_BASE_URL`. The zero value of `API` is the Responses API; `APIChatCompletions` is for compatible endpoints.
- **In the course:** `BaseURL` is agentgateway (a literal in `Harness.spec.env`), and the process holds no `APIKey`: the gateway injects the provider key (Day 1 route; L2.3). That no key is sent when none is set is `inferred`; read it off the first run. The key never enters the Actor, a snapshot or the S3 store.
- The flow builds the `LLMRequest` from the instruction, the Session's events and the tool declarations. The before/after model callbacks (5.5) wrap exactly this call.

### 5.4 Tools, and how a tool call becomes events (6 min)

`tool.Tool` is `Name()`, `Description()`, `IsLongRunning()`; a `tool.Toolset` returns tools for a context (`tool/tool.go`). Three kinds you use today:

| Kind | Constructor (v2.9.0) | Notes |
|---|---|---|
| function tool | `functiontool.New[TArgs, TResults](functiontool.Config{Name, Description}, func(agent.Context, TArgs) (TResults, error))` (`tool/functiontool/function.go`) | the argument type must be a struct or a map; the JSON schema is inferred unless `InputSchema` is set |
| MCP toolset | `mcptoolset.New(mcptoolset.Config{Endpoint: url})` returns a `tool.Toolset` (`tool/mcptoolset/set.go`); pass it in `llmagent.Config.Toolsets` | Streamable HTTP when `Endpoint` is set; `Transport` for others; `RequireConfirmation`; allow-list with `tool.FilterToolset` (`Config.ToolFilter` is deprecated) |
| agent as tool | `agenttool.New(subAgent, &agenttool.Config{SkipSummarization: false})` (`tool/agenttool/agent_tool.go`) | the sub-agent runs in its **own runner and a fresh in-memory session** (section 9) |

**How one tool call becomes events** (`internal/llminternal/base_flow.go`):

1. The model event holds `FunctionCall` parts and is yielded and stored first.
2. `handleFunctionCalls` runs each call. Calls run concurrently by default; with more than one call in a step a merged `execute_tool (merged)` span wraps them.
3. For each call, `callTool` runs, in order: plugin before-tool callbacks, the agent's `BeforeToolCallbacks`, `tool.Run`, the on-tool-error callbacks if it failed, then the after-tool callbacks. An error that no callback handles becomes the result `{"error": "..."}`, so the model sees the failure as data. Since `v2.7` (seen in `v2.9.0`) a panic in a callback or tool is recovered the same way, and the callbacks get a copy of the arguments (`cloneArgs`), so editing `args` in place still changes the call and nothing else (`observed`; the `v2.6.0` code differed in structure only).
4. The results are merged into **one function-response event**; state changes made through the tool's context ride in its `Actions.StateDelta`.
5. The flow calls the model again. It now sees the call and the response in the history.
6. A tool that needs a human (`ctx.RequestConfirmation(hint, payload)`, or `RequireConfirmation` on an MCP toolset) makes the flow emit a confirmation-request event; the client answers and the run continues (`inferred` from `generateRequestConfirmationEvent`). kagent's HITL UI bridge for this is `[UNVERIFIED]` (section 9).

### 5.5 Callbacks are where guards go (5 min)

All are fields of `llmagent.Config` (`agent/llmagent/llmagent.go`); every callback receives `agent.Context`:

| Callback | Signature (after `ctx`) | Return |
|---|---|---|
| `BeforeModelCallbacks` | `(*model.LLMRequest) (*model.LLMResponse, error)` | non-nil response or error: the model call is skipped and that is used (cache, block) |
| `AfterModelCallbacks` | `(*model.LLMResponse, error) (*model.LLMResponse, error)` | non-nil: replaces the response (redact, count tokens) |
| `BeforeToolCallbacks` | `(tool.Tool, args map[string]any) (map[string]any, error)` | non-nil result or error: the tool is skipped and the result is used. Change `args` in place and return `(nil, nil)` to alter the call |
| `AfterToolCallbacks` | `(tool.Tool, args, result map[string]any, error) (map[string]any, error)` | non-nil: replaces the result |

Also `OnModelErrorCallbacks`, `OnToolErrorCallbacks`, `BeforeAgentCallbacks`, `AfterAgentCallbacks`. Callbacks run in the order given until one returns non-nil. A **plugin** (`runner.Config.PluginConfig`) installs the same hooks for a whole runner and runs first (`base_flow.go`).

```go
BeforeToolCallbacks: []llmagent.BeforeToolCallback{
    func(ctx agent.Context, t tool.Tool, args map[string]any) (map[string]any, error) {
        if amt, ok := args["amount"].(float64); ok && t.Name() == "refund" && amt > 100 {
            return map[string]any{"error": "over limit: needs approval"}, nil // tool skipped
        }
        return nil, nil // run the tool
    },
},
```

**Limit of a callback guard** (`inferred`): it is code inside your image. It catches a model mistake, and it is one place to log and count. It is not authorization: the process still holds the tool's reach. The boundary that holds is identity and policy at the gateway, which is Day 3.

### 5.6 Where telemetry spans come from (2 min)

- ADK emits its own spans through the global OpenTelemetry tracer (`internal/telemetry/telemetry.go`, tracer name `gcp.vertex.agent`): `invoke_agent <agent>`, `generate_content <model>`, `execute_tool <tool>`, and for graphs `invoke_workflow <name>` and `invoke_node <node>` (`internal/telemetry/node_tracing.go`). An `AgentNode` skips the `invoke_node` wrapper because the agent already emits `invoke_agent` (`workflow/agent_node.go`).
- **Nothing leaves the process unless a tracer provider with an exporter is installed.** ADK ships a helper, `telemetry.New(ctx, opts...)` (`telemetry/telemetry.go`). kagent's own Go runtime calls its `go/adk/pkg/telemetry.Init` before the first invocation (`go/adk/cmd/main.go:111`) and passes `Telemetry` and `Flush` to `app.New`; that adds request attributes such as the conversation and task IDs to the spans.
- From `v2.7` the span schema follows the GenAI semantic conventions v2 by default; `ADK_TELEMETRY_SCHEMA_VERSION_OPT_IN=otel_semconv_1_36` restores the old one (`observed`: `internal/telemetry/logger.go`). Whether the span names above differ is `[UNVERIFIED]`.
- Message content is off by default: kagent sets ADK's capture variable to `disabled` unless the runtime config asks for span capture (`go/adk/pkg/telemetry/tracing.go:20-25`).
- The L2.3 `main.go` as written calls neither (`observed` in the file): its spans are created and dropped.
- Where the spans land (OTel Collector, Langfuse) is Day 4. They are not in the Platform yet.

### 5.7 What the Platform gives, and what you own (2 min)

For a `byo` ADK agent:

| The Platform gives | You own |
|---|---|
| a Worker, the gVisor sandbox, suspend and resume at a task boundary, snapshots (Substrate) | the loop: the agent, its instruction, tools and sub-agents |
| the private A2A front, `/readyz` and the TaskStore, from `app.New` | the model client and its `BaseURL` |
| the bootstrap bundle and `/config/config.json` | choosing and opening the session service (the URL is given) |
| `session_db_url`, pointing at sqlite on `/data` | what goes in State, and at which scope |
| egress policy and credential injection, so no key in the process | callbacks and guards |
| kagent Session, revision pinning, checkpoints | telemetry init and export |
| telemetry identity (`kagent.runtime=byo`) | the graph, if you run one; the image build and its digest; the version match with the controller |

The managed `kagent` harness does the same assembly for you from `ADKConfig` (`go/adk/cmd/main.go`, `go/adk/pkg/runner/adapter.go`: `CreateRunnerConfig`). `byo` is that assembly in your hands.

## 6. Harness types and the `byo` contract (15 min)

| Type | Runtime | Config the compiler emits | Notes |
|---|---|---|---|
| `kagent` | Go (or Python) ADK | `ADKConfig`, memory, compaction, Shared subagents, HITL extension | default; `kagent.memory` needs an embedding ModelConfig |
| `codex` | Codex App Server | native config, OpenAI/Bedrock model, MCP, skills | needs the Responses API; approvals disabled by policy |
| `claude` | Claude runtime | Anthropic/Bedrock/Vertex model, MCP, skills | |
| `byo` | **your image** | optional `ADKConfig` | the contract below |

Defaults created by `kagent install`: Harnesses `kagent-default`, `codex-default`, `claude-default`, one WorkerPool, `default-model-config`.

**The `byo` contract** (`observed`, v1.0.1):

1. `workload.image` pinned by sha256 digest and a non-empty `workload.command`: CEL rules reject anything else. All images in the platform are digest-pinned.
2. Bootstrap: fetch the immutable bundle with `config.MaterializeFromBootstrap(ctx, "/config")`; read `/config/config.json` (ProtoJSON `ADKConfig`, `runtime` + `agent`). A BYO root may omit the model; the image must implement the fields it uses.
3. Serve private A2A (port from `runtime.port`, 80) and `/readyz` (8081) only after A2A is listening: Substrate may snapshot right after ready. A Go image gets all of it from `app.New(AppConfig, executor)`.
4. Persist tasks through the private TaskStore at `runtime.control_plane_url`. An upstream A2A server with an in-memory store is not enough.
5. Honour the egress trust bundle; do not override reserved runtime env vars. Endpoints must be full DNS names.
6. **Build against the same kagent as the controller.** "Bootstrap requires matching controller and runtime images."

What you own: the loop. What the platform gives: placement, sandboxing, snapshots, TaskStore, session routing, telemetry identity (`kagent.runtime=byo`), egress and credential injection. Section 5.7 lists both columns in full.

#### Reading, not shown live (6)

**How the `claude` and `codex` harnesses are built** (`documented`, kagent v1.0.1 `docs/architecture`; not run). Both keep the front every harness has: a private A2A server in the Actor on port `80` (readiness on `8081`), tasks through the private TaskStore, the bootstrap bundle and the skills on `/data`. Behind that front runs a native runtime that owns the loop and its tools: the Claude runtime (Anthropic, Bedrock or Vertex model; MCP servers over HTTP/SSE) or the Codex App Server (OpenAI or Bedrock model, Responses API required; MCP servers over Streamable HTTP; approvals disabled by policy). Tools are MCP servers the runtime calls itself; model and tool calls leave through the Substrate egress gateway and then agentgateway (Day 3). A Shared subagent runs in-process in the same runtime, not over A2A. How each harness image bridges A2A to its runtime internally is `[UNVERIFIED]`. This is the front you write yourself for `byo`.

## 7. A custom ADK Go agent as `byo`

Walk `labs/L2.3-byo-harness-adk-go/main.go`; four numbered jobs: (1) bootstrap; (2) your loop: `llmagent` + `openaimodel` pointed at the gateway; (3) sessions: sqlite on `/data` when `session_db_url` is set, otherwise in memory; (4) `app.New` with an `adka2a` executor.

Rules of the road: model calls go through agentgateway (the agent holds no key; env values are literals only), the image is digest-pinned, `docker buildx imagetools inspect` gives the digest, `localhost:5001` is the kind registry, and the build compiles against a checkout of kagent `v1.0.1` through a `replace` directive (no Go module tag exists for `./go`). Open points, all `[UNVERIFIED]`: ADK executor with kagent's TaskStore, HITL continuations and snapshot resume; durable sessions for a BYO ADK agent; gateway egress for a BYO image.

**Session store, as read in source.** The compiler sets `session_db_url` to `sqlite+aiosqlite:////data/sessions.db` for `byo` Harnesses too (`observed`: `go/core/internal/translator/adkconfig/builder.go:93`; the `byo` compiler calls the same `Build`, `go/core/internal/translator/byo/compiler.go:36`). The lab's `main.go` opens it with `session.NewService` (`go/adk/pkg/session/local.go:71`). That the store survives a suspend, and that the ADK executor and kagent's TaskStore agree, stay `[UNVERIFIED]` until a run. The lab's `main.go` also does not call kagent's `telemetry.Init` (section 5.6), so ADK spans are created and dropped (`observed` in the file).

pi-go v0.4.0 (L2.5) is the same contract with a loop somebody else wrote; its fit on v1.0.1 is `[UNVERIFIED]`.

## 8. ADK Go workflows (proposed module M-W) (30 min)

Timing inside the block: nodes, routes, HITL and validator 10 min; 8.1 LLM node and tool node 6; 8.2 four patterns 5; "not yet multi-agent" 2; Demo 2 5; 8.3 where this goes next 2.

The `google.golang.org/adk/v2/workflow` package (since `v2.0.0`, `documented`) runs a **graph** of nodes:

| Node | Constructor | Use |
|---|---|---|
| function | `NewFunctionNode`, `NewEmittingFunctionNode` | plain Go step; emitting variant sets routes or requests input |
| tool | `NewToolNode`, `NewNamedToolNode` | call an ADK tool as a step |
| agent | `NewAgentNode` | wrap an agent; `single_turn` mid-graph, `chat` only right after START, **`task` rejected** |
| join | `NewJoinNode` | barrier over all incoming edges; output `map[string]any` by predecessor name |
| parallel worker | `NewParallelWorker` | run a wrapped node over a slice with bounded concurrency |
| dynamic | `NewDynamicNode` | body decides at runtime and calls `workflow.RunNode`; loops with bounded iterations |
| sub-workflow | `NewWorkflowNode` | nested graph with its own START; forwards exactly one terminal output |

Routes: `StringRoute`, `IntRoute`, `BoolRoute`, `MultiRoute`, `Default`. **HITL:** a node emits `NewRequestInputEvent` and returns `ErrNodeInterrupted`; the run ends as `input-required`; the reply resumes the run and becomes the successor's input. Resume is rebuilt from persisted session events, so in-memory sessions lose a paused run on restart. There is no graph fingerprint on resume: do not roll an image with a different graph while tasks are paused (`documented` in the design note).

```mermaid
flowchart LR
  S([START]) --> C[classify]
  C -- REFUND --> P[prepare]
  C -- BUG --> B[handle_bug]
  C -- OTHER --> O[handle_other]
  P --> PO[check_policy]
  P --> HI[check_history]
  PO --> J{{gather: join}}
  HI --> J
  J --> A[approve: HITL]
  A --> F[finish_refund]
```

*Diagram: the L2.4 graph. Routing, parallel fan-out, join, HITL.*

**Validator rules and review rules** (`workflow/validation.go`, `documented`; tests in L2.4):

| Rule | Enforced by ADK? |
|---|---|
| Two or more **unconditional** edges into a non-join node (fan-in) are rejected: `ErrUnsupportedFanIn` | yes |
| An **unconditional loop** is rejected: `ErrUnconditionalCycle`; loops need a conditional back-edge | yes |
| A **task-mode** agent node is rejected | yes |
| Unreachable nodes, duplicate names, duplicate edges, two default routes | yes |
| **Convergent routes:** exclusive routed branches converging on a non-join node pass ADK validation (only unconditional edges are counted); the course/harness design forbids it, give each branch its own terminal | no: review rule |
| **Fan-out without gather:** branches that never meet in a join leave several terminal outputs; top-level behaviour `[UNVERIFIED]` | no: review rule |
| Conditional routing **into** a join: the barrier waits for a branch that never fires; run can look successful with the downstream skipped | no: review rule |

### 8.1 An LLM node and a tool node (6 min)

L2.4 Part A has only Go function nodes. Two more node kinds make the graph useful, both from `workflow/` in v2.9.0 (`observed`):

- **LLM node.** Wrap an `llmagent` with `workflow.NewAgentNode(agent, workflow.NodeConfig{})` (`workflow/agent_node.go`). In a graph the default mode is `single_turn`: one model turn, no chat with the user (`llmagent.Config.Mode`, `agent/llmagent/llmagent.go`). The reply becomes the node's `Output` for the next node; `OutputKey` also stores it in State. List the agent in `workflowagent.Config.SubAgents`, as upstream's `examples/workflow/routing/llm/main.go` does. The model behind it is the same `openaimodel` pointed at agentgateway (section 5.3).
- **Tool node.** `workflow.NewToolNode(tool, cfg)` or `NewNamedToolNode(name, tool, cfg)` (`workflow/tool_node.go`) runs a `tool.Tool`, such as a function tool from section 5.4, as a step. The model is not involved; the node's output is the tool result. A tool that is not directly runnable is rejected at construction. Wrapping a tool from an MCP toolset is the Day 3 case and is `[UNVERIFIED]` here.
- **Step budgets.** `NodeConfig.Timeout` bounds one activation of a node; `NodeConfig.RetryConfig` sets retries (`workflow/config.go`).

The pattern the upstream example shows: **the model labels, the code routes.** A classifier LLM node answers one word; a function node normalises it and sets `Event.Routes`; edges with `StringRoute` pick the branch. The label is never trusted as a route name without that normalising step.

```go
classifier, _ := llmagent.New(llmagent.Config{
    Name: "classify", Model: m, OutputKey: "label",
    Instruction: "Answer with one word: REFUND, BUG or OTHER.",
})
classifyNode, _ := workflow.NewAgentNode(classifier, workflow.NodeConfig{})
route := workflow.NewEmittingFunctionNode("route", routeByLabel, workflow.NodeConfig{})
lookup, _ := functiontool.New(functiontool.Config{Name: "lookup_invoice", Description: "..."}, lookupInvoice)
lookupNode, _ := workflow.NewNamedToolNode("lookup_invoice", lookup, workflow.NodeConfig{})
// edges: Start -> classifyNode -> route; then StringRoute edges as in L2.4; SubAgents: {classifier}
```

*Sketch, not compiled. The LLM node exists in L2.4 Part B (`CLASSIFIER=llm`); the tool node is design.*

### 8.2 Who decides the next step: four patterns (5 min)

A graph is a way to say who decides what happens next. Read the ladder top to bottom: each rung hands one more decision away from your code.

| Pattern | Who decides the next step | ADK pieces | Where in the labs |
|---|---|---|---|
| **Parallel + join** | the code: the shape of the graph | two unconditional edges, then `NewJoinNode` | L2.4 Part A |
| **Router** | the model labels, the code routes | LLM node + emitting function node + `StringRoute` edges | L2.4 Part B |
| **Iterative refinement loop** | the model judges, the code bounds | a **conditional** back-edge from a reviewer to a writer; a counter in State and `NodeConfig.Timeout` stop it. An unconditional cycle is rejected (`ErrUnconditionalCycle`) | L2.4 Part B (design) |
| **Human approval** | the human | `NewRequestInputEvent` and `ErrNodeInterrupted` | L2.4 Part A |

The refinement loop is the one with a cost risk. ADK's own `loopagent.Config.MaxIterations` treats `0` as unlimited (`agent/workflowagents/loopagent/agent.go`), and ADK has no sentinel error for an exhausted loop in `workflow/errors.go`: write your own bound and your own error.

**The declarative YAML.** `adk.declarative/v0.2` (`kind: AgentSystem`) is the owner's own spec; its implementation is the branch `feat/adk-declarative-workflows` of `dimetron/kagent`, **not** an upstream ADK feature (ADR-0020; `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`). ADK Go has no public declarative loader: its own YAML loader is `internal` and chain-style. Day 4 writes the L2.4 graph as this YAML. Today, teach the Go API.

**What counts as a separate agent.** A 2026 empirical study of 443 open-source LangGraph systems that ship deployment artifacts found that 67.3% are fixed workflows or single-agent applications, that 40.7% of the systems making architectural claims overstate their agent count, and that only three give an agent role its own container (Mastouri et al., arXiv 2612.05071; `documented` from the abstract and the threats-to-validity section, not something we ran; the authors use a control-based definition of an agent, and other definitions would give other numbers). The lesson for this module is `inferred`, not from the paper: an ADK workflow graph is a set of steps, and in L2.4 all nodes run inside one process, one Session and one isolation boundary, so the whole graph is **one** Agent however many `agent` nodes it holds. Something is a separate agent when it has its own context, identity and isolation boundary, which on Agent Substrate means its own Actor; the Dedicated subagent that would give you that is not implemented in kagent v1.0.1 (section 9). Ask of every graph you draw: where is the isolation boundary?

**Demo 2 — run the graph locally (no cluster, 5 min):**

| | |
|---|---|
| Command | `cd labs/L2.4-workflow-graph && go test ./... && go run . console` then type `refund for invoice 42`, then `yes` |
| Expected | tests `ok`; the console prints `Approve refund? (policy: ... \| history: ...) Answer yes or no.` then `refund issued`. With `no`: `refund declined`. `the app crashed` goes to `bug queue: ...` (`observed locally` 2026-11-15, piped stdin) |
| Timebox | 5 min |
| Fallback | no network or no Go: show the transcript above from this file and the four test names in `main_test.go` |

### 8.3 Where this goes next (2 min)

- **Day 3:** a workflow whose tool node calls an MCP server through agentgateway with the caller's identity, a guard callback, and a human approval step.
- **Day 4:** the same graph as a YAML document (`adk.declarative/v0.2`) with CEL for routing and guards, baked into a `byo` image, then a loop that scores traces in Langfuse and proposes a better prompt through a pull request. The loop is a design until a recorded run.
- Both are UNTESTED (ADR-0020). The Go API in this section stays the reference: the YAML compiles to the same graph.

## 9. Shared vs Isolated subagents, and why the managed harness has no graph (5 min)

Kagent has two distinct subagent mechanisms (`observed`, `a2a-subagents.md`):

| | Shared (works) | Dedicated / Isolated (deferred) |
|---|---|---|
| Binding | `AgentTemplate.spec.tools[].subAgent.templateRef` | `agentRef` — commented out in source, absent from the served API |
| Runtime | compiled into **one** runtime under the parent's Harness; native in-process subagent | separate Agent with its own Harness and Session, over A2A |
| Sessions | shares the root runner's session store | would have its own |
| Status | supported by kagent, Codex and Claude per capability | **not implemented**; policy-enforced cross-Session delegation also not implemented |

**Agent as tool is a third thing.** ADK's `agenttool.New(agent, cfg)` runs the wrapped agent in its **own runner with a fresh in-memory session**, seeded with a copy of the caller's State minus the `_adk` keys, and returns the last content event as the tool result (`observed`: `tool/agenttool/agent_tool.go`, v2.9.0). Its events are not in the parent's Session and are not durable. It is neither kagent's Shared subagent (shares the root runner's session store) nor a Dedicated one (own Actor).

**Why no graph on the managed harness:** the `kagent` harness compiles an agent tree into `ADKConfig` (model, prompt, tools, Shared subagents) and runs it with an LLM-driven loop. `ADKConfig` has no node/edge/route schema, and v1.0.1 does not compile one. To run a workflow graph on the platform today, ship it as a `byo` image (L2.3 wiring + L2.4 graph); kagent's HITL UI bridge for `adk_request_input` is `[UNVERIFIED]` (kagent's own HITL extension `https://kagent.dev/extensions/hitl/v1` uses `tool_approval_request` / `ask_user_request`). Not implemented in kagent v1.0.1 at all: dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

#### Reading, not shown live (9)

A runtime **remote A2A tool** exists in the Go and Python ADK: it sends an A2A message to an addressable remote agent and keeps child task/context IDs, so a parent can continue a child in `input-required`. That is a runtime helper, not platform delegation.

## 10. Checkpoint (end of the session)

Learners answer in chat, one line each:

1. Which object holds `latestSuccessfulRevision`, and what keeps a Session on an old revision?
2. Why does an Actor lose process memory on suspend but not `/data`? Name the fidelity.
3. In Book chapter 4, why does the second Actor get a 503, and what frees the parked request?
4. Name two parts of the `byo` contract that the CRD enforces and two it does not.
5. Which validator error stops a fan-in without a join?
6. Why can't the managed kagent harness run your graph?
7. What ends the loop inside one turn of an ADK agent, and which event carries a tool's result?
8. Where does a guard on a tool call go, and why is it not authorization?

Labs before Day 3: L2.1 (Book chapters 3-5 through adapters, then the kagent trace) → L2.2 → L2.3 (needs a registry; Part B is a design) → L2.4 (workflows, preview, local; Part B is a design); L2.5 is optional. The adapters for L2.1 do not exist yet.

## Caveats

- **UNTESTED:** no cluster run exists. Output formats shown as "expected" are `[UNVERIFIED]`.
- **Pin:** ADR-0008 (accepted) fixes kagent `v1.0.1`, fork `v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` + node `v1.37.0`. On 1.37 the Day 1 install ran from scratch with fork `v1.0.0` (2026-12-04, 2026-12-06) and after an upgrade with fork `v1.0.1` (2026-12-07); no Day 2 lab has run. <!-- pin:evidence -->
- **Book adapters:** not built; L2.1 part A is UNTESTED and cannot run as written. Book numbers (960 Mi, 5 s budget) are the book's lab values.
- **Pause:** glossary term vs earlier "no Pause at v1.0.0" reading: unresolved, `[UNVERIFIED]`.
- **Levan's repos:** no licence; cited only.
- **ADK Go version:** the managed harness of kagent v1.0.1 links `v2.6.0` (`observed`); the course's own ADK code uses `v2.9.0`; the pairing at run time is `[UNVERIFIED]`.
- **API stability:** all kagent CRDs are `v1alpha3` even in a GA release.
- **Substrate numbers** (density, resume latency) are the project's claims, not measurements.
- **ADK internals (section 5)** and **LLM and tool nodes (section 8)** are read from `v2.9.0` source, not run. The code sketches were not compiled. Whether an OpenAI-compatible client sends no key when none is set is `inferred`.
- **L2.3 and L2.4 Part B:** the function tool, guard, state write and LLM node are code with offline tests; the MCP toolset, refinement loop and tool node are design. Nothing ran on a cluster.
- **M-W workflows** is a preview; `adk.declarative/v0.2` is a local design, not upstream.
- Disk space: building images and Go modules needs several GB free; the authoring host ran at 100% disk, which limited local builds.

## Sources

- `docs/adr/0001`, `0008` (with amendments), `0010`, `0017`; `GLOSSARY.md` (Substrate section); `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`; `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.
- `solo-io/substrate-book-src` `e655c83` (Apache-2.0): `README.md`, `scripts/lib.sh`, `tests/verify_chapters.py`, `manifests/*`.

- `research/notes/GA-STACK-FACTS-2026-11-15.md`; kagent `v1.0.1` (`558e3d76`): `docs/architecture/{configuration-and-compilation,runtime-and-lifecycle,persistence-checkpoints-and-forks,human-in-the-loop,a2a-subagents,sandboxes}.md`, `go/api/v1alpha3/*`, `go/go.mod`, `go/core/test/byoa2a/main.go`, `go/adk/cmd/main.go`, `helm/kagent/templates/{harnesses,substrate-workerpool}.yaml`.
- Fork `kagent-dev/substrate v1.0.0` (`563df06f`): `docs/concepts/architecture.md`, `docs/reference/{sandbox-classes,kubectl-ate,glossary}.md`, `api/ateapi/v1/ateapi.proto`. <!-- pin:evidence -->
- `google/adk-go` `v2.5.0`: `workflow/validation.go`, `workflow/join_node.go`, `examples/workflow/*`.
- `google/adk-go` `v2.9.0` (read 2026-12-07, sections 5 and 8): `runner/runner.go`, `runner/run_node.go`, `internal/llminternal/base_flow.go`, `session/{session,service,inmemory}.go`, `session/database/service.go`, `agent/llmagent/llmagent.go`, `agent/common_context.go`, `model/llm.go`, `model/openaimodel/openaimodel.go`, `tool/{tool.go,functiontool/function.go,mcptoolset/set.go,agenttool/agent_tool.go}`, `internal/telemetry/{telemetry,node_tracing}.go`, `telemetry/telemetry.go`, `server/adka2a/v2/metadata.go`, `workflow/{agent_node,tool_node,config}.go`, `agent/workflowagents/loopagent/agent.go`, `examples/workflow/routing/llm/main.go`.
- kagent `v1.0.1` (read 2026-12-07): `go/adk/cmd/main.go`, `go/adk/pkg/{session/local.go,telemetry/tracing.go,app/app.go,runner/adapter.go}`, `go/core/internal/translator/{adkconfig/builder.go,byo/compiler.go}`.
- **Provenance, sections 5 and 8:** the explanations of the Runner loop, state and events, the stop conditions and the node families are adapted from the mentor's `prometheus-courses` (private repository, Ukrainian, ADK v2.8.0; reuse requested by the owner 2026-12-07; ADR-0020). Rewritten in English and every API name re-checked against `v2.9.0`.
- `docs/adr/0020-adk-workflows-thread-days-2-to-4.md`; `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`.
- Repo: `research/internals-daily/00-COMPONENT-MAP.md` and `components/FLOW-*` (alpha-era, used for shape only), `research/notes/SUBSTRATE-V1-API-2026-10-26.md`, `demos/day2/`, `demos/harness-adk-go-workflow/DESIGN.md`, `modules/custom-harness-pi-go/`, `research/proposals/PROPOSAL-2026-11-04-workflows-and-extensions.md`, `COURSE_INFO_V2.md`.
