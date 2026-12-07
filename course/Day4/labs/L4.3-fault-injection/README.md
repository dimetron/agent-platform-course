# L4.3 — fault injection and the debugging runbook

> Українською: [README.uk.md](README.uk.md). **Status: UNTESTED draft, revised 2026-11-27 to ADR-0002, 0009, 0013.** kagent v1.0.1 / agentgateway v1.8.1 (ADR-0008). Time: about 2 h. Destructive only to your own Platform: you break the Platform you will keep, so restore after every drill, through Git where the change is in the Platform repo (ArgoCD self-heal may revert a manual edit; that is itself a finding).

**Goal.** Break the platform in six (or more) controlled ways, find each failure in a **documented signal** (not by guessing), and write the result into the runbook table.

## Prerequisites
L4.1 done (so traces exist and message content capture is on, ADR-0011), the gateway from Day 1/3 reachable at `agentgateway.agentgateway-system.svc:3000` (adjust the `baseUrl` in [`chaos-agents.yaml`](chaos-agents.yaml)), `kagent-controller` port-forwarded to `:8083` for the CLI, `jq`, `envsubst`.

## Drills (do them in order; reset to a healthy state between drills). Drills 7-9 are new platform-level drills: no script exists for them yet

| # | Inject | How |
|---|---|---|
| 1 | Gateway 503, 401, 429, delay | load [`gateway-faults.config.yaml`](gateway-faults.config.yaml) into the gateway, `kubectl apply -f chaos-agents.yaml`, then `./03-inject.sh chaos-503` (then `chaos-401`, `chaos-429`, `chaos-delay`) |
| 2 | Missing model key | `./03-inject.sh missing-key` — the Secret does not exist |
| 3 | Wrong provider key | set a wrong `OPENAI_API_KEY` in the gateway environment, restart the gateway, run `./03-inject.sh default-model-config` |
| 4 | Egress denied | `envsubst < sandbox-egress.yaml \| kubectl apply -f -`, wait for the template, `kagent sandbox create egress-drill --request-id r1`, `kagent sandbox exec <ID> -- curl -sI https://example.org` (flags per `kagent sandbox` help `[UNVERIFIED]`). Then add the `egressPolicyRefs` line, re-apply, repeat |
| 5 | Bad image digest | edit a Harness or SandboxTemplate image to a digest that does not exist |
| 6 | Kill a worker | `./04-worker-kill.sh`, delete the worker pod that hosts your actor while a session is open |
| 7 | Failed ArgoCD sync | in a scratch branch of your Platform repo, break one value (a chart version that does not exist); watch the Application go `OutOfSync` or `Degraded` and read the sync error `[UNVERIFIED]`; revert the branch |
| 8 | Gate job stays queued | stop the runner pod or use a wrong label; the workflow job waits (L4.2) |
| 9 | Egress wildcard and metadata (ADR-0013) | try to add an `EgressPolicy` with `*` and read what stops it (the mechanism that rejects it, an admission check or a CI check, is `[UNVERIFIED]`); from an agent namespace try `169.254.169.254` and expect it blocked by the NetworkPolicy `[UNVERIFIED]` |

For each drill write: the **first** signal you saw, the command that showed it, the fix, and the time to detect.

## Debugging runbook (the table you complete)

Rows marked `documented` come from kagent `v1.0.1` docs/source or Substrate `v1.0.0` docs; everything else is a hypothesis for you to confirm. Condition types `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied` are `observed` in `go/api/v1alpha3/agent_types.go`.

