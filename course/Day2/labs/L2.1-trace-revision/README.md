# L2.1 Book chapters 3-5 on the Platform's Substrate, then the same objects under a kagent Agent

> **Status: UNTESTED, revised 2026-11-27.** Replaces the trace-only L2.1 of 2026-11-15 (ADR-0017). Stack per ADR-0008: kagent v1.0.1, fork v1.0.1, kind v0.33.0 + node v1.37.0 (fallback v0.31.0 + v1.35.0). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> **Part A cannot run yet: the course adapters are not built; UNTESTED.** Part B (the trace scripts in this folder) needs only the Platform.
> The folder keeps its old name because the scripts of part B live here.

## Goal

1. **Part A.** Run Book chapters 3-5 with the book's deterministic agent against the Substrate your Platform already runs: WorkerPool, ActorTemplate and golden Tag; capacity, the router, 503 and request parking; snapshot fidelity (MEMORY fidelity vs VOLUMES fidelity), Suspend, Pause and forks.
2. **Part B.** Show the same Substrate objects under a kagent `Agent`: Agent → `harnessRef` → WorkerPool → SandboxConfig → revision → golden snapshot. A kagent Session runs as one Actor.

## Credit and licence

Part A is the work of `solo-io/substrate-book-src` (https://github.com/solo-io/substrate-book-src), the examples for Christian Posta's *Agent Substrate* book, licensed **Apache-2.0**. Pinned commit `e655c83`. Nothing from it is copied here. If an adapter ever has to copy a file, it carries the licence text and a NOTICE (ADR-0017).

Michael Levan's `Agentic-AI-The-Hard-Way` (https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way) has **no licence**: cite and link only. Further reading in `isolated-agent-substrate/`: `microvm.md`, `multiplexing.md`, `worker-packing.md`, `cost-comparison.md` (topics the book lacks). The author says they were not run end to end, and we have not run them either. Do not copy the literal API key pattern in `multiplexing.md`.

## Prerequisites

- Day 2 start state ([../README.md](../README.md)): the Platform is running; **you install nothing** (ADR-0001). Snapshots go to the shared S3 store, bucket `ate-snapshots` (ADR-0010).
- `git`, `kubectl`, `jq`, a `kubectl-ate` that reports fork v1.0.1, a credential and an access policy for it (`[UNVERIFIED]` on the Argo-installed Platform).
- Part A also needs the book's three demo images (agent, webapp, source-control) built and pushed by digest. The book publishes none (`observed`, deep dive 7.1). Where the course publishes them is not decided.

```bash
git clone https://github.com/solo-io/substrate-book-src "$HOME/src/substrate-book-src"
git -C "$HOME/src/substrate-book-src" checkout e655c83
```

**Never run `scripts/setup-kind.sh`, `scripts/test-lab.sh` or `tests/verify_chapters.py` against your Platform.** The first builds a second cluster; the others delete Worker pods and patch platform ConfigMaps.

## The adapters: not built; UNTESTED

As shipped, the book cannot run against an existing Substrate (`observed`, deep dive section 5). A course adapter must override the following. Each fix is `inferred`.

| # | Override | Why (book source, `observed`) |
|---|---|---|
| 1 | `KUBECTL_CONTEXT` must be an input; drop the `startswith("kind-")` check | `lib.sh:13-14` assigns it unconditionally |
| 2 | `kubectl-ate` version gate (`v1.0.0` or commit `563df06...`) matches the Platform's CLI, or is relaxed; Linux binary for the webapp image | `lib.sh` `ensure_cli`, `Dockerfile` |
| 3 | Lock file: point at the course lock (ADR-0008 amendment) or skip exact-digest assertions | `setup-kind.sh`, `verify_chapters.py:149-153` |
| 4 | Platform values (in the Platform repo, not the adapter): `atenetRouter.ingressAllowedSPIFFEIDs` includes the webapp, `atenetRouter.requestParking.budget`, and `ate-api-authentication` accepts the webapp's ServiceAccount token | `substrate-values.yaml`, `setup-kind.sh:92-101` |
| 5 | Names `book-workbench`, `generic-worker`, `repo-workbench`: parametrise only on collision | `lib.sh:15-19` |
| 6 | Build and push the three images by digest | `deploy-example.sh`, `Dockerfile` |
| 7 | Cluster-scoped RBAC (ClusterRole/Binding, Role in `ate-system`) goes to the Platform repo | `platform.yaml.tmpl:43-94` |
| 8 | Chapter 4 and 5 assertions take Worker count/capacity, router ConfigMap name, the S3 listing and the `gs://ate-snapshots/atespaces/book-workbench/` prefix as inputs; no ConfigMap patching (ArgoCD self-heal) | `verify_chapters.py:96-111, 437-441` |
| 9 | Worker deletion and atelet restart only on a disposable Local deploy | `verify_chapters.py:625-630` |
| 10 | Teardown deletes what the Platform repo created, by name | `teardown-example.sh:31-32` |

Not known: whether the Argo-installed Substrate keeps the object names the scripts hard-code (`deploy/rustfs`, `atenet-router-agentgateway-config`, `ate-client`) `[UNVERIFIED]`; the book's database connection uses `verify-full` and pod certificates, CNPG support `[UNVERIFIED]` (ADR-0005 risk).

## Part A: the book's chapters

The agent is the book's "Repo Workbench": a deterministic 7-step repo-repair state machine, no LLM (`observed`, book `README.md`). Commands below are as the book prints them (chapter 3, `observed`) or as its verifier runs them (chapters 4 and 5, `inferred`). Run them through the adapter, which does not exist yet. Output strings are the book's own checkpoints (`documented`), not our recordings.

### A1. Chapter 3: WorkerPool, ActorTemplate, golden Tag, Actors

```bash
kubectl get workerpools -n book-workbench
kubectl get pods -n book-workbench
kubectl ate get actor-template repo-workbench -a book-workbench
kubectl ate get actors -a book-workbench                  # expect: none
kubectl ate create actor repo-workbench-1 -a book-workbench --template repo-workbench
kubectl ate get actors -a book-workbench ; kubectl ate get workers
kubectl ate suspend actor repo-workbench-1 -a book-workbench --mode sync
kubectl ate get actor repo-workbench-1 -a book-workbench
```

Advance the agent in the book's web UI between suspend and resume (`./scripts/open-workbench.sh` forwards port 8080). **Checkpoints (`documented`):** a new Actor is `ACTOR_STATE_SUSPENDED` with no Worker assignment; resume shows step 0; a second Actor reuses the same Worker; after suspend and resume the step, transcript and files are unchanged; replaying a stale step is rejected with HTTP 409.

### A2. Chapter 4: capacity, the router, 503 and parking

```bash
kubectl ate resume actor repo-workbench-2 -a book-workbench      # expect: ResourceExhausted
# request Actor 2's state through the book's web app / router     # expect: HTTP 503 after the parking budget
kubectl ate suspend actor repo-workbench-1 -a book-workbench --mode sync   # frees the Worker; a parked request can now succeed
```

**Checkpoints (`documented`):** one running Actor (512 MiB in the book) fills the Worker (960 Mi in the book's lab); Actor 2 stays `SUSPENDED`; the router answers 503 after the budget (the book lab sets 5 s, the release default is 60 s). Numbers on our Platform are `[UNVERIFIED]` until measured. **Not for the shared Platform:** the book's recovery step (delete the Worker pod, see `ACTOR_STATE_CRASHED`, `kubectl ate revert actor ...`, `kubectl ate resume actor ...`) and the 30 s budget patch. Instructor demo or disposable Local deploy only.

### A3. Chapter 5: snapshot fidelity, Suspend, Pause, forks

```bash
kubectl ate suspend actor repo-workbench-1 -a book-workbench --mode async   # local snapshot now, durable copy pending
kubectl ate get actor-template repo-workbench -a book-workbench -o json     # copy, set preferredFidelity=SNAPSHOT_FIDELITY_VOLUMES, rename repo-workbench-data
kubectl ate create actor-template -f -                                      # the VOLUMES fidelity copy
kubectl ate create actor repo-workbench-3 --template repo-workbench-data -a book-workbench
kubectl ate create tag step-6-review --actor repo-workbench-1 -a book-workbench
kubectl ate create actor repo-workbench-4 --tag step-6-review -a book-workbench
```

Listing the snapshot objects in bucket `ate-snapshots` is **an adapter job**: the book does it with `kubectl exec` into `deploy/rustfs`, which is wrong for the shared store. No command is given here.

**Checkpoints (`documented`):** a MEMORY fidelity snapshot is 12 objects; async suspend leaves a local snapshot with the durable copy `PENDING`; with VOLUMES fidelity the step resets to 0 but the repaired `src/slugify.py` stays (the `DurableDir`); the Actor forked from Tag `step-6-review` resumes at step 6; deleting the fork removes its snapshot.

**Pause.** The glossary defines Pause as a local-snapshot operation on the same Worker, not an Actor state. The book does not use the word, and we found no Pause command at fork v1.0.0 (`[UNVERIFIED]`, conflict open). Do not run or demo a `pause` command; `suspend --mode async` is the observable behaviour. <!-- pin:evidence -->

### A4. Same objects, kagent view

Keep the Atespace and the Actors list open and go to part B. A kagent Session will show up as one Actor in the same listing (`kubectl ate get actors -A`, `[UNVERIFIED]`).

## Part B: the same objects under a kagent Agent

Read-only. Needs the `assistant` Agent if you have none:

```bash
kubectl apply -f assistant-agent.yaml
kubectl wait --for=condition=Ready agent/assistant -n kagent --timeout=300s
```

The first Ready takes about a minute: the controller compiles a revision, applies an ActorTemplate in ate-api, and the golden runtime boots and is snapshotted (`documented` in `configuration-and-compilation.md`; the time is `inferred`).

Compare with part A: the book's ActorTemplate has MEMORY fidelity; kagent's templates and Sessions use VOLUMES fidelity (`documented`), so process memory does not survive a suspend.

### B1. Read the Agent status

```bash
AGENT=assistant NS=kagent ./trace-agent.sh        # all sections, read-only
```

Section 1 prints the four `status` facts that matter:

| Field | Meaning (`observed`, `agent_types.go`) |
|---|---|
| `conditions` | `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, and `EgressPoliciesApplied` |
| `desiredRevision` | the revision compiled from the current spec; empty when compilation failed |
| `latestSuccessfulRevision` | the revision new Sessions pin; it stays at the old value during pending or failed edits |
| `workloadImage` | the digest-pinned runtime image of the desired revision |

**Expected (illustrative, `[UNVERIFIED]` format):**

```text
Accepted=True (Accepted)
ResolvedRefs=True (...)
Compatible=True (...)
Ready=True (...)
desiredRevision=<digest-like id>
latestSuccessfulRevision=<same id once the golden snapshot is ready>
workloadImage=ghcr.io/kagent-dev/...@sha256:...
```

### B2. Find the Harness, pool and sandbox class

The same script follows `spec.harnessRef` to the Harness, then `spec.substrate.workerPoolRef` to the WorkerPool, then prints `status.sandboxClasses[]`. Answer:

1. Which runtime variant does the Harness select (`kagent`, `codex`, `claude` or `byo`)?
2. Is there a `workload` block? (For the built-in Harnesses it is omitted; the release image is chosen by the controller.)
3. Which sandbox class does the pool use, and which `SandboxConfig` does it resolve to (`gvisor-default` or `microvm`)?

### B3. Ask the schemas, not the docs

```bash
./explain.sh        # kubectl explain for agent.status, harness.spec, workerpool.spec ...
```

Use `kubectl explain harness.spec.substrate --api-version=api.kagent.dev/v1alpha3` to see which fields are required (`workerPoolRef`, `snapshotPolicy.location`). If the old `kagent.dev` Agent API is also installed, always pass `--api-version`.

### B4. Look at what Substrate does

```bash
kubectl get pods -n ate-system
AGENT=assistant ./ate-logs.sh ate-controller
AGENT=assistant ./ate-logs.sh ate-api-server
```

The scripts discover pod names; they do not assume them. Log line formats are `[UNVERIFIED]`. You are looking for ActorTemplate creation and the golden Actor reaching a snapshot, in the minutes around your Agent's creation.

### B5. Optional: see Actors and ActorTemplates (`kubectl ate`)

Actors and ActorTemplates are **not** CRDs: `kubectl get actor` returns nothing (`documented`, fork `docs/reference/kubectl-ate.md`). Only the control plane knows them.

```bash
kubectl ate get atespaces
kubectl ate get actor-templates -A
kubectl ate get actors -A          # golden actors have a UUID name; Session actors are created suspended
kubectl ate get workers
```

This needs a credential and an access policy (`[UNVERIFIED]` on a default `kagent install`). If it returns `Unauthenticated` or `PermissionDenied`, skip the step; nothing later depends on it.

### B6. Create a Session and watch the state

```bash
kagent agent session create --agent assistant -n kagent
kagent agent session list -n kagent
```

Per `runtime-and-lifecycle.md`, a new Session creates its Actor **suspended**; it resumes when the first message arrives and is suspended again when the turn settles (`documented`). Send one message with `kagent agent invoke --session <ID> --task "hi" -n kagent` and run `kagent agent session list` again. `STATE` should read `READY`-like values; the exact strings are `[UNVERIFIED]`.

## Expected (summary)

- Part A (when the adapters exist): the checkpoints under A1, A2 and A3.
- Part B: Agent `Ready=True`, `latestSuccessfulRevision` set, `workloadImage` is a `@sha256:` reference; Harness `kagent-default` points at WorkerPool `kagent-default`, class `gvisor`, config `gvisor-default`; ate-system pods Running.

## Checkpoint

Write down, from your own cluster, one line each:

1. Chapter 3: which state does a new Actor start in, and does it have a Worker assignment? `________`
2. Chapter 4: what do you get for the second Actor when the Worker is full, and what frees a parked request? `________`
3. Chapter 5: after resume, which survives with VOLUMES fidelity and which does not? `________`
4. `latestSuccessfulRevision` of your Agent: `________`
5. The `workloadImage` digest: `________`
6. The WorkerPool name and sandbox class: `________`
7. Which object would show the error if the model config were missing? (Answer: the Agent `status.conditions`, reason on `ResolvedRefs`/`Compatible`.)

## Troubleshooting

| Symptom | Likely cause | Check |
|---|---|---|
| `error: the server doesn't have a resource type "workerpools"` | CRD group is `ate.dev`, version `v1` | use `workerpools.ate.dev` |
| Agent never Ready, `desiredRevision` empty | compile failed (missing ModelConfig or Harness) | `kubectl get agent -o yaml` conditions and `warnings` |
| `desiredRevision` set, `latestSuccessfulRevision` empty | golden snapshot not ready yet | `ate-logs.sh`, `kubectl get pods -n ate-system` |
| `Compatible=False` | selected image missing or not digest-pinned | `workloadImage`, Harness `workload` |
| WorkerPool condition `Resolved=False` | SandboxConfig missing or class mismatch | `kubectl get sandboxconfigs.ate.dev` |
| `kubectl ate` unauthenticated | needs token and policy | skip B5 |
| Part A: any command fails on context, names or images | the adapters are not built | stop; this is expected today |
| Part A: `kubectl ate` unauthenticated | needs token and policy | `[UNVERIFIED]` on this Platform |

## Evidence table (fill in during a dry run)

| Claim | Label | Source | Run result |
|---|---|---|---|
| Book chapter 3 commands and checkpoints | `observed` (README), `documented` (verifier) | book `e655c83` `README.md`, `tests/verify_chapters.py:148-259` | `[ ]` |
| Book chapter 4 and 5 commands and checkpoints | `inferred` (commands), `documented` (assertions) | `verify_chapters.py:262-453` | `[ ]` |
| The book runs against an existing Substrate through adapters | `[UNVERIFIED]`; as shipped it does not | deep dive section 5 | `[ ]` |
| Snapshots land in bucket `ate-snapshots` of the shared store | `[UNVERIFIED]` | ADR-0010 | `[ ]` |
| Pipeline order Agent → compiler → WorkerPool class → revision → ActorTemplate → bundle → golden snapshot → latest | `observed` (docs) | `configuration-and-compilation.md` | `[ ]` |
| Agent status fields exist as named | `observed` (types) | `agent_types.go` | `[ ]` |
| New Session Actor is created suspended | `documented` | `runtime-and-lifecycle.md` | `[ ]` |
| `kubectl ate` works on the Argo-installed Platform | `[UNVERIFIED]` | — | `[ ]` |
