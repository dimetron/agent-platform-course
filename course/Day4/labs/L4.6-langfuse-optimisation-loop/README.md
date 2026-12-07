# L4.6 — An optimisation loop with Langfuse: dataset, prompt versions, accept rule, patch

> Українською: [README.uk.md](README.uk.md). **Status: PARTLY TESTED 2026-12-07 (the loop ran once from the host against the live Platform); the GitOps half is UNTESTED.** Optional homework, about 1 h to read, run and change. Lecture: [Day 4, block 6](../../Lecture.md). Files `dataset.jsonl` and `evaluator.json` are copied from `dimetron/kagent` branch `feat/adk-declarative-workflows`, commit `5e0ffea3`, Apache-2.0; see `NOTICE`. The Go program, `baseline-weak.txt` and `out/` are course code written 2026-12-07.

**Goal.** Run a small loop that improves the `instruction` of the `classify` node of the declarative agent from L4.5 ([`llm-router.yaml`](../../../harness/workflow-agent/examples/llm-router.yaml)): it scores the instruction on a Langfuse dataset, asks the model for a revised instruction, keeps the revision only if the acceptance rule holds, stores it as a Langfuse prompt version labelled `candidate`, and writes the patch that would become a pull request. A human promotes and merges.

**Prerequisites.** L4.5; Langfuse at `http://langfuse.localhost:8080` (project `platform`); the model gateway (agentgateway `v1.8.1`, Service `agentgateway-proxy`); Go 1.26 or newer; `kubectl` with context `kind-platform`. The eval gate (Block 2) is not built.

## What the program is

A Go program, standard library only (`go.mod` has no dependencies), about 1100 lines with tests.

| File | Does |
|---|---|
| `main.go` | flags, the loop, the report |
| `loop.go` | dataset loading, the deterministic split, the scorer, the acceptance rule, the proposer prompt |
| `langfuse.go` | Langfuse REST + OTLP client (`Recorder`); counts the HTTP status of every endpoint; never prints a key or a response body |
| `model.go` | gateway client (OpenAI-compatible `POST /v1/chat/completions`) and the call cap |
| `yamlpatch.go` | reads and replaces the `instruction: \|` block of one node; writes a unified diff |
| `stub.go`, `loop_test.go` | an offline fake model and the tests |

The steps of one run:

1. **Seed.** The `classify` instruction from `llm-router.yaml` becomes the Langfuse prompt `llm-router/classify`, label `production`, if it does not exist.
2. **Dataset.** `dataset.jsonl` becomes the Langfuse dataset `llm-router-classify` (`expected` becomes `expectedOutput`). The 10 items are split **deterministically**: inside each label the items are ordered by `sha256(input)` and the first is held out, so 3 are held out (one per label) and 7 are for tuning.
3. **Evaluate.** For each item the instruction is the system message and the item's text is the user message. Score: exact match of the normalised reply (lowercase, surrounding punctuation stripped) with `expected`. This is a **deterministic scorer**; the LLM-as-judge in `evaluator.json` was **not** used (a chatty reply is simply wrong, which is what the router's CEL node would also see). Each run goes to Langfuse as a dataset run: one OTLP trace per item, one dataset run item linking item and trace, one `exact_match` score per item, one `exact_match_rate` score on the run.
4. **Propose.** The model gets the current instruction and the **tuning** items it got wrong (message, expected, got), and returns one revised instruction. The held-out items are never shown to it.
5. **Decide** by the acceptance rule below.
6. **On accept**, the proposal's prompt version gets the label `candidate` (never `production`) and `out/<patch>` is written: a unified diff that changes the `instruction` of node `classify` in `llm-router.yaml`. Nothing is committed and no pull request is opened.
7. **Report:** scores per round, accepted or rejected and why, calls used, Langfuse links, the HTTP status of each endpoint.

## Run it

Offline first (fake model, nothing written anywhere):

```sh
cd course/Day4/labs/L4.6-langfuse-optimisation-loop
go vet ./... && go test ./...
go run . -stub -baseline-file baseline-weak.txt -out /tmp/l46-stub
```

Against the Platform. The keys are read from the cluster Secret into the environment of this shell; never echo them and never write them to a file:

