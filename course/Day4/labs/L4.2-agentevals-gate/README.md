# L4.2 — The eval gate: GitHub Actions on the in-cluster runner

> Українською: [README.uk.md](README.uk.md). Part A ran on 2026-12-13 (the recording in this folder) and again from an empty folder on 2026-12-18 (macOS arm64, Python 3.15, CLI `0.13.0`): `exit: 0`, then `exit: 1`. Parts B and C were not run and need a runner the Platform does not have. Draft revised 2026-11-27 to ADR-0011, 0015, 0016.

> **Update 2026-12-18.** The Platform's default trace store is Phoenix, and it has no in-cluster runner yet: steps 3, 4, 7 and 12 to 14 are a plan. What works today is the offline gate (`./04-offline-demo.sh`, recorded in this folder) and, for scores on live answers, the Phoenix evaluators ([demo D2](../../demos/D2-phoenix-evaluators/README.md)). Where a step names the trace store, Phoenix takes a score as a span annotation (`POST /v1/span_annotations`, no key while sign-in is off; documented, not run here), Langfuse through `POST /api/public/scores`.

**Goal.** Score a recorded agent run against a golden eval set with agentevals, make the exit code fail a **GitHub Actions workflow in your Platform repo** after a regression, on a **self-hosted runner inside your own cluster**, and see the scores in your trace store. Any LLM judge calls models through agentgateway.

> **The workflow is a template.** `agentevals-gate.yml.template` was written for GitHub-hosted runners and trace files committed to a repo. It must be adapted to `runs-on: <your runner label>` and to the traces your Platform already holds. The template repository that would ship it does not exist yet. `01-setup-cli.sh` makes a local venv for Part A only; agentevals itself is already a Platform component, so you do not install it for Part B.

**Recording:** [recording.gif](recording.gif) of `04-offline-demo.sh` on 2026-12-13 (offline; exit 0, then exit 1), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape).

## How the gate works

agentevals reads **recorded OTel telemetry**, not a rerun, so it costs no agent tokens and can be repeated. The eval set is an ADK `EvalSet` JSON file. The eval-set file field is `eval_set_id`; the OTel resource attribute is `agentevals.eval.set.id` (renamed at v0.13.0; the old `agentevals.eval_set_id` is not read). Exit code is `1` if a metric fails or errors.

Where things run: a push to your Platform repo starts the workflow; GitHub dispatches the job to the **runner pod in your cluster**, which can reach the Platform on its own network. GitHub-hosted runners cannot reach a Platform on localhost, and exposing the trace store to the internet was rejected.

Scores: agentevals results are written to the trace store: to Phoenix as span annotations, to Langfuse through `POST /api/public/scores` with one service-account key held in the Platform.

Judge: a judge metric calls a model **through agentgateway**, like every model call. Deterministic metrics need no model and are what the gate should use.

## Prerequisites

- L4.1 done: traces exist, **message content capture is on**, because the eval set compares tool arguments and answers. If you switched capture off, switch it on for this lab.
- A GitHub account with admin on your Platform repo, `gh` authenticated.
- Python >= 3.11 for Part A.

## Steps

### Part A: offline, 20 min (no cluster)
1. `./01-setup-cli.sh` for a local venv with the agentevals CLI at the version in your lock file. Expected: version printed and the `run` help.
2. Clone agentevals at the matching tag and set `AGENTEVALS_SRC`; `./04-offline-demo.sh` — first run `[PASS] tool_trajectory_avg_score 1` and `exit: 0`, second with a renamed tool `[FAIL] … 0`, the expected and the actual tool, and `exit: 1` (ran 2026-12-18). If `pip` in step 1 times out on PyPI, `uv pip install --python .venv-evals/bin/python agentevals-cli==0.13.0` installs the same package.

