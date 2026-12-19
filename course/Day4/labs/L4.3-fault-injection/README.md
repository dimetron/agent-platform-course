# L4.3 — fault injection and the debugging runbook

> Українською: [README.uk.md](README.uk.md). kagent v1.0.1 / agentgateway v1.8.1. Time: about 2 h. Destructive only to your own Platform: you break the Platform you will keep, so restore after every drill, through Git where the change is in the Platform repo (ArgoCD self-heal may revert a manual edit; that is itself a finding).

**Goal.** Break the platform in six (or more) controlled ways, find each failure in a **documented signal** (not by guessing), and write the result into the runbook table.

## Eight drills that run on the Platform today (homework 4 takes two of them)

**Ran 2026-12-18** on the Platform (Local deploy, macOS arm64, an existing cluster with the Istio Add-on, trace store Phoenix), each from its file in [`drills/`](drills/). Every object is named `zz-drill-*`; all live in the namespace `kagent`, except the Application of drill 7 in `argocd`. None changes a component of the Platform; drill 8 deletes one worker pod, which its Deployment replaces.

| # | File | What breaks | The first signal, and the command that showed it |
|---|---|---|---|
| 1 | `1-missing-modelconfig.yaml` | the Agent names a ModelConfig that does not exist | `ResolvedRefs=False`, `ReferenceResolutionFailed: resolve ModelConfig "kagent/no-such-model-config": not found` · `kubectl -n kagent describe agent zz-drill-model` |
| 2 | `2-missing-harness.yaml` | the Agent names a Harness that does not exist | `ResolvedRefs=False`, `resolve Harness "kagent/no-such-harness": not found` · the same command |
| 3 | `3-missing-key.yaml` | the ModelConfig names a Secret that does not exist | on the Agent `ResolvedRefs=False`, `secret zz-drill-no-such-secret not found`; on the ModelConfig `ResolvedRefs=False`, reason `APIKeySecretNotFound` · `kubectl -n kagent describe modelconfig zz-drill-nokey` |
| 4 | `4-wrong-key.yaml` | the key is not one the gateway knows | the Agent is **Ready**; the turn fails with `OpenAI API error: 401 Unauthorized`; in the trace the gateway span `POST /v1/chat/completions` has `error.type=APIKeyAuth`, `http.response.status_code=401`, and `generate_content` ends with finish reason `error` |
| 5 | `5-bad-document.yaml` | a workflow document with an edge to a node that does not exist | the Agent stays `Ready=False`, `ActorTemplatePending: rebuilding after golden failure`; the cause is only in a worker's log: `agents[0].edges[0].to: unknown node "nowhere"` |
| 6 | `6-bad-image-digest.yaml` | a Harness whose image digest does not exist | `Ready=False`, `ActorTemplateRetrying: golden build failed (GoldenActorCrashed): could not pull image …@sha256:0000…, retry 2 at …` · `kubectl -n kagent describe agent zz-drill-digest` |
| 7 | `7-failed-sync.yaml` | an ArgoCD Application that asks for a Git revision that does not exist | sync status `Unknown`, condition `ComparisonError: … unable to resolve 'v0.0.0-no-such-tag' to a commit SHA: revision not found` · `kubectl -n argocd describe application zz-drill-sync` |
| 8 | no file: kill a worker during a turn | the worker pod that hosts the Actor is deleted | the client gets `server closed the stream without sending trailers`; `kubectl ate get actors -a kagent` shows `ACTOR_STATE_CRASHED`; a new worker pod is Running 25 s later; the next turn on that Session fails with `resource conflict` |

How to run one, from `course/platform`:

```bash
kubectl apply -f ../Day4/labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
kubectl -n kagent get agent zz-drill-model -o jsonpath='{range .status.conditions[*]}{.type}={.status}  {.reason}: {.message}{"\n"}{end}'
kubectl delete -f ../Day4/labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
```

For drill 4, send one turn and read its trace:

```bash
SID=$(task -s session-new AGENT=zz-drill-wrongkey); task -s chat SESSION=$SID TASK="Say hello"
../Day4/demos/D1-linked-trace/trace.sh $SID        # or Phoenix, project kagent, tab Sessions
```

