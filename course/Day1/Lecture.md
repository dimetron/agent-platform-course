# Day 1 — Install the whole Platform, then meet the first sandboxed agent

**Course:** Enterprise Agent Platform on Kubernetes and Agent Substrate (FWDays Academy) · **Mentor:** Дмитро Рашко, Platform Architect
**Status: PARTLY TESTED 2026-12-04 (Local deploy only); rewritten 2026-11-27 to match ADR-0001, 0002, 0003, 0008 (as amended) and 0009.** The core of the Production install ran once; see the update block below for what that covers. Keycloak, the OTel Collector, Langfuse, agentevals, the CI runner and the dev container are not built, and the steps that use them are the target design. Ukrainian twin: [Lecture.uk.md](Lecture.uk.md). Slides: [slides.html](slides.html) (open slide items: [SLIDE-TODO-2026-11-27.md](SLIDE-TODO-2026-11-27.md)). Labs: [labs/README.md](labs/README.md).

Evidence labels used throughout: `documented`, `observed`, `inferred`, `[UNVERIFIED]`.

## Update 2026-12-06 — identity, Gitea and one address for every UI

**Status now: PARTLY TESTED, Local deploy only (macOS arm64).** A second run from scratch installed the Platform with Gitea, Keycloak and SSO: 44 checkpoints passed, none failed, one was skipped (the model call, no key). Record: DRY-RUN-GA-2026-12-06. Tools to install before the session: [PREREQUISITES](PREREQUISITES.md).

| Was `[UNVERIFIED]` or "not built" below | Now |
|---|---|
| Keycloak (operator) with SSO (ADR-0004) | installed by ArgoCD from the upstream kustomization at `26.8.2`; realm `platform`, user `learner`, group `platform-admins` (`observed` in a run). keycloak-config-cli for later changes is not built |
| SSO login to the kagent UI | works through the oauth2-proxy that the kagent chart ships (`observed`). The controller's own mode is still `insecure` |
| SSO login to ArgoCD | works through ArgoCD's Dex with an OIDC connector to Keycloak; `platform-admins` is admin (`observed`) |
| The agentgateway UI | its admin UI is reachable behind oauth2-proxy and Keycloak (`observed`) |
| How a learner reaches the UIs (ADR-0003: localhost only) | `http://<name>.localhost:8080` through a second agentgateway `Gateway`, `platform-ingress`; no port-forward (`observed` on macOS) |
| Where ArgoCD reads the Platform repo on Day 1 | a Gitea inside the cluster, filled by the bootstrap; GitHub is not needed on Day 1 (`observed`) |
| The wave order of section 3.3 | 8 waves, 20 Applications; the table in lab L1.1 is the one that ran |
| Go | a required tool: the agents of this course are written in Go with ADK |

Still not built: cert-manager, the OTel Collector, Langfuse, agentevals, the CI runner, the dev container. Still not tested: a model call, the Codespace.

**For the session:** the first demo after the install is the sign-in (lab L1.1 Part C): one Keycloak login, three applications. It makes the identity layer visible on Day 1 and prepares Day 3.

## Update 2026-12-04 — the first recorded run

**Status now: PARTLY TESTED, Local deploy only (macOS arm64).** One run installed the core of the Platform through ArgoCD on the target pin and brought a test Agent to Ready: 33 checkpoints passed, none failed, one was skipped (the model call: no key was set). Record: DRY-RUN-GA-2026-12-04. Where the text below disagrees with this block or with [lab L1.1](labs/L1.1-kind-cluster/README.md), this block and the lab are right.

| Was `[UNVERIFIED]` or "not built" below | Now |
|---|---|
| The Platform repo, the lock file, the bootstrap command | exist: [`course/platform/`](../platform/README.md), `platform-lock.json`, `bootstrap/bootstrap.sh` (`observed` in a run) |
| Kubernetes 1.37 with kagent `v1.0.1` and fork `v1.0.0`; feature gates | works with a plain kind config, no gates (`observed` in runs on fork `v1.0.0`; fork `v1.0.1`, the pin since 2026-12-07, ran on an upgraded cluster) <!-- pin:evidence --> |
| The Substrate pool Job under ArgoCD (ADR-0009) | works as a Sync hook Job in its own Application at wave 1, with in-cluster credentials (`observed` in a run) |
| kagent and Substrate on CloudNativePG (ADR-0005) | work with `clientCertificate(s).enabled: false` and password connection strings, `sslmode=require` (`observed` in a run); `verify-full` stays `[UNVERIFIED]` |
| Platform namespace names | `argocd`, `kagent`, `ate-system`, `podcertificate-controller-system`, `cnpg-system`, `agentgateway-system` (`observed`) |
| The wave order of section 3.3 | 8 waves, 16 Applications; the table in lab L1.1 is the one that ran |
| `AgentgatewayBackend` auth field | `policies.auth.secretRef` is Accepted by the controller (`observed`); traffic through it is `[UNVERIFIED]` |