```sh
kubectl --context kind-platform port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80 &
export LANGFUSE_PUBLIC_KEY=$(kubectl --context kind-platform -n langfuse get secret langfuse-init -o jsonpath='{.data.public-key}' | base64 -d)
export LANGFUSE_SECRET_KEY=$(kubectl --context kind-platform -n langfuse get secret langfuse-init -o jsonpath='{.data.secret-key}' | base64 -d)

go run .                                                                        # the real baseline
go run . -baseline-file baseline-weak.txt -patch-name llm-router.demo.patch     # demonstration baseline

kill %1                                                                         # stop the port-forward
```

| Flag / env | Default | Meaning |
|---|---|---|
| `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY` | none, required | project keys; the program exits without them unless `-stub` |
| `LANGFUSE_HOST`, `LANGFUSE_PROJECT` | `http://langfuse.localhost:8080`, `platform` | Langfuse URL, project id (for links) |
| `GATEWAY_URL`, `MODEL` | `http://localhost:18080`, `gpt-oss:120b` | model gateway (the port-forward above) and model name |
| `-rounds` | 3 | maximum proposal rounds, one candidate each |
| `-max-calls` | 80 | **hard cap** on model calls (every attempt counts, retries too); a run with the defaults needs at most 10 + 3 x 11 = 43 |
| `-baseline-file` | none | a text file used as baseline instead of the YAML's; the prompt is then stored as `llm-router/classify-demo`, so a demonstration never touches the real prompt |
| `-patch-name`, `-out` | `llm-router.patch`, `out` | where the patch goes |
| `-stub` | off | offline fake model; `go test` uses the same |

## The acceptance rule

Keep a candidate **only if** all three hold, otherwise keep the current version:

1. the **tuning** score rises strictly (a tie is a reject);
2. **no held-out item** that was correct with the current instruction is wrong with the candidate;
3. the **held-out** score does not drop.

Rule 2 is the "no approved passing case may regress" policy of Langfuse's CI guide (`documented`, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, read 2026-12-07), applied to the held-out part. The rule is code in `Decide` and is tested.

## Guard rails

- **Held-out split.** The optimiser sees only tuning failures; acceptance also looks at items it never saw. 10 items are a demonstration size, not evidence: a real loop needs many more labelled items (`inferred`). Run-to-run noise is real: see the evidence table.
- **Call cap.** Enforced in code (`Capped`), not by convention. Rate-limit the optimiser's route at agentgateway as well.
- **A human promotes.** The loop only ever sets `candidate`; moving `production` is a person's action in Langfuse. The production source stays the YAML in Git; the agent does not read Langfuse prompts.
- **A pull request and an eval gate** sit between the patch and the Platform: the patch is a file; a person opens the PR; the gate (Block 2, not built) must pass; a person merges. ArgoCD syncs after merge; on kagent `v1.0.1` the document is baked into the `byo` image, so a merge also means a new image and digest.

**What "auto" means.** Automatic: running the dataset, scoring, proposing, comparing, storing the version, writing the patch. Manual: curating the dataset and the `expected` labels (two are disputable: "Tell me a story" is labelled `statement`, "Can you explain how a Kubernetes controller works" has no `?` and is labelled `question`), choosing the scorer, the budget and the rule, promoting `candidate`, opening, reviewing and merging the PR, the eval gate. The program never edits the cluster, the `production` label, or git.

## What ran (2026-12-07)

Full console output: [`out/run-2026-12-07.txt`](out/run-2026-12-07.txt) (checked: no key in it). Patch of the demonstration run: [`out/llm-router.demo.patch`](out/llm-router.demo.patch), which `git apply --check` accepts against `llm-router.yaml`.

