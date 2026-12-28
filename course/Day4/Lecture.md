# Day 4 — Observability, evals, operations, capstone

> Українською: [Lecture.uk.md](Lecture.uk.md). The other recorded runs that touch Day 4 are Day 1's (2026-12-04, 2026-12-06) and the install-test checkpoint described below (2026-12-07). Evidence labels: `documented`, `observed` (read in source, or seen in a run where stated), `inferred`.

## Update 2026-12-18 — the Platform's trace store is Phoenix; the deck and the demos follow it

**Versions, the night of 2026-12-18.** Nine patch bumps went into the lock file and ran on the cluster the webinar is presented from: kagent `v1.0.2`, ArgoCD `v3.6.7`, Gateway API `v1.7.1`, cert-manager `v1.21.4`, Keycloak `26.8.3`, Istio `1.32.2`, Kiali `2.36.1`, the Phoenix chart `15.0.1` (Phoenix `23.1.0`) and the tools image `1.37.4`; five pushes of 53 to 104 s each, then `task health` OK and the install test at PASS 82, FAIL 0, **on an existing cluster, not from scratch**. The deck names these versions. Where the rest of this file says kagent `v1.0.1`, chart `15.0.0` or Phoenix `23.0.0`, it is the version the statement was read or run on.

Since 2026-12-12 the Platform has one trace store, chosen by `OBSERVABILITY_PROVIDER`: `phoenix` (the default), `langfuse` or `tempo`. With `phoenix` it also installs seven evaluators and the Agent `evals-agent`. The deck (`slides.html`, 80 slides, seven recorded demos) and the presenter companion (`lecture.html` in English, `lecture-ua.html` in Ukrainian) were rewritten on 2026-12-18 to what is installed. **Where they differ from this section, this section wins.** The sections below keep their own status lines. On 2026-12-28 ADR-0022 made Phoenix the default trace store and the sections below were edited to say "the trace store" (Phoenix by default). Langfuse is named where the text is about the `langfuse` choice or is a dated record (the update of 2026-12-07).

**The session is 150 minutes** (11:00 to 13:30 Kyiv on 19 December): recap 5, telemetry 25, evals 30, operations 10, failures and the runbook 10, break 10 (12:20, the only one), declarative agents 20, optimisation loop 20, capstone and certificate 10, Q&A 10. The ten minutes of the removed break carry five concept slides taken from `ideas/day4-eval-loop-plan.md`: the span tree as the trajectory (the spans of one real turn of `llm-router`), three layers of checks, evals against guardrails, where an eval set comes from, and hill climbing with its one rule. They describe a practice. One hour of that climb did run, in the night before the webinar, on the workflow Agent `writer-critics`: 20 synthetic cases, deterministic graders with the trajectory read from Phoenix spans, eight candidates, one accepted, one correction of the eval set; on 78 tuning runs before and after, the gate went from 71 to 78 passes, the first-pass rate from 0.47 to 0.72 and the tokens per run from 6,150 to 3,221. The hill-climbing slide draws that run as minutes against the first-pass rate, the slide after it is the report, and demo 7 (`demos/D7-eval-loop/`) is its recording. Demos 1, 2 and 6 were recorded again that night on the upgraded cluster (kagent `1.0.2`, Phoenix `23.1.0`); demos 3, 4 and 5 run offline and were not affected by the version change. The program, every result and what the run does not show: `course/harness/workflow-agent/evals/RESULTS.md`. The Agent on the cluster was not changed.

**Added on 2026-12-20, after the session** (not presented on 19 December). Two things, each with one slide; the deck now has 82 slides. **Rubrics:** an eval should let you write the expectation in plain English. On the Platform a rubric is one sentence, for example "The response bases the diagnosis on the pod's logs or startup command, not only on the CrashLoopBackOff status." One more LLM judge, `rubric`, scores every such sentence with the agent's system prompt, the conversation with its tool results and the reply, and answers `yes`, `no` or `not_applicable`. A rubric is added as an entry under `phoenixEvaluators.rubrics` in Git, or by telling `evals-agent` the sentence. `observed` on 2026-12-20 on an existing cluster, not through ArgoCD and not from scratch: three turns of `k8s-agent` got `yes`, `not_applicable` and `no`, and a test set of ten cases agreed 10 of 10. This is the online side: a rubric reports and blocks nothing; the rule "gate on deterministic scores, report judge scores" stands. **ATIF:** "the span tree is the trajectory" holds for what the course runs. A trace is live telemetry; the Agent Trajectory Interchange Format (ATIF v2.0, Harbor project with Google, Apache-2.0, announced 2026-12-18) is a durable record of a whole run for evaluation, replay and training, beside OpenTelemetry and not in place of it. The Platform does not install or write ATIF, and a conversion of its spans to ATIF v2 does not exist. The presenter companion (`lecture.html`, `lecture-ua.html`) was not changed.

What changed, block by block:

