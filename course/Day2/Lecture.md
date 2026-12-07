# Day 2 — Substrate internals, your own harness on ADK Go, workflows

**Course:** Enterprise Agent Platform on Kubernetes and Agent Substrate (FWDays Academy). **Mentor:** Дмитро Рашко, Platform Architect.
**Ukrainian:** [Lecture.uk.md](Lecture.uk.md). **Deck:** [slides.html](slides.html). **Labs:** [labs/README.md](labs/README.md).

> **Status: UNTESTED draft 2026-11-15, revised 2026-11-27** to match ADR-0001, 0008, 0010 and 0017 (ADRs override older text). Nothing here ran on a cluster. The only runs are local Go builds and tests listed in the labs. Times are Europe/Prague.
> Evidence labels: `documented`, `observed` (read in source), `inferred`, `[UNVERIFIED]`. Only a recorded run changes UNTESTED to TESTED.

## Update 2026-12-04 — what the first recorded run changes for Day 2

Day 1's Production install ran once on the target pin (Local deploy, macOS arm64): DRY-RUN-GA-2026-12-04. **No Day 2 lab was run; every lab here stays UNTESTED.** What the run adds:

- **The Platform these labs run on now exists** as [`course/platform/`](../platform/README.md): Substrate, two CloudNativePG databases, kagent with the WorkerPool `kagent-default` and the Harnesses `kagent-default`, `codex-default`, `claude-default`, and the gateway. Namespaces: `kagent`, `ate-system`, `podcertificate-controller-system`.
- **The Agent conditions, as seen** on a test Agent: `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready`, with the Ready message "ActorTemplate golden snapshot is ready" (19 s on a warm cluster). Use these names in L2.1.
- **Substrate's view, as seen** with `kubectl ate` `v1.0.0`: `get actor-templates -a kagent` and `get actors -a kagent` work without a token and print a warning that you act as the shared identity `system:serviceaccount:ate-system:ate-client`. A Session's Actor is named `session-<session id>` and its template `kagent/<agent>-<revision prefix>`.
- **Suspend is fast:** a new Session with no turn was `ACTOR_STATE_SUSPENDED` 6 seconds after creation (seen once).
- **Open for `byo` labs (L2.3, L2.5):** the Platform has no local image registry. The book's setup uses a `kind-registry` container; the Platform repo does not create one yet.
- **Not in the Platform yet:** Langfuse, so no trace step of Day 2 can work.

## Stack (ADR-0008, accepted 2026-11-27)

ADR-0008 (accepted 2026-11-27) fixes the GA stack. `AGENTS.md` still says alpha14 and the dated `PROPOSAL-2026-11-27-ga-pin.md` that the pin rule requires is not written yet, so treat the table as the accepted decision, not yet as the recorded pin. Sources: `docs/adr/0008-ga-stack-pin.md`, `research/notes/GA-STACK-FACTS-2026-11-15.md`.

