# Day 4 — Observability, evals, operations, capstone

> Українською: [Lecture.uk.md](Lecture.uk.md). **Status: UNTESTED draft, revised 2026-11-27 to the accepted ADRs (`docs/adr/`).** Nothing here was run on a cluster. Evidence labels: `documented`, `observed` (read in source), `inferred`, `[UNVERIFIED]`.

## Update 2026-12-04 — what the first recorded run changes for Day 4

Day 1's Production install ran once on the target pin (Local deploy, macOS arm64): [DRY-RUN-GA-2026-12-04](../../research/dry-runs/DRY-RUN-GA-2026-12-04.md). **No Day 4 lab was run; every lab here stays UNTESTED.** What the run adds:

- **"Nothing is installed on Day 4" is not true yet.** The Platform repo ([`course/platform/`](../platform/README.md)) has **no OTel Collector, Langfuse, agentevals or CI runner**. L4.1 and L4.2 have nothing to read or gate on until those are added to the Platform repo (ADR-0006, 0011, 0015).
- **The lock file exists:** `course/platform/platform-lock.json` holds the chart versions and chart digests that ArgoCD installs. The upgrade drill (L4.4) is a change to that file and a sync. No bump was run. Image digests are not in it yet.
- **CA rotation has a concrete shape.** The run created the seven Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` in `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` in `ate-system`. The Job in the `substrate-bootstrap` Application creates only what is missing, so rotation would be: delete the six CA Secrets, sync that Application, restart the Substrate and kagent workloads (`inferred`; not run).
- **Substrate already tries to export telemetry.** With no Collector, `ate-api-server` logs "failed to upload metrics … 127.0.0.1:4317: connection refused" (`observed`). The `substrate` and `substrate-atelet` charts have an `otel.endpoint` value for the Collector; setting it was not run.
- **A pattern for checks:** `course/Day1/labs/e2e/test-day1-install.sh` writes one ledger line per checkpoint and exits non-zero on a failure. The fault-injection lab (L4.3) and the eval gate can reuse that shape.

## What changed on 2026-11-27

Day 4 **installs nothing** (ADR-0001). Langfuse, agentevals and the shared OTel Collector are Platform components that Day 1 already installed through ArgoCD from your Platform repo (ADR-0002, ADR-0006, ADR-0011). Day 4 goes deeper into that Layer: you read it, configure it by changing Git, gate on it and operate it. The older "plain Helm is the production path" framing is gone (ADR-0002): the Production install is the one you already run. Where a lab below says "change the Platform repo", the change is a pull request that ArgoCD syncs.

## Stack (ADR-0008 as amended)

| Component | Pin | Evidence |
|---|---|---|
| kagent | `v1.0.1` | `documented` (ADR-0008) |
| Substrate fork `kagent-dev/substrate` | `v1.0.0` | `documented` (ADR-0008) |
| agentgateway | `v1.7.0` | `documented` (ADR-0008) |
| kind / node image | `v0.33.0` / `kindest/node:v1.37.0` | `documented` (ADR-0008 amendment); fallback kind `v0.31.0` + node `v1.35.0`; kagent `v1.0.1` + fork `v1.0.0` on 1.37 is `[UNVERIFIED]` |
| Langfuse, agentevals, OTel Collector, CI runner, CNPG, S3 store | the version in your Platform repo's **lock file** | `documented` (ADR-0008: one lock file pins everything) |

The concrete lock-file versions go into `PROPOSAL-2026-11-27-ga-pin.md`, which does not exist yet. The 2026-11-15 draft names agentevals `v0.13.0` and Langfuse app `v4.80.0`; treat those as `[UNVERIFIED]` against the lock file. `AGENTS.md` still shows the alpha14 pin until that proposal fixes it (conflict, see the report). `platform.sh`, `versions.env`, the template repository, checker scripts and CI do not exist yet; the labs name them only as planned.

## Outcomes

After Day 4 you can:
1. Read one trace from the already-running collector in the already-running Langfuse, knowing which hop linked and which did not, and say where message content capture is on and how to switch it off.
2. Write an eval set and run agentevals as a regression gate in a GitHub Actions workflow on the self-hosted runner in your cluster, and as a nightly `ScheduledRun` eval; explain how scores reach Langfuse and why the judge goes through agentgateway.
3. Operate the Platform: a patch bump in the lock file as a pull request synced by ArgoCD, CA pool rotation before the one-year expiry, a restore order.
4. Inject a fault, find it in a documented signal, and fill a runbook row: symptom, signal, command, fix.
5. Scope and submit the capstone: your own always-on agent team on your Platform.

## Timing (about 3 h live)

| Min | Block | Slides | Lab link |
|---|---|---|---|
| 5 | Recap and outcomes | 1–3 | — |
| 35 | 1. Telemetry path on the running Platform; **demo 1** | 4–11 | L4.1 |
| 10 | Break | — | — |
| 35 | 2. Evals: push-triggered gate on the in-cluster runner, nightly `ScheduledRun` eval, scores and the judge; **demo 2** and **demo 2b** | 12–20 | L4.2 |
| 20 | 3. Operations: lock-file patch bump (ArgoCD sync), CA rotation, restore | 21–24 | L4.4 |
| 30 | 4. Failure injection and the debug runbook; **demo 3** | 25–30 | L4.3 |
| 10 | **Add-on demo:** Kagent Admin Agent (`admin-mcp`, write approval) | 31–32 | demo (instructor) |
| 5 | Demo 4: the hosted platform with the Client apps (short) | 33 | demo (instructor) |
| 20 | Capstone brief, always-on defaults, rubric, wrap | 34–37 | CAPSTONE |
| 10 | Q&A | 37 | — |

Total 180 min. To fit the two new demos (nightly eval 5 min, Admin Agent 10 min) the recap went from 10 to 5 min, demo 3 from 15 to 10 min, and the hosted-platform demo from 10 to 5 min. **Nothing moved to the bonus pack in this change.** The Admin Agent *build* lab (writing `admin-mcp`) is an Add-on, not a Day 4 lab. Slide numbers are provisional until `slides.html` is rebuilt (see `SLIDE-TODO-2026-11-27.md`).

Cut list if late: the online-monitor slide, the content-capture detail, demo 4 (show a recording), the optional two-provider relay, then the A2A paragraph. Day 4 is the first candidate to shorten (`COURSE_INFO_V2.md`): the capstone briefing can become a document.

## 1. Observability: one signal path, already running

kagent exports traces from the controller and from every agent runtime when telemetry is on. Two Helm keys: `config.telemetry` (controller) and `config.runtimeDefaults.telemetry` (managed runtimes), each with `traces`, `metrics`, `logs`, `endpoint`, `protocol` and `timeout`; an absent signal is off (`documented`, kagent `docs/architecture/telemetry.md`). On the course Platform these keys, the collector and Langfuse are set by the Platform repo since Day 1 (ADR-0011); that Day 1 wiring is `[UNVERIFIED]` until a dry run of the Production install.

```mermaid
flowchart LR
    CL[client or Client app] -->|A2A over HTTP, traceparent| GW[agentgateway]
    GW -->|A2A over HTTP| CTRL[kagent controller]
    CTRL -->|dispatch| RT[agent runtime in an Actor]
    RT -->|MCP over HTTP| MCP[MCP server]
    GW -. OTLP .-> COL[one shared OTel Collector]
    CTRL -. OTLP .-> COL
    RT -. OTLP .-> COL
    COL -->|OTLP HTTP + Basic auth| LF[self-hosted Langfuse]
    COL -->|same spans, TaskStore spans filtered| EV[agentevals]