| Block | Now | Evidence |
|---|---|---|
| 1. Telemetry | **How Phoenix is installed:** the switch, then three ArgoCD Applications (`phoenix` in wave 2: chart `15.0.0`, one pod, SQLite on a 5 Gi volume, no sign-in; `otel-collector` in wave 7; `agents` in wave 8 with the PostSync Jobs `phoenix-llm-provider` and `phoenix-evaluators`), and two commands that check it. One OTel Collector (`0.166.0`) sends to Phoenix (`23.0.0`), project `kagent`. kagent's two Helm keys and the gateway's `AgentgatewayPolicy` `tracing` are read from the Platform's files. Two Harnesses (`claude`, `pi-go`) send no spans of their own; the gateway's span is the only record of their model calls, and the policy puts the prompt and the completion on it. | Demo 1, recorded 2026-12-14 ([demos/D1-linked-trace](demos/D1-linked-trace/README.md)): one trace holds the agent's spans and the gateway's spans. |
| 2. Evals | Two kinds. **Online:** Phoenix runs four code evaluators and three LLM judges on new spans and writes a label on each; the judges call their model through agentgateway with the virtual key `phoenix`, at sampling 0.1. Git owns code, prompts, filters and mappings; Phoenix owns enabled and the sampling rate. **Offline:** agentevals scores a recorded trace against a golden set and returns an exit code. | Demo 2, recorded 2026-12-18 ([demos/D2-phoenix-evaluators](demos/D2-phoenix-evaluators/README.md)): five code scores and two judge verdicts with explanations on one turn of `k8s-agent`. Demo 3 is the offline gate of L4.2, recorded 2026-12-13. The gate in CI, the in-cluster runner and the nightly `ScheduledRun` are a plan: not built, not run. |
| 3. Operations | A version change is a change of `platform-lock.json` that ArgoCD syncs; rollback is Git. | On a running cluster: the Istio Add-on `1.30.9` to `1.32.1`, back and up again, about a minute each (2026-12-14); kagent `1.0.1` to `1.0.2` Healthy after 131 s and back in 221 s (2026-12-13); the trace store Phoenix to Langfuse to Phoenix with no manual step (2026-12-12). CA pool rotation is a plan inferred from the bootstrap Job; it was never run. |
| 4. Failures | Read the signal first. The first False condition of an Agent names the cause; some causes are elsewhere (a worker pod's log, the gateway's span, ArgoCD). | Three drills on 2026-12-18 on the Platform: an Agent with a missing ModelConfig and one with a missing Harness gave `ResolvedRefs=False`, `ReferenceResolutionFailed`, with the object named; an Agent on the Harness `workflow` with an edge to a missing node stayed `Ready=False`, `ActorTemplatePending`, and the validator's message (`agents[0].edges[0].to: unknown node "nowhere"`) was in a worker pod's log. The drills of L4.3 as written were not run; its fault route is for a standalone gateway config. |
| 5. Declarative agents | The Platform runs two Agents from a YAML document, `llm-router` and `writer-critics`: the Harness `workflow` is the course's `byo` image by digest, and the document travels as the Agent's system prompt. | Both answer on every `task health`. The image is built with ADK Go `v2.9.1`. `workflowFrom` stays a preview on the branch. |
| 6. Optimisation loop | One loop, two things to tune: a judge's prompt (with `evals-agent` on Phoenix) and an agent's instruction (the Go program of L4.6). | The judge `answers_question` went from 71 "no" of 119 labels to 7 of 48 to 0 of 45 in three rounds on 2026-12-13, against a reviewer's labels, not human ones. The L4.6 run is the one of 2026-12-07 with the `langfuse` trace store. |

Homework 4 is two fault drills on the learner's own Platform and a runbook table in `homework/hw4/` (the full text: [HOMEWORK.md](../HOMEWORK.md)). Lab L4.3 now has eight drills, seven with a file in `labs/L4.3-fault-injection/drills/`; all eight ran on the Platform on 2026-12-18 (a missing ModelConfig, a missing Harness, a missing key Secret, a wrong key that gives 401 on the gateway span, a broken workflow document, an image digest that does not exist, an ArgoCD Application with a revision that does not exist, and a worker pod killed during a turn: the Actor went to `ACTOR_STATE_CRASHED`, a new worker was Running 25 s later, and the Session had to be deleted with `--force`). Demo 6, recorded the same day ([demos/D6-ask-what-is-broken](demos/D6-ask-what-is-broken/README.md)), asks `k8s-agent` why the first of them is not Ready. It stands in for the Kagent Admin Agent recording that the programme names: `admin-mcp` does not exist, and no recording of the Client apps is in this repository.

Lab L4.1 was rewritten for Phoenix on 2026-12-18 (its steps 1 and 3 to 7 ran as demos D1 and D2; step 8 did not); L4.2 to L4.4 and the capstone brief now say "your trace store" and mark the in-cluster runner as a plan.

Also run on 2026-12-18: L4.2 Part A (the offline gate, `exit: 0` then `exit: 1`) and the read-only steps 1, 4 and 5 of L4.4 (seven pool Secrets, the five CA pools end on 2027-12-15 on the course cluster; four CNPG Clusters and no backup configured). The upstream files that L4.3 cites were read again at the pins.

Not run: Parts B and C of L4.2 (the runner), the version bump and the rollback of L4.4 as written, the remaining older drills of L4.3 (gateway fault route, egress denied, wildcard egress, a queued gate job); a from-scratch install for the demos (all ran on an existing cluster); the Day on `langfuse` or `tempo`.

## Update 2026-12-07 — Langfuse is installed, and the Day gains two blocks

**What the Platform now does** (`course/platform/` and the Day 1 install test, `course/Day1/labs/e2e/test-day1-install.sh`):