For drill 5, wait about a minute, then read the workers' log:

```bash
kubectl -n kagent logs deploy/kagent-default --all-pods --all-containers --since=10m | grep zz-drill-document | grep 'unknown node'
```

For drill 8, start a long turn, find the worker that hosts its Actor and delete that pod. Use a Session of your own and do not delete a worker that hosts somebody else's Actor:

```bash
SID=$(task -s session-new AGENT=k8s-agent)
task -s chat SESSION=$SID TASK="Describe every namespace of this cluster one by one, then summarise." &
kubectl ate get actors -a kagent | grep session-$SID          # the column WORKER POD
kubectl -n kagent delete pod <that worker pod>
```

What we saw after it: reverting the Actor (`kubectl ate revert actor session-$SID -a kagent`) put it back to `ACTOR_STATE_SUSPENDED`, but the Session still refused a turn with `resource conflict`, and a plain delete was refused ("work is active or pending"). The way out that worked: `./bootstrap/kagent-cli.sh agent session delete $SID --force`, then a new Session, which answered at once. The kagent CLI at `v1.0.1` has no command to revert a Session.

**Homework 4.** Run two of the eight (or two of your own), one at a time. For each write one runbook row: symptom, the signal and the command that showed it, cause, fix. Put the table in `homework/hw4/`. Delete the drill objects when you finish: `kubectl delete -f drills/`.

## Prerequisites for the older drills below
L4.1 done, the gateway from Day 1/3 reachable at `agentgateway.agentgateway-system.svc:3000` (adjust the `baseUrl` in [`chaos-agents.yaml`](chaos-agents.yaml)), `kagent-controller` port-forwarded to `:8083` for the CLI, `jq`, `envsubst`.

## More drills, not run on the Platform (do them in order; reset to a healthy state between drills). Drills 7-9 are new platform-level drills: no script exists for them yet

| # | Inject | How |
|---|---|---|
| 1 | Gateway 503, 401, 429, delay | load [`gateway-faults.config.yaml`](gateway-faults.config.yaml) into the gateway, `kubectl apply -f chaos-agents.yaml`, then `./03-inject.sh chaos-503` (then `chaos-401`, `chaos-429`, `chaos-delay`) |
| 2 | Missing model key | `./03-inject.sh missing-key` — the Secret does not exist |
| 3 | Wrong provider key | set a wrong `OPENAI_API_KEY` in the gateway environment, restart the gateway, run `./03-inject.sh default-model-config` |
| 4 | Egress denied | `envsubst < sandbox-egress.yaml \ | kubectl apply -f -`, wait for the template, `kagent sandbox create egress-drill --request-id r1`, `kagent sandbox exec <ID> -- curl -sI https://example.org`. Then add the `egressPolicyRefs` line, re-apply, repeat |
| 5 | Bad image digest | edit a Harness or SandboxTemplate image to a digest that does not exist |
| 6 | Kill a worker | `./04-worker-kill.sh`, delete the worker pod that hosts your actor while a session is open |
| 7 | Failed ArgoCD sync | — |
| 8 | Gate job stays queued | stop the runner pod or use a wrong label; the workflow job waits (L4.2) |
| 9 | Egress wildcard and metadata | — |

For each drill write: the **first** signal you saw, the command that showed it, the fix, and the time to detect.

## Debugging runbook (the table you complete)

Rows marked `documented` come from kagent `v1.0.1` docs/source or Substrate `v1.0.1` docs; everything else is a hypothesis for you to confirm. Condition types `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied` are `observed` in `go/api/v1alpha3/agent_types.go`.