```

Points to teach:
- **One collector, two destinations.** One shared collector sends every trace to both Langfuse and agentevals and filters out TaskStore spans (`documented`, ADR-0011). Langfuse accepts OTLP over HTTP only, with Basic auth and the header `x-langfuse-ingestion-version: 4` (`documented`). All traces go to the Langfuse inside your environment; Langfuse Cloud is not used (ADR-0006), so gateway, A2A, Substrate Actor, MCP and Client app traces, and pi-bot's chat feedback scores, share one instance.
- **Sampling.** Keep SDK sampling parent-based AlwaysOn and sample in the collector (`documented`).
- **Propagation.** Runtime defaults include `OTEL_PROPAGATORS=tracecontext`; the gateway's `clientSampling` defaults to true (`documented`, agentgateway `schema/config.md`). Whether every hop shares one `trace_id` is **`[UNVERIFIED]`**: it is the lab's finding.
- **GenAI semantic conventions.** Spans `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` with `gen_ai.*`, plus `kagent.*` and `a2a.*`; `kagent.runtime` is `adk-go` or `byo` (`documented`). Find a session by `gen_ai.conversation.id`; Substrate runtimes set no `service.session.id`.
- **Message content capture is on by default in Learner environments** (ADR-0011): prompts, responses and tool arguments appear on spans, bounded by `maxCaptureBytes` (16 KiB default, 64 KiB max) (`documented`). The reason: the data is yours, it stays on localhost, and agentevals and Langfuse are of little use without it. The Platform repo has a documented off setting for daily use with sensitive data; its exact key is `[UNVERIFIED]` until the template repository exists. The Go ADK still writes `gcp.vertex.agent.tool_call_args` whatever the setting (google/adk-go#1634); kagent's reference collector drops it as a backstop. Capture stays a data-protection decision.
- **Token usage is not inferred any more.** Langfuse v4.77 and later no longer infers token usage (ADR-0016). The harness or agentgateway must report `gen_ai.usage.*` on the spans; whether kagent `v1.0.1` and agentgateway `v1.7.0` do so for every provider is `[UNVERIFIED]`, and a lab step checks it.
- **Revisions.** Telemetry settings are compiled into the agent revision: wait for `desiredRevision == latestSuccessfulRevision` before testing.
- **Resumed turns.** A turn paused for approval resumes as a new segment with an OTel link `kagent.invocation.relationship=resume_origin`; consumers must expect several segments per task (`documented`).

### Demo 1 — one linked trace (10 min)

| | |
|---|---|
| Command | `kagent agent invoke --session "$SID" --task "What is 17 plus 25?"` then open your Langfuse → Tracing, search `gen_ai.conversation.id` |
| Expected | A trace with `invoke_agent`, `chat`, `execute_tool`; gateway span in the same trace if propagation works `[UNVERIFIED]`; usage on the `chat` observation `[UNVERIFIED]` |
| Timebox | 10 min including the first-trace delay (~10 s) |
| Fallback | A saved screenshot of a trace; or the collector `debug` exporter log |

## 2. Evals as a regression gate on an in-cluster runner

agentevals scores **recorded telemetry**, so a check costs no agent tokens and is repeatable. Inputs: a trace and an ADK-format eval set. Output: scores per metric and an exit code (`1` if any metric fails or errors) (`observed`, agentevals `cli.py`). That exit code is the gate.

```mermaid
flowchart LR
    PUSH[push or pull request to the Platform repo] --> GH[GitHub Actions workflow]
    GH -->|job picked up by| RUN[self-hosted runner pod in your cluster]
    RUN -->|agentevals run| AE[agentevals]
    GS[(golden eval set, in Git)] --> RUN
    AE -->|reads traces| COL[(shared collector data)]
    AE -->|POST /api/public/scores| LF[Langfuse]
    AE -->|judge calls| GW[agentgateway] --> M[model provider]
    AE -->|exit 0 or 1| GH