### Part B: the gate on your Platform, 90 min
3. **Make the runner token by hand.** Create the registration token for your Platform repo in GitHub (repo Settings, Actions, Runners; or the GitHub API through `gh`). Store it **only** in a Kubernetes Secret as the Platform repo documents; never commit it, never paste it in a pull request.
4. **Turn the runner on in Git.** The runner (Actions Runner Controller or a single runner pod) is a Platform component. Enable it through the values file of your Platform repo by pull request; ArgoCD syncs it. Expected: the runner appears as `Idle` in GitHub (Settings, Actions, Runners). If it stays offline, see Failure signals.
5. **Golden run.** Apply [`ops-agent.yaml`](ops-agent.yaml) (edit the MCP server name and tool; its `agentevals.eval.set.id=ops-agent-golden` attribute stays). Check the tool calls and answers, then edit `eval-set.json` to match.
6. **Score golden against itself:** `./03-run-eval.sh traces/golden.jsonl`: expect `exit code: 0`.
7. **Wire the workflow.** Copy `agentevals-gate.yml.template` to `.github/workflows/agentevals-gate.yml` in your Platform repo with `evals/eval-set.json` and `evals/traces/*.jsonl`; set `runs-on` to your runner's label. Push through a pull request. Expected: the job runs **on the runner pod** (`kubectl get pods` in the runner namespace shows it busy) and passes.
8. **Regress.** Change the agent's `systemPrompt` or remove a tool; wait for the revision; capture `candidate.jsonl`; commit it in a pull request. Expected: score below 1.0, exit `1`, the workflow fails and the pull request is blocked if a required check is set.
9. **Scores in the trace store.** Open the trace in your trace store and find the score the run posted. If none appears, check the URL; with Langfuse also the service-account key and whether the organisation accepts scores only through legacy ingestion.
10. **Open the agentevals UI by port-forward.** The UI is reached only by `kubectl port-forward` to the agentevals Service; there is no custom `kagent-ui` image and no ingress. Expected: the UI on localhost.
11. **Judge (optional).** If you add a judge metric, confirm in the gateway's request log and the trace store that the judge's model call went through agentgateway, not directly to the provider. Report it, do not gate on it.

### Part C: the nightly eval as a `ScheduledRun`, 20 min (instructor demo 2b, learner optional)
12. **Read the schedule rules.** `ScheduledRunService` is a kagent API, not a CRD: 5-field cron, `CRON_TZ` allowed, UTC by default, `Local` rejected, `execution_timeout` default 15 min, a manual trigger, and a fresh Session per occurrence (`PROPOSAL-2026-11-22-crosscutting.md` section 3). Do not guess a command.
13. **Schedule the eval prompt.** Create a `ScheduledRun` that sends the same prompt as the golden run to `ops-agent`, in **UTC**, with the local time in a comment, for example `0 2 * * *   # 02:00 UTC = 03:00 Prague in winter`. Fire it once with the manual trigger instead of waiting.
14. **See the result.** Expected: a new Session, a trace in the trace store, and a score for it. The nightly eval reports; it does not block a pull request. Compare it with the push-triggered gate from step 7.
15. **Online monitor (read only).** One slide in the lecture; not a lab step, because it has no release tags.

## Checkpoint

1. Part A shows exit `0` then exit `1`.
2. The workflow ran on the runner in your cluster, failed on the regressed trace and passed on the golden trace.
3. A score is visible in the trace store for the run.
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
| No score in the trace store | — |
| Judge call missing in the gateway log | judge goes straight to the provider: not allowed in this Platform |

## Cleanup

`rm -rf .venv-evals traces result.json`; delete `ops-agent`. Keep the runner (it is a Platform component); remove the workflow on a pull request if you do not want it. Revoke the registration token in GitHub if you made one for the lab only.

## Sources

ADR-0011, 0015, 0016, 0003, 0019. agentevals README, `docs/eval-set-format.md`, `src/agentevals/cli.py`. kagent `v1.0.1` `telemetry.md`. Revised 2026-11-27, Europe/Prague.
