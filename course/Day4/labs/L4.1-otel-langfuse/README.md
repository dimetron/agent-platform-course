# L4.1 — Read the running collector and the trace store, one linked trace

> Українською: [README.uk.md](README.uk.md). Steps 1 and 3 to 7 ran on the Platform (Local deploy, macOS arm64, an existing cluster, not from scratch) on 2026-12-14 and 2026-12-18, as demos [D1](../../demos/D1-linked-trace/README.md) and [D2](../../demos/D2-phoenix-evaluators/README.md). Step 8 (capture off through Git) was not run. Nothing here ran with `langfuse` or `tempo`. Time: about 1 h.

**What this lab needs.** The default Platform, with Phoenix as the trace store. It does not need `OBSERVABILITY_PROVIDER=langfuse` (the folder name is from the first version).

**Goal.** Nothing is installed today. One OTel Collector and one trace store have run since Day 1. Find one trace that has spans from the agent and from the gateway, read the token usage and the cost on it, read the scores Phoenix wrote on it, and know where message content capture is switched.

> **Old files in this folder.** `01-prereqs.sh`, `02-secrets.sh`, `03-install-langfuse.sh`, `04-install-collector.sh` and `verify.sh` were written for an install by hand, with Langfuse. Do not run them: ArgoCD owns the trace store and the collector. The YAML files beside them are older reference; the real configuration is in the Platform's files named in step 2.

## What is already running

```
Client app / chat ─▶ agentgateway ─▶ kagent controller ─▶ agent runtime (Actor) ─MCP─▶ tool
        └──────────────── OTLP ───────────┴────────────────────────┘
                                  ▼
            one shared OTel Collector (drops TaskStore spans, names the project)
                                  ▼
            the trace store: Phoenix (default) · Langfuse · Tempo
                                  ▼
            with Phoenix: seven evaluators write a score on new spans
```

The trace store is chosen once, at install, with `OBSERVABILITY_PROVIDER` (`phoenix` when it is not set). This lab is written for `phoenix`. With `langfuse` the same spans are in Langfuse's Tracing page, and steps 7 and the scripts of the demo folders do not apply.

## How Phoenix got there

You did not install it by hand. `task up` rendered the ArgoCD Applications, and three of them make the observe Layer:

| Application | Wave | What it brings |
|---|---|---|
| `phoenix` | 2 | the Phoenix chart: one pod, SQLite on a 5 Gi volume, no sign-in |
| `otel-collector` | 7 | one collector Deployment; its exporter follows the provider |
| `agents` | 8 | two Jobs after every sync: `phoenix-llm-provider` (Phoenix's model provider `agentgateway`) and `phoenix-evaluators` (the seven evaluators) |

The route `http://phoenix.localhost:8080` comes from the Application `ingress`, and the tool server `phoenix` for agents from `agentgateway-routes`.

## Prerequisites

- The Platform healthy: `task health` in `course/platform`.
- A browser on `http://phoenix.localhost:8080`.

## Steps

1. **See what ArgoCD runs.**
   ```bash
   kubectl -n argocd get applications phoenix otel-collector agents
   kubectl -n observability get pods,pvc,jobs
   ```
   Expected: three Applications `Synced` and `Healthy`; one `phoenix` pod, one collector pod, the volume `phoenix-data-pvc`, and the Jobs `phoenix-llm-provider` and `phoenix-evaluators` `Complete`.
2. **Read the wiring in Git.** Three places in `course/platform`:
   - kagent: `apps/templates/wave6-kagent-gateway.yaml`, the keys `config.telemetry` and `config.runtimeDefaults.telemetry`;
   - the gateway: `components/agentgateway/templates/tracing.yaml`, one `AgentgatewayPolicy` with `frontend.tracing`;
   - the collector: `apps/templates/wave1-7-observability.yaml`, the processors and the exporter `otlphttp/phoenix`.
3. **Make one trace.** From `course/platform`:
   ```bash
   SID=$(task -s session-new AGENT=k8s-agent); echo $SID
   task -s chat SESSION=$SID TASK="What is 17 plus 25?"
   ```
4. **Read it in Phoenix.** Project `kagent`, tab **Sessions**, the newest one. Or from the terminal: `../Day4/demos/D1-linked-trace/trace.sh $SID`. Expected spans: `invoke_agent k8s_agent`, `generate_content <model>`, `POST /v1/chat/completions` and the call to the provider.
5. **Check the link.** The gateway's `POST /v1/chat/completions` is in the same trace as `invoke_agent`. If your agent runs on the Harness `claude` or `pi-go`, expect only the gateway span: those Harnesses send no spans of their own.
6. **Token usage and cost.** Open `generate_content`: `gen_ai.usage.input_tokens` and `gen_ai.usage.output_tokens`. Open the gateway span: the same counts, and `agw.ai.usage.cost.total`. Write down the cost of your one turn.
7. **Scores.** Open the answer span, tab **Annotations**. Expected: `answer_substance` and `session_turn_integrity` from code. The two LLM judges score one answer in ten, so they may be missing. From the terminal: `../Day4/demos/D2-phoenix-evaluators/scores.sh $SID`.
8. **Message content capture.** It is on: the prompt and the reply are on the spans. The switch is `captureContent` in `apps/templates/wave6-kagent-gateway.yaml`; the gateway adds the prompt and the completion to its own span in `tracing.yaml`. To turn it off, change both, `task push`, wait for the sync, start a new Session and look again. Turn it off whenever you use sensitive data: Phoenix has no sign-in here.

## Checkpoint

One trace in your trace store with spans from the agent and from the gateway; the token counts and the cost of the turn; at least two scores on the answer; and where capture is switched.

## Failure signals

| Symptom | Likely cause | Check |
|---|---|---|
| No trace at all | the collector cannot reach the store, or the Session is old | `kubectl -n observability logs deploy/otel-opentelemetry-collector`; start a new Session |
| Traces in the project `default` | the collector's `resource/phoenix-project` processor is missing | the collector's pipeline in step 2 |
| Only gateway spans | the agent runs on `claude` or `pi-go` | the Agent's Harness |
| No scores | the Job `phoenix-evaluators` failed, or sampling skipped this answer | `kubectl -n observability logs job/phoenix-evaluators`; `evaluators.sh` in the D2 folder |
| A judge's score never arrives | the judge's model call failed at the gateway | the gateway's request log, virtual key `phoenix` |

## Cleanup

Delete the Session: `task session-delete SESSION=$SID`. If you changed capture, put it back through Git. Do not uninstall anything.

## Sources

The Platform's files named in step 2. kagent `v1.0.1` `docs/architecture/telemetry.md`. Phoenix `23.0.0` REST API (`/v1/sessions`, `/v1/projects/<name>/spans`, `/v1/projects/<name>/span_annotations`). Revised 2026-12-18, Europe/Prague. <!-- pin:evidence -->