- ArgoCD installs **Langfuse** (chart `2.3.2`, app `4.88.0`, so Langfuse v4) and **one OTel Collector** (chart `0.184.3`) on Day 1. Langfuse answers at `http://langfuse.localhost:8080`; the learner signs in as `learner@platform.localhost`. The collector has one trace exporter, to Langfuse, plus `debug`: **no agentevals exporter**.
- `observed` 2026-12-07 (install-test checkpoint `6-trace`, reported by the course owner; there is no dated dry-run file for it yet): after one chat through agentgateway, Langfuse held the **gateway's span** for the model call. **Agent-runtime spans were not seen in that first run** (0 spans named `invoke_agent`, checkpoint `6-trace-agent`, which is not asserted); a later install test saw 2, and the workflow-harness run of 2026-12-07 produced agent-runtime spans (`invoke_agent`, `invoke_workflow`, `invoke_node`, `generate_content`) in Langfuse for its three chat turns; the cause of the first gap is unknown.
- **agentevals and the CI runner are still not built.** The gate and the nightly eval of block 2 stay a design, and L4.2 still has nothing to run on.
- `observed` 2026-12-07: Langfuse v4 no longer serves the old `GET /api/public/traces` read API; the instance answered "events_only mode". The v4 OpenAPI spec lists only DELETE on `/api/public/traces` and names `GET /api/public/v2/observations` as the real-time read path (this is the cloud spec, not the `4.88.0` instance's). A lab step that reads traces back over REST must use observations v2 or the UI.

**What ADR-0020 changes in the Day:** two new blocks at the end (5, declarative agents with CEL; 6, an optimisation loop with Langfuse); their minutes come from blocks 1 to 4 (35 to 25, 35 to 25, 20 to 15, 30 to 20); the Kagent Admin Agent demo and the Client apps demo leave the live Day and stay as recordings, which supersedes that line of ADR-0019. Where a block shrank, the cut material moved to a "Reading, not shown live" list in the same section: no fact was deleted.

## Update 2026-12-04 — what the first recorded run changes for Day 4

> Superseded in part on 2026-12-07 (see above): the OTel Collector and Langfuse are installed now; agentevals and the CI runner are not. The bullets below are kept as written.

- **"Nothing is installed on Day 4" is not true yet.** The Platform repo ([`course/platform/`](../platform/README.md)) has **no OTel Collector, Langfuse, agentevals or CI runner**. L4.1 and L4.2 have nothing to read or gate on until those are added to the Platform repo.
- **The lock file exists:** `course/platform/platform-lock.json` holds the chart versions and chart digests that ArgoCD installs. The upgrade drill (L4.4) is a change to that file and a sync. No bump was run. Image digests are not in it yet.
- **CA rotation has a concrete shape.** The run created the seven Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` in `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` in `ate-system`. The Job in the `substrate-bootstrap` Application creates only what is missing, so rotation would be: delete the six CA Secrets, sync that Application, restart the Substrate and kagent workloads (not run).
- **Substrate already tries to export telemetry.** With no Collector, `ate-api-server` logs "failed to upload metrics … 127.0.0.1:4317: connection refused". The `substrate` and `substrate-atelet` charts have an `otel.endpoint` value for the Collector; setting it was not run.
- **A pattern for checks:** `course/Day1/labs/e2e/test-day1-install.sh` writes one ledger line per checkpoint and exits non-zero on a failure. The fault-injection lab (L4.3) and the eval gate can reuse that shape.

## What changed on 2026-11-27

Day 4 **installs nothing**. The trace store (Phoenix by default), agentevals and the shared OTel Collector are Platform components that Day 1 already installed through ArgoCD from your Platform repo. Day 4 goes deeper into that Layer: you read it, configure it by changing Git, gate on it and operate it. The older "plain Helm is the production path" framing is gone: the Production install is the one you already run. Where a lab below says "change the Platform repo", the change is a pull request that ArgoCD syncs.

## Stack

| Component | Pin | Evidence |
|---|---|---|
| kagent | `v1.0.1` | `documented` |
| Substrate fork `kagent-dev/substrate` | `v1.0.1` | `documented` |
| agentgateway | `v1.8.1` | `documented` |
| kind / node image | `v0.33.0` / `kindest/node:v1.37.0` | — |
| Phoenix (or Langfuse), agentevals, OTel Collector, CI runner, CNPG, S3 store | the version in your Platform repo's **lock file** | `documented` |

The concrete lock-file versions go into `PROPOSAL-2026-11-27-ga-pin.md`, which does not exist yet. `AGENTS.md` still shows the alpha14 pin until that proposal fixes it (conflict, see the report). `platform.sh`, `versions.env`, the template repository, checker scripts and CI do not exist yet; the labs name them only as planned.

## Outcomes

After Day 4 you can:
1. Read one trace from the already-running collector in the already-running trace store (Phoenix), knowing which hop linked and which did not (on 2026-12-07 the gateway's span was seen and the agent runtime's were not), and say where message content capture is on and how to switch it off.
2. Write an eval set and run agentevals as a regression gate in a GitHub Actions workflow on the self-hosted runner in your cluster, and as a nightly `ScheduledRun` eval; explain how scores reach the trace store and why the judge goes through agentgateway.
3. Operate the Platform: a patch bump in the lock file as a pull request synced by ArgoCD, CA pool rotation before the one-year expiry, a restore order.
4. Inject a fault, find it in a documented signal, and fill a runbook row: symptom, signal, command, fix.
5. Read a declarative agent: an `adk.declarative/v0.2` YAML document with CEL for routing and guards; say what the validator rejects and where it runs on kagent `v1.0.1`.
6. Sketch an optimisation loop (on Langfuse in L4.6: dataset, judge, prompt versions, acceptance rule, pull request) and name what stays manual.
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
| 20 | **6. Optimisation loop (L4.6 runs on Langfuse): dataset, scorer, prompt versions, accept rule, patch; demo 5: replay the recorded run** (new) | 49–55 | L4.6 |
| 15 | Recordings note, lab list, caveats; capstone brief, always-on defaults, wrap (was 20) | 56–65 | CAPSTONE |
| 10 | Q&A | 65 | — |

Total 180 min. ADR-0020 adds blocks 5 and 6 inside the same three hours. The Kagent Admin Agent demo (10 min) and the Client apps demo (5 min) **leave the live Day**: their text is kept under "Recorded, not shown live" at the end of this file, and one slide says so. Inside the shrunk blocks the demos got shorter (demo 1: 8 min, demo 2: 7, demo 2b: 3, demo 3: 7); the material cut from the live minutes sits under "Reading, not shown live" in each section. The Admin Agent *build* lab (writing `admin-mcp`) is an Add-on, not a Day 4 lab. Slide numbers are from the deck as of 2026-12-07.

Cut list if late: the online-monitor slide, the content-capture detail, demo 5 (slides only), demo 4's offline test (show the document only), the optional two-provider relay, then the A2A paragraph. Day 4 is the first candidate to shorten (`COURSE_INFO_V2.md`): the capstone briefing can become a document.

## 1. Observability: one signal path, already running (25 min)

kagent exports traces from the controller and from every agent runtime when telemetry is on. Two Helm keys: `config.telemetry` (controller) and `config.runtimeDefaults.telemetry` (managed runtimes), each with `traces`, `metrics`, `logs`, `endpoint`, `protocol` and `timeout`; an absent signal is off.

```mermaid
flowchart LR
    CL[client or Client app] -->|A2A over HTTP, traceparent| GW[agentgateway]
    GW -->|A2A over HTTP| CTRL[kagent controller]
    CTRL -->|dispatch| RT[agent runtime in an Actor]
    RT -->|MCP over HTTP| MCP[MCP server]
    GW -. OTLP .-> COL[one shared OTel Collector]
    CTRL -. OTLP .-> COL
    RT -. OTLP .-> COL
    COL -->|OTLP HTTP| TS[Phoenix, the default trace store]
    COL -->|same spans, TaskStore spans filtered| EV[agentevals]
```

Points to teach:
- **One collector, two destinations.** One shared collector sends every trace to both the trace store and agentevals and filters out TaskStore spans. The default store is Phoenix, in the project `kagent`; with `OBSERVABILITY_PROVIDER=langfuse` the same collector sends to Langfuse, which accepts OTLP over HTTP only, with Basic auth and the header `x-langfuse-ingestion-version: 4`. All traces go to the store inside your environment; no cloud trace service is used, so gateway, A2A, Substrate Actor, MCP and Client app traces share one instance.
- **Propagation.** Runtime defaults include `OTEL_PROPAGATORS=tracecontext`; the gateway's `clientSampling` defaults to true.
- **GenAI semantic conventions.** Spans `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` with `gen_ai.*`, plus `kagent.*` and `a2a.*`; `kagent.runtime` is `adk-go` or `byo`. Find a session by `gen_ai.conversation.id`; Substrate runtimes set no `service.session.id`.
- **Message content capture is on by default in Learner environments**: prompts, responses and tool arguments appear on spans, bounded by `maxCaptureBytes` (16 KiB default, 64 KiB max). The reason: the data is yours, it stays on localhost, and agentevals and the trace store are of little use without it. The Go ADK still writes `gcp.vertex.agent.tool_call_args` whatever the setting (google/adk-go#1634); kagent's reference collector drops it as a backstop. Capture stays a data-protection decision.

### Demo 1 — one linked trace (8 min)

| | |
|---|---|
| Command | `kagent agent invoke --session "$SID" --task "What is 17 plus 25?"` then open the trace of your Session in Phoenix (project `kagent`) and find it by `gen_ai.conversation.id` |
| Expected | — |
| Timebox | 8 min including the first-trace delay (~10 s) |
| Fallback | A saved screenshot of a trace; or the collector `debug` exporter log |

### Reading, not shown live

Cut from the live minutes; the facts stay here for self-study.

- **Sampling.** Keep SDK sampling parent-based AlwaysOn and sample in the collector.
- **Revisions.** Telemetry settings are compiled into the agent revision: wait for `desiredRevision == latestSuccessfulRevision` before testing.
- **Resumed turns.** A turn paused for approval resumes as a new segment with an OTel link `kagent.invocation.relationship=resume_origin`; consumers must expect several segments per task.

## 2. Evals as a regression gate on an in-cluster runner (25 min)

agentevals scores **recorded telemetry**, so a check costs no agent tokens and is repeatable. Inputs: a trace and an ADK-format eval set. Output: scores per metric and an exit code (`1` if any metric fails or errors). That exit code is the gate.

```mermaid
flowchart LR
    PUSH[push or pull request to the Platform repo] --> GH[GitHub Actions workflow]
    GH -->|job picked up by| RUN[self-hosted runner pod in your cluster]
    RUN -->|agentevals run| AE[agentevals]
    GS[(golden eval set, in Git)] --> RUN
    AE -->|reads traces| COL[(shared collector data)]
    AE -->|score over REST| TS[trace store]
    AE -->|judge calls| GW[agentgateway] --> M[model provider]
    AE -->|exit 0 or 1| GH
```

Points to teach:
- **Where the gate runs.** A GitHub Actions workflow in your Platform repo, on a **self-hosted runner inside your own cluster**. GitHub-hosted runners cannot reach a Platform that is only on localhost, exposing the trace store to the internet was rejected, and a local `make eval` would not be the CI gate the listing promises.
- **Registration needs a GitHub token you make by hand**. It is a secret: it goes into a Kubernetes Secret, never into Git.
- **Scores go to the trace store over REST.** With Langfuse: `POST /api/public/scores`, with one service-account key held in the Platform: the same call pi-bot already makes for chat feedback. With Phoenix a score is a span annotation, `POST /v1/span_annotations`, with no key while sign-in is off. An MCP `batchCreateScores` tool was rejected because a plain HTTP call does the job. Whether a new Langfuse organisation accepts scores only through legacy ingestion must be checked at the Langfuse version in the lock file.
- **The judge goes through agentgateway.** An LLM judge calls models like any other agent: cost, keys, routing and traces stay governed. A judge that skipped the gateway would break the "all model traffic is governed" rule from Day 3.
- **Deterministic vs judge.** `tool_trajectory_avg_score` and `response_match_score` need no model; judge metrics do and are noisy. Gate on deterministic ones; report judge scores.
- ADK Go has no evaluation package in the version kagent links; the course gate is agentevals on OTel traces.
- **Two triggers, one eval set.** The push-triggered gate answers "did this change break the agent?". The nightly eval answers "did anything drift while nobody pushed?" (model behaviour, a tool backend, a quota). The gate blocks a pull request; the nightly eval only reports scores.
- **The nightly eval is a `ScheduledRun`**. `ScheduledRunService` is a kagent **API, not a CRD**: 5-field cron, `CRON_TZ` allowed, time zone defaults to **UTC** (`Local` is rejected), `execution_timeout` default 15 min including queueing, a manual `TriggerScheduledRun`, and **every occurrence creates a fresh Session** (see `research/proposals/PROPOSAL-2026-11-22-crosscutting.md` section 3). The run sends the eval prompt to an Agent; the spans flow through the shared collector to the trace store and agentevals like any other turn. The 2026-10-29 evals proposal called ScheduledRun "open, once it ships"; the 2026-11-22 source read shows it in `v1.0.1`.

### Demo 2 — the gate flips (7 min)

| | |
|---|---|
| Command | the offline demo (agentevals `samples/`), pass then fail; then the workflow run on the in-cluster runner for the instructor's repo |
| Expected | — |
| Timebox | 7 min |
| Fallback | The `run` output from the agentevals README and the template workflow YAML |

### Demo 2b — the nightly eval (3 min)

| | |
|---|---|
| Command | show the `ScheduledRun` definition for the eval prompt (cron in UTC, local time in a comment), then fire it once with the manual trigger (`TriggerScheduledRun`); open the new Session and its trace in the trace store. |
| Expected | — |
| Timebox | 3 min. The schedule is shown, never waited for |
| Fallback | Screenshot of a scheduled run's Session and trace; the schedule definition on a slide |

Write the schedule with the time zone visible. Example of the comment convention (a cron string only, not a command): `0 2 * * *   # 02:00 UTC = 03:00 Prague in winter, 04:00 in summer`.

### Reading, not shown live

Cut from the live minutes; the facts stay here for self-study.

- **The agentevals attribute rename** (breaking at v0.13.0): OTel attribute `agentevals.eval.set.id`; the old `agentevals.eval_set_id` is not read; the eval-set file field stays `eval_set_id`.
- **Paused and resumed turns count as one** if the resumed `invoke_agent` span links to the starting span, has the same `gen_ai.agent.name` and no input messages of its own.
- **Pitfalls.** Traces over 10 000 spans lose the agent span (the collector filters TaskStore spans); the golden eval set must come from a checked real trace; tool arguments must be in the trace, which is why content capture matters.
- **The agentevals UI is reached by port-forward only**: `kubectl port-forward` to the agentevals Service. There is no custom `kagent-ui` image and no ingress for it. Learners open it on localhost, like every other Platform UI.
- **The online monitor is one slide, not a demo**. It would score live traffic instead of a recorded trace, but it has no release tags, so we cannot pin it or tell learners it works at the lock-file version.

## 3. Operations of what is already running (15 min)

The old "production path" slide is replaced. You already have the Production install; Day 4 teaches how to keep it alive.

- **The upgrade demo is a real patch bump through a pull request**. Edit the Platform repo's lock file: a **patch** release of one component (not a minor or major), with its new checksum or digest; open a pull request, read the diff and the upstream release notes, merge, and **watch ArgoCD sync it**. The CA pool rotation (next bullets) is the second half of the same demo. This is the "change Git, watch the sync" shape from ADR-0002. ArgoCD enforces image digests through kustomize `images:` because it cannot run a Helm post-renderer. Move pieces together: kagent and the Substrate CRDs, control plane and workers; controller and runtime images together; snapshots of older runtime images are recreated.
- **Rollback is Git.** Revert the pull request; ArgoCD syncs back.
- **CA pool rotation.** The Substrate CA pools created by the PreSync hook Job expire after one year. Rotation recreates 6 of the 7 secrets. Rotate before expiry, not after: after expiry the mTLS and Actor identity paths fail.
- **Restore order, on paper.** Lock file at the old commit → CNPG clusters from backup → Substrate → kagent → secrets → wait for `desiredRevision == latestSuccessfulRevision`. The Platform as the course installs it configures **no backup** for its CloudNativePG Clusters (no `Backup`, no `ScheduledBackup`, no object store for WAL): this order is a plan until you add one. Until then a deleted cluster loses what kagent, Keycloak, Agent Substrate and the gateway keep in their databases.

### Reading, not shown live

Cut from the live minutes; the facts stay here for self-study.

- **GA release, alpha API.** All kagent CRDs are `api.kagent.dev/v1alpha3` at `v1.0.1`: fields may still change. The first upgrade question is "what changed in `go/api/v1alpha3`".
- **Watch defaults.** `kagent install` (the Simple install, only the fallback now) creates `default-model-config` and default Harnesses; the bare Helm chart does not.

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

- **Agent status.** Conditions `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied`; `desiredRevision` and `latestSuccessfulRevision`; `warnings`.
- **Revision and golden snapshot failures.** `Ready=False`, reason `RuntimePreparationFailed` (safe error code only, retried with 1–30 s backoff); `ActorTemplateRetrying`, possibly `could not pull image <ref>`; compilation errors and template conflicts stop until the input changes.
- **Egress denied.** Actors have no egress by default; a denied request gets HTTP 403. Fix: an `EgressPolicy` destination referenced in `egressPolicyRefs`; DNS names, not IPs. **The Platform forbids wildcard `*` and blocks `169.254.169.254/32` from every agent namespace**: a fix that adds `*` is wrong in this Platform, and a cloud-metadata call that fails is the default working as designed.
- **Gateway 401/429/5xx.** Inject with a header-driven `directResponse` and `delay` on a route; a real 429 comes from `localRateLimit` or the provider.

### Demo 3 — a 503 you can see (7 min)

| | |
|---|---|
| Command | the gateway fault route (`x-chaos`), applied by a change to the Platform repo or a scratch overlay |
| Expected | — |
| Timebox | 7 min including the `missing-key` drill (2 min), which shows a condition instead of a trace |
| Fallback | Screenshots of a failing trace and `kubectl describe agent` output |

### Reading, not shown live

Cut from the live minutes; the facts stay here for self-study.

- **Actor and session issues.** Suspension happens automatically at turn end, not on an idle timer; `sessions.idleTtl` (7 days) deletes abandoned sessions. A crashed runtime shows `FAILED` / `REVERT` / `RuntimeCrashed`; `RevertSession` restores the last durable snapshot; retry mutations with the **same request ID**; `ABORTED` may last up to 2 minutes.
- **Not implemented in v1.0.1:** dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination (`docs/architecture/README.md`).

## 5. Declarative agents: the workflow as a YAML document with CEL (25 min)

> Source of truth: the branch `feat/adk-declarative-workflows` of `dimetron/kagent` at commit `5e0ffea3` (Apache-2.0), read in source on 2026-12-07. The upstream kagent pull request #3673 is stale and #3676 (the library core) was closed on 2026-12-06; nothing of it is in any kagent release, `v1.0.1` included (the pull request states were read on 2026-12-07 and may have moved). **ADK Go itself has no public declarative loader and no evaluation package**: this block is kagent-side, and block 6 is Langfuse-side. Quoted code below is marked with its source; YAML comes only from the branch.

Points to teach:
- **The document shape.** One YAML file: `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, a list of `agents` whose first entry is the root. Each agent has an `agent_class`: `Workflow` (nodes and edges), `LlmAgent`, `SequentialAgent`, `ParallelAgent` or `LoopAgent`. A `Workflow` lists `nodes`, each with a `type` (`llm`, `cel`, `tool`, `agent`, `function`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl`), and `edges` of the form `{from, to, route?}`, where `START` is the entry and `DEFAULT` the route taken when no other matched. The library compiles the document into native ADK 2.x agents and adds no engine: routing, fan-out and join, retries, pause and resume are the ADK `workflow` package's behaviour. A document carries no code; names of functions, tools and models are attached by the image that runs it.
- **CEL does the glue between model calls.** A `cel` node computes with Common Expression Language instead of Go code:

