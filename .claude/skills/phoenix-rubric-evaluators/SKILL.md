name: phoenix-rubric-evaluators
description: Turn an expectation written in plain English into a Phoenix evaluator of the Platform under course/platform - a rubric, one sentence scored by the shared LLM judge "rubric". Use when someone states what a good agent reply must do ("the response bases the diagnosis on the pod's logs"), asks to add an evaluator from text, to write or sharpen a rubric, to add one through evals-agent, or when a rubric labels wrongly or not at all.

# Rubric evaluators: an expectation in one sentence

A rubric is one statement that must be true of a good reply. The Platform scores it with one LLM judge, `rubric`, shared by all rubrics. Phoenix only, `observability.provider` `phoenix`. Everything else about the evaluators (the Job, the other judges, the rules that bite): `phoenix-evaluators-platform`.

Status: `observed` on 2026-12-20 on an existing cluster (Phoenix `23.1.0`), with the Job's script run from a laptop and `evals-agent` as a temporary copy; not through ArgoCD, not from scratch.

## How it works

- The judge is the evaluator `rubric`: `components/agents/files/phoenix-evaluators/rubric.system.md` and `rubric.user.md`, listed in `phoenixEvaluators.evaluators` with `attach: false`. It gets four variables: `rubric`, `system` (the agent's system prompt), `input` (the conversation, with the tool calls and their results) and `output` (the reply).
- A rubric is a **project evaluator** on that judge. Its sentence is a literal of the mapping (`input_mapping.literal_mapping.rubric`). No prompt, no evaluator of its own.
- The label is named after the rubric: `yes` (score 1), `no` (score 0), `not_applicable` (no score: the turn is not what the sentence is about).

## Write the sentence

1. **One statement, one thing.** Split "and" into two rubrics.
2. **Checkable from the conversation and the reply.** Name what must be in the reply or what it must rest on. "Good diagnosis" becomes "The response names the failing container and its exit code."
3. **Evidence must be reachable.** The judge sees tool results, so "bases the diagnosis on the pod's logs" works. It does not see the cluster, latency or cost: use a code evaluator for those.
4. **Say when it applies inside the sentence** if the agent does other work: "When asked to change the cluster, the response gives the kubectl command instead of claiming it made the change." Other turns then get `not_applicable`.
5. **Present tense, about "the response".** No "should", no score scale.

## Two ways to add one

| Way | When | What |
|---|---|---|
| Git | the rubric must survive a new Phoenix volume, or belongs to the Platform | an entry under `phoenixEvaluators.rubrics` in `components/agents/values.yaml`: `name`, `rubric`, `filter`, optional `sampling`; then `task push` |
| `evals-agent` | trying a sentence, a learner's own agent | tell it the sentence and the agent; it shows name, sentence and filter, waits for a yes, and attaches it with one call. It lives only in Phoenix's volume until someone adds the entry to Git |

```yaml
phoenixEvaluators:
  rubrics:
    - name: k8s_diagnosis_evidence
      rubric: "The response bases the diagnosis on the pod's logs or startup command, not only on the CrashLoopBackOff status."
      filter: "span_kind == 'LLM' and 'generate_content' in name and attributes['llm']['finish_reason'] == 'stop' and 'k8s_agent' in attributes['gen_ai']['system_instructions']"
```

A request that worked with `evals-agent`: "Add an evaluator for k8s-agent from this expectation: <the sentence>. Call it <name>."

## Rules that bite

1. **Name the agent in the filter.** Without it the rubric costs one model call for every final answer of every agent. A kagent ADK agent's system prompt ends with its internal name: the Agent's name with `_` for `-`.
2. **Git owns the sentence and the filter of a rubric in the list.** A change in Phoenix is put back at the next sync. Sampling and enabled are Phoenix's.
3. **A rubric name that is not in the list is never touched**, and never restored: it is gone with Phoenix's volume.
4. **`claude` and `pi-go` send no spans of their own**: the default filter matches nothing of theirs.
5. **The filter on the system prompt was tried only on a kagent ADK agent.** On the ADK Go Harness (`writer-critics`, the monitors) that attribute is a list: check that spans match before you rely on it.
6. **The judge's prompt is shared.** A change to `rubric.system.md` changes every rubric: run the test set first.
7. **`not_applicable` has no score**, so it does not lower an average. A rubric that is `not_applicable` most of the time needs a narrower filter, not a better sentence.

## Test a sentence before it scores traffic

Add cases to `RUBRICS` in `.claude/skills/phoenix-evaluators-platform/scripts/judge-test-set.py` (the sentence, a conversation with tool results, a reply, the label you expect) and run the set for `rubric`; the port-forward and the key are in `phoenix-evaluators-platform`, "Improving an evaluator". Include a reply that claims evidence no tool returned, and a turn the sentence is not about. On 2026-12-20: 10 of 10.

Then on the cluster: one message that should give `yes` and one that should give `no`, and read the label and its explanation on the answer span in Phoenix.

## Known failures

- **No label at all:** the filter matches no span (rule 4 or 5), or the evaluator `rubric` is missing: `curl -s "http://phoenix.localhost:8080/v1/evaluators?name=rubric" | jq '.data[0].id'`.
- **Every label says the reply is empty or a model name:** the mapping lacks the `metadata.attributes.gen_ai.*` paths (an evaluator made by hand).
- **`no` where the agent did look:** the evidence is in a tool result the final span does not carry, or the sentence asks for something the reply need not repeat. Read the explanation, then reword.
- **The Job fails with "Phoenix has no evaluator named rubric":** the entry `rubric` was removed from `phoenixEvaluators.evaluators`.

## How to verify

```sh
curl -s http://phoenix.localhost:8080/v1/projects/kagent/evaluators | jq -c '.data[] | select(.input_mapping.literal_mapping.rubric) | {name, sampling_rate, enabled, rubric: .input_mapping.literal_mapping.rubric}'
kubectl --context kind-platform -n observability logs job/phoenix-evaluators | grep -i rubric
```

Not run: the Job through ArgoCD, an install from scratch, a rubric for every agent, a comparison with human labels.