| Component | Version | Note |
|---|---|---|
| kagent | `v1.0.1` | CRDs `api.kagent.dev/v1alpha3` (GA release, alpha API version) |
| Substrate fork `kagent-dev/substrate` | `v1.0.0` | what kagent v1.0.1 pins (`go.mod` replace); 7 Actor states |
| agentgateway | `v1.7.0` | Day 1 and Day 3; here only as the model hop |
| kind | `v0.33.0`, node `kindest/node:v1.37.0` | ADR-0008 amendment. **Fallback** if the first dry run fails on 1.37: kind `v0.31.0` + node `v1.35.0` (the book's validated pair). Whether 1.37 still needs the Pod Certificate feature gates is `[UNVERIFIED]` |
| Substrate book examples | `solo-io/substrate-book-src` at commit `e655c83`, Apache-2.0 | ADR-0017. Tracks fork v1.0.0. Used through course adapters (section 3.1), never through its `setup-kind.sh` |
| S3 store | bucket `ate-snapshots`, RustFS leading candidate | ADR-0010. One store for Substrate snapshots and Langfuse. RustFS maturity `[UNVERIFIED]` |
| ADK Go | lock-file pin `v2.6.0`; code on disk is `v2.5.0` in standalone samples (L2.4) and `v2.6.0` in L2.3. The `v2.5.0` samples will move to `v2.6.0` (`go.mod` not edited yet) | **mismatch:** kagent v1.0.1 `go/go.mod` links `v2.6.0`, the facts note said `v2.5.0`. A `byo` image that imports kagent's Go module gets `v2.6.0`. `v2.7.1` is the latest tag and is `[UNVERIFIED]` for our samples |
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
6. Name the four harness types and state the `byo` contract; build and deploy a custom ADK Go agent as `byo` (digest-pinned).
7. Build an ADK Go workflow graph with routing, parallel fan-out, a join and a HITL step, and name the validator rules (preview).
8. Say why the managed kagent harness does not run a graph yet, and how Shared subagents differ from the deferred Dedicated ones.

## Timing (about 3 h live; labs are homework)

| # | Block | Min | Content |
|---|---|---|---|
| 1 | Recap, Q&A on the install, and where Day 2 starts | 10 | who had trouble installing the Platform after Day 1; the Platform that is already running (ADR-0001), stack table, what is UNTESTED |
| 2 | Compilation pipeline | 20 | Agent → revision → golden snapshot; Demo 1 |
| 3 | Substrate objects: Book chapters 3-5, then the same under kagent | 40 | WorkerPool, ActorTemplate, golden Tag; capacity, router, 503; MEMORY vs VOLUMES fidelity, Suspend, Pause, forks |
| 4 | Isolation classes | 10 | gVisor vs microVM (theory); Levan further reading |
| 5 | Sessions, checkpoints, forks | 10 | pinned revisions, VOLUMES fidelity forks |
| — | Break | 10 | |
| 6 | Harness types and the `byo` contract | 25 | contract table, version match |
| 7 | Custom ADK Go agent as `byo` | 15 | code walk of L2.3 |
| 8 | ADK Go workflows (preview) | 25 | nodes, routes, HITL, validator; Demo 2 |
| 9 | Shared vs Isolated subagents; why no graph on managed harness | 10 | |
| 10 | Wrap-up, checkpoint, homework, Q&A | 5 | |
| | **Total** | **180** | |

## 1. Recap and starting state

Everything is already running (ADR-0001). Day 1 installed the whole Platform through ArgoCD from the learner's Platform repo: kind, cert-manager, kagent, Agent Substrate with gVisor, agentgateway, Keycloak, PostgreSQL (CNPG), the shared S3 store, the OTel Collector, Langfuse, agentevals and the CI runner. **Day 2 installs nothing.** It goes deeper into the Substrate and harness Layer that is already there. There is no skip-ahead path: a Day 1 failure is fixed on Day 1's checkpoints, not by a second install on Day 2 (the old `kagent install` skip-ahead is gone).

The model of the platform for today, in one line: **kagent decides what an agent is (compilation); Substrate decides where and how it runs (Actors on Workers)**; PostgreSQL holds Session and task history; the shared S3 store (bucket `ate-snapshots`) holds the snapshots (ADR-0010).

Not yet recorded anywhere: kagent `v1.0.1` with fork `v1.0.0` on Kubernetes 1.37 (ADR-0008 amendment). The first dry run decides between 1.37 and the 1.35.0 fallback (`[UNVERIFIED]`).

## 2. The compilation pipeline: Agent to golden snapshot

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
- **Bootstrap bundle** (compiled config + Agent Card, 256 KiB max) is stored per revision. The runtime fetches it during golden initialization with a separate `kagent-bootstrap` JWT audience and saves it at `/data/kagent/bootstrap/bundle.pb` before reporting ready. New Sessions inherit it through the snapshot.
- **Golden snapshot**: the golden Actor boots, loads config, becomes ready, and is snapshotted. New Actors start from that snapshot (fast resume, no cold boot per Session).
- **Failure keeps the last good revision:** a failed compile leaves `latestSuccessfulRevision` untouched; fresh Sessions use it; existing Sessions keep theirs. `desiredRevision` is empty when compilation failed.
- Where to look when an Agent is stuck: `Agent.status.conditions` (`Accepted`, `ResolvedRefs`, `Compatible`, `Ready`), `warnings`, `workloadImage`; then ate-system pods.

### Demo 1 — read the chain (cluster, 5 min)

| | |
|---|---|
| Command | `cd labs/L2.1-trace-revision && AGENT=assistant NS=kagent ./trace-agent.sh` |
| Expected (`[UNVERIFIED]` format) | conditions `Accepted/ResolvedRefs/Compatible/Ready = True`; `desiredRevision` equal to `latestSuccessfulRevision`; `workloadImage=...@sha256:...`; Harness `kagent-default` → WorkerPool `kagent-default` → class `gvisor`, config `gvisor-default` |
| Timebox | 5 min including questions |
| Fallback | no cluster: show the Mermaid above and `kubectl explain agent.status` output from a screenshot; or run L2.4 (Demo 2) first |

## 3. Substrate runtime model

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
- Fork: the book forks an Actor from a Substrate Tag at the Substrate layer (MEMORY fidelity resumed at step 6 in the book's verifier); kagent's Session fork works only from VOLUMES fidelity checkpoints (section 5). Whether the two layers agree on your cluster is `[UNVERIFIED]`.

### 3.3 Reference: parts, lifecycle, fidelity, density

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

**Actor lifecycle (fork v1.0.0, seven states):** the proto lists `RESUMING`, `RUNNING`, `SUSPENDING`, `SUSPENDED`, `CRASHED`, `DELETING`, `REVERTING` (`observed`, `api/ateapi/v1/ateapi.proto` L880-887). **Suspend vs Pause** (course glossary, book terms): **Suspend** saves an Actor to a snapshot and frees its Worker; **Pause** is an operation that takes a local snapshot on the same Worker and is **not an Actor state**. The book's chapter 5 behaviour that matches "local snapshot" is `suspend --mode async` (local checkpoint now, durable copy pending). **Conflict, unresolved:** my earlier reading of fork v1.0.0 found no Pause state or RPC (the states above are the whole enum; the RPC list was not rechecked), and the book mentions Pause only in its alpha-era records (`UPGRADE.md` L48-50, `docs/validation-kagent-alpha3.md` L26, L33: local Pause snapshots recorded through `locality`), not in `docs/validation-kagent-v1.0.0.md` or `tests/verify_chapters.py` (`observed`, 2026-11-27). So whether a separate Pause command exists at v1.0.0 is `[UNVERIFIED]`; teach the glossary meaning, show only `suspend --mode async` and `--mode sync`, and do not demo a `pause` command.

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

*Diagram: Actor states and operations at fork v1.0.0. States `observed`; the edges for `CRASHED` and `REVERTING` are `documented` in `docs/concepts/architecture.md` (revert from RUNNING, CRASHED, or SUSPENDED with a node-local snapshot) and in the alpha-era lifecycle note (`FLOW-ACTOR-LIFECYCLE`), so edge details at v1.0.0 are `inferred`.*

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

**Density and oversubscription.** Capacity is workers × per-worker limits, not Actors. `kubectl ate get workers` shows `ACTORS allocated/capacity`, CPU millicores and memory per worker. The compiler resolves `runtimeDefaults.cpu` and `.memory` (default 1 CPU, 1 GiB, both required by Substrate) into each revision. Oversubscription works because most Actors are suspended; a burst of simultaneously active Actors is where it breaks, and `request parking` holds requests while an Actor resumes (`documented`, `docs/concepts/request-parking.md`). Sizing numbers for your workload are `[UNVERIFIED]` until measured.

## 4. Isolation classes: gVisor vs microVM (theory)

| | gVisor (`ateworker-gvisor`) | microVM (`ateworker-microvm`) |
|---|---|---|
| Isolation | user-space kernel (`runsc`, Sentry) intercepts syscalls | Kata guest on Cloud Hypervisor: own guest kernel |
| Suspend/resume | native `runsc` checkpoint/restore | memory-only VM snapshot, restored with `userfaultfd` demand paging |
| `DurableDir` | inside the Sentry filesystem, saved as `fs/` and `rootfs/` bundles | host directory shared over virtio-fs, archived as tar |
| Min memory | none enforced by worker | 128 MiB, VMM and `virtiofsd` overhead extra |
| Host needs | gVisor assets via `SandboxConfig` | KVM (nested on VM hosts), runtime assets, device plugin |
| kind default | yes (`KIND_SANDBOX_CLASS=gvisor`) | `setup-microvm.sh`, KVM required |

Source: fork `docs/reference/sandbox-classes.md`, `docs/concepts/architecture.md`; kagent `configuration-and-compilation.md` (`documented`). Selecting `microvm` in a pool does not install its prerequisites. Choice is a trade of syscall-compat and startup cost against isolation strength; we do not benchmark it in this course (`[UNVERIFIED]` for any number). Kind on a laptop or in a Codespace has no KVM, so microVM stays theory today (ADR-0003 context).

**Further reading, cite only (ADR-0017).** Michael Levan's `Agentic-AI-The-Hard-Way` (https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way, folder `isolated-agent-substrate/`) has labs on topics the book lacks: `microvm.md` (gVisor vs micro-VM), `multiplexing.md` and `worker-packing.md` (more Actors than Pods), `cost-comparison.md` (Deployment per agent vs Actor per agent). The repo has **no licence**, so the course links to it and copies nothing. The author says the labs were checked against source and **not run end to end** (`documented`); we have not run them either (`UNTESTED`). `multiplexing.md` puts an API key as a literal env value in templates: do not copy that pattern. Notes: `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.

## 5. Sessions, checkpoints and forks

The Substrate Tag fork you saw in Book chapter 5 is the layer underneath; a checkpoint is kagent's name for a Tag plus Session metadata.

- A **Session** is PostgreSQL state: it pins **one prepared revision** and names one Actor. It is not a Kubernetes resource. `Session.id` equals the public A2A context ID.
- Edit an Agent or AgentTemplate and a **new** revision is prepared; existing Sessions keep their pinned revision; new Sessions use the latest successful one. This is what L2.2 shows.
- **Checkpoint:** a named immutable boundary after a task reaches a terminal state, backed by a Substrate `Tag` (a copied snapshot in independent storage, the shared S3 store). Creation returns `FailedPrecondition` until the snapshot is durable. `INPUT_REQUIRED`/`AUTH_REQUIRED` tasks are not checkpointable.
- **Fork:** a new Session from a checkpoint with new session, context and task IDs; history is copied up to the cutoff. Only VOLUMES fidelity checkpoints can be forked; MEMORY fidelity and ROOTFS fidelity return `FAILED_PRECONDITION`. Forks cold-boot.
- Source Sessions may be deleted while their checkpoints remain; a checkpoint referenced by a fork cannot be deleted.
- CLI: `kagent agent session create|get|list|delete`, `kagent agent invoke --session ID --task ...`. Checkpoint tools are exposed through the `kagent-api` RemoteMCPServer (`documented`, facts note).

Note: the alpha14 demo README said upstream docs contradicted each other about forks. At v1.0.1 `persistence-checkpoints-and-forks.md` describes forks explicitly; whether forks **work** on your cluster is `[UNVERIFIED]` until run.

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

## 6. Harness types and the `byo` contract

| Type | Runtime | Config the compiler emits | Notes |
|---|---|---|---|
| `kagent` | Go (or Python) ADK | `ADKConfig`, memory, compaction, Shared subagents, HITL extension | default; `kagent.memory` needs an embedding ModelConfig |
| `codex` | Codex App Server | native config, OpenAI/Bedrock model, MCP, skills | needs the Responses API; approvals disabled by policy |
| `claude` | Claude runtime | Anthropic/Bedrock/Vertex model, MCP, skills | |
| `byo` | **your image** | optional `ADKConfig` | the contract below |

Defaults created by `kagent install`: Harnesses `kagent-default`, `codex-default`, `claude-default`, one WorkerPool, `default-model-config`.

**How the `claude` and `codex` harnesses are built** (`documented`, kagent v1.0.1 `docs/architecture`; not run). Both keep the front every harness has: a private A2A server in the Actor on port `80` (readiness on `8081`), tasks through the private TaskStore, the bootstrap bundle and the skills on `/data`. Behind that front runs a native runtime that owns the loop and its tools: the Claude runtime (Anthropic, Bedrock or Vertex model; MCP servers over HTTP/SSE) or the Codex App Server (OpenAI or Bedrock model, Responses API required; MCP servers over Streamable HTTP; approvals disabled by policy). Tools are MCP servers the runtime calls itself; model and tool calls leave through the Substrate egress gateway and then agentgateway (Day 3). A Shared subagent runs in-process in the same runtime, not over A2A. How each harness image bridges A2A to its runtime internally is `[UNVERIFIED]`. This is the front you write yourself for `byo`.

**The `byo` contract** (`observed`, v1.0.1):

1. `workload.image` pinned by sha256 digest and a non-empty `workload.command`: CEL rules reject anything else. All images in the platform are digest-pinned.
2. Bootstrap: fetch the immutable bundle with `config.MaterializeFromBootstrap(ctx, "/config")`; read `/config/config.json` (ProtoJSON `ADKConfig`, `runtime` + `agent`). A BYO root may omit the model; the image must implement the fields it uses.
3. Serve private A2A (port from `runtime.port`, 80) and `/readyz` (8081) only after A2A is listening: Substrate may snapshot right after ready. A Go image gets all of it from `app.New(AppConfig, executor)`.
4. Persist tasks through the private TaskStore at `runtime.control_plane_url`. An upstream A2A server with an in-memory store is not enough.
5. Honour the egress trust bundle; do not override reserved runtime env vars. Endpoints must be full DNS names.
6. **Build against the same kagent as the controller.** "Bootstrap requires matching controller and runtime images."

What you own: the loop. What the platform gives: placement, sandboxing, snapshots, TaskStore, session routing, telemetry identity (`kagent.runtime=byo`), egress and credential injection.

## 7. A custom ADK Go agent as `byo`

Walk `labs/L2.3-byo-harness-adk-go/main.go`; four numbered jobs: (1) bootstrap; (2) your loop: `llmagent` + `openaimodel` pointed at the gateway; (3) sessions: sqlite on `/data` when `session_db_url` is set, otherwise in memory; (4) `app.New` with an `adka2a` executor.

Rules of the road: model calls go through agentgateway (the agent holds no key; env values are literals only), the image is digest-pinned, `docker buildx imagetools inspect` gives the digest, `localhost:5001` is the kind registry, and the build compiles against a checkout of kagent `v1.0.1` through a `replace` directive (no Go module tag exists for `./go`). Open points, all `[UNVERIFIED]`: ADK executor with kagent's TaskStore, HITL continuations and snapshot resume; durable sessions for a BYO ADK agent; gateway egress for a BYO image.

pi-go v0.4.0 (L2.5) is the same contract with a loop somebody else wrote; its fit on v1.0.1 is `[UNVERIFIED]`.

## 8. ADK Go workflows (proposed module M-W)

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

**The declarative YAML.** `adk.declarative/v0.2` (`kind: AgentSystem`) in `demos/harness-adk-go-workflow/` is a local design with a strict loader and validator, **not** an upstream ADK feature (`[UNVERIFIED]` provenance). ADK's own YAML loader is `internal` and chain-style. Teach the Go API; show the YAML as a preview of "graphs as config".

**What counts as a separate agent.** A 2026 empirical study of 443 open-source LangGraph systems that ship deployment artifacts found that 67.3% are fixed workflows or single-agent applications, that 40.7% of the systems making architectural claims overstate their agent count, and that only three give an agent role its own container (Mastouri et al., arXiv 2612.05071; `documented` from the abstract and the threats-to-validity section, not something we ran; the authors use a control-based definition of an agent, and other definitions would give other numbers). The lesson for this module is `inferred`, not from the paper: an ADK workflow graph is a set of steps, and in L2.4 all nodes run inside one process, one Session and one isolation boundary, so the whole graph is **one** Agent however many `agent` nodes it holds. Something is a separate agent when it has its own context, identity and isolation boundary, which on Agent Substrate means its own Actor; the Dedicated subagent that would give you that is not implemented in kagent v1.0.1 (section 9). Ask of every graph you draw: where is the isolation boundary?

**Demo 2 — run the graph locally (no cluster, 5 min):**

| | |
|---|---|
| Command | `cd labs/L2.4-workflow-graph && go test ./... && go run . console` then type `refund for invoice 42`, then `yes` |
| Expected | tests `ok`; the console prints `Approve refund? (policy: ... \| history: ...) Answer yes or no.` then `refund issued`. With `no`: `refund declined`. `the app crashed` goes to `bug queue: ...` (`observed locally` 2026-11-15, piped stdin) |
| Timebox | 5 min |
| Fallback | no network or no Go: show the transcript above from this file and the four test names in `main_test.go` |

## 9. Shared vs Isolated subagents, and why the managed harness has no graph

Kagent has two distinct subagent mechanisms (`observed`, `a2a-subagents.md`):

| | Shared (works) | Dedicated / Isolated (deferred) |
|---|---|---|
| Binding | `AgentTemplate.spec.tools[].subAgent.templateRef` | `agentRef` — commented out in source, absent from the served API |
| Runtime | compiled into **one** runtime under the parent's Harness; native in-process subagent | separate Agent with its own Harness and Session, over A2A |
| Sessions | shares the root runner's session store | would have its own |
| Status | supported by kagent, Codex and Claude per capability | **not implemented**; policy-enforced cross-Session delegation also not implemented |

A runtime **remote A2A tool** exists in the Go and Python ADK: it sends an A2A message to an addressable remote agent and keeps child task/context IDs, so a parent can continue a child in `input-required`. That is a runtime helper, not platform delegation.

**Why no graph on the managed harness:** the `kagent` harness compiles an agent tree into `ADKConfig` (model, prompt, tools, Shared subagents) and runs it with an LLM-driven loop. `ADKConfig` has no node/edge/route schema, and v1.0.1 does not compile one. To run a workflow graph on the platform today, ship it as a `byo` image (L2.3 wiring + L2.4 graph); kagent's HITL UI bridge for `adk_request_input` is `[UNVERIFIED]` (kagent's own HITL extension `https://kagent.dev/extensions/hitl/v1` uses `tool_approval_request` / `ask_user_request`). Not implemented in kagent v1.0.1 at all: dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

## 10. Checkpoint (end of the session)

Learners answer in chat, one line each:

1. Which object holds `latestSuccessfulRevision`, and what keeps a Session on an old revision?
2. Why does an Actor lose process memory on suspend but not `/data`? Name the fidelity.
3. In Book chapter 4, why does the second Actor get a 503, and what frees the parked request?
4. Name two parts of the `byo` contract that the CRD enforces and two it does not.
5. Which validator error stops a fan-in without a join?
6. Why can't the managed kagent harness run your graph?

Labs before Day 3: L2.1 (Book chapters 3-5 through adapters, then the kagent trace) → L2.2 → L2.3 (needs a registry) → L2.4 (workflows, preview, local); L2.5 is optional. The adapters for L2.1 do not exist yet.

## Caveats

- **UNTESTED:** no cluster run exists. Output formats shown as "expected" are `[UNVERIFIED]`.
- **Pin:** ADR-0008 (accepted) fixes kagent `v1.0.1`, fork `v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` + node `v1.37.0`; `AGENTS.md` still says alpha14 until `PROPOSAL-2026-11-27-ga-pin.md` lands. Nobody has run this stack on 1.37.
- **Book adapters:** not built; L2.1 part A is UNTESTED and cannot run as written. Book numbers (960 Mi, 5 s budget) are the book's lab values.
- **Pause:** glossary term vs earlier "no Pause at v1.0.0" reading: unresolved, `[UNVERIFIED]`.
- **Levan's repos:** no licence; cited only.
- **ADK Go version:** the lock-file pin is `v2.6.0` (kagent v1.0.1 links it, `observed`); the facts note said `v2.5.0`; the samples on disk will move to `v2.6.0`; `v2.7.1` is `[UNVERIFIED]` here.
- **API stability:** all kagent CRDs are `v1alpha3` even in a GA release.
- **Substrate numbers** (density, resume latency) are the project's claims, not measurements.
- **M-W workflows** is a preview; `adk.declarative/v0.2` is a local design, not upstream.
- Disk space: building images and Go modules needs several GB free; the authoring host ran at 100% disk, which limited local builds.

## Sources

- `docs/adr/0001`, `0008` (with amendments), `0010`, `0017`; `GLOSSARY.md` (Substrate section); `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`; `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md`.
- `solo-io/substrate-book-src` `e655c83` (Apache-2.0): `README.md`, `scripts/lib.sh`, `tests/verify_chapters.py`, `manifests/*`.

- `research/notes/GA-STACK-FACTS-2026-11-15.md`; kagent `v1.0.1` (`558e3d76`): `docs/architecture/{configuration-and-compilation,runtime-and-lifecycle,persistence-checkpoints-and-forks,human-in-the-loop,a2a-subagents,sandboxes}.md`, `go/api/v1alpha3/*`, `go/go.mod`, `go/core/test/byoa2a/main.go`, `go/adk/cmd/main.go`, `helm/kagent/templates/{harnesses,substrate-workerpool}.yaml`.
- Fork `kagent-dev/substrate v1.0.0` (`563df06f`): `docs/concepts/architecture.md`, `docs/reference/{sandbox-classes,kubectl-ate,glossary}.md`, `api/ateapi/v1/ateapi.proto`.
- `google/adk-go` `v2.5.0`: `workflow/validation.go`, `workflow/join_node.go`, `examples/workflow/*`.
- Repo: `research/internals-daily/00-COMPONENT-MAP.md` and `components/FLOW-*` (alpha-era, used for shape only), `research/notes/SUBSTRATE-V1-API-2026-10-26.md`, `demos/day2/`, `demos/harness-adk-go-workflow/DESIGN.md`, `modules/custom-harness-pi-go/`, `research/proposals/PROPOSAL-2026-11-04-workflows-and-extensions.md`, `COURSE_INFO_V2.md`.