| Field | What it does |
|---|---|
| `vars` | named intermediate values, evaluated in order, read as `vars.<name>` |
| `routes` | ordered `{route, when}` rules; the **first** true `when` wins; none matching takes the `DEFAULT` edge |
| `route` | one expression returning a route name or a list (excludes `routes`) |
| `output` | replaces the node output (otherwise the input passes through) |
| `state_delta` | writes each key's value to session state |
| `retry.when` | on a node with `retry`: a predicate over `error` (`message`, `timeout`, `canceled`); an evaluation error means no retry |

  Expressions see `input`, `vars`, `state`, `session`, `user` and `invocation`; they compile when the document is validated and run under a cost limit of 1,000,000. The helpers `json`, `toJson`, `default` and `with` take their names from the agentgateway CEL functions, so one expression reads the same in both.
- **The llm-router, Go next to YAML.** The branch's example (`go/adk/examples/workflow/llm-router/`) is a port of the ADK Go sample `examples/workflow/routing/llm`: START, then `classify` (an `llm` node that answers with one word), then `route` (a `cel` node), then one `llm` node per branch. The Go original needs a custom function node to turn the label into `Event.Routes`; the YAML does the same job with a `cel` node. The Go side is from `google/adk-go` `v2.9.0` `examples/workflow/routing/llm/main.go`, Apache-2.0, Copyright 2026 Google LLC:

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
- **Callbacks are CEL rules.** An `llm` node (or `LlmAgent`) takes `callbacks` at four points: `before_model`, `after_model`, `before_tool`, `after_tool`. Each is an ordered list of rules; a rule applies when its CEL `when` is true and either `action: accept` (run unchanged, stop evaluating) or `action: reject` with a required `message`, or it names a registered Go `Hook` with `function`. A rejected model call is answered with the message; a rejected tool call returns `{"error": message}` to the model. Rules see `request` (before_model), `response` (after_model) or `tool` (`name`, `args`, and after the call `result`, `error`). From dimetron/kagent@5e0ffea3, Apache-2.0, `go/adk/pkg/declarative/mcp_test.go` (a test fixture, not a Platform file):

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
- **What the validator rejects.** `declarative.Validate` is pure and registry-free; it reports every issue with a field path such as `agents[0].nodes[2].function`. Two of its checks: a **terminal `tool` node** ("terminal tool node emits structured output that A2A clients do not display; end the branch with a function node": the ADK accepts the graph, but no client would show the result) and **two nodes that run concurrently and write the same `output_key`** ("both write the state key ...; give each its own output_key": branches isolate history, not state). Two further anti-patterns, an unconditional cycle and mutually exclusive routes that converge on a non-`join` node, are refused later, by the ADK engine at `Build`, with the same result in Go and in YAML. Unknown fields anywhere in the document are decode errors.
- **Model names resolve to the template's ModelConfig.** `model: reviewer` is a label, not a provider. The generic workflow-agent runtime maps every model name in the document to the `AgentTemplate`'s `ModelConfig`, created once and shared by all nodes; with no `ModelConfig` the name is used as an OpenAI model name; `stub` is the offline test model. So the document holds no key and no provider, and on this Platform the `ModelConfig` is the one that reaches agentgateway.
- **Where it runs: the course's own generic workflow-agent `byo` image, on stock kagent `v1.0.1`.** The course builds it in `course/harness/workflow-agent/` (README there): it vendors the branch's `declarative` package and a runtime derived from the branch's `go/adk/examples/declarative`, under Apache-2.0, and needs no CRD or controller change. A `byo` Harness runs the image (Day 2 contract); the document is baked in at build time (the default, and the Day 4 path: the image digest identifies the document), or comes from an env value or a ConfigMap through the Agent's instruction. `model: reviewer` resolves to the Agent's `ModelConfig`. Trade-offs against the branch: an invalid document fails at pod start, not at reconcile; `instruction_from` takes only `env`; no per-node author labels in the chat. Observed: the image built (linux/arm64, 23.6 MB) and was pushed; the `byo` Harness and Agent were accepted and the Agent reached `Ready=True` (golden snapshot built); a Session started an Actor; three chat turns (`question`, `exclamation`, `statement`) each returned the classifier label and then the answer of the matching branch node, through agentgateway to `gpt-oss:120b`; Langfuse held the gateway spans (76 to 82) and agent-runtime spans (`invoke_agent classify` and `react_exclamation`, `invoke_workflow llm_router`, `invoke_node route`, `generate_content gpt-oss:120b`); the Actor showed `ACTOR_STATE_SUSPENDED` about 35 s after the last reply and the next message in the same session was answered (1.9 s); a document from `examples/anti/` made the pod fail at start with `function "classify" is not registered` (the topology message `non-JoinNode fan-in` is only in the offline tests, because the anti documents use `function` nodes and this image registers none). **An ADK Go v2.9.0 `byo` image worked with the stock kagent v1.0.1 controller in this one run** (one machine, one session; not a measurement). **Not run:** the image outside kagent (the entrypoint fetches the kagent bootstrap bundle first, so `WORKFLOW_STUB_MODEL=true` cannot be smoke-tested with `docker run`), `hitl` through the kagent UI, a from-scratch cluster, Linux or amd64, the ConfigMap channel, kagent `main` at run time. **Registry finding:** the Platform has no registry of its own; the run used a lab registry in namespace `lab-registry`. The Substrate atelet pulls the image itself (inside its pod, not the node's containerd), speaks plain http only to `localhost` and RFC 1918 addresses, and `localhost` there is the atelet pod; so the image name is the registry Service's ClusterIP, not `localhost:5001` and not a `*.svc.cluster.local` name (README of the harness, section 6). The controller path, `AgentTemplate.spec.workflowFrom` (a ConfigMap key; validated at reconcile; at most 64 KiB; root template of a `byo` Harness only), does **not exist in the `v1.0.1` CRDs**: it stays a preview, on the branch only. The managed `kagent` harness cannot run a graph.
- The format may never land upstream. What transfers either way: a graph as data, CEL for the glue, guards as rules.