**Still not built:** Keycloak and SSO, cert-manager, the OTel Collector, Langfuse, agentevals, the CI runner, the dev container. Sections that walk through them are still the target design. **Still not run:** the Codespace, a model call, the Langfuse trace, suspend and resume, the Simple install.

Time on the test host: bootstrap 73 s, everything Synced and Healthy after 217 s, 3.3 GiB of node memory, for this subset on a fast connection. The 20–30 minute budget with Langfuse is still unmeasured.

## What changed from the 2026-11-15 draft

| Before | Now | Decided in |
|---|---|---|
| Day 1 installs a "development stack" with `kagent install` | Day 1 installs the **whole Platform** through the ArgoCD **Production install** from the learner's own **Platform repo**; Days 2–4 install nothing | ADR-0001, ADR-0002 |
| `kagent install` is the main path | `kagent install` is the **Simple install**: shown briefly, and the fallback when the sync fails | ADR-0002 |
| Laptop only, kind node `v1.35.0` | Two **Learner environments** (Local deploy, Codespace), localhost only; target kind `v0.33.0` + node `v1.37.0` | ADR-0003, ADR-0008 |
| "GA candidate, pending approval" | GA stack accepted; `AGENTS.md` still names alpha14 until the dated `PROPOSAL-2026-11-27-ga-pin.md` lands | ADR-0008 |
| Keycloak and OTel "later" | Keycloak with SSO, Langfuse, the OTel Collector and agentevals run from the start | ADR-0001, 0004, 0006, 0011 |

## Stack for this Day

| Component | Version | Evidence |
|---|---|---|
| kagent | `v1.0.1` | `documented` (ADR-0008); tag read in `GA-STACK-FACTS-2026-11-15` |
| Agent Substrate (kagent fork) | `kagent-dev/substrate v1.0.1` | `documented` (ADR-0008); `observed` in kagent `go/go.mod` |
| agentgateway | `v1.8.1` | `documented` (ADR-0008 amendment 2026-12-07) |
| kind | target `v0.33.0`, node `kindest/node:v1.37.0` | `documented` (ADR-0008 amendment); `observed` on 1.37 with a plain kind config: fork `v1.0.0` from scratch (2026-12-04, 2026-12-06); fork `v1.0.1` on an upgraded cluster, not from scratch (2026-12-07) <!-- pin:evidence --> |
| kind fallback | `v0.31.0`, node `v1.35.0`, plus the Pod Certificate feature gates | `observed` in the book's `setup-kind.sh` and `kind.yaml`; used if the first dry run fails on 1.37 |
| Everything else (cert-manager, CNPG, Keycloak, S3 store, Langfuse, agentevals, OTel Collector, CI runner, ADK Go) | one **lock file** in the template repo | `documented` (ADR-0008 amendment); the file does not exist; the versions come with `PROPOSAL-2026-11-27-ga-pin.md` |

Keycloak `26.8.2` is the version named in ADR-0004 (`documented`). ADK Go: the lock-file pin is `v2.6.0`, the version kagent v1.0.1 links (`observed`, kagent `go/go.mod`). `labs/L1.6-adk-go-hello` on disk still targets `v2.5.0`; the samples will move to `v2.6.0` (not done yet; `go.mod` is unchanged). Every API is `api.kagent.dev/v1alpha3`: GA release, alpha API version, fields may still change.

## Learning outcomes

After Day 1 you can:

1. Explain why agents need isolation, durable state and cheap idleness, and which layer provides each.
2. Draw the Platform (K8s → Agent Substrate → kagent → agentgateway, with Keycloak, Langfuse and the OTel Collector beside them) and say what each layer owns.
3. Explain how the **Production install** works: a Platform repo, an app-of-apps root, sync waves and one PreSync Job for the Substrate CA pools; and say when you would use the **Simple install** instead.
4. Log in to the kagent UI through Keycloak SSO and find the same request as a trace in Langfuse.
5. Tell `Agent`, `AgentTemplate`, `Harness` and `ModelConfig` apart, and write a minimal `Agent`.
6. Run a hello agent as a Substrate Actor in a gVisor sandbox, with model traffic through agentgateway.
7. Say what survives **Suspend** and resume, and what does not.
8. (Optional) Write the same agent in ADK Go.