| Symptom | Signal to read | Command | Fix |
|---|---|---|---|
| Agent never becomes ready | `status.conditions`, `desiredRevision` ≠ `latestSuccessfulRevision` | `kubectl -n kagent get agent X -o yaml` · `kubectl describe agent X` | read the first condition with `status: "False"`; its `reason` says which input is wrong |
| `ResolvedRefs=False`, reason `APIKeySecretNotFound` (or `...KeyNotFound`) | ModelConfig / Agent reference failure (`observed` in translator) | `kubectl -n kagent describe modelconfig M` | create the Secret and key named in `apiKeySecret` / `apiKeySecretKey` |
| Reason `WorkerPoolNotFound` or `RevisionInvalid`; no ActorTemplate is made | Agent condition (`documented`, configuration-and-compilation.md) | `kubectl get workerpools -A` | point `harness.spec.substrate.workerPoolRef` at an existing pool with a supported sandbox class |
| `Ready=False`, reason `RuntimePreparationFailed` | Agent status with a safe error code; raw backend text is **not** copied (`documented`) | controller logs: `kubectl -n kagent logs deploy/kagent-controller` `[UNVERIFIED name]` | fix the prerequisite (Substrate, database); the controller retries with 1–30 s backoff and clears the failure when it recovers |
| `Ready=False`, reason `ActorTemplateRetrying` (golden snapshot failed) | Agent condition; message may say `could not pull image <ref>` (`documented`) | `kubectl describe agent X`; check the digest with your registry tooling | use a digest-pinned, pullable image; the controller deletes and recreates the ActorTemplate on a schedule |
| Compilation error or immutable template conflict | preparation stops until inputs change (`documented`) | `kubectl describe agent X` | change the offending input; a retry loop will not help |
| Model call returns 401 | span `error.type` on the `chat` span; gateway access log; collector | Langfuse trace → failing observation; `kubectl -n agentgateway-system logs deploy/agentgateway` `[UNVERIFIED name]` | fix the key where it is injected (gateway env or ModelConfig Secret) |
| Model call returns 429 | same signals; response from provider or from `localRateLimit` | same | back off, raise the limit, or route to a second provider (Day 3 L3.1) |
| Model call returns 5xx or hangs | same; duration on `gen_ai.invoke_agent.duration` | same; `time kagent agent invoke ...` | retry with the **same request ID** for lifecycle calls; fix or fail over the provider |
| Tool/HTTP call from an actor gets 403 | HTTP 403 from the egress enforcement point (`documented`, network-egress.md); Agent/SandboxTemplate `EgressPoliciesApplied` | `kubectl get egresspolicy -A`; `kubectl describe agent X` | add an `EgressPolicy` destination (`origin: https://host`) and reference it in `egressPolicyRefs`; use DNS names, not IPs. **Never `*`, and `169.254.169.254/32` stays blocked** (ADR-0013) |
| Session `FAILED`, operation `REVERT`, reason `RuntimeCrashed` | `GetSession` fields (`documented`, lifecycle-retries.md) | API / UI Session view | call `RevertSession` again until done (restores the last durable snapshot, fails interrupted turns), or delete the Session and start a new one |
| Lifecycle call returns `ABORTED` | another attempt holds a claim, up to 2 min (`documented`) | retry later | retry the **same** mutation with the same request ID and a fresh deadline |
| `kagent agent session create` re-run makes a new session | no `--request-id` kept (`documented`) | — | always pass and keep `--request-id` |
| Actor not suspending / not waking | suspension happens automatically at turn end (task boundary), not on an idle timer; no explicit Session suspend RPC; `sessions.idleTtl` (7 days) deletes abandoned sessions (`documented`, coordinator correction 2026-11-15) | Substrate pages in the kagent UI; `kubectl get pods -A \| grep worker` | confirm the turn finished (task settled); check the runtime for an open task; `[UNVERIFIED]` beyond that |
| No traces at all | telemetry keys not applied or revision not rebuilt | L4.1 `verify.sh` | see L4.1 failure table |

## Checkpoint
A filled runbook with at least six drills (the six original ones, plus any of 7-9), each with: first signal, command, fix, detection time. One drill must be diagnosed **from the trace alone** in Langfuse (error type, duration, provider).

## Cleanup
Revert scratch branches and values in Git; `kubectl delete -f chaos-agents.yaml`; `kubectl delete -f sandbox-egress.yaml` (with the image variable set); restore the gateway config and the correct provider key; delete any leftover sessions and sandboxes.

## Sources
agentgateway `v1.7.0` `examples/fault-injection/`, `schema/config.md`. kagent `v1.0.1` `docs/architecture/{configuration-and-compilation,egress-policies,sandboxes}.md`, `docs/lifecycle-retries.md`, `go/api/v1alpha3`. Substrate `v1.0.0` `docs/guides/network-egress.md`. Course: `research/dry-runs/DRY-RUN-ALPHA17-2026-10-22.md` (failure-signal style). ADR-0009, 0013. Revised 2026-11-27, Europe/Prague. <!-- pin:evidence -->