```

Points to teach:
- **Where the gate runs (ADR-0015).** A GitHub Actions workflow in your Platform repo, on a **self-hosted runner inside your own cluster**. GitHub-hosted runners cannot reach a Platform that is only on localhost (ADR-0003), exposing Langfuse to the internet was rejected, and a local `make eval` would not be the CI gate the listing promises. The runner (Actions Runner Controller or a single runner pod) is part of the Platform; its footprint in a Codespace is `[UNVERIFIED]`.
- **Registration needs a GitHub token you make by hand** (ADR-0015). It is a secret: it goes into a Kubernetes Secret, never into Git. The exact token type and scopes are `[UNVERIFIED]` until the first dry run.
- **Scores go to Langfuse over REST (ADR-0016).** `POST /api/public/scores`, with one service-account key held in the Platform: the same call pi-bot already makes for chat feedback. An MCP `batchCreateScores` tool was rejected because a plain HTTP call does the job. Whether a new Langfuse organisation accepts scores only through legacy ingestion must be checked at the Langfuse version in the lock file (`[UNVERIFIED]`). How agentevals itself is made to call this endpoint is not settled; the lab may use a small `curl` step after the run, labelled `[UNVERIFIED]`.
- **The judge goes through agentgateway (ADR-0016).** An LLM judge calls models like any other agent: cost, keys, routing and traces stay governed. A judge that skipped the gateway would break the "all model traffic is governed" rule from Day 3. Whether agentevals' judge can be pointed at a gateway base URL is `[UNVERIFIED]`.
- **Deterministic vs judge.** `tool_trajectory_avg_score` and `response_match_score` need no model; judge metrics do and are noisy. Gate on deterministic ones; report judge scores.
- **The agentevals attribute rename** (breaking at v0.13.0): OTel attribute `agentevals.eval.set.id`; the old `agentevals.eval_set_id` is not read; the eval-set file field stays `eval_set_id` (`documented`).
- **Paused and resumed turns count as one** if the resumed `invoke_agent` span links to the starting span, has the same `gen_ai.agent.name` and no input messages of its own. Whether kagent's link target is the span agentevals expects is `[UNVERIFIED]`.
- **Pitfalls.** Traces over 10 000 spans lose the agent span (the collector filters TaskStore spans); the golden eval set must come from a checked real trace; tool arguments must be in the trace, which is why content capture matters.
- ADK Go has no evaluation package in the version kagent links; the course gate is agentevals on OTel traces.
- **The agentevals UI is reached by port-forward only** (ADR-0019): `kubectl port-forward` to the agentevals Service (Service name and port `[UNVERIFIED]`). There is no custom `kagent-ui` image and no ingress for it. Learners open it on localhost, like every other Platform UI (ADR-0003).
- **The online monitor is one slide, not a demo** (ADR-0019). It would score live traffic instead of a recorded trace, but it has no release tags, so we cannot pin it or tell learners it works at the lock-file version. Show it as "where this goes next" and label it `[UNVERIFIED]`.
- **Two triggers, one eval set.** The push-triggered gate answers "did this change break the agent?". The nightly eval answers "did anything drift while nobody pushed?" (model behaviour, a tool backend, a quota). The gate blocks a pull request; the nightly eval only reports scores (`inferred`).
- **The nightly eval is a `ScheduledRun`** (ADR-0019). `ScheduledRunService` is a kagent **API, not a CRD**: 5-field cron, `CRON_TZ` allowed, time zone defaults to **UTC** (`Local` is rejected), `execution_timeout` default 15 min including queueing, a manual `TriggerScheduledRun`, and **every occurrence creates a fresh Session** (`observed`, source-read at `v1.0.1`: `proto/kagent/api/v1/scheduled_runs.proto`, `go/api/scheduledrun/schedule.go`; see `research/proposals/PROPOSAL-2026-11-22-crosscutting.md` section 3). The run sends the eval prompt to an Agent; the spans flow through the shared collector to Langfuse and agentevals like any other turn. How the scheduled trace is picked up and scored by agentevals, and whether the Helm chart or the Platform repo has a place to declare a schedule, are `[UNVERIFIED]`. The 2026-10-29 evals proposal called ScheduledRun "open, once it ships"; the 2026-11-22 source read shows it in `v1.0.1`.

### Demo 2 — the gate flips (10 min)

| | |
|---|---|
| Command | the offline demo (agentevals `samples/`), pass then fail; then the workflow run on the in-cluster runner for the instructor's repo |
| Expected | first `exit: 0`; second, with a renamed tool, `exit: 1` and a score below 1; the workflow job runs on the runner pod `[UNVERIFIED]` |
| Timebox | 10 min |
| Fallback | The `run` output from the agentevals README and the template workflow YAML |

### Demo 2b — the nightly eval (5 min)

| | |
|---|---|
| Command | show the `ScheduledRun` definition for the eval prompt (cron in UTC, local time in a comment), then fire it once with the manual trigger (`TriggerScheduledRun`); open the new Session and its trace in Langfuse. The exact client call (CLI, UI or API) is `[UNVERIFIED]`; do not wait for the cron time |
| Expected | a fresh Session per run; a trace in Langfuse; scores for it appear after the eval step `[UNVERIFIED]` |
| Timebox | 5 min. The schedule is shown, never waited for |
| Fallback | Screenshot of a scheduled run's Session and trace; the schedule definition on a slide |

Write the schedule with the time zone visible. Example of the comment convention (a cron string only, not a command): `0 2 * * *   # 02:00 UTC = 03:00 Prague in winter, 04:00 in summer`.