### Demo 4 — a document, a router and a rejected graph (7 min)

| | |
|---|---|
| Command | open `course/harness/workflow-agent/examples/llm-router.yaml` beside the Go router above; then, in `course/harness/workflow-agent/`, `go test ./...` (offline, scripted stub model; needs a `v1.0.1` kagent checkout as `_kagent`); then show an `examples/anti/` document being refused, or add a terminal `tool` node to a copy and show the validator message with its field path. On the Platform the message is in the worker pod's log, and for `examples/anti/` it is `function "classify" is not registered` (observed 2026-12-07), not the topology message. Optional live part (observed once): apply the Harness and Agent and send one message |
| Expected | the offline tests pass; the refused document or the validation error names the rule (for the terminal `tool` node: end the branch with a function node) |
| Timebox | 7 min. The test needs a kagent `v1.0.1` checkout, not the Platform; the optional live part needs a registry the atelet can pull from (ClusterIP name) |
| Fallback | the `go test` result lines in the harness README (a laptop run on 2026-12-07, not a Platform run) and a screenshot of the validation message |

Not run on the Platform: only the harness author's offline laptop run (2026-12-07) is recorded.

## 6. Optimisation loop (20 min; L4.6 runs on Langfuse)

> **Which trace store.** The Platform's default store is Phoenix. The Go program of L4.6 calls Langfuse's API, so it needs `OBSERVABILITY_PROVIDER=langfuse`; on the default Platform only the recorded run can be replayed. A port to Phoenix is a proposal, not built (`research/proposals/PROPOSAL-2026-12-28-l46-on-phoenix.md`). The text of this block is about Langfuse for that reason.

