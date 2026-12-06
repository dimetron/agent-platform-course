# L4.2 — The eval gate: GitHub Actions on the in-cluster runner

> Українською: [README.uk.md](README.uk.md). **Status: UNTESTED draft, revised 2026-11-27 to ADR-0011, 0015, 0016.** Nothing here was run. Time: about 2 h. agentevals is the version in your lock file; the 2026-11-15 draft read `v0.13.0` (`documented`), `[UNVERIFIED]` against the lock file.

**Goal.** Score a recorded agent run against a golden eval set with agentevals, make the exit code fail a **GitHub Actions workflow in your Platform repo** after a regression, on a **self-hosted runner inside your own cluster** (ADR-0015), and see the scores in your Langfuse (ADR-0016). Any LLM judge calls models through agentgateway.

> **The workflow is a template.** `agentevals-gate.yml.template` was written for GitHub-hosted runners and trace files committed to a repo. It must be adapted to `runs-on: <your runner label>` and to the traces your Platform already holds (adaptation is `[UNVERIFIED]`). The template repository that would ship it does not exist yet. `01-setup-cli.sh` makes a local venv for Part A only; agentevals itself is already a Platform component (ADR-0011), so you do not install it for Part B.

## How the gate works

agentevals reads **recorded OTel telemetry**, not a rerun, so it costs no agent tokens and can be repeated (`documented`, agentevals README). The eval set is an ADK `EvalSet` JSON file. The eval-set file field is `eval_set_id`; the OTel resource attribute is `agentevals.eval.set.id` (renamed at v0.13.0; the old `agentevals.eval_set_id` is not read). Exit code is `1` if a metric fails or errors (`observed`, `cli.py`).

Where things run: a push to your Platform repo starts the workflow; GitHub dispatches the job to the **runner pod in your cluster**, which can reach the Platform on its own network. GitHub-hosted runners cannot reach a Platform on localhost, and exposing Langfuse to the internet was rejected (ADR-0015).

Scores: agentevals results are written to Langfuse through `POST /api/public/scores` with one service-account key held in the Platform (ADR-0016). How agentevals' output is turned into those calls is `[UNVERIFIED]`; if it does not do it itself, add a small step to the workflow that posts the scores with the key from a Kubernetes Secret.

Judge: a judge metric calls a model **through agentgateway**, like every model call (ADR-0016). Pointing agentevals' judge at the gateway is `[UNVERIFIED]`. Deterministic metrics need no model and are what the gate should use.

A paused and resumed turn counts as one only if the resumed `invoke_agent` span links to the starting span, has the same agent name and no input of its own (`documented`); whether kagent's link target is the span agentevals expects is `[UNVERIFIED]`.

## Prerequisites

- L4.1 done: traces exist, **message content capture is on** (ADR-0011), because the eval set compares tool arguments and answers. If you switched capture off, switch it on for this lab.
- A GitHub account with admin on your Platform repo, `gh` authenticated.
- Python >= 3.11 for Part A.

## Steps

### Part A: offline, 20 min (no cluster)
1. `./01-setup-cli.sh` for a local venv with the agentevals CLI at the version in your lock file (the script pins `0.13.0`, `[UNVERIFIED]` against the lock). Expected: version printed and the `run` help.
2. Clone agentevals at the matching tag and set `AGENTEVALS_SRC`; `./04-offline-demo.sh` — first run `exit: 0`, second with a renamed tool `exit: 1` (`[UNVERIFIED]` until run).