## Timing (about 3 hours; the total is `[UNVERIFIED]`)

ADR-0001 says Day 1 is the heaviest Day and the install runs live in the first 20–30 minutes from Codespace prebuilds. The sync time with prebuilt images has never been measured (`[UNVERIFIED]`); if it takes longer, the lecture blocks that run during the sync absorb it.

| Min | Block | Type |
|---|---|---|
| 0:00 – 0:10 | Welcome, outcomes; **start the install** (L1.0, L1.1 up to "sync started") | lecture + lab |
| 0:10 – 0:30 | Why agents need a new substrate (sync runs in the background) | lecture |
| 0:30 – 0:50 | The Platform, layer by layer; read the ArgoCD sync-wave view | lecture + demo 1 |
| 0:50 – 1:00 | Break (sync should be finished; checkpoint 1) | break |
| 1:00 – 1:20 | UI tour and Keycloak SSO login | demo 2 |
| 1:20 – 1:40 | Agent, AgentTemplate, Harness, ModelConfig | lecture |
| 1:40 – 1:55 | Hello agent through the gateway; the trace in Langfuse | demo 3 |
| 1:55 – 2:05 | Break | break |
| 2:05 – 2:25 | Suspend and resume | lecture + demo 4 |
| 2:25 – 2:33 | The Simple install, shown briefly; Production vs Simple | lecture |
| 2:33 – 2:43 | Same agent in ADK Go (optional lab L1.6); AX aside | lecture |
| 2:43 – 2:53 | Lab intro and homework | lab intro |
| 2:53 – 3:00 | Q&A | Q&A |

## 1. Why agents need a new substrate

A chat completion is a stateless HTTP call. An agent is a long-running loop that calls tools, writes files, holds a conversation and waits for people. Run that as an ordinary Deployment and four problems appear:

- **Isolation.** The model chooses what code runs. A container shares a kernel with its neighbours; gVisor gives each sandbox its own user-space kernel.
- **State.** The conversation and working files must survive restarts, node drains and pauses.
- **Idle cost.** Most agents wait most of the time. A pod that waits still reserves memory.
- **Governance.** Who is the agent, what may it reach, which model did it call, what did it cost?

Agent Substrate answers the first three (sandboxed **Actors** with snapshots). kagent adds the agent model on top (Agent, Harness, Session, A2A). agentgateway answers the fourth for model and tool traffic. Keycloak (human identity), Langfuse and the OTel Collector (traces) make the answers visible.

```mermaid
flowchart TB
    subgraph PLAT["The Platform (all installed on Day 1)"]
        K8S["Kubernetes (kind)<br/>scheduling, CRDs, Pod Certificates"]
        SUB["Agent Substrate (ate-system)<br/>Actors in gVisor, snapshots, Suspend/resume"]
        KAG["kagent (kagent namespace)<br/>Agent, Harness, ModelConfig, Session, A2A, UI"]
        AGW["agentgateway<br/>model and tool traffic, keys, policy"]
        ID["Keycloak (operator)<br/>human identity, SSO"]
        OBS["OTel Collector, Langfuse, agentevals<br/>traces and evals"]
    end
    K8S --> SUB --> KAG
    KAG -->|"HTTP /v1/chat/completions"| AGW
    AGW -->|"HTTPS + provider key"| LLM["Model provider"]
    ID -.-> KAG
    OBS -.-> AGW
    OBS -.-> KAG
```

*AX aside (1 slide, not taught):* Google's AX is a separate task API on Substrate, an Add-on pinned to a release candidate (ADR-0014). It is not installed on Day 1.

## 2. The Platform, layer by layer

Day 1 installs every **Layer**. Days 2–4 study Layers that are already running and install nothing (ADR-0001).