| Run | Round | Tuning | Held-out | Decision | Model calls |
|---|---|---|---|---|---|
| Production baseline (the YAML's instruction) | baseline | 7/7 | 3/3 | nothing to fix, loop stops, no patch | 10 |
| Demonstration baseline "Classify the message." | baseline | 0/7 | 0/3 | | 10 |
| | round 1 | 7/7 | 2/3 | ACCEPT: tuning 0 to 7, held-out 0 to 2, no held-out regression | 21 |

The demonstration baseline is deliberately weak and is **not** the Platform's instruction. The accepted candidate (prompt `llm-router/classify-demo` version 3, label `candidate`) still got "Tell me a story" wrong (`question`), which is the disputable label above. The same command run minutes earlier, with the same code but a longer console print, gave round 1 a candidate with 7/7 and 3/3 (10/10): `gpt-oss:120b` at temperature 0 through the gateway is not deterministic, so one run is an example, not a measurement. That earlier run's traces, runs and prompt version are also in the Langfuse project.

## Evidence

All `observed` rows: `observed 2026-12-07 on kind platform, macOS arm64, Ollama Cloud gpt-oss:120b through agentgateway v1.8.1, Langfuse 4.88.0`.

| Row | Result | Label |
|---|---|---|
| `go vet ./... && go test ./...` (offline, stub) | passes | observed 2026-12-07, macOS arm64, Go 1.27.4 |
| Baseline scored through the gateway | 10/10, 10 calls | observed (as above) |
| Loop from the weak baseline: one proposal, accepted | 0/10 to 10/10 in the first run, 0/10 to 9/10 in the recorded run; 21 calls | observed (as above) |
| Call cap, split and acceptance rule | in code, covered by unit tests | observed (offline) |
| Patch file applies to `llm-router.yaml` | `git apply --check` passes | observed |
| `POST /api/public/v2/datasets`, `POST /api/public/dataset-items` | HTTP 200 | observed |
| `POST /api/public/v2/prompts` (new version, with label) | HTTP 201 | observed |
| `GET /api/public/v2/prompts/{name}?label=production` | 200 when the prompt exists, 404 before the first seed | observed |
| `PATCH /api/public/v2/prompts/{name}/versions/{v}` (`newLabels`) | HTTP 200 | observed |
| `POST /api/public/otel/v1/traces` (one trace per item, header `x-langfuse-ingestion-version: 4`) | HTTP 200 (accepted; the trace pages were not opened) | observed |
| `POST /api/public/dataset-run-items` | HTTP 200, returns `datasetRunId` (so a REST call does create an experiment run; the earlier note that none exists is wrong for this instance) | observed |
| `POST /api/public/scores` (per trace, and per `datasetRunId`) | HTTP 200 | observed |
| `GET /api/public/datasets/{name}/runs/{run}`, `GET /api/public/dataset-run-items`, `GET /api/public/v2/scores` | HTTP 404 "not available in events_only mode" | observed: runs and scores can be written but not read back over REST here |
| `GET /api/public/v2/observations` | HTTP 200 (lists the gateway's spans) | observed |
| `DELETE /api/public/v2/prompts/{name}` | HTTP 204; `DELETE /api/public/v2/datasets/{name}` HTTP 405 (a probe dataset `probe-llm-router` stays in the project) | observed |
| Dataset, run and prompt pages in the Langfuse UI (links in the console output), per-item scores shown in the run view | links built from the returned ids; **not opened** | not run |
| LLM-as-judge from `evaluator.json` (`POST /api/public/v2/evaluators`) | not used | not run |
| Pull request opened, ArgoCD sync, new `byo` image | not run | UNTESTED |
| Eval gate on the pull request | not built | UNTESTED |
| The declarative agent loading the new instruction and answering better | not run | UNTESTED |
| Agent-runtime spans of the declarative agent in Langfuse | 0 seen on 2026-12-07 for a gateway-only chat, cause unknown; the program's traces are its own and carry only the model call | `[UNVERIFIED]` |

## Exercises

1. Read `out/run-2026-12-07.txt`. Which of the two baselines gives the loop work to do, and why does the first stop in round 1?
2. Change the held-out choice (`Split`) so "Tell me a story" is a tuning item. Does the proposer fix it? Does the rule still accept?
3. Add a fourth guard to `Decide`: no tuning item that was correct may regress. What does it cost in accepted candidates?
4. Replace the scorer with the judge in `evaluator.json` through your Langfuse LLM connection (the connection's fit with agentgateway is `[UNVERIFIED]`).

## Sources (read 2026-12-07)

https://langfuse.com/docs/prompt-management/get-started.md · https://langfuse.com/docs/evaluation/experiments/datasets.md · https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md · https://langfuse.com/docs/evaluation/experiments/data-model.md · https://langfuse.com/docs/opentelemetry/get-started · https://cloud.langfuse.com/generated/api/openapi.yml (the cloud spec, not the `4.88.0` instance).

## Files

`main.go`, `loop.go`, `langfuse.go`, `model.go`, `yamlpatch.go`, `stub.go`, `loop_test.go`, `go.mod`, `baseline-weak.txt`, `dataset.jsonl` and `evaluator.json` (copied unchanged), `NOTICE`, `out/run-2026-12-07.txt`, `out/llm-router.demo.patch`.