### Part B: the gate on your Platform, 90 min
3. **Make the runner token by hand.** Create the registration token for your Platform repo in GitHub (repo Settings, Actions, Runners; or the GitHub API through `gh`). The token type and scopes are `[UNVERIFIED]`. Store it **only** in a Kubernetes Secret as the Platform repo documents (the Secret name is `[UNVERIFIED]`); never commit it, never paste it in a pull request.
4. **Turn the runner on in Git.** The runner (Actions Runner Controller or a single runner pod) is a Platform component (ADR-0015). Enable it through the values file of your Platform repo by pull request; ArgoCD syncs it. Expected: the runner appears as `Idle` in GitHub (Settings, Actions, Runners). If it stays offline, see Failure signals.
5. **Golden run.** Apply [`ops-agent.yaml`](ops-agent.yaml) (edit the MCP server name and tool; its `agentevals.eval.set.id=ops-agent-golden` attribute stays). Capture a trace with [`02-capture-trace.sh`](02-capture-trace.sh) (read it first: `[UNVERIFIED]` against the shared collector's file branch; [`collector-evals-overlay.yaml`](collector-evals-overlay.yaml) is a reference for the old per-lab overlay, not something to apply). Check the tool calls and answers, then edit `eval-set.json` to match.
6. **Score golden against itself:** `./03-run-eval.sh traces/golden.jsonl`: expect `exit code: 0`.
7. **Wire the workflow.** Copy `agentevals-gate.yml.template` to `.github/workflows/agentevals-gate.yml` in your Platform repo with `evals/eval-set.json` and `evals/traces/*.jsonl`; set `runs-on` to your runner's label. Push through a pull request. Expected: the job runs **on the runner pod** (`kubectl get pods` in the runner namespace shows it busy) and passes.
8. **Regress.** Change the agent's `systemPrompt` or remove a tool; wait for the revision; capture `candidate.jsonl`; commit it in a pull request. Expected: score below 1.0, exit `1`, the workflow fails and the pull request is blocked if a required check is set.
9. **Scores in Langfuse.** Open the trace in your Langfuse and find the score the run posted. Expected `[UNVERIFIED]`. If none appears, check the service-account key and whether the organisation accepts scores only through legacy ingestion (`[UNVERIFIED]`, ADR-0016).
10. **Open the agentevals UI by port-forward.** The UI is reached only by `kubectl port-forward` to the agentevals Service (ADR-0019); there is no custom `kagent-ui` image and no ingress. Service name and port are `[UNVERIFIED]`: read them with `kubectl get svc` in the namespace the Platform repo uses. Expected: the UI on localhost.
11. **Judge (optional).** If you add a judge metric, confirm in the gateway access log and Langfuse that the judge's model call went through agentgateway, not directly to the provider. Report it, do not gate on it.

### Part C: the nightly eval as a `ScheduledRun`, 20 min (instructor demo 2b, learner optional)
12. **Read the schedule rules.** `ScheduledRunService` is a kagent API, not a CRD: 5-field cron, `CRON_TZ` allowed, UTC by default, `Local` rejected, `execution_timeout` default 15 min, a manual trigger, and a fresh Session per occurrence (`observed`, source at `v1.0.1`; `PROPOSAL-2026-11-22-crosscutting.md` section 3). How you create one (CLI, UI, API call, or a Platform-repo manifest) is `[UNVERIFIED]`: find it in the `v1.0.1` docs and record what you used. Do not guess a command.
13. **Schedule the eval prompt.** Create a `ScheduledRun` that sends the same prompt as the golden run to `ops-agent`, in **UTC**, with the local time in a comment, for example `0 2 * * *   # 02:00 UTC = 03:00 Prague in winter`. Fire it once with the manual trigger instead of waiting.
14. **See the result.** Expected: a new Session, a trace in Langfuse, and a score for it (`[UNVERIFIED]`: how agentevals picks up that trace). The nightly eval reports; it does not block a pull request. Compare it with the push-triggered gate from step 7.
15. **Online monitor (read only).** One slide in the lecture; not a lab step, because it has no release tags (ADR-0019).

## Checkpoint

1. Part A shows exit `0` then exit `1`.
2. The workflow ran on the runner in your cluster, failed on the regressed trace and passed on the golden trace.
3. A score is visible in Langfuse for the run.
4. One sentence each: why `tool_trajectory_avg_score` is deterministic and why a judge metric is not.
5. (Part C) A `ScheduledRun` fired once, with the Session it created, written in UTC with a local-time comment.

## Failure signals

| Symptom | Likely cause |
|---|---|
| Runner shows offline, job stays queued | token wrong or expired, Secret not mounted, or the pod cannot reach github.com; a Codespace that stopped idle also stops the runner |
| Job picked by nobody | `runs-on` label differs from the runner's |
| Score 0 on a correct run | eval-set tool name or args differ from the trace; compare; try `--trajectory-match-type ANY_ORDER` while debugging |
| "No traces/turns found" | no GenAI spans, or content capture off |
| Trace truncated | over 10 000 spans: the collector TaskStore filter is missing |
| Old attribute ignored | you set `agentevals.eval_set_id`; use `agentevals.eval.set.id` |
| No score in Langfuse | wrong service-account key, wrong URL, or legacy-ingestion-only organisation `[UNVERIFIED]` |
| Judge call missing in the gateway log | judge goes straight to the provider: not allowed in this Platform |

## Evidence table

| Claim | Label before the run | Your result |
|---|---|---|
| Exit code 1 on a failed metric | `observed` (cli.py) | |
| A job runs on the self-hosted runner in the cluster | `documented` (ADR-0015); footprint `[UNVERIFIED]` | |
| `POST /api/public/scores` accepts the run's scores | `documented` (ADR-0016); org setting `[UNVERIFIED]` | |
| Judge model call goes through agentgateway | `documented` (ADR-0016); wiring `[UNVERIFIED]` | |
| Resumed HITL turn scored as one | `[UNVERIFIED]` | |
| `ScheduledRun` creates a fresh Session per run, UTC default | `observed` (source, `v1.0.1`) | |
| agentevals scores the scheduled run's trace | `[UNVERIFIED]` | |
| agentevals UI reachable by port-forward | `documented` (ADR-0019); Service name `[UNVERIFIED]` | |

## Cleanup

`rm -rf .venv-evals traces result.json`; delete `ops-agent`. Keep the runner (it is a Platform component); remove the workflow on a pull request if you do not want it. Revoke the registration token in GitHub if you made one for the lab only.

## Sources

ADR-0011, 0015, 0016, 0003, 0019. agentevals README, `docs/eval-set-format.md`, `src/agentevals/cli.py`. kagent `v1.0.1` `telemetry.md`. Revised 2026-11-27, Europe/Prague.