## 3. Operations of what is already running

The old "production path" slide is replaced (ADR-0002). You already have the Production install; Day 4 teaches how to keep it alive.

- **GA release, alpha API.** All kagent CRDs are `api.kagent.dev/v1alpha3` at `v1.0.1`: fields may still change (`observed`). The first upgrade question is "what changed in `go/api/v1alpha3`".
- **The upgrade demo is a real patch bump through a pull request** (ADR-0019). Edit the Platform repo's lock file: a **patch** release of one component (not a minor or major), with its new checksum or digest; open a pull request, read the diff and the upstream release notes, merge, and **watch ArgoCD sync it**. The CA pool rotation (next bullets) is the second half of the same demo. This is the "change Git, watch the sync" shape from ADR-0002. Which component and which version is deliberately not fixed here, so no version appears on a slide, and the whole drill is `UNTESTED`. ArgoCD enforces image digests through kustomize `images:` because it cannot run a Helm post-renderer (`documented`, ADR-0008). Move pieces together: kagent and the Substrate CRDs, control plane and workers; controller and runtime images together; snapshots of older runtime images are recreated (`documented`, kagent `helm/README.md`).
- **Rollback is Git.** Revert the pull request; ArgoCD syncs back. Whether a database schema change can be reverted that way is `[UNVERIFIED]`: Substrate before release has one baseline migration and no upgrade path (`documented`); back up the CNPG clusters first (ADR-0005).
- **CA pool rotation (ADR-0009).** The Substrate CA pools created by the PreSync hook Job expire after one year. Rotation recreates 6 of the 7 secrets (5 CA pools and 1 JWT pool, `inferred` from ADR-0009's list). Rotate before expiry, not after: after expiry the mTLS and Actor identity paths fail. The rotation procedure, the right moment in the sync waves and the effect on running Actors are `[UNVERIFIED]`; nobody has run the hook-Job version yet (ADR-0009).
- **Restore order, on paper.** Lock file at the old commit → CNPG clusters from backup → Substrate → kagent → secrets → wait for `desiredRevision == latestSuccessfulRevision`.
- **Watch defaults.** `kagent install` (the Simple install, only the fallback now) creates `default-model-config` and default Harnesses; the bare Helm chart does not (`observed`).

## 4. Failure injection and debugging

Rule: **read the documented signal before you guess.** The decision tree below is the order of questions.

```mermaid
flowchart TD
    S[Symptom: agent fails or never answers] --> Q1{Agent Ready?}
    Q1 -->|no| C[Read status.conditions and reason]
    C --> R1[ResolvedRefs / APIKeySecretNotFound: fix Secret]
    C --> R2[WorkerPoolNotFound / RevisionInvalid: fix pool or class]
    C --> R3[RuntimePreparationFailed: Substrate or DB, controller retries]
    C --> R4[ActorTemplateRetrying: golden snapshot, image pull]
    Q1 -->|yes| Q2{Does a trace exist?}
    Q2 -->|no| T[Telemetry keys / revision not rebuilt]
    Q2 -->|yes| Q3{Error on the chat span?}
    Q3 -->|401, 429, 5xx| G[Gateway log and provider: key, limit, fault config]
    Q3 -->|tool or HTTP 403| E[Egress policy: add EgressPolicy destination]
    Q3 -->|none, session FAILED| X[RuntimeCrashed: RevertSession or new Session]
```

- **Agent status.** Conditions `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied`; `desiredRevision` and `latestSuccessfulRevision`; `warnings` (`observed`).
- **Revision and golden snapshot failures.** `Ready=False`, reason `RuntimePreparationFailed` (safe error code only, retried with 1–30 s backoff); `ActorTemplateRetrying`, possibly `could not pull image <ref>`; compilation errors and template conflicts stop until the input changes (`documented`).
- **Egress denied.** Actors have no egress by default; a denied request gets HTTP 403 (`documented`). Fix: an `EgressPolicy` destination referenced in `egressPolicyRefs`; DNS names, not IPs. **The Platform forbids wildcard `*` and blocks `169.254.169.254/32` from every agent namespace** (ADR-0013): a fix that adds `*` is wrong in this Platform, and a cloud-metadata call that fails is the default working as designed.
- **Gateway 401/429/5xx.** Inject with a header-driven `directResponse` and `delay` on a route; a real 429 comes from `localRateLimit` or the provider (`observed`, agentgateway `examples/fault-injection`).
- **Actor and session issues.** Suspension happens automatically at turn end, not on an idle timer; `sessions.idleTtl` (7 days) deletes abandoned sessions. A crashed runtime shows `FAILED` / `REVERT` / `RuntimeCrashed`; `RevertSession` restores the last durable snapshot; retry mutations with the **same request ID**; `ABORTED` may last up to 2 minutes (`documented`, `docs/lifecycle-retries.md`).
- **Platform-level drills.** Add a failed ArgoCD sync (a bad lock-file entry), a missing runner token (the gate job stays queued), and, after the CA rotation topic, an expired or missing CA secret `[UNVERIFIED]`.
- **Not implemented in v1.0.1:** dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

### Demo 3 — a 503 you can see (10 min)

| | |
|---|---|
| Command | the gateway fault route (`x-chaos`), applied by a change to the Platform repo or a scratch overlay |
| Expected | the invoke fails after a delay; conditions stay Ready; the Langfuse trace shows an error on the `chat` span; retry behaviour `[UNVERIFIED]` |
| Timebox | 10 min including the `missing-key` drill (2 min), which shows a condition instead of a trace |
| Fallback | Screenshots of a failing trace and `kubectl describe agent` output |

## 5. Add-on demo — the Kagent Admin Agent (10 min)

The Kagent Admin Agent is an **Add-on** with a short Day 4 demo (ADR-0019). It is an in-cluster agent that answers "what is broken?" and can propose changes to other agents, with a human approving every write. It is the failure-debugging section from the angle of an operator who asks an agent instead of running `kubectl` themselves.

Design, from `research/proposals/PROPOSAL-kagent-admin-agent.md` (a draft, read at alpha13 and carried forward through the pin moves, **not re-read at `v1.0.1`**):
- A small custom MCP server, **`admin-mcp`**, registered as a `RemoteMCPServer`, wrapping the kagent API: read tools (`list_agents`, `get_agent`, `list_sessions`, `system_health` over `GetSubstrateSummary` and worker status) and write tools (`create_agent`, `update_agent`) that need approval. No delete tools. `[UNVERIFIED]` for `v1.0.1`: the gRPC service names and paths, and whether the tool list is unchanged.
- **Write approval** uses `requireApproval` on the MCP tools of the agent. It was seen on `AgentTemplate` at alpha14 (`documented`); behaviour at `v1.0.1` is `[UNVERIFIED]`. The proposal's fallback is a tool that returns only a plan and a diff for the human to apply.
- Scoped RBAC: a dedicated ServiceAccount with write verbs in one namespace, no `delete`, no `secrets`, read-only elsewhere (`inferred` design, not applied anywhere).
- **`admin-mcp` does not exist in this repository.** The demo is `UNTESTED` and depends on someone building it; until then show the design and a screenshot. Do not present it as something learners run.

| | |
|---|---|
| Command | ask the Admin Agent "what is broken?" (it calls `system_health`), then ask it to create a small agent and show the approval prompt before the write; open the trace in Langfuse |
| Expected | a health summary; a plan and diff; an approval request that is not auto-approved `[UNVERIFIED]` |
| Timebox | 10 min |
| Fallback | A saved screenshot and the tool table from the proposal |

The build lab (about 1.5 h in the proposal) stays an Add-on. It is not on the Day 4 lab list and not in the capstone rubric.

## 6. Final demo — the hosted platform with the Client apps (5 min)

The instructor shows a hosted Platform and the Client apps against it, short (5 min): pi-bot on the desktop and kagent-mobile on the phone (ADR-0007). They are the same agents, traces and scores you built, reached from outside the cluster; in the capstone that path is the Tailscale Add-on (ADR-0003), which no Day depends on. Both apps are private today and will be open-sourced and re-pinned to the course GA stack; until then the repo holds placeholder folders `apps/pi-bot/` and `apps/kagent-mobile/` and the demo is `UNTESTED` on the course pin. Both apps are to move from `KAGENT_TOKEN` to Keycloak OIDC (ADR-0004). Show: a chat in an app, the resulting trace in Langfuse, a chat feedback score on that trace. Fallback: recorded screen capture. The older two-provider A2A relay is kept as an optional extension (`labs/demo-a2a-providers`).

## 7. Capstone and wrap

Brief and rubric: `labs/CAPSTONE.md` (100 points, pass 70, about 8 h, self-paced after Day 4, optional). It is the learner's own always-on agent team on their own Platform (ADR-0018): agents with routines (`ScheduledRun`), connectors as `RemoteMCPServer` behind `EgressPolicy`, the Client apps over the Tailscale Add-on, and an eval gate. **Always-on defaults** (ADR-0019), and the "bots" explanation (ADR-0018) that this block owes the learner: sleep is automatic (a turn boundary triggers a `VOLUMES` snapshot), wake is external (an A2A message, a push, or a `ScheduledRun`), and memory lives outside the process (`observed`, `PROPOSAL-2026-11-22-crosscutting.md` section 3). Two defaults stay as they are: kagent's **7-day idle-session cleanup** stays on (it deletes idle Sessions after `idle_ttl`, default 7 days, sweep every minute; a bot that keeps one long chat Session loses its runtime state after a week of silence, so keep state in durable volumes or an external store), and `ScheduledRun` schedules are written in **UTC with the local time in a comment**. See `labs/CAPSTONE.md`. Alternative theme for SREs: Levan's self-healing "Autonomous k8s engineer", cited only (no licence, nothing copied: ADR-0017). Deadline: 25 December 2026, the same as the homework; homework is checked by the mentor; the certificate needs homework 1 only, and the capstone is optional.

## Checkpoint (end of Day 4)

- [ ] One Langfuse trace with spans from at least two services, and a note on the unlinked hop.
- [ ] An eval gate that fails the workflow on the in-cluster runner after a regression and passes on the golden trace; a score visible in Langfuse.
- [ ] A runbook with six drills, each symptom → signal → command → fix.
- [ ] A lock-file patch-bump pull request with its ArgoCD sync result, and a written CA rotation plan.

## Caveats

- Every lab is **UNTESTED**. The Production install, the template repository, the in-cluster runner and the lock file have not been run (ADR-0009, ADR-0015).
- `[UNVERIFIED]`: Helm key name for the idle TTL (the source field is `idle_ttl`; this file says `sessions.idleTtl`, check it); the agentevals Service name and port for the port-forward; how a `ScheduledRun` trace is scored by agentevals; `admin-mcp` and `requireApproval` at `v1.0.1`; the online monitor (no release tags); component versions in the lock file; kind node 1.37 with kagent `v1.0.1` and fork `v1.0.0`; runner footprint in a Codespace; the GitHub token type; trace linkage across each hop; token usage reporting; how agentevals writes scores; judge through the gateway; CA rotation procedure; kagent's resume link vs agentevals' expected span; exact FWDays certificate terms.
- The upstream agentevals Kubernetes example was written for kagent `v1.0.0-alpha12`; fit with `v1.0.1` is unverified.

## Sources

- ADRs 0001, 0002, 0003, 0006, 0007, 0008, 0009, 0011, 0013, 0015, 0016, 0017, 0018, 0019 (`docs/adr/`).
- `research/proposals/PROPOSAL-2026-11-22-crosscutting.md` section 3 (ScheduledRun, idle TTL); `research/proposals/PROPOSAL-kagent-admin-agent.md`; `modules/evals-module/PROPOSAL-2026-10-29.md`.
- kagent `v1.0.1`: `docs/architecture/telemetry.md`, `configuration-and-compilation.md`, `egress-policies.md`, `docs/lifecycle-retries.md`, `helm/README.md`.
- agentgateway `v1.7.0`: `schema/config.md`, `examples/fault-injection`.
- agentevals: `README.md`, `docs/eval-set-format.md`, `src/agentevals/cli.py` (the 2026-11-15 reading was at `v0.13.0`).
- Course: `review/ADR-PROPOSAL-RECONCILIATION-2026-11-27.md`, `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`, `research/notes/LEVAN-DEMO-REPO-DEEP-DIVE-2026-11-27.md`.
