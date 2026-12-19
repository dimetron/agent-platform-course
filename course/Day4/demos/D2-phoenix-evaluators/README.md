# Day 4, demo 2 — Phoenix scores one turn

Ran 2026-12-18 on the Platform with its default trace store, Phoenix. Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder. Recorded again on 2026-12-19 on the same cluster after its version bumps (kagent `1.0.2`, Phoenix `23.1.0`); the commands and the output are the same.

The Platform installs seven evaluators on the Phoenix project `kagent`: four are code, three are LLM judges. Phoenix runs them on every new span that matches their filter and writes a label on the span. In class this demo is a browser: one turn, then the tab Annotations on the answer span. The recording shows the same from the terminal:

```bash
./evaluators.sh
./sampling.sh 1          # the two judges score every answer
SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent); echo $SID
task -s -d ../../../platform chat SESSION=$SID TASK="How many namespaces does this cluster have?"
./scores.sh $SID
./sampling.sh 0.1        # back to one answer in ten
```

| Script | What it does |
|---|---|
| `evaluators.sh` | lists the evaluators of the project: name, kind, sampling rate, which spans they run on |
| `sampling.sh RATE` | sets the sampling rate of the two judges on agent spans (`answers_question`, `follows_instructions`) |
| `scores.sh SESSION_ID` | prints the scores on the spans of that Session's trace; it waits until the judges have written theirs |

What to expect: `answer_substance` and `session_turn_integrity` are `true` on the final answer, `tool_call_failed` is `false` on the tool call, `model_call_outcome` is `ok` on each model call at the gateway, and with sampling 1 each judge writes `yes` or `no` with an explanation.

A judge makes one model call for every answer it scores. The Platform's default is 0.1, one answer in ten; set it back after the demo. The sampling rate is kept by Phoenix: a sync from Git does not change it.

These scripts read Phoenix only. With Langfuse or Tempo as the trace store there are no evaluators to list.
