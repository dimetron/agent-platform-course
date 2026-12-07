# Day 4 — Observability, evals, operations, capstone

> Українською: [Lecture.uk.md](Lecture.uk.md). **Status: UNTESTED draft, revised 2026-11-27 to the accepted ADRs (`docs/adr/`); retimed and extended on 2026-12-07 (ADR-0020).** No Day 4 lab or demo has a recorded run. The recorded runs that touch Day 4 are Day 1's (2026-12-04, 2026-12-06) and the install-test checkpoint described below (2026-12-07). Evidence labels: `documented`, `observed` (read in source, or seen in a run where stated), `inferred`, `[UNVERIFIED]`.

## Update 2026-12-07 — Langfuse is installed, and the Day gains two blocks

**What the Platform now does** (`course/platform/` and the Day 1 install test, `course/Day1/labs/e2e/test-day1-install.sh`):

- ArgoCD installs **Langfuse** (chart `2.3.2`, app `4.88.0`, so Langfuse v4) and **one OTel Collector** (chart `0.184.3`) on Day 1 (`documented`: `platform-lock.json`, `apps/templates/wave1-7-observability.yaml`). Langfuse answers at `http://langfuse.localhost:8080`; the learner signs in as `learner@platform.localhost` (`documented`, same template). The collector has one trace exporter, to Langfuse, plus `debug`: **no agentevals exporter** (`documented`).
- `observed` 2026-12-07 (install-test checkpoint `6-trace`, reported by the course owner; there is no dated dry-run file for it yet): after one chat through agentgateway, Langfuse held the **gateway's span** for the model call. **Agent-runtime spans were not seen** (0 spans named `invoke_agent`, checkpoint `6-trace-agent`, which is not asserted); the cause is unknown. "One trace linked across every hop" therefore stays `[UNVERIFIED]` and now has a first known gap.
- **agentevals and the CI runner are still not built.** The gate and the nightly eval of block 2 stay a design, and L4.2 still has nothing to run on.
- `observed` 2026-12-07: Langfuse v4 no longer serves the old `GET /api/public/traces` read API; the instance answered "events_only mode". The v4 OpenAPI spec lists only DELETE on `/api/public/traces` and names `GET /api/public/v2/observations` as the real-time read path (`documented`, https://cloud.langfuse.com/generated/api/openapi.yml, read 2026-12-07; this is the cloud spec, not the `4.88.0` instance's). A lab step that reads traces back over REST must use observations v2 or the UI. Whether `POST /api/public/scores` behaves the same on `4.88.0` is `[UNVERIFIED]` (the spec lists it).

**What ADR-0020 changes in the Day:** two new blocks at the end (5, declarative agents with CEL; 6, an optimisation loop with Langfuse); their minutes come from blocks 1 to 4 (35 to 25, 35 to 25, 20 to 15, 30 to 20); the Kagent Admin Agent demo and the Client apps demo leave the live Day and stay as recordings, which supersedes that line of ADR-0019. Where a block shrank, the cut material moved to a "Reading, not shown live" list in the same section: no fact was deleted. Everything under blocks 5 and 6 is `UNTESTED`; block 6 is a design, not code.

## Update 2026-12-04 — what the first recorded run changes for Day 4

> Superseded in part on 2026-12-07 (see above): the OTel Collector and Langfuse are installed now; agentevals and the CI runner are not. The bullets below are kept as written.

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
| Substrate fork `kagent-dev/substrate` | `v1.0.1` | `documented` (ADR-0008 amendment 2026-12-07) |
| agentgateway | `v1.8.1` | `documented` (ADR-0008 amendment 2026-12-07) |
| kind / node image | `v0.33.0` / `kindest/node:v1.37.0` | `documented` (ADR-0008 amendment); fallback kind `v0.31.0` + node `v1.35.0`; kagent `v1.0.1` + fork `v1.0.1` on 1.37 is observed once on an upgraded cluster (2026-12-07), `[UNVERIFIED]` from scratch |
| Langfuse, agentevals, OTel Collector, CI runner, CNPG, S3 store | the version in your Platform repo's **lock file** | `documented` (ADR-0008: one lock file pins everything) |

The concrete lock-file versions go into `PROPOSAL-2026-11-27-ga-pin.md`, which does not exist yet. The 2026-11-15 draft names agentevals `v0.13.0` and Langfuse app `v4.80.0`; treat those as `[UNVERIFIED]` against the lock file. `AGENTS.md` still shows the alpha14 pin until that proposal fixes it (conflict, see the report). `platform.sh`, `versions.env`, the template repository, checker scripts and CI do not exist yet; the labs name them only as planned.

## Outcomes

After Day 4 you can:
1. Read one trace from the already-running collector in the already-running Langfuse, knowing which hop linked and which did not (on 2026-12-07 the gateway's span was seen and the agent runtime's were not), and say where message content capture is on and how to switch it off.
2. Write an eval set and run agentevals as a regression gate in a GitHub Actions workflow on the self-hosted runner in your cluster, and as a nightly `ScheduledRun` eval; explain how scores reach Langfuse and why the judge goes through agentgateway.
3. Operate the Platform: a patch bump in the lock file as a pull request synced by ArgoCD, CA pool rotation before the one-year expiry, a restore order.
4. Inject a fault, find it in a documented signal, and fill a runbook row: symptom, signal, command, fix.
5. Read a declarative agent: an `adk.declarative/v0.2` YAML document with CEL for routing and guards; say what the validator rejects and where it runs on kagent `v1.0.1`.
6. Sketch an optimisation loop on Langfuse (dataset, judge, prompt versions, acceptance rule, pull request) and name what stays manual.
7. Scope and submit the capstone: your own always-on agent team on your Platform, which may be a `byo` ADK workflow.

## Timing (about 3 h live)

| Min | Block | Slides | Lab link |
|---|---|---|---|
| 5 | Recap and outcomes | 1–5 | — |
| 25 | 1. Telemetry path on the running Platform; **demo 1** (was 35) | 6–14 | L4.1 |
| 10 | Break | — | — |
| 25 | 2. Evals: gate on the in-cluster runner, nightly eval, scores and the judge; **demo 2** and **demo 2b** (was 35) | 15–28 | L4.2 |
| 15 | 3. Operations: lock-file patch bump, CA rotation, restore (was 20) | 29–33 | L4.4 |
| 20 | 4. Failure injection and the debug runbook; **demo 3** (was 30) | 34–40 | L4.3 |
| 10 | Break | — | — |
| 25 | **5. Declarative agents: the workflow as a YAML document with CEL; demo 4** (new) | 41–48 | L4.5 |
| 20 | **6. Optimisation loop with Langfuse: dataset, judge, prompt variants, pull request; demo 5** (new) | 49–55 | L4.6 |
| 15 | Recordings note, lab list, caveats; capstone brief, always-on defaults, wrap (was 20) | 56–65 | CAPSTONE |
| 10 | Q&A | 65 | — |

Total 180 min. ADR-0020 adds blocks 5 and 6 inside the same three hours. The Kagent Admin Agent demo (10 min) and the Client apps demo (5 min) **leave the live Day**: their text is kept under "Recorded, not shown live" at the end of this file, and one slide says so (ADR-0020 supersedes that line of ADR-0019). Inside the shrunk blocks the demos got shorter (demo 1: 8 min, demo 2: 7, demo 2b: 3, demo 3: 7); the material cut from the live minutes sits under "Reading, not shown live" in each section. The Admin Agent *build* lab (writing `admin-mcp`) is an Add-on, not a Day 4 lab. Slide numbers are from the deck as of 2026-12-07.

Cut list if late: the online-monitor slide, the content-capture detail, demo 5 (slides only), demo 4's offline test (show the document only), the optional two-provider relay, then the A2A paragraph. Day 4 is the first candidate to shorten (`COURSE_INFO_V2.md`): the capstone briefing can become a document.

## 1. Observability: one signal path, already running (25 min)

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
- **Propagation.** Runtime defaults include `OTEL_PROPAGATORS=tracecontext`; the gateway's `clientSampling` defaults to true (`documented`, agentgateway `schema/config.md`). Whether every hop shares one `trace_id` is **`[UNVERIFIED]`**: it is the lab's finding.
- **GenAI semantic conventions.** Spans `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` with `gen_ai.*`, plus `kagent.*` and `a2a.*`; `kagent.runtime` is `adk-go` or `byo` (`documented`). Find a session by `gen_ai.conversation.id`; Substrate runtimes set no `service.session.id`.
- **Message content capture is on by default in Learner environments** (ADR-0011): prompts, responses and tool arguments appear on spans, bounded by `maxCaptureBytes` (16 KiB default, 64 KiB max) (`documented`). The reason: the data is yours, it stays on localhost, and agentevals and Langfuse are of little use without it. The Platform repo has a documented off setting for daily use with sensitive data; its exact key is `[UNVERIFIED]` until the template repository exists. The Go ADK still writes `gcp.vertex.agent.tool_call_args` whatever the setting (google/adk-go#1634); kagent's reference collector drops it as a backstop. Capture stays a data-protection decision.
- **Token usage is not inferred any more.** Langfuse v4.77 and later no longer infers token usage (ADR-0016). The harness or agentgateway must report `gen_ai.usage.*` on the spans; whether kagent `v1.0.1` and agentgateway `v1.8.1` do so for every provider is `[UNVERIFIED]`, and a lab step checks it.

### Demo 1 — one linked trace (8 min)

| | |
|---|---|
| Command | `kagent agent invoke --session "$SID" --task "What is 17 plus 25?"` then open your Langfuse → Tracing, search `gen_ai.conversation.id` |
| Expected | A trace with `invoke_agent`, `chat`, `execute_tool`; gateway span in the same trace if propagation works `[UNVERIFIED]`; usage on the `chat` observation `[UNVERIFIED]` |
| Timebox | 8 min including the first-trace delay (~10 s) |
| Fallback | A saved screenshot of a trace; or the collector `debug` exporter log |

### Reading, not shown live

Cut from the live minutes (ADR-0020); the facts stay here for self-study.

- **Sampling.** Keep SDK sampling parent-based AlwaysOn and sample in the collector (`documented`).
- **Revisions.** Telemetry settings are compiled into the agent revision: wait for `desiredRevision == latestSuccessfulRevision` before testing.
- **Resumed turns.** A turn paused for approval resumes as a new segment with an OTel link `kagent.invocation.relationship=resume_origin`; consumers must expect several segments per task (`documented`).

## 2. Evals as a regression gate on an in-cluster runner (25 min)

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
- ADK Go has no evaluation package in the version kagent links; the course gate is agentevals on OTel traces.
- **Two triggers, one eval set.** The push-triggered gate answers "did this change break the agent?". The nightly eval answers "did anything drift while nobody pushed?" (model behaviour, a tool backend, a quota). The gate blocks a pull request; the nightly eval only reports scores (`inferred`).
- **The nightly eval is a `ScheduledRun`** (ADR-0019). `ScheduledRunService` is a kagent **API, not a CRD**: 5-field cron, `CRON_TZ` allowed, time zone defaults to **UTC** (`Local` is rejected), `execution_timeout` default 15 min including queueing, a manual `TriggerScheduledRun`, and **every occurrence creates a fresh Session** (`observed`, source-read at `v1.0.1`: `proto/kagent/api/v1/scheduled_runs.proto`, `go/api/scheduledrun/schedule.go`; see `research/proposals/PROPOSAL-2026-11-22-crosscutting.md` section 3). The run sends the eval prompt to an Agent; the spans flow through the shared collector to Langfuse and agentevals like any other turn. How the scheduled trace is picked up and scored by agentevals, and whether the Helm chart or the Platform repo has a place to declare a schedule, are `[UNVERIFIED]`. The 2026-10-29 evals proposal called ScheduledRun "open, once it ships"; the 2026-11-22 source read shows it in `v1.0.1`.

### Demo 2 — the gate flips (7 min)

| | |
|---|---|
| Command | the offline demo (agentevals `samples/`), pass then fail; then the workflow run on the in-cluster runner for the instructor's repo |
| Expected | first `exit: 0`; second, with a renamed tool, `exit: 1` and a score below 1; the workflow job runs on the runner pod `[UNVERIFIED]` |
| Timebox | 7 min |
| Fallback | The `run` output from the agentevals README and the template workflow YAML |

### Demo 2b — the nightly eval (3 min)

| | |
|---|---|
| Command | show the `ScheduledRun` definition for the eval prompt (cron in UTC, local time in a comment), then fire it once with the manual trigger (`TriggerScheduledRun`); open the new Session and its trace in Langfuse. The exact client call (CLI, UI or API) is `[UNVERIFIED]`; do not wait for the cron time |
| Expected | a fresh Session per run; a trace in Langfuse; scores for it appear after the eval step `[UNVERIFIED]` |
| Timebox | 3 min. The schedule is shown, never waited for |
| Fallback | Screenshot of a scheduled run's Session and trace; the schedule definition on a slide |

Write the schedule with the time zone visible. Example of the comment convention (a cron string only, not a command): `0 2 * * *   # 02:00 UTC = 03:00 Prague in winter, 04:00 in summer`.

### Reading, not shown live

Cut from the live minutes (ADR-0020); the facts stay here for self-study.

- **The agentevals attribute rename** (breaking at v0.13.0): OTel attribute `agentevals.eval.set.id`; the old `agentevals.eval_set_id` is not read; the eval-set file field stays `eval_set_id` (`documented`).
- **Paused and resumed turns count as one** if the resumed `invoke_agent` span links to the starting span, has the same `gen_ai.agent.name` and no input messages of its own. Whether kagent's link target is the span agentevals expects is `[UNVERIFIED]`.
- **Pitfalls.** Traces over 10 000 spans lose the agent span (the collector filters TaskStore spans); the golden eval set must come from a checked real trace; tool arguments must be in the trace, which is why content capture matters.
- **The agentevals UI is reached by port-forward only** (ADR-0019): `kubectl port-forward` to the agentevals Service (Service name and port `[UNVERIFIED]`). There is no custom `kagent-ui` image and no ingress for it. Learners open it on localhost, like every other Platform UI (ADR-0003).
- **The online monitor is one slide, not a demo** (ADR-0019). It would score live traffic instead of a recorded trace, but it has no release tags, so we cannot pin it or tell learners it works at the lock-file version. Show it as "where this goes next" and label it `[UNVERIFIED]`.

## 3. Operations of what is already running (15 min)

The old "production path" slide is replaced (ADR-0002). You already have the Production install; Day 4 teaches how to keep it alive.

- **The upgrade demo is a real patch bump through a pull request** (ADR-0019). Edit the Platform repo's lock file: a **patch** release of one component (not a minor or major), with its new checksum or digest; open a pull request, read the diff and the upstream release notes, merge, and **watch ArgoCD sync it**. The CA pool rotation (next bullets) is the second half of the same demo. This is the "change Git, watch the sync" shape from ADR-0002. Which component and which version is deliberately not fixed here, so no version appears on a slide, and the whole drill is `UNTESTED`. ArgoCD enforces image digests through kustomize `images:` because it cannot run a Helm post-renderer (`documented`, ADR-0008). Move pieces together: kagent and the Substrate CRDs, control plane and workers; controller and runtime images together; snapshots of older runtime images are recreated (`documented`, kagent `helm/README.md`).
- **Rollback is Git.** Revert the pull request; ArgoCD syncs back. Whether a database schema change can be reverted that way is `[UNVERIFIED]`: Substrate before release has one baseline migration and no upgrade path (`documented`); back up the CNPG clusters first (ADR-0005).
- **CA pool rotation (ADR-0009).** The Substrate CA pools created by the PreSync hook Job expire after one year. Rotation recreates 6 of the 7 secrets (5 CA pools and 1 JWT pool, `inferred` from ADR-0009's list). Rotate before expiry, not after: after expiry the mTLS and Actor identity paths fail. The rotation procedure, the right moment in the sync waves and the effect on running Actors are `[UNVERIFIED]`; nobody has run the hook-Job version yet (ADR-0009).
- **Restore order, on paper.** Lock file at the old commit → CNPG clusters from backup → Substrate → kagent → secrets → wait for `desiredRevision == latestSuccessfulRevision`.

### Reading, not shown live

Cut from the live minutes (ADR-0020); the facts stay here for self-study.

- **GA release, alpha API.** All kagent CRDs are `api.kagent.dev/v1alpha3` at `v1.0.1`: fields may still change (`observed`). The first upgrade question is "what changed in `go/api/v1alpha3`".
- **Watch defaults.** `kagent install` (the Simple install, only the fallback now) creates `default-model-config` and default Harnesses; the bare Helm chart does not (`observed`).

## 4. Failure injection and debugging (20 min)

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

### Demo 3 — a 503 you can see (7 min)

| | |
|---|---|
| Command | the gateway fault route (`x-chaos`), applied by a change to the Platform repo or a scratch overlay |
| Expected | the invoke fails after a delay; conditions stay Ready; the Langfuse trace shows an error on the `chat` span; retry behaviour `[UNVERIFIED]` |
| Timebox | 7 min including the `missing-key` drill (2 min), which shows a condition instead of a trace |
| Fallback | Screenshots of a failing trace and `kubectl describe agent` output |

### Reading, not shown live

Cut from the live minutes (ADR-0020); the facts stay here for self-study.

- **Actor and session issues.** Suspension happens automatically at turn end, not on an idle timer; `sessions.idleTtl` (7 days) deletes abandoned sessions. A crashed runtime shows `FAILED` / `REVERT` / `RuntimeCrashed`; `RevertSession` restores the last durable snapshot; retry mutations with the **same request ID**; `ABORTED` may last up to 2 minutes (`documented`, `docs/lifecycle-retries.md`).
- **Platform-level drills.** Add a failed ArgoCD sync (a bad lock-file entry), a missing runner token (the gate job stays queued), and, after the CA rotation topic, an expired or missing CA secret `[UNVERIFIED]`.
- **Not implemented in v1.0.1:** dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

## 5. Declarative agents: the workflow as a YAML document with CEL (25 min)

> **Status: UNTESTED, a branch and not a release.** Source of truth: the branch `feat/adk-declarative-workflows` of `dimetron/kagent` at commit `5e0ffea3` (Apache-2.0), read in source on 2026-12-07 (`observed`). The upstream kagent pull request #3673 is stale and #3676 (the library core) was closed on 2026-12-06; nothing of it is in any kagent release, `v1.0.1` included (`documented`: `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md` section 2.2; the pull request states were read on 2026-12-07 and may have moved). **ADK Go itself has no public declarative loader and no evaluation package** (same note, ADR-0020): this block is kagent-side, and block 6 is Langfuse-side. Quoted code below is marked with its source; YAML comes only from the branch.

Points to teach:
- **The document shape.** One YAML file: `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, a list of `agents` whose first entry is the root. Each agent has an `agent_class`: `Workflow` (nodes and edges), `LlmAgent`, `SequentialAgent`, `ParallelAgent` or `LoopAgent`. A `Workflow` lists `nodes`, each with a `type` (`llm`, `cel`, `tool`, `agent`, `function`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl`), and `edges` of the form `{from, to, route?}`, where `START` is the entry and `DEFAULT` the route taken when no other matched. The library compiles the document into native ADK 2.x agents and adds no engine: routing, fan-out and join, retries, pause and resume are the ADK `workflow` package's behaviour (`documented`, branch `docs/architecture/workflow-agents.md`). A document carries no code; names of functions, tools and models are attached by the image that runs it.
- **CEL does the glue between model calls.** A `cel` node computes with Common Expression Language instead of Go code:

| Field | What it does |
|---|---|
| `vars` | named intermediate values, evaluated in order, read as `vars.<name>` |
| `routes` | ordered `{route, when}` rules; the **first** true `when` wins; none matching takes the `DEFAULT` edge |
| `route` | one expression returning a route name or a list (excludes `routes`) |
| `output` | replaces the node output (otherwise the input passes through) |
| `state_delta` | writes each key's value to session state |
| `retry.when` | on a node with `retry`: a predicate over `error` (`message`, `timeout`, `canceled`); an evaluation error means no retry |

  Expressions see `input`, `vars`, `state`, `session`, `user` and `invocation`; they compile when the document is validated and run under a cost limit of 1,000,000. The helpers `json`, `toJson`, `default` and `with` take their names from the agentgateway CEL functions, so one expression reads the same in both (`documented`, same file).
- **The llm-router, Go next to YAML.** The branch's example (`go/adk/examples/workflow/llm-router/`) is a port of the ADK Go sample `examples/workflow/routing/llm`: START, then `classify` (an `llm` node that answers with one word), then `route` (a `cel` node), then one `llm` node per branch. The Go original needs a custom function node to turn the label into `Event.Routes`; the YAML does the same job with a `cel` node. The Go side (read in the module cache, `observed`) is from `google/adk-go` `v2.9.0` `examples/workflow/routing/llm/main.go`, Apache-2.0, Copyright 2026 Google LLC:

```go
func routeByClassification(ctx agent.Context, input any, emit func(*session.Event) error) (any, error) {
	category := strings.TrimRight(strings.ToLower(strings.TrimSpace(fmt.Sprint(input))), ".")
	if category != "question" && category != "exclamation" && category != "statement" {
		category = "statement"
	}
	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Routes = []string{category}
	// ... emit(ev)
```

  The YAML side (from dimetron/kagent@5e0ffea3, Apache-2.0, `agent-system.yaml`; the full file is `course/harness/workflow-agent/examples/llm-router.yaml`):

```yaml
      - id: route
        type: cel
        vars:
          - name: label
            expr: input.trim().lowerAscii()
        routes:
          - route: QUESTION
            when: vars.label.startsWith('question')
          - route: EXCLAMATION
            when: vars.label.startsWith('exclamation')
        output: user.content
        state_delta:
          label: vars.label
    edges:
      - { from: START, to: classify }
      - { from: classify, to: route }
      - { from: route, to: answer_question, route: QUESTION }
      - { from: route, to: react_exclamation, route: EXCLAMATION }
      - { from: route, to: comment_statement, route: DEFAULT }
```

  Read it in three moves: `vars` normalises the label; `routes` is a first-match-wins table, and a reply that matches nothing (the model ignored "one word") takes `DEFAULT`, the same fall-back the Go sample hard-codes; `output: user.content` forwards the user's original message, because a `single_turn` `llm` node sees only its input. The Go handlers only echo the text; in the YAML each branch is its own `llm` node with its own `instruction`.
- **Callbacks are CEL rules.** An `llm` node (or `LlmAgent`) takes `callbacks` at four points: `before_model`, `after_model`, `before_tool`, `after_tool`. Each is an ordered list of rules; a rule applies when its CEL `when` is true and either `action: accept` (run unchanged, stop evaluating) or `action: reject` with a required `message`, or it names a registered Go `Hook` with `function`. A rejected model call is answered with the message; a rejected tool call returns `{"error": message}` to the model. Rules see `request` (before_model), `response` (after_model) or `tool` (`name`, `args`, and after the call `result`, `error`) (`documented`). From dimetron/kagent@5e0ffea3, Apache-2.0, `go/adk/pkg/declarative/mcp_test.go` (a test fixture, not a Platform file):

```yaml
callbacks:
  before_model:
    - when: request.text.matches(r'(?i)password')
      action: reject
      message: I cannot help with credentials.
  before_tool:
    - when: tool.name == 'delete_customer'
      action: reject
      message: deleting customers is not allowed
```

  This is the declarative form of the Day 3 guard callback.
- **What the validator rejects.** `declarative.Validate` is pure and registry-free; it reports every issue with a field path such as `agents[0].nodes[2].function`. Two of its checks (`documented`; message texts read in `validate.go` at `5e0ffea3`, `observed`): a **terminal `tool` node** ("terminal tool node emits structured output that A2A clients do not display; end the branch with a function node": the ADK accepts the graph, but no client would show the result) and **two nodes that run concurrently and write the same `output_key`** ("both write the state key ...; give each its own output_key": branches isolate history, not state). Two further anti-patterns, an unconditional cycle and mutually exclusive routes that converge on a non-`join` node, are refused later, by the ADK engine at `Build`, with the same result in Go and in YAML (`documented`, branch `docs/architecture/workflow-patterns.md`, "Rejected graphs"). Unknown fields anywhere in the document are decode errors.
- **Model names resolve to the template's ModelConfig.** `model: reviewer` is a label, not a provider. The generic workflow-agent runtime maps every model name in the document to the `AgentTemplate`'s `ModelConfig`, created once and shared by all nodes; with no `ModelConfig` the name is used as an OpenAI model name; `stub` is the offline test model (`documented`, branch `go/adk/examples/declarative/main.go`). So the document holds no key and no provider, and on this Platform the `ModelConfig` is the one that reaches agentgateway (`inferred` from Day 3).
- **Where it runs: the course's own generic workflow-agent `byo` image, on stock kagent `v1.0.1`.** The course builds it in `course/harness/workflow-agent/` (README there): it vendors the branch's `declarative` package and a runtime derived from the branch's `go/adk/examples/declarative`, under Apache-2.0, and needs no CRD or controller change. A `byo` Harness runs the image (Day 2 contract); the document is baked in at build time (the default, and the Day 4 path: the image digest identifies the document), or comes from an env value or a ConfigMap through the Agent's instruction. `model: reviewer` resolves to the Agent's `ModelConfig`. Trade-offs against the branch (`documented`, the harness README): an invalid document fails at pod start, not at reconcile; `instruction_from` takes only `env`; no per-node author labels in the chat. Status: its author reports `go build`, `go vet` and `go test` passing offline on a laptop on 2026-12-07 (`observed locally`); the image build, the deploy, a chat and `hitl` are **not run**, and the folder was still being written on 2026-12-07. The controller path, `AgentTemplate.spec.workflowFrom` (a ConfigMap key; validated at reconcile; at most 64 KiB; root template of a `byo` Harness only), does **not exist in the `v1.0.1` CRDs**: it stays a preview, on the branch only (`documented`/`observed`: branch diff). The managed `kagent` harness cannot run a graph.
- **Say the status out loud.** The format is a branch pinned by commit, not a release; its upstream pull requests are stale or closed; the course's harness is `UNTESTED` on the Platform; no image build and no cluster run is recorded. The format may never land upstream. What transfers either way: a graph as data, CEL for the glue, guards as rules.

### Demo 4 — a document, a router and a rejected graph (7 min)

| | |
|---|---|
| Command | open `course/harness/workflow-agent/examples/llm-router.yaml` beside the Go router above; then, in `course/harness/workflow-agent/`, `go test ./...` (offline, scripted stub model; needs a `v1.0.1` kagent checkout as `_kagent`); then show an `examples/anti/` document being refused, or add a terminal `tool` node to a copy and show the validator message with its field path. Whether the message reaches the log as quoted is `[UNVERIFIED]` |
| Expected | the offline tests pass; the refused document or the validation error names the rule (for the terminal `tool` node: end the branch with a function node) |
| Timebox | 7 min. The test needs a kagent `v1.0.1` checkout, not the Platform |
| Fallback | the `go test` result lines in the harness README (a laptop run on 2026-12-07, not a Platform run) and a screenshot of the validation message |

Not run on the Platform: only the harness author's offline laptop run (2026-12-07) is recorded.

## 6. Optimisation loop with Langfuse (20 min)

> **Status: a design. The loop does not exist as code** (ADR-0020). It is built from five real pieces, each labelled below, and nothing in it has run. Langfuse API facts were read on 2026-12-07 from the pages listed under Sources; a fact from the OpenAPI spec is the cloud spec (version "4"), not the `4.88.0` instance in the lock file.

The idea: the declarative agent from block 5 is a text file, so "improve the agent" can mean "propose a better `instruction`, measure it, and open a pull request". Langfuse already holds the parts that measure.

The six steps, from trace to pull request:

1. **Traces land in Langfuse.** The declarative runtime initialises telemetry from the delivered settings like the managed runtime (`documented`, branch `workflow-agents.md`). On this Platform the gateway's span per model call was seen in Langfuse on 2026-12-07 (`observed`, install test `6-trace`); **agent-runtime spans were not seen** (0 spans, cause unknown) and the declarative runtime has never run here: `[UNVERIFIED]`. Without those spans the loop reads failures from the dataset run, not from live traffic.
2. **A dataset and a judge.** `labs/L4.6-langfuse-optimisation-loop/dataset.jsonl` has 10 labelled messages (3 questions, 3 exclamations, 4 statements; `observed`, copied from the branch). Langfuse datasets hold items with an `input` and an `expectedOutput` (`documented`); the file's `expected` key must be mapped to `expectedOutput` (`inferred`). `evaluator.json` is an LLM-as-judge evaluator named `instruction_following`, with a boolean output and one sentence of reasoning (`observed`, from the branch). Its fields (`type: llm_as_judge`, `variableMapping`, `outputDefinition`) match the evaluator schema of `POST /api/public/v2/evaluators` in the Langfuse OpenAPI spec (`documented`); creating it through that call, and its `modelConfig` (`provider: google`, `model: gemini-3.8-flash` is the upstream author's choice, not a course pin), are `[UNVERIFIED]`. A self-hosted judge runs in the Langfuse **worker**, which needs network egress to the model provider or gateway set in the project's LLM connection (`documented`). Whether that connection can point at agentgateway, as the "judge through the gateway" rule of block 2 wants, is `[UNVERIFIED]`.
3. **Prompt variants as Langfuse prompts.** Keep a node's `instruction` as a Langfuse prompt: each save is a new **version**, and **labels** (`production`, `staging`, or your own such as `candidate-a`) point at versions (`documented`). Names: create with `POST /api/public/v2/prompts` (same name adds a version), read with `GET /api/public/v2/prompts/{promptName}?label=...` or `?version=...`, move a label with `PATCH /api/public/v2/prompts/{name}/versions/{version}`; the list endpoint `GET /api/public/v2/prompts` is deprecated in favour of `GET /api/public/v3/prompts` (`documented`). **The agent never reads these prompts.** `instruction_from` takes a ConfigMap, a Secret or an environment variable, not Langfuse (`documented`, branch `spec.go`); the production source stays the document in Git. The Langfuse prompt is the experiment's variable and the audit trail of variants.
4. **The optimiser, itself a small workflow.** It reads the failed dataset items with the judge's one-sentence reasoning, proposes a revised `instruction` (an `llm` node with a JSON schema for its reply), runs the experiment, and decides. The experiment runner is the Python or JS/TS SDK, `dataset.run_experiment(...)` with a task function and evaluators; **there is no public REST endpoint that creates an experiment run**, and the old `POST /api/public/dataset-run-items` is deprecated; results are read back with `GET /api/public/experiments` (`documented`). The task function must run the agent with the candidate instruction (a scratch copy of the Agent built from a candidate document, called over A2A: `inferred`, never built). For the `classify` node alone, a prompt experiment in the Langfuse UI (a prompt version against the dataset) is enough (`documented` feature; fit to this agent `inferred`). Shape of the graph (a design, not a branch file): `collect` (tool) → `propose` (llm) → `evaluate` (tool) → `decide` (cel, routes `ACCEPT` or `REJECT`) → `open_pr` (tool) → `approve` (hitl). Note the validator rule from block 5: a branch may not end on a bare `tool` node.
5. **The acceptance rule, in one line.** Keep a variant **only if the score rises and no item that passed before now fails.** Langfuse's own CI guide names the second half as a release policy: "No approved passing case may regress" (`documented`). As a `decide` condition it would read like `vars.after.pass_rate > vars.before.pass_rate && size(vars.regressed) == 0` (a design sketch in the style of block 5, not a file from the branch). A tie is a reject.
6. **The change lands as a pull request.** The loop edits the `instruction:` text in the YAML document in the Platform repo and opens a pull request. ArgoCD syncs it after merge, and the eval gate from block 2 runs on the pull request (it does not exist yet: agentevals and the CI runner are not built). **On kagent `v1.0.1` the document is baked into a `byo` image**, so a merged prompt change also means a new image and a new digest in the lock file or manifest; with `workflowFrom` (preview) it would be a ConfigMap edit that prepares a new revision (`documented`, branch). Either way, the change is a Git diff a human reads.

Guard rails, all three required:
- **A held-out part of the dataset.** Optimise on some items, accept on items the optimiser never saw. The 10 items of the example are a demonstration size: 7 and 3 prove nothing statistically. A real loop needs more labelled items (`inferred`).
- **A budget cap in model calls.** Each candidate costs one agent call per item plus one judge call per item. Cap candidates per run and items per candidate in the optimiser's own document (a `LoopAgent` has `max_iterations`; a `dynamic` node has `max_iters`: `documented`), and rate-limit the optimiser's route at the gateway (`localRateLimit`, `observed`, agentgateway `examples`). The judge is a model too: score drift and judge bias are real, so the judge's output is a signal, not the truth (`inferred`).
- **A human approves the pull request.** The loop opens it and never merges it.

**What "auto" means here.** Automatic: reading failures, proposing variants, running experiments up to the budget, comparing scores, writing the diff, opening the pull request. Manual, always: curating the dataset and its expected values, writing and calibrating the judge, setting the budget and the acceptance rule, reviewing and merging the pull request, and any change to the eval gate. The loop never edits the cluster, the dataset, the evaluator or the gate.

### Demo 5 — walk the pieces, not a run (6 min)

| | |
|---|---|
| Command | none run. Open the Langfuse UI at `http://langfuse.localhost:8080` (user `learner@platform.localhost`) and walk: Prompts (versions and labels), Datasets (the 10 items), Evaluators (`instruction_following`), an experiment comparison view; then the illustrative pull request diff in `labs/L4.6-langfuse-optimisation-loop/README.md` |
| Expected | nothing is expected to exist yet: the prompt, dataset and evaluator are created by hand for the walk-through (`[UNVERIFIED]` steps) or shown from screenshots of Langfuse's own docs |
| Timebox | 6 min |
| Fallback | slides only; the lab README table of evidence rows, all "not run" |

Marked **not run**: Demo 5 shows where each piece lives, not a working loop.

## 7. Capstone and wrap

Brief and rubric: `labs/CAPSTONE.md` (100 points, pass 70, about 8 h, self-paced after Day 4, optional). It is the learner's own always-on agent team on their own Platform (ADR-0018): agents with routines (`ScheduledRun`), connectors as `RemoteMCPServer` behind `EgressPolicy`, the Client apps over the Tailscale Add-on, and an eval gate. **Always-on defaults** (ADR-0019), and the "bots" explanation (ADR-0018) that this block owes the learner: sleep is automatic (a turn boundary triggers a `VOLUMES` snapshot), wake is external (an A2A message, a push, or a `ScheduledRun`), and memory lives outside the process (`observed`, `PROPOSAL-2026-11-22-crosscutting.md` section 3). Two defaults stay as they are: kagent's **7-day idle-session cleanup** stays on (it deletes idle Sessions after `idle_ttl`, default 7 days, sweep every minute; a bot that keeps one long chat Session loses its runtime state after a week of silence, so keep state in durable volumes or an external store), and `ScheduledRun` schedules are written in **UTC with the local time in a comment**. See `labs/CAPSTONE.md`. Alternative theme for SREs: Levan's self-healing "Autonomous k8s engineer", cited only (no licence, nothing copied: ADR-0017). Deadline: 25 December 2026, the same as the homework; homework is checked by the mentor; the certificate needs homework 1 only, and the capstone is optional. **The always-on agent may be a `byo` ADK workflow** (ADR-0020), written in Go (Day 2, Day 3) or as a declarative document (block 5, L4.5). The rubric does not change: the agent counts under "Agents with routines", and a workflow that does is expected to show its graph in Git, a run, and its trace in Langfuse. A declarative document on kagent `v1.0.1` means a `byo` image with the document baked in; `workflowFrom` is a preview on a branch, so a capstone must not depend on it (`documented`, ADR-0020). All of it is `UNTESTED`.

## Recorded, not shown live

ADR-0020 takes two demos off the live Day: the Kagent Admin Agent (was 10 min) and the hosted platform with the Client apps (was 5 min). It supersedes that line of ADR-0019 ("The Kagent Admin Agent is an Add-on with a Day 4 demo"); the rest of ADR-0019 stands. Both are recordings the instructor publishes, and one slide in the deck says so. Their text is unchanged below, except the headings.

### The Kagent Admin Agent (was a 10 min Add-on demo)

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

### The hosted platform with the Client apps (was a 5 min demo)

The instructor shows a hosted Platform and the Client apps against it, short (5 min): pi-bot on the desktop and kagent-mobile on the phone (ADR-0007). They are the same agents, traces and scores you built, reached from outside the cluster; in the capstone that path is the Tailscale Add-on (ADR-0003), which no Day depends on. Both apps are private today and will be open-sourced and re-pinned to the course GA stack; until then the repo holds placeholder folders `apps/pi-bot/` and `apps/kagent-mobile/` and the demo is `UNTESTED` on the course pin. Both apps are to move from `KAGENT_TOKEN` to Keycloak OIDC (ADR-0004). Show: a chat in an app, the resulting trace in Langfuse, a chat feedback score on that trace. Fallback: recorded screen capture. The older two-provider A2A relay is kept as an optional extension (`labs/demo-a2a-providers`).

## Checkpoint (end of Day 4)

- [ ] One Langfuse trace with spans from at least two services, and a note on the unlinked hop.
- [ ] An eval gate that fails the workflow on the in-cluster runner after a regression and passes on the golden trace; a score visible in Langfuse.
- [ ] A runbook with six drills, each symptom → signal → command → fix.
- [ ] A lock-file patch-bump pull request with its ArgoCD sync result, and a written CA rotation plan.
- [ ] Optional, L4.5 and L4.6 (homework, `UNTESTED`): a declarative document validated or baked into a `byo` image with its status line written down (branch, not release), and an optimisation-loop design with the acceptance rule and the three guard rails.

## Caveats

- Every lab is **UNTESTED**. The Production install, the template repository, the in-cluster runner and the lock file have not been run (ADR-0009, ADR-0015).
- `[UNVERIFIED]`: Helm key name for the idle TTL (the source field is `idle_ttl`; this file says `sessions.idleTtl`, check it); the agentevals Service name and port for the port-forward; how a `ScheduledRun` trace is scored by agentevals; `admin-mcp` and `requireApproval` at `v1.0.1`; the online monitor (no release tags); component versions in the lock file; kind node 1.37 with kagent `v1.0.1` and fork `v1.0.1`; runner footprint in a Codespace; the GitHub token type; trace linkage across each hop; token usage reporting; how agentevals writes scores; judge through the gateway; CA rotation procedure; kagent's resume link vs agentevals' expected span; exact FWDays certificate terms.
- `[UNVERIFIED]`, blocks 5 and 6: the course harness (`course/harness/workflow-agent/`) as a built image, a deployed Agent, a chat and `hitl` through the kagent UI; a registry on `localhost:5001` on the Platform; `workflowFrom` on any cluster; agent-runtime spans in Langfuse (0 seen on 2026-12-07); whether a Langfuse LLM connection can point at agentgateway; the judge `modelConfig` of `evaluator.json`; creating the evaluator through `POST /api/public/v2/evaluators`; mapping `expected` to `expectedOutput`; an experiment run against a scratch candidate Agent over A2A; the whole optimisation loop (a design); that the upstream branch lands upstream at all (PR #3673 stale, #3676 closed).
- The upstream agentevals Kubernetes example was written for kagent `v1.0.0-alpha12`; fit with `v1.0.1` is unverified.

## Sources

- ADRs 0001, 0002, 0003, 0006, 0007, 0008, 0009, 0011, 0013, 0015, 0016, 0017, 0018, 0019 (`docs/adr/`).
- `research/proposals/PROPOSAL-2026-11-22-crosscutting.md` section 3 (ScheduledRun, idle TTL); `research/proposals/PROPOSAL-kagent-admin-agent.md`; `modules/evals-module/PROPOSAL-2026-10-29.md`.
- kagent `v1.0.1`: `docs/architecture/telemetry.md`, `configuration-and-compilation.md`, `egress-policies.md`, `docs/lifecycle-retries.md`, `helm/README.md`.
- agentgateway `v1.7.0`: `schema/config.md`, `examples/fault-injection`.
- agentevals: `README.md`, `docs/eval-set-format.md`, `src/agentevals/cli.py` (the 2026-11-15 reading was at `v0.13.0`).
- Course: `review/ADR-PROPOSAL-RECONCILIATION-2026-11-27.md`, `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`, `research/notes/LEVAN-DEMO-REPO-DEEP-DIVE-2026-11-27.md`.
- ADR-0020 (`docs/adr/`); `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md` (sections 2.2, 3.3).
- Block 5, `dimetron/kagent` branch `feat/adk-declarative-workflows` at `5e0ffea3` (Apache-2.0), read 2026-12-07: `docs/architecture/workflow-agents.md`, `workflow-patterns.md`, `go/adk/pkg/declarative/` (`spec.go`, `validate.go`, `cel_node.go`, `hooks.go`, `prompts.go`, `mcp.go`, `mcp_test.go`), `go/adk/examples/declarative/main.go`, `go/adk/examples/workflow/llm-router/`. Go side of the router: `google/adk-go` `v2.9.0`, `examples/workflow/routing/llm/main.go` (Apache-2.0, Copyright 2026 Google LLC), read in the local Go module cache.
- Block 6, Langfuse docs, all read 2026-12-07: https://langfuse.com/docs/prompt-management/get-started.md, https://langfuse.com/docs/prompt-management/features/prompt-version-control.md, https://langfuse.com/docs/evaluation/experiments/datasets.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-ui.md, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, https://langfuse.com/docs/evaluation/experiments/data-model.md, https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge.md, and the OpenAPI spec https://cloud.langfuse.com/generated/api/openapi.yml. The page `https://langfuse.com/docs/evaluation/experiments/overview.md` answered 404, so the experiments facts come from the pages above.
