# L4.1 — Read the running collector and Langfuse, one linked trace

> Українською: [README.uk.md](README.uk.md). **Status: UNTESTED draft, revised 2026-11-27 to ADR-0001, 0006, 0011, 0016.** Nothing here was run. Time: about 1.5 h.

**Goal.** Nothing is installed (ADR-0001). The self-hosted Langfuse and the one shared OTel Collector have run since Day 1. Find one trace in your Langfuse that has spans from more than one service, name the hop that did not link, check whether token usage is reported, and switch message content capture off and on.

> **Superseded files.** `01-prereqs.sh`, `02-secrets.sh`, `03-install-langfuse.sh` and `04-install-collector.sh` install Langfuse and a collector by hand. On the Platform that is wrong: ArgoCD owns both (ADR-0002, ADR-0011). Do not run them. `kagent-telemetry-values.yaml`, `collector-langfuse-overlay.yaml`, `agentgateway-tracing.config.yaml` and `collector-content-on.yaml` are **reference** for what your Platform repo should contain; compare, do not apply. `verify.sh` is read-only and may help (`[UNVERIFIED]` against the Platform's namespaces and names).

## What is already running

```
client / Client app ─A2A/HTTP─▶ agentgateway ─▶ kagent controller ─▶ agent runtime (Actor) ─MCP─▶ tool
        └──────────────── OTLP ────────────────┴──────────────────────────┘
                                  ▼
                   one shared OTel Collector (filters TaskStore spans)
                       ├── OTLP/HTTP + Basic auth ─▶ Langfuse (self-hosted)
                       └── ─────────────────────────▶ agentevals
```

Which namespace and Service names the Platform repo uses is `[UNVERIFIED]` until the template repository exists. Find them in ArgoCD.

## Prerequisites

- The Platform synced and healthy in ArgoCD; an agent with an MCP tool (Day 3), or accept a shorter trace.
- Your Langfuse reachable on localhost by port-forward or Codespaces port forwarding (ADR-0003). Login is the Platform's, not Langfuse Cloud.

## Steps

1. **See what ArgoCD runs.** In the ArgoCD UI or `argocd app list`, find the Applications for Langfuse, the collector, agentevals and kagent. Expected: `Synced` and `Healthy` `[UNVERIFIED]`. Write down the namespaces.
2. **Read the wiring in Git.** In your Platform repo find the kagent telemetry values (`config.telemetry`, `config.runtimeDefaults.telemetry`), the collector config (two exporters, TaskStore filter), and the gateway tracing config. Compare with the reference files here.
3. **Make one trace.** `kagent agent invoke` for an agent that calls a tool, or a request through the gateway. Wait about 10 s. If the agent has no trace, check `desiredRevision == latestSuccessfulRevision` first.
4. **Read it in Langfuse.** Open Tracing and search `gen_ai.conversation.id`. Expect `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` and `kagent.runtime`.
5. **Name the unlinked hop.** Does the gateway span share the `trace_id`? Does the MCP hop? Write down which one does not. This is a finding, not a bug in your lab.
6. **Check token usage (ADR-0016).** Open a `chat` observation. Langfuse v4.77 and later does not infer usage, so look for usage reported by the harness or gateway. Missing usage and cost is a finding; the fix is reported at the source, not in Langfuse.
7. **Message content capture (ADR-0011).** It is on by default in Learner environments: see prompts and responses on the spans. Find the documented off setting in the Platform repo (key `[UNVERIFIED]`), change it **by pull request**, let ArgoCD sync, wait for the agent revisions, make a trace and confirm content is gone. Decide which setting you keep. Turn it off whenever you use sensitive data.
8. **Optional.** Run `./verify.sh` for a read-only check of each hop, after reading it.

## Checkpoint

One trace in your Langfuse with spans from at least two services, the unlinked hop named, a usage yes/no, and a capture on/off before and after.

## Failure signals

| Symptom | Likely cause | Check |
|---|---|---|
| Nothing in Langfuse | telemetry values not applied or revision not rebuilt | ArgoCD sync; `desiredRevision` vs `latestSuccessfulRevision` |
| Nothing from the gateway | gateway tracing missing, sampling off | gateway config, `randomSampling` |
| Collector shows spans, Langfuse empty | wrong auth, or gRPC toward Langfuse | `otlphttp/langfuse` exporter errors |
| Data arrives minutes late | missing `x-langfuse-ingestion-version: 4` | collector headers |
| Duplicate model spans or doubled tokens | de-duplication processors removed | processors list |
| Gateway and agent are two traces | `traceparent` not propagated | finding |
| Cost is zero, usage missing | Langfuse no longer infers usage | harness or gateway reporting |

## Evidence table (`UNTESTED` until a dated run exists)

| Claim | Label before the run | Your result |
|---|---|---|
| Collector reaches Langfuse over OTLP/HTTP | `documented` (Langfuse docs) | |
| Runtime spans appear (`invoke_agent`, `chat`, `execute_tool`) | `documented` (telemetry.md) | |
| Gateway and kagent spans share one `trace_id` | `[UNVERIFIED]` | |
| Token usage is reported by harness or gateway | `[UNVERIFIED]` | |
| Content capture is on by default and switches off | `documented` (ADR-0011); the off key `[UNVERIFIED]` | |

## Cleanup

Revert the capture setting through Git if you changed it for the lab. Do not uninstall anything: the Platform keeps running.

## Sources

ADR-0001, 0002, 0006, 0011, 0016. kagent `v1.0.1` `docs/architecture/telemetry.md`. agentgateway `v1.7.0` `schema/config.md`. Revised 2026-11-27, Europe/Prague. <!-- pin:evidence -->
