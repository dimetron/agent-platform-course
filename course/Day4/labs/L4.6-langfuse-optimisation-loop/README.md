# L4.6 — An optimisation loop with Langfuse: dataset, prompt versions, accept rule, patch

> Українською: [README.uk.md](README.uk.md). Optional homework, about 1 h to read, run and change. Lecture: [Day 4, block 6](../../Lecture.md). Files `dataset.jsonl` and `evaluator.json` are copied from `dimetron/kagent` branch `feat/adk-declarative-workflows`, commit `5e0ffea3`, Apache-2.0; see `NOTICE`. The Go program, `baseline-weak.txt` and `out/` are course code written 2026-12-07.

**What this lab needs: `OBSERVABILITY_PROVIDER=langfuse`.** The program calls Langfuse's REST API (`langfuse.go`) and does not run against Phoenix, the default trace store. On the default Platform you can run it offline (`go test ./...`, `-stub`) and read the recorded run in `out/`. A port to Phoenix is only a proposal: PROPOSAL-2026-12-28-l46-on-phoenix. Everything below is written for Langfuse.

**Goal.** Run a small loop that improves the `instruction` of the `classify` node of the declarative agent from L4.5 ([`llm-router.yaml`](../../../harness/workflow-agent/examples/llm-router.yaml)): it scores the instruction on a Langfuse dataset, asks the model for a revised instruction, keeps the revision only if the acceptance rule holds, stores it as a Langfuse prompt version labelled `candidate`, and writes the patch that would become a pull request. A human promotes and merges.

**Prerequisites.** L4.5; Langfuse at `http://langfuse.localhost:8080` (project `platform`); the model gateway (agentgateway `v1.8.1`, Service `agentgateway-proxy`); Go 1.26 or newer; `kubectl` with context `kind-platform`. The eval gate (Block 2) is not built.

**Recording:** [recording.gif](recording.gif) of this lab's run on 2026-12-13, made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder.

## What the program is

A Go program, standard library only (`go.mod` has no dependencies), about 1100 lines with tests.

| File | Does |
|---|---|
| `main.go` | flags, the loop, the report |
| `loop.go` | dataset loading, the deterministic split, the scorer, the acceptance rule, the proposer prompt |
| `langfuse.go` | Langfuse REST + OTLP client (`Recorder`); counts the HTTP status of every endpoint; never prints a key or a response body |
| `model.go` | gateway client (OpenAI-compatible `POST /v1/chat/completions`) and the call cap |
| `yamlpatch.go` | reads and replaces the `instruction: \ | ` block of one node; writes a unified diff |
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

Rule 2 is the "no approved passing case may regress" policy of Langfuse's CI guide, applied to the held-out part. The rule is code in `Decide` and is tested.

## Guard rails

- **Held-out split.** The optimiser sees only tuning failures; acceptance also looks at items it never saw. 10 items are a demonstration size, not evidence: a real loop needs many more labelled items. Run-to-run noise is real: see the evidence table.
- **Call cap.** Enforced in code (`Capped`), not by convention. Rate-limit the optimiser's route at agentgateway as well.
- **A human promotes.** The loop only ever sets `candidate`; moving `production` is a person's action in Langfuse. The production source stays the YAML in Git; the agent does not read Langfuse prompts.
- **A pull request and an eval gate** sit between the patch and the Platform: the patch is a file; a person opens the PR; the gate (Block 2, not built) must pass; a person merges. ArgoCD syncs after merge; on kagent `v1.0.1` the document is baked into the `byo` image, so a merge also means a new image and digest.

**What "auto" means.** Automatic: running the dataset, scoring, proposing, comparing, storing the version, writing the patch. Manual: curating the dataset and the `expected` labels (two are disputable: "Tell me a story" is labelled `statement`, "Can you explain how a Kubernetes controller works" has no `?` and is labelled `question`), choosing the scorer, the budget and the rule, promoting `candidate`, opening, reviewing and merging the PR, the eval gate. The program never edits the cluster, the `production` label, or git.

## What ran (2026-12-07)

Full console output: [`out/run-2026-12-07.txt`](out/run-2026-12-07.txt) (checked: no key in it). Patch of the demonstration run: [`out/llm-router.demo.patch`](out/llm-router.demo.patch), which `git apply --check` accepts against `llm-router.yaml`.

| Run | Round | Tuning | Held-out | Decision | Model calls |
|---|---|---|---|---|---|
| Production baseline (the YAML's instruction) | baseline | 7/7 | 3/3 | nothing to fix, loop stops, no patch | 10 |
| Demonstration baseline "Classify the message." | baseline | 0/7 | 0/3 |  | 10 |
|  | round 1 | 7/7 | 2/3 | ACCEPT: tuning 0 to 7, held-out 0 to 2, no held-out regression | 21 |

The demonstration baseline is deliberately weak and is **not** the Platform's instruction. The accepted candidate (prompt `llm-router/classify-demo` version 3, label `candidate`) still got "Tell me a story" wrong (`question`), which is the disputable label above. The same command run minutes earlier, with the same code but a longer console print, gave round 1 a candidate with 7/7 and 3/3 (10/10): `gpt-oss:120b` at temperature 0 through the gateway is not deterministic, so one run is an example, not a measurement. That earlier run's traces, runs and prompt version are also in the Langfuse project.

## Exercises

1. Read `out/run-2026-12-07.txt`. Which of the two baselines gives the loop work to do, and why does the first stop in round 1?
2. Change the held-out choice (`Split`) so "Tell me a story" is a tuning item. Does the proposer fix it? Does the rule still accept?
3. Add a fourth guard to `Decide`: no tuning item that was correct may regress. What does it cost in accepted candidates?
4. Replace the scorer with the judge in `evaluator.json` through your Langfuse LLM connection.

## Sources (read 2026-12-07)

https://langfuse.com/docs/prompt-management/get-started.md · https://langfuse.com/docs/evaluation/experiments/datasets.md · https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md · https://langfuse.com/docs/evaluation/experiments/data-model.md · https://langfuse.com/docs/opentelemetry/get-started · https://cloud.langfuse.com/generated/api/openapi.yml (the cloud spec, not the `4.88.0` instance).

## Files

`main.go`, `loop.go`, `langfuse.go`, `model.go`, `yamlpatch.go`, `stub.go`, `loop_test.go`, `go.mod`, `baseline-weak.txt`, `dataset.jsonl` and `evaluator.json` (copied unchanged), `NOTICE`, `out/run-2026-12-07.txt`, `out/llm-router.demo.patch`.
