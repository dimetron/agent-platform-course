# Day 4, demo 7 — the eval loop on a workflow Agent

Ran 2026-12-19 on the Platform (an existing cluster, kagent `1.0.2`, trace store Phoenix `23.1.0`). Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder, after the first command below.

The demo shows the hour of hill climbing on the Agent `writer-critics` ([RESULTS.md](../../../harness/workflow-agent/evals/RESULTS.md)) in three steps: the commits of the run, the stored evaluations, and one evaluation live.

Before the recording, make a throwaway Agent from the accepted document (the Platform's own Agent is not touched):

```bash
cd course/harness/workflow-agent/evals
go run . apply -name zz-opt-after -doc ../../../platform/components/agents/workflows/writer-critics.yaml
```

The recording:

```bash
git log --reverse --format='%s' --grep='^eval' -- . | cut -c1-90
go run . show results/round0-tune.json results/round2-tune.json results/round9-tune.json
go run . run -agent zz-opt-after -set tune -parallel 4 | head -6
```

`show` prints one line for each stored evaluation: the baseline, the accepted round, and the accepted document run again. `run` sends the 13 tuning cases to the Agent, reads each reply and its trace from Phoenix, and prints the gate score, the first-pass rate and the cost of a run. The live evaluation runs every case once, so its numbers move more than the stored ones, which are the mean of three repeats.

Clean up:

```bash
go run . delete -name zz-opt-after
```