>. The loop is a Go program, standard library only, in lab `labs/L4.6-langfuse-optimisation-loop/` with offline tests (model calls through agentgateway v1.8.1 to Ollama Cloud `gpt-oss:120b`; Langfuse 4.88.0). Langfuse API facts that were not exercised were read on 2026-12-07 from the pages listed under Sources; a fact from the OpenAPI spec is the cloud spec (version "4"), not the `4.88.0` instance in the lock file.

The idea: the declarative agent from block 5 is a text file, so "improve the agent" can mean "propose a better `instruction`, measure it, and hand a human a patch". Langfuse holds the parts that store and compare; the program is the glue.

The steps of one run:

1. **Seed.** The `classify` instruction from `llm-router.yaml` becomes the Langfuse prompt `llm-router/classify`, label `production`, if it does not exist.
2. **A dataset and a deterministic scorer.** `dataset.jsonl` has 10 labelled messages (3 questions, 3 exclamations, 4 statements; copied from the branch) and becomes the Langfuse dataset `llm-router-classify` (`expected` mapped to `expectedOutput`). The items are split deterministically: inside each label they are ordered by `sha256(input)` and the first is held out, so **7 are for tuning and 3 are held out**. The score is an **exact match** of the normalised reply with `expected`. The LLM judge in `evaluator.json` was **not used** (not run). Each run is written to Langfuse as a dataset run: one OTLP trace per item, one dataset run item, one `exact_match` score per item and one `exact_match_rate` score on the run.
3. **Propose.** The model sees the current instruction and only the **tuning** items it got wrong, and returns one revised instruction. The held-out items are never shown to it.
4. **Decide by the acceptance rule.** Keep a candidate **only if** the tuning score rises strictly (a tie is a reject), no held-out item that was correct is now wrong, and the held-out score does not drop. Rule 2 is Langfuse's CI policy "No approved passing case may regress", applied to the held-out part. The rule is code (`Decide`) and is covered by unit tests.
5. **On accept**, the prompt version gets the label `candidate`, **never `production`: a human promotes it.** A unified diff of the `instruction:` of node `classify` is written to `out/`. Nothing is committed and no pull request is opened.
6. **Report:** scores per round, the decision and why, model calls used, Langfuse links, the HTTP status per endpoint.