| Layer / component | Namespace | Owns | Day 1 contact point |
|---|---|---|---|
| Kubernetes (kind), `proxy_arp=1` on each node | — | scheduling, CRDs, Pod Certificates | L1.1 |
| ArgoCD | `argocd` [UNVERIFIED name] | syncs the Platform from your Platform repo | L1.1 |
| cert-manager | `cert-manager` [UNVERIFIED name] | certificates for the Langfuse chart's ClickHouse operator (`observed`, `course/Day4/labs/L4.1-otel-langfuse/01-prereqs.sh:3`). Substrate does not need it: it has its own pod-certificate controller (`substrate-podcert`, ADR-0009 amendment, `documented`) | L1.1 |
| Agent Substrate + gVisor | `ate-system`, `podcertificate-controller-system` | WorkerPool, Actor, snapshots, ingress | L1.1, L1.5 |
| kagent | `kagent` | `Agent`, `Harness`, `ModelConfig`, Sessions, UI | L1.1, L1.4 |
| agentgateway | `agentgateway-system` | one entry for model traffic, holds the provider key | L1.3 |
| Keycloak (operator) | [UNVERIFIED] | SSO for the UI | L1.1 |
| CNPG PostgreSQL | per consumer | one `Cluster` for each of kagent, Substrate, Keycloak, Langfuse, agentevals (ADR-0005) | L1.1 |
| S3 store | [UNVERIFIED] | Substrate snapshots and Langfuse blobs, separate buckets (ADR-0010); product is `[UNVERIFIED]`, RustFS is the leading candidate | L1.1, L1.5 |
| OTel Collector, Langfuse, agentevals | [UNVERIFIED] | traces to Langfuse and agentevals (ADR-0006, 0011) | L1.4 |
| Self-hosted CI runner | [UNVERIFIED] | the Day 4 eval gate runs here (ADR-0015); on Day 1 only check that it registers | L1.1 |

Key idea: **kagent is the control plane for agents; Substrate is where they run; Git is where the Platform is defined.** A change to the Platform is a commit to your Platform repo, then a sync.

Note on two gateways: Substrate ships its own embedded agentgateway-based dataplane in `ate-system` (`observed` in the 2026-10-24 note). The gateway in `agentgateway-system` is a separate one, for *model* traffic. Do not confuse them.

## 3. The Production install (target design; not built yet; UNTESTED)

> **Not built yet.** The course template repo, the dev container, the lock file and the adapters do not exist. Everything in this section is the design that ADR-0002 and ADR-0009 commit to, with the sources that support each part. Commands that nobody has run are marked `[UNVERIFIED]`. No source has run the hook-Job version of the Substrate bootstrap (ADR-0009).

### 3.1 The shape

1. The learner makes a **Platform repo** from the course template (`[UNVERIFIED]` name and URL; the template does not exist). It holds an app-of-apps root, one ArgoCD `Application` per component, and values files. Add-ons are switched on by a values-file change (ADR-0002).
2. The **Learner environment** starts: a Codespace from the committed dev container (prebuilt, images already pulled, docker-in-docker), or a Local deploy on the learner's own machine. Both reach the Platform on localhost only (port-forward or Codespaces port forwarding). Tailscale is an Add-on; nothing on Day 1 uses it (ADR-0003).
3. A cluster is created and ArgoCD is bootstrapped with the root app. The exact command (`[UNVERIFIED]`, for example a `make` target in the template) does not exist yet.
4. ArgoCD syncs the Platform in waves. The learner watches the sync, not a script.

### 3.2 Cluster step (documented in the book, adapted)