| Symptom | Signal to read | Command | Fix |
|---|---|---|---|
| Agent never becomes ready | `status.conditions`, `desiredRevision` ≠ `latestSuccessfulRevision` | `kubectl -n kagent get agent X -o yaml` · `kubectl describe agent X` | read the first condition with `status: "False"`; its `reason` says which input is wrong |
| `ResolvedRefs=False`, reason `APIKeySecretNotFound` (or `...KeyNotFound`) | ModelConfig / Agent reference failure | `kubectl -n kagent describe modelconfig M` | create the Secret and key named in `apiKeySecret` / `apiKeySecretKey` |
| Reason `WorkerPoolNotFound` or `RevisionInvalid`; no ActorTemplate is made | Agent condition | `kubectl get workerpools -A` | point `harness.spec.substrate.workerPoolRef` at an existing pool with a supported sandbox class |
| `Ready=False`, reason `RuntimePreparationFailed` | Agent status with a safe error code; raw backend text is **not** copied | — | fix the prerequisite (Substrate, database); the controller retries with 1–30 s backoff and clears the failure when it recovers |
| `Ready=False`, reason `ActorTemplateRetrying` (golden snapshot failed) | Agent condition; message may say `could not pull image <ref>` | `kubectl describe agent X`; check the digest with your registry tooling | use a digest-pinned, pullable image; the controller deletes and recreates the ActorTemplate on a schedule |
| Compilation error or immutable template conflict | preparation stops until inputs change | `kubectl describe agent X` | change the offending input; a retry loop will not help |
| Model call returns 401 | span `error.type` on the `chat` span; gateway access log; collector | — | fix the key where it is injected (gateway env or ModelConfig Secret) |
| Model call returns 429 | same signals; response from provider or from `localRateLimit` | same | back off, raise the limit, or route to a second provider (Day 3 L3.1) |
| Model call returns 5xx or hangs | same; duration on `gen_ai.invoke_agent.duration` | same; `time kagent agent invoke ...` | retry with the **same request ID** for lifecycle calls; fix or fail over the provider |
| Tool/HTTP call from an actor gets 403 | HTTP 403 from the egress enforcement point; Agent/SandboxTemplate `EgressPoliciesApplied` | `kubectl get egresspolicy -A`; `kubectl describe agent X` | add an `EgressPolicy` destination (`origin: https://host`) and reference it in `egressPolicyRefs`; use DNS names, not IPs. **Never `*`, and `169.254.169.254/32` stays blocked** |
| Session `FAILED`, operation `REVERT`, reason `RuntimeCrashed` | `GetSession` fields | API / UI Session view | call `RevertSession` again until done (restores the last durable snapshot, fails interrupted turns), or delete the Session and start a new one |
| Lifecycle call returns `ABORTED` | another attempt holds a claim, up to 2 min | retry later | retry the **same** mutation with the same request ID and a fresh deadline |
| `kagent agent session create` re-run makes a new session | no `--request-id` kept | — | always pass and keep `--request-id` |
| Actor not suspending / not waking | suspension happens automatically at turn end (task boundary), not on an idle timer; no explicit Session suspend RPC; `sessions.idleTtl` (7 days) deletes abandoned sessions | Substrate pages in the kagent UI; `kubectl get pods -A \ | grep worker` | — |
| No traces at all | telemetry keys not applied or revision not rebuilt | L4.1 `verify.sh` | see L4.1 failure table |

## Checkpoint
A filled runbook with at least six drills (the six original ones, plus any of 7-9), each with: first signal, command, fix, detection time. One drill must be diagnosed **from the trace alone** in your trace store (error type, duration, provider).

## Cleanup
Revert scratch branches and values in Git; `kubectl delete -f chaos-agents.yaml`; `kubectl delete -f sandbox-egress.yaml` (with the image variable set); restore the gateway config and the correct provider key; delete any leftover sessions and sandboxes.

## Sources
agentgateway `v1.8.1` `examples/fault-injection/README.md` (`directResponse.conditional`, `delay.duration`) and `schema/config.md` (`localRateLimit`), read again at the pin on 2026-12-18. kagent `v1.0.1` `docs/architecture/{configuration-and-compilation,egress-policies,sandboxes}.md`, `docs/lifecycle-retries.md`, `go/api/v1alpha3`. Substrate `v1.0.1` `docs/guides/network-egress.md`, read again at the pin on 2026-12-18 (a request denied by policy receives HTTP 403; the link-local range `169.254.0.0/16` is rejected before the policy point). ADR-0009, 0013. Revised 2026-11-27, Europe/Prague. <!-- pin:evidence -->
