# L4.6 — An optimisation loop with Langfuse: dataset, judge, prompt variants, pull request

> Українською: [README.uk.md](README.uk.md). **Status: a DESIGN, UNTESTED, written 2026-12-07 for ADR-0020. The loop does not exist as code and nothing here was run.** Optional homework, about 1 h of reading and paper steps, more if you build pieces. Lecture: [Day 4, block 6](../../Lecture.md). Files `dataset.jsonl` and `evaluator.json` are copied from `dimetron/kagent` branch `feat/adk-declarative-workflows`, commit `5e0ffea3`, Apache-2.0; see `NOTICE`.

**Goal.** Write down, and build as far as your Platform allows, a loop that improves the `instruction` of one node of the declarative agent from L4.5: it scores the agent's traces on a Langfuse dataset with an LLM judge, proposes a revised instruction, tests it, keeps it only if it is better, and opens a pull request that a human reviews.

**Prerequisites.** L4.5 (the document); Langfuse on the Platform at `http://langfuse.localhost:8080` (user `learner@platform.localhost`, `documented` in `course/platform/apps/templates/wave1-7-observability.yaml`); Block 2 for the eval gate (not built yet).

## The loop

1. **Run the agent on the dataset; traces land in Langfuse.** `[UNVERIFIED]`: agent-runtime spans were not seen in Langfuse on 2026-12-07 (0 spans, cause unknown); the gateway's span for each model call was (`observed`).
2. **Score each item with the judge.** `evaluator.json` is an LLM-as-judge named `instruction_following` with a boolean output and one sentence of reasoning. It matches the evaluator schema of `POST /api/public/v2/evaluators` (`documented`). Its `modelConfig` names `provider: google`, `model: gemini-3.8-flash`, which is the upstream author's choice: replace it with a model your Langfuse LLM connection can reach (the connection's fit with agentgateway is `[UNVERIFIED]`).
3. **Keep each instruction as a Langfuse prompt.** One prompt per node; each save is a new version; labels such as `production` and `candidate-a` point at versions (`documented`). The agent does **not** read Langfuse prompts: the production source stays the YAML in Git.
4. **The optimiser reads the failed items and the judge's reasoning, proposes a revised instruction, runs the experiment** through the Langfuse Python or JS/TS SDK (`dataset.run_experiment`); there is no public REST endpoint that creates experiment runs (`documented`).
5. **Accept or reject by the acceptance rule** below.
6. **Open a pull request** that edits the `instruction:` text of that node in the document in the Platform repo. ArgoCD syncs it after merge; on kagent `v1.0.1` the document is baked into the `byo` image, so a merge also means a new image and a new digest.

## The acceptance rule

Keep a variant **only if** (1) the pass rate on the dataset rises, **and** (2) no item that passed with the current instruction fails with the candidate. A tie is a reject. Langfuse's CI guide names rule (2) as a release policy: "No approved passing case may regress" (`documented`, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, read 2026-12-07).

## Guard rails (all three)

- **Held-out items.** Optimise on some items; accept on items the optimiser did not see. The 10 items here (3 questions, 3 exclamations, 4 statements) are a demonstration size, not evidence: a real loop needs many more labelled items (`inferred`).
- **A budget cap in model calls.** Per run: candidates, items per candidate, agent calls plus judge calls. Rate-limit the optimiser's route at agentgateway.
- **A human approves the pull request.** The loop never merges.

**What "auto" means.** Automatic: reading failures, proposing variants, running experiments within the budget, comparing scores, writing the diff, opening the pull request. Manual: curating the dataset and expected values, writing and calibrating the judge, the budget and the acceptance rule, reviewing and merging, any change to the eval gate. The loop never edits the cluster, the dataset, the evaluator or the gate.

## Steps (paper first)

1. **Map the dataset (10 min).** Each line of `dataset.jsonl` has `input` and `expected`. A Langfuse dataset item takes `input` and `expectedOutput` (`documented`); write the mapping (`expected` to `expectedOutput`, `inferred`). Note the two labels a reader may dispute: "Tell me a story" is labelled `statement` (it is an imperative), and "Can you explain how a Kubernetes controller works" has no question mark and is labelled `question`. Decide which labels you would keep.
2. **Read the judge (10 min).** Read `evaluator.json`. Which constraints does it check for the `classify` node and for each branch node? Would it see the node's system instruction in the observation input? That depends on message content capture (on by default in Learner environments, ADR-0011): `[UNVERIFIED]` for this runtime.
3. **Write the acceptance rule and the budget (10 min).** The rule above, plus numbers: candidates per run, items per candidate.
4. **Draw the optimiser as a graph (15 min).** `collect` (tool), `propose` (llm), `evaluate` (tool), `decide` (cel, routes `ACCEPT` and `REJECT`), `open_pr` (tool), `approve` (hitl). Remember the validator rule from L4.5: a branch may not end on a bare `tool` node.
5. **Optional, if your Langfuse is up (30 min).** Create the dataset from the ten lines and the prompt for `classify` in the Langfuse UI; run a prompt experiment from the UI on the dataset (`documented` feature); read the comparison view. Everything in this step is `UNTESTED`.

## An illustrative pull request diff

Written by hand to show the shape of the output. **It is not the result of any run**, and the wording of the instruction is invented for the example:

```diff
       - id: classify
         type: llm
         model: reviewer
         instruction: |
           Classify the user's message into one of three categories:
-          - "question": ends with '?' or asks for information
+          - "question": ends with '?' or asks for information, even without a question mark
           - "exclamation": expresses strong emotion, often ends with '!'
           - "statement": a neutral declarative sentence
```

## Evidence

| Row | Result | Label |
|---|---|---|
| Agent-runtime spans of the declarative agent in Langfuse | not run (0 seen on 2026-12-07 for a gateway-only chat) | `[UNVERIFIED]` |
| Dataset created from `dataset.jsonl` | not run | `UNTESTED` |
| `evaluator.json` created through `POST /api/public/v2/evaluators` | not run | `UNTESTED` |
| Judge reaches a model through agentgateway | not run | `[UNVERIFIED]` |
| Prompt versions and labels for `classify` | not run | `UNTESTED` |
| Experiment run against a candidate Agent over A2A | not run | `UNTESTED` |
| Optimiser workflow (`collect` to `approve`) | not built | `UNTESTED` |
| Acceptance rule applied to a real before/after pair | not run | `UNTESTED` |
| Pull request opened by the loop, eval gate on it | not run (the gate is not built) | `UNTESTED` |

## Sources (read 2026-12-07)

https://langfuse.com/docs/prompt-management/get-started.md · https://langfuse.com/docs/prompt-management/features/prompt-version-control.md · https://langfuse.com/docs/evaluation/experiments/datasets.md · https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk.md · https://langfuse.com/docs/evaluation/experiments/experiments-via-ui.md · https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md · https://langfuse.com/docs/evaluation/experiments/data-model.md · https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge.md · https://cloud.langfuse.com/generated/api/openapi.yml (the cloud spec, version "4", not the `4.88.0` instance). `https://langfuse.com/docs/evaluation/experiments/overview.md` answered 404.

## Files

`dataset.jsonl`, `evaluator.json` (copied unchanged), `NOTICE`.
