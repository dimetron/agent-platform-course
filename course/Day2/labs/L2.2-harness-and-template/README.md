# L2.2 A custom Harness and a shared AgentTemplate; sessions pinned to revisions

> — kagent v1.0.1 / agentgateway v1.8.1 (revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).

## Goal

1. Create a **Harness** (platform-owned: kagent runtime with compaction, its own WorkerPool).
2. Create one **AgentTemplate** (author-owned: behaviour) and use it from **two Agents**.
3. Edit the template and prove that existing **Sessions stay pinned** to the revision they were created on, while new Sessions get the new one.

## Prerequisites

Day 2 start state; `jq`; the kagent CLI. `default-model-config` must work (the Responses API for `gpt-5-mini` on the Platform).

## Files

| File | What it is |
|---|---|
| `create-workerpool.sh` | copies `kagent-default` into a second pool `day2-pool` |
| `harness-day2.yaml` | `Harness` `day2-kagent`: `kagent.compaction`, own `workerPoolRef` |
| `agenttemplate.yaml` | `AgentTemplate` `support-persona` (prompt ends replies with `[v1]`) |
| `agents.yaml` | Agents `support-a` and `support-b`, both `template.ref: support-persona` |
| `pin-revisions.sh` | edit the template, compare Agent revisions and Session `preparedRevision` |

All YAML decodes strictly into the kagent v1.0.1 Go types (`observed locally`, 2026-11-15, scratch test). CEL rules and admission were **not** exercised.

## Steps

### 1. A second WorkerPool

```bash
./create-workerpool.sh
```

**Expected:** `kubectl get workerpools.ate.dev -n kagent` lists `kagent-default` and `day2-pool`. A WorkerPool is platform capacity, not an Agent property; a Harness points at one by name.

### 2. The Harness

```bash
kubectl apply -f harness-day2.yaml
kubectl get harness day2-kagent -n kagent -o yaml | sed -n '/^spec:/,$p'
```

A Harness has **no status** in v1.0.1: readiness shows on each Agent that uses it. Compaction needs at least one strategy; `compactionInterval: 3` summarizes every three completed user invocations. The CRD rejects `tokenThreshold` without `eventRetentionSize` and `overlapSize` without `compactionInterval`.

Memory (`kagent.memory.modelConfigRef`, an embedding ModelConfig) is commented out in the file. Try it only if you bring your own database.

### 3. Template and two Agents

```bash
kubectl apply -f agenttemplate.yaml -f agents.yaml
kubectl wait --for=condition=Ready agent/support-a agent/support-b -n kagent --timeout=420s
```

Each Agent gets **its own** revision, ActorTemplate and golden snapshot, even though the template is shared (the Agent pairs them). Compare:

```bash
for a in support-a support-b; do
  kubectl get agent $a -n kagent -o jsonpath="$a {.status.latestSuccessfulRevision}{\"\n\"}"
done
```

**Expected:** two Ready Agents, two revision IDs (they can differ because the Agent identity is part of the revision `[inferred]`).

### 4. Edit the template; watch the pins

```bash
./pin-revisions.sh
```

The script creates Session S1 on `support-a`, patches the template prompt from `[v1]` to `[v2]`, waits for both Agents to finish a new revision, creates S2, and prints `preparedRevision` for both Sessions.

**Expected (shape):**

```text
== before the edit
support-a latestSuccessfulRevision: R1
session S1 (...) preparedRevision: R1
== edit the shared AgentTemplate ...
support-a latestSuccessfulRevision: R2
support-b latestSuccessfulRevision: R2'
== S1 is still pinned; a new session S2 gets the new revision
S1 preparedRevision: R1
S2 (...) preparedRevision: R2
```

Then ask both: `kagent agent invoke --session <S1> --task "say hi" -n kagent` should end with `[v1]`; S2 with `[v2]`. The model may ignore the marker; that is a model result, not a platform result.

### 5. Break it on purpose

Patch the template with a bad reference, for example `modelConfig: {name: does-not-exist}`:

```bash
kubectl patch agenttemplate support-persona -n kagent --type merge -p '{"spec":{"modelConfig":{"name":"does-not-exist"}}}'
kubectl get agent support-a -n kagent -o jsonpath='{.status.latestSuccessfulRevision}{" desired="}{.status.desiredRevision}{"\n"}{range .status.conditions[*]}{.type}={.status} {.reason}{"\n"}{end}'
```

**Expected:** `desiredRevision` empty, `latestSuccessfulRevision` still the old one, a failing condition. A failed compile keeps the previous successful revision available for **new** Sessions. Restore the template afterwards.

## Checkpoint

- You can show two Agents with one `template.ref` and one `harnessRef`.
- S1 `preparedRevision` != S2 `preparedRevision`, and S1's value did not change after the edit.
- You can explain why a failed edit does not break existing Sessions.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `harness ... workerPoolRef not found` / Agent `WorkerPoolNotFound` | `day2-pool` missing or in another namespace; `workerPoolRef` is namespace-local |
| Agents stay not Ready on `day2-pool` | — |
| Compaction rejected on apply | at least one strategy is required; see the CEL messages |
| `kagent agent session get -o json` has no `.session.preparedRevision` | — |
| Revision did not change after the patch | the controller still compiling: wait; read `observedGeneration` on the Agent |