**Two runs, 2026-12-07** (full output in `out/run-2026-12-07.txt`):

| Start from | Round | Tuning | Held-out | Decision | Model calls |
|---|---|---|---|---|---|
| the production instruction of `llm-router.yaml` | baseline | 7/7 | 3/3 | nothing to fix; the loop stops, no patch | 10 |
| a deliberately weak demonstration baseline, "Classify the message." | baseline | 0/7 | 0/3 |  | 10 |
|  | round 1 | 7/7 | 2/3 | ACCEPT: tuning 0 to 7, held-out 0 to 2, no held-out regression | 21 of 80 allowed |

The production instruction already scored 10/10, so the honest result is "nothing to fix". The weak baseline is a demonstration, not the Platform's instruction; its prompt is stored as `llm-router/classify-demo` so the real prompt is untouched. The accepted candidate (version 3, label `candidate`) still got "Tell me a story" wrong (`question`): one of two disputable labels in the dataset. **One run is an example, not a measurement:** an identical earlier run reached 10/10, because `gpt-oss:120b` at temperature 0 through the gateway is not deterministic.

**What is still manual or not run.** Manual, always: curating the dataset and its `expected` labels, choosing the scorer, the budget (a hard cap of 80 model calls, enforced in code; this run used 21) and the rule, promoting `candidate`, opening, reviewing and merging the pull request. **Not run:** the pull request, the ArgoCD sync (on kagent `v1.0.1` a merge also means a new `byo` image and digest), the eval gate (not built: agentevals and the CI runner), the declarative agent loading the new instruction and answering better, the LLM judge, and opening the dataset, run and prompt pages in the Langfuse UI. The agent never reads Langfuse prompts: `instruction_from` takes a ConfigMap, a Secret or an environment variable; the production source stays the YAML in Git.

**Which Langfuse endpoints answered on this instance**:

- Worked, HTTP 200 (201 for a new prompt version): `POST /api/public/v2/datasets`, `POST /api/public/dataset-items`, `POST /api/public/v2/prompts`, `GET /api/public/v2/prompts/{name}?label=production` (404 before the first seed), `PATCH /api/public/v2/prompts/{name}/versions/{v}` (labels), `POST /api/public/otel/v1/traces` (header `x-langfuse-ingestion-version: 4`), `POST /api/public/dataset-run-items` (returns `datasetRunId`, so a REST call does create an experiment run on this instance), `POST /api/public/scores`, `GET /api/public/v2/observations`.
- Answered **404 "not available in events_only mode"**: `GET /api/public/datasets/{name}/runs/{run}`, `GET /api/public/dataset-run-items`, `GET /api/public/v2/scores`. **Runs and scores can be written but not read back over REST here**, so the program keeps its own scores and the UI is the place to read a run.

Guard rails, all three required:
- **A held-out part of the dataset.** Optimise on some items, accept on items the optimiser never saw. 10 items is a demonstration size: 7 and 3 prove nothing statistically. A real loop needs many more labelled items.
- **A budget cap in model calls**, enforced in code (every attempt counts, retries too), plus a rate limit on the optimiser's route at the gateway.
- **A human promotes and merges.** The loop only ever sets `candidate`; it never moves `production` and never merges.

**What "auto" means here.** Automatic: running the dataset, scoring, proposing, comparing, storing the version, writing the patch. Manual: everything in the paragraph above.

### Demo 5 — replay the recorded run (6 min)

| | |
|---|---|
| Command | show the recorded run and its patch; no cluster needed: `cat labs/L4.6-langfuse-optimisation-loop/out/run-2026-12-07.txt` and `cat labs/L4.6-langfuse-optimisation-loop/out/llm-router.demo.patch`. Optional live re-run from the lab directory, with the port-forward and keys from the lab README: `go run . -baseline-file baseline-weak.txt -patch-name llm-router.demo.patch`. A live run costs about 20 to 30 model calls (21 in the recorded run, cap 80) and may give a different score |
| Expected | the offline tests pass (`go vet ./... && go test ./...`); the recorded run shows 0/7 and 0/3 going to 7/7 and 2/3 in one round, ACCEPT, label `candidate`, a patch that changes only the `instruction:` of `classify`. A live run may differ: say so |
| Timebox | 6 min |
| Fallback | the recorded file and the patch only (the replay is the demo); the lab README evidence table |

Marked **observed for the recorded run; a live re-run is not recorded.** The Langfuse UI pages of the run were not opened (not run).

## 7. Capstone and wrap