- Target: kind `v0.33.0`, node `kindest/node:v1.37.0`. On 1.37 the Pod Certificate APIs are GA in `certificates.k8s.io/v1` and on by default (`documented` in Levan's `installation.md`, a single source; the Kubernetes release notes were not checked: `[UNVERIFIED]`). Whether 1.37 needs the feature gates is `[UNVERIFIED]`.
- Fallback: kind `v0.31.0`, node `v1.35.0`, the three feature gates (`ClusterTrustBundle`, `ClusterTrustBundleProjection`, `PodCertificateRequest`) and `certificates.k8s.io/v1beta1` (`observed` in the book's `kind.yaml`).
- **`proxy_arp=1` on each kind node**, set with `docker exec ... sysctl net.ipv4.conf.all.proxy_arp=1` after the cluster is created, **not** in the kind config (`observed`: the book's `setup-kind.sh:38`; ADR-0009). The fork's gVisor pod-to-pod traffic needs it (`inferred`; the course's kind config omits it today). Whether NDP is also needed is `[UNVERIFIED]`.

### 3.3 Substrate bootstrap under ArgoCD (ADR-0009)

The book's install order is `observed` in `setup-kind.sh`; the translation into ArgoCD waves is `inferred` and never run. Wave numbers are illustrative, only the order matters.

| Order | What | Source and status |
|---|---|---|
| 0 | namespaces `ate-system`, `podcertificate-controller-system`, `kagent`; CRDs (`kagent-crds`, `substrate-crds`); operators: cert-manager (for the Langfuse ClickHouse operator, not for Substrate), CNPG, Keycloak | book `setup-kind.sh:43-47` `observed`; operator list from ADR-0004/0005/0009 |
| 1 | **PreSync Job** pinned to the `kubectl-ate` CLI version: `make-ca-pool` ×5 (`service-dns`, `pod-identity`, `postgres`, `actor-id`, `egress-mitm`) and `make-jwt-pool` ×1; derives `actor-id-ca-certs`; creates the `ate-api-authentication` ConfigMap from the cluster's OIDC issuer | ADR-0009 `documented`; the book's steps `observed` (`setup-kind.sh:49-101`); the Job itself `[UNVERIFIED]`. Existence check is mandatory (regenerating a pool orphans every issued certificate); ArgoCD must not prune the pool Secrets |
| 2 | chart `substrate-crds`, then `substrate-podcert`; wait until the three ClusterTrustBundles are `live` | book `observed`; the health gate form `[UNVERIFIED]` |
| 3 | CNPG `Cluster`s and the setup SQL | ADR-0005 `documented`; how kagent and Substrate connect (`verify-full` with Pod Certificate client certificates) is `[UNVERIFIED]` for CNPG (ADR-0017) |
| 4 | chart `substrate-atelet`, then chart `substrate` with `atelet.enabled=false`; the S3 store credentials; WorkerPool, Harness and `snapshotLocation` values | book `observed`: four charts in the order crds, podcert, atelet, substrate |
| 5 | `kagent` chart with an external database; `actorJwtIssuer` equal to Substrate's issuer | ADR-0009 `documented`; how kagent's chart points at an external database is `[UNVERIFIED]` (ADR-0005) |
| 6 | agentgateway, Keycloak (`KeycloakRealmImport` once, then keycloak-config-cli as a sync hook), OTel Collector, Langfuse, agentevals, CI runner | ADR-0004, 0006, 0011, 0015 `documented`; keycloak-config-cli with Keycloak 26.8 `[UNVERIFIED]` |

The CA pools expire after one year; rotation is a Day 4 operations topic (ADR-0009).

### 3.4 What the learner sees

The learner opens the ArgoCD UI on localhost and watches the `Application`s turn Healthy in order. If one stays red, the instructor's rule is: diagnose for a fixed time box, then fall back to the Simple install (section 8) so the learner is not stuck. The fallback replaces only kagent, Substrate and its database; ArgoCD keeps syncing every other Application from the same Platform repo (ADR-0019). The learner rebuilds the Production install as homework before Day 3.

### Demo 1 — read the sync

| | |
|---|---|
| Command | `[UNVERIFIED]` ArgoCD UI on localhost; CLI form not defined (the template does not exist) |
| Expected (inferred) | every `Application` `Synced` and `Healthy`, in the wave order of 3.3 |
| Timebox | 5 min |
| Fallback | show the recorded sync from the instructor's Codespace (no recording exists yet) |

## 4. UI tour and Keycloak SSO

1. Open the kagent UI through the learner's localhost port-forward (command `[UNVERIFIED]`). The UI redirects to Keycloak; log in with the realm user the Platform repo creates (`[UNVERIFIED]`: how the UI is wired to Keycloak at kagent `v1.0.1` is not documented in this course's sources).
2. Find Agents, Models, Sessions.
3. The login is **human identity**. The **Actor JWT** that Substrate gives an Actor is **workload identity**: do not mix them (GLOSSARY).

### Demo 2 — what did the Platform create?

| | |
|---|---|
| Command | `kubectl get ns kagent ate-system && kubectl get harnesses,modelconfigs -n kagent` |
| Expected (inferred) | both namespaces `Active`; Harnesses `kagent-default`, `codex-default`, `claude-default` and ModelConfig `default-model-config` **only if** the Platform repo's values enable them (they are `kagent install` defaults, `observed`; whether the chart path creates them is `[UNVERIFIED]`) |
| Timebox | 5 min |
| Fallback | a screenshot of the same output |

## 5. Agent, AgentTemplate, Harness, ModelConfig

Four objects, four questions.

| Object | Question it answers | Notes |
|---|---|---|
| `ModelConfig` | which model, which endpoint, which credentials | `provider`, `model`, `openAI.baseUrl`, `openAI.apiFormat` |
| `AgentTemplate` | what is the agent *made of* (prompt, tools, skills) | reusable; an `Agent` can reference it (`template.ref`) |
| `Harness` | *where and how* does it run | one of `kagent` / `codex` / `claude` / `byo`, plus Substrate settings (WorkerPool, snapshot location) |
| `Agent` | a deployable agent | `spec.template` (inline or ref) + `spec.harnessRef` (+ `egressPolicyRefs`) |

The Harness is **never embedded** in the Agent. The same prompt can run on different runtimes; platform teams own Harnesses, app teams own Agents.

The smallest Agent (`observed` in `configuration-and-compilation.md`):

```yaml
apiVersion: api.kagent.dev/v1alpha3
kind: Agent
metadata: {name: assistant, namespace: kagent}
spec:
  template:
    inline:
      modelConfig: {name: default-model-config}
      systemPrompt: You are a helpful assistant.
  harnessRef: {name: kagent-default}
```

When you apply an Agent, kagent compiles it. `Ready` means the golden snapshot exists, not that A2A already works.

```mermaid
flowchart LR
    A["Agent<br/>template + harnessRef"] -->|"compile"| C["runtime compiler<br/>kagent / Codex / Claude / BYO"]
    C -->|"WorkerPool sandbox class"| R["immutable revision"]
    R -->|"ate-api"| T["ActorTemplate"]
    T -->|"bootstrap bundle"| G["golden snapshot (Golden Tag)"]
    G -->|"latest successful revision"| S["Session (pinned to a revision)"]
```

In the Production install the learner adds the hello Agent as a manifest in the Platform repo (a commit and a sync), not with `kubectl apply` from a lab folder (`inferred` from ADR-0002; the path is `[UNVERIFIED]`).

## 6. Hello agent through the gateway, and the trace

The ModelConfig points at the in-cluster gateway Service; the gateway holds the provider key; the agent holds none. The OTel Collector sends the spans to Langfuse (ADR-0006), with prompt and response content captured by default in Learner environments (ADR-0011).

```mermaid
sequenceDiagram
    participant U as You (CLI or UI)
    participant K as kagent controller (A2A gateway)
    participant A as Actor (gVisor, ate-system)
    participant G as agentgateway
    participant M as OpenAI
    participant L as Langfuse (via OTel Collector)
    U->>K: agent invoke --session ID --task "..."
    K->>A: A2A message (Substrate ingress)
    A->>G: POST /v1/chat/completions (no key)
    G->>M: HTTPS + provider key
    M-->>G: completion
    G-->>A: completion
    G-->>L: spans
    A-->>K: task update (persisted to PostgreSQL)
    K-->>U: streamed answer
```

Risks to say out loud:

- The Actor's egress is an allowlist compiled from the `baseUrl` host (IP addresses unsupported); whether cluster-local Service names pass it is `[UNVERIFIED]`.
- The Platform forbids a wildcard `EgressPolicy` and blocks `169.254.169.254/32` from every agent namespace (ADR-0013). Do not "fix" a blocked call with `*`.
- Which spans the Actor and the gateway emit at this pin, and whether Langfuse shows token usage (it stopped inferring usage in v4.77, ADR-0016), is `[UNVERIFIED]`.

### Demo 3 — chat with the hello agent, then open the trace

| | |
|---|---|
| Command | add `labs/L1.4-hello-agent/hello.yaml` to the Platform repo and let ArgoCD sync (path `[UNVERIFIED]`); then `labs/L1.4-hello-agent/chat.sh`; then open Langfuse on localhost |
| Expected (inferred) | `Ready` after a short wait; a two-sentence answer; one trace for the request in Langfuse |
| Timebox | 15 min (compile time on first apply is `[UNVERIFIED]`) |
| Fallback | `kubectl apply -f hello.yaml` directly (not GitOps, but it teaches the same objects); if the gateway fails, point the Agent at `default-model-config` and say what you lose: key control and one place for policy |

## 7. Suspend and resume

`observed` in the v1.0.1 docs (`runtime-and-lifecycle.md`):

- "Idle" is a **task boundary**, not a timer. When a turn finishes, a lifecycle worker **suspends** the Actor and records a durable `VOLUMES` snapshot (Snapshot fidelity).
- The Session stays logically `READY`. Substrate ingress resumes the Actor on the next message. There are no public Session suspend or resume commands.
- Conversation history is stored in PostgreSQL (a CNPG `Cluster` in the Platform), not in the process.
- `sessions.idleTtl` (default 7 days) removes abandoned sessions; it is not the suspend timer.
- Snapshots go to the Platform's S3 store (`ate-snapshots` bucket, ADR-0010; `[UNVERIFIED]` that the value reaches the chart as the course expects).

```mermaid
stateDiagram-v2
    [*] --> Running: first message (resume from golden snapshot)
    Running --> Suspended: turn ends, snapshot recorded
    Suspended --> Running: next message, Substrate ingress resumes
    Suspended --> [*]: Session deleted or idleTtl expired
```

| Survives | Does not survive |
|---|---|
| conversation history (PostgreSQL) | variables and caches in the process |
| files in the DurableDir (snapshot) | open connections, running child processes |
| the Session ID and its pinned revision | anything not written to disk or the store |

"Process memory does not survive" is `inferred` from the snapshot fidelity; it is `[UNVERIFIED]` by experiment. The idle claim is `documented`, not seen.

### See the Actors with `kubectl ate`

Each kagent Session runs as one **Actor** in the `kagent` atespace. Actors, workers and actor templates are not Kubernetes CRDs: they live in the Substrate control plane's PostgreSQL, so `kubectl get actor` returns nothing. The `kubectl ate` plugin (pinned `v1.0.0`, installed by `course/platform/bootstrap/install-kubectl-ate.sh`) is the client that reads them. Without `--token-file` it acts as the shared `ate-client` ServiceAccount and prints a Warning; that is expected here. Full reference: `.claude/skills/kubectl-ate/`.

| Command (all read-only) | Shows |
|---|---|
| `kubectl ate get actors -A` | every Actor: `STATE`, template, worker pod, `VERSION` |
| `kubectl ate get workers` | worker capacity: `ACTORS` allocated/capacity |
| `kubectl ate get actor-templates -A` | templates and their golden tag |
| `kubectl ate get tags -A` | snapshot tags: scope, state, fidelity |
| `kubectl ate logs actor NAME -a kagent` | logs; only while the Actor is `ACTOR_STATE_RUNNING` |

`observed` 2026-12-07 on kind `platform`, macOS arm64: after a turn the Actors were `ACTOR_STATE_SUSPENDED` with `WORKER POD` `<none>`, and the one worker showed `ACTORS 0/1000`. `VERSION` rises on every suspend and resume. `logs actor` was not run: `[UNVERIFIED]` (it is in the fork `v1.0.0` reference). <!-- pin:evidence -->

### Demo 4 — ask after the pause

| | |
|---|---|
| Command | `kagent agent invoke --session $SID --task "What word did I ask you to remember?" --stream` (after the earlier turn "remember pelican"); the `kagent` CLI is only a client here, it does not install anything |
| Expected (inferred) | the agent answers "pelican"; first token slower than the previous turn |
| Timebox | 8 min |
| Fallback | if the agent forgot, say so: it is a finding about persistence; show `kagent agent session get $SID --output-format json` |

## 8. The Simple install (shown briefly; the fallback)

`kagent install` is the **Simple install**. It runs, `observed`: CRDs → Pod Certificate prerequisites → a bundled PostgreSQL (`postgres:18-alpine`, "not for production") → `substrate-atelet` → `substrate` → kagent; it creates a WorkerPool, the three default Harnesses and `default-model-config` (`gpt-5-mini`, `openAI.apiFormat: responses`).

Why it is not the course path (ADR-0002, ADR-0005):

- a bundled PostgreSQL that has to be migrated later is wasted work and a data-loss trap;
- it is one imperative CLI, so labs would be scripts instead of "change Git, watch the sync";
- it installs only kagent and Substrate (plus the bundled PostgreSQL). It does not replace the rest of the Platform: Keycloak, CNPG, the S3 store, the Collector, Langfuse, agentevals and the runner stay as ArgoCD Applications (ADR-0019).

Why it still exists on Day 1: when the sync fails live, a learner can still reach a working Agent (lab L1.2, whose content is kept for exactly this role). It is never used for daily use. The Simple install replaces only kagent, Substrate and its database; ArgoCD keeps syncing every other Application from the same Platform repo (ADR-0019). The learner rebuilds the Production install as homework before Day 3. Wiring kagent to Keycloak with the same values on either path is `[UNVERIFIED]`.

> The plain chart default model is `gpt-4.1-mini`; `kagent install` overrides it to `gpt-5-mini`. Know which path you used.

## 9. The same agent in ADK Go (optional, lab L1.6)

An `Agent` YAML covers the common case. Code is for custom tools, workflow graphs and your own runtime. `labs/L1.6-adk-go-hello/main.go` builds an `llmagent` with `openaimodel.ClientConfig{BaseURL, API}` pointed at the gateway, one `functiontool`, and the ADK launcher. It compiled (`go build` and `go vet`, 2026-11-15, `observed`) against `google.golang.org/adk/v2 v2.5.0`; it was never run. The lock-file pin is `v2.6.0`; the sample will move to it (`go.mod` not edited yet). On Day 2 the same code becomes a `byo` Harness.

## Checkpoints (what you show before Day 2)

1. The ArgoCD view: every `Application` `Synced` and `Healthy`, or the instructor-approved list of what is red and why.
2. A screenshot of the kagent UI after Keycloak SSO login.
3. The hello agent answering in the CLI and the matching trace in Langfuse.
4. Your three-line L1.5 note: what you saw after the turn, the resume latency, one thing that survives and one that does not.

Skip-ahead rules are in [labs/README.md](labs/README.md#skip-ahead-path).

## Homework

Finish L1.0 to L1.5 (L1.6 optional). Bring: the hello `Agent` manifest committed in your Platform repo, and your answer to "what would you store in the DurableDir and what would you keep in memory?"

## Caveats and unresolved conflicts

- Everything is **UNTESTED**: no run is recorded. Expected outputs are `inferred`.
- The template repo, dev container, lock file, adapters, bootstrap command, hook Job and every Platform namespace name are not built. Any command not shown literally is `[UNVERIFIED]`.
- kagent `v1.0.1` with fork `v1.0.1` on Kubernetes 1.37 ran only on an upgraded cluster (2026-12-07, install test 51 PASS), never from scratch; the fallback is kind `v0.31.0` + node `v1.35.0` + gates.
- Whether kagent's chart can use an external (CNPG) database without `kagent install`, whether CNPG supports `verify-full` with Pod Certificate client certificates, and whether the PreSync Job works with in-cluster credentials are `[UNVERIFIED]` (ADR-0005, 0009, 0017).
- Codespace machine size and whether the whole Platform fits are unmeasured (ADR-0003: 8-core is a working assumption). Day 1 timing is unmeasured.
- **Fallback rule (ADR-0019):** the Simple install replaces only kagent, Substrate and its database, so Keycloak, Langfuse and the runner still come from ArgoCD. Rebuilding the Production install before Day 3 is homework. Wiring kagent to Keycloak with the same values on either path is `[UNVERIFIED]`.
- The lab scripts on disk (`create-cluster.sh`, `kind-config.yaml`, `install.sh`) still encode the 2026-11-15 design (node `v1.35.0`, no `proxy_arp`, `kagent install`); they are stale for the Production install.
- ADK Go version: the lock-file pin is `v2.6.0` (kagent v1.0.1 links it, `observed`). `v2.5.0` is still on disk and the samples will move to `v2.6.0`; latest tag `v2.7.1` is `[UNVERIFIED]`.
- agentgateway: chart version `v1.8.1` on `cr.agentgateway.dev`, standalone binary source and the `AgentgatewayBackend` auth field (`secretRef` vs `key`) are `[UNVERIFIED]`.

## Sources

Repo:
- `docs/adr/0001` to `0018` (ADRs override everything else); `GLOSSARY.md`
- `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md` sections 4.1 to 4.4 (install order, charts, CA pools, `proxy_arp`)
- `research/notes/LEVAN-HARD-WAY-DEEP-DIVE-2026-11-27.md` sections 3.8 to 3.10 (Kubernetes 1.37, what ArgoCD + CNPG must recreate); Levan's repos have no licence: cited, never copied
- `research/notes/GA-STACK-FACTS-2026-11-15.md`
- `research/notes/INSTALL-SETUP-kind-2026-10-24.md`, `...-kagent-...`, `...-agentgateway-...`
- [`course/PLAN.md`](../PLAN.md) (overridden by the ADRs where they differ), `COURSE_INFO_V2.md`
- `research/internals-daily/00-COMPONENT-MAP.md`

Upstream (read at tags, 2026-11-15 and 2026-11-27):
- [kagent v1.0.1](https://github.com/kagent-dev/kagent/tree/v1.0.1): `docs/architecture/{installation,configuration-and-compilation,runtime-and-lifecycle,a2a-gateway}.md`
- [agentgateway v1.7.0](https://github.com/agentgateway/agentgateway/tree/v1.7.0) <!-- pin:evidence -->
- [kagent-dev/substrate v1.0.0](https://github.com/kagent-dev/substrate/tree/v1.0.0) <!-- pin:evidence -->
- [google/adk-go v2.5.0](https://github.com/google/adk-go/tree/v2.5.0)
- `solo-io/substrate-book-src` at the pinned commit (`e655c83` today, ADR-0017): `scripts/setup-kind.sh`, `scripts/runtime-lock.json`