Brief and rubric: `labs/CAPSTONE.md` (100 points, pass 70, about 8 h, self-paced after Day 4, optional). It is the learner's own always-on agent team on their own Platform: agents with routines (`ScheduledRun`), connectors as `RemoteMCPServer` behind `EgressPolicy`, the Client apps over the Tailscale Add-on, and an eval gate. **Always-on defaults**, and the "bots" explanation that this block owes the learner: sleep is automatic (a turn boundary triggers a `VOLUMES` snapshot), wake is external (an A2A message, a push, or a `ScheduledRun`), and memory lives outside the process. Two defaults stay as they are: kagent's **7-day idle-session cleanup** stays on (it deletes idle Sessions after `idle_ttl`, default 7 days, sweep every minute; a bot that keeps one long chat Session loses its runtime state after a week of silence, so keep state in durable volumes or an external store), and `ScheduledRun` schedules are written in **UTC with the local time in a comment**. See `labs/CAPSTONE.md`. Alternative theme for SREs: Levan's self-healing "Autonomous k8s engineer", cited only. Deadline: 25 December 2026, the same as the homework; homework is checked by the mentor; the certificate needs homework 1 only, and the capstone is optional. **The always-on agent may be a `byo` ADK workflow**, written in Go (Day 2, Day 3) or as a declarative document (block 5, L4.5). The rubric does not change: the agent counts under "Agents with routines", and a workflow that does is expected to show its graph in Git, a run, and its trace in the trace store. A declarative document on kagent `v1.0.1` means a `byo` image with the document baked in; `workflowFrom` is a preview on a branch, so a capstone must not depend on it.

## Recorded, not shown live

ADR-0020 takes two demos off the live Day: the Kagent Admin Agent (was 10 min) and the hosted platform with the Client apps (was 5 min). It supersedes that line of ADR-0019 ("The Kagent Admin Agent is an Add-on with a Day 4 demo"); the rest of ADR-0019 stands. Both are recordings the instructor publishes, and one slide in the deck says so. Their text is unchanged below, except the headings.

### The Kagent Admin Agent (was a 10 min Add-on demo)

The Kagent Admin Agent is an **Add-on** with a short Day 4 demo. It is an in-cluster agent that answers "what is broken?" and can propose changes to other agents, with a human approving every write. It is the failure-debugging section from the angle of an operator who asks an agent instead of running `kubectl` themselves.

Design, from `research/proposals/PROPOSAL-kagent-admin-agent.md` (a draft, read at alpha13 and carried forward through the pin moves, **not re-read at `v1.0.1`**):
- A small custom MCP server, **`admin-mcp`**, registered as a `RemoteMCPServer`, wrapping the kagent API: read tools (`list_agents`, `get_agent`, `list_sessions`, `system_health` over `GetSubstrateSummary` and worker status) and write tools (`create_agent`, `update_agent`) that need approval. No delete tools.
- **Write approval** uses `requireApproval` on the MCP tools of the agent. The proposal's fallback is a tool that returns only a plan and a diff for the human to apply.
- Scoped RBAC: a dedicated ServiceAccount with write verbs in one namespace, no `delete`, no `secrets`, read-only elsewhere.
- Do not present it as something learners run.

| | |
|---|---|
| Command | ask the Admin Agent "what is broken?" (it calls `system_health`), then ask it to create a small agent and show the approval prompt before the write; open the trace in the trace store (Phoenix) |
| Expected | — |
| Timebox | 10 min |
| Fallback | A saved screenshot and the tool table from the proposal |

The build lab (about 1.5 h in the proposal) stays an Add-on. It is not on the Day 4 lab list and not in the capstone rubric.

### The hosted platform with the Client apps (was a 5 min demo)

The instructor shows a hosted Platform and the Client apps against it, short (5 min): pi-bot on the desktop and kagent-mobile on the phone. They are the same agents, traces and scores you built, reached from outside the cluster; in the capstone that path is the Tailscale Add-on, which no Day depends on. Both apps are to move from `KAGENT_TOKEN` to Keycloak OIDC. Show: a chat in an app, the resulting trace in the trace store, a chat feedback score on that trace (with Langfuse). Fallback: recorded screen capture. The older two-provider A2A relay is kept as an optional extension (`labs/demo-a2a-providers`).

## Checkpoint (end of Day 4)

- [ ] One trace with spans from at least two services, and a note on the unlinked hop.
- [ ] An eval gate that fails the workflow on the in-cluster runner after a regression and passes on the golden trace; a score visible in your trace store.
- [ ] A runbook with six drills, each symptom → signal → command → fix.
- [ ] A lock-file patch-bump pull request with its ArgoCD sync result, and a written CA rotation plan.
- [ ] Optional, L4.5 and L4.6: a declarative document validated or baked into a `byo` image with its status line written down (branch, not release), and an optimisation-loop design with the acceptance rule and the three guard rails.

## Caveats

- The Production install, the template repository, the in-cluster runner and the lock file have not been run.
- `observed` once, not a measurement: the L4.6 loop on 2026-12-07 (the model is not deterministic at temperature 0 through the gateway); that the upstream branch lands upstream at all (PR #3673 stale, #3676 closed).
- The upstream agentevals Kubernetes example was written for kagent `v1.0.0-alpha12`; fit with `v1.0.1` is unverified.

## Sources

- kagent `v1.0.1`: `docs/architecture/telemetry.md`, `configuration-and-compilation.md`, `egress-policies.md`, `docs/lifecycle-retries.md`, `helm/README.md`.
- agentgateway `v1.7.0`: `schema/config.md`, `examples/fault-injection`. <!-- pin:evidence -->
- agentevals: `README.md`, `docs/eval-set-format.md`, `src/agentevals/cli.py` (the 2026-11-15 reading was at `v0.13.0`).
- Block 5, `dimetron/kagent` branch `feat/adk-declarative-workflows` at `5e0ffea3` (Apache-2.0), read 2026-12-07: `docs/architecture/workflow-agents.md`, `workflow-patterns.md`, `go/adk/pkg/declarative/` (`spec.go`, `validate.go`, `cel_node.go`, `hooks.go`, `prompts.go`, `mcp.go`, `mcp_test.go`), `go/adk/examples/declarative/main.go`, `go/adk/examples/workflow/llm-router/`. Go side of the router: `google/adk-go` `v2.9.0`, `examples/workflow/routing/llm/main.go` (Apache-2.0, Copyright 2026 Google LLC), read in the local Go module cache.
- Block 6, Langfuse docs, all read 2026-12-07: https://langfuse.com/docs/prompt-management/get-started.md, https://langfuse.com/docs/prompt-management/features/prompt-version-control.md, https://langfuse.com/docs/evaluation/experiments/datasets.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-ui.md, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, https://langfuse.com/docs/evaluation/experiments/data-model.md, https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge.md, and the OpenAPI spec https://cloud.langfuse.com/generated/api/openapi.yml. The page `https://langfuse.com/docs/evaluation/experiments/overview.md` answered 404, so the experiments facts come from the pages above.
