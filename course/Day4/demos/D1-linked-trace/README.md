# Day 4, demo 1 — find one linked trace

Ran 2026-12-14 on the Platform with its default trace store, Phoenix. Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder.

In class this demo is a browser: one turn, then the trace in the trace store's UI. The recording shows the same from the terminal:

```bash
SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent); echo $SID
task -s -d ../../../platform chat SESSION=$SID TASK="What is 17 plus 25?"
./trace.sh $SID
```

`trace.sh` asks Phoenix for the Session's trace and prints its spans in order. One trace holds the A2A request, `invoke_agent`, the agent's tool discovery, `generate_content`, the gateway's `POST /v1/chat/completions` and the call to the model provider. With Langfuse as the trace store, look for the same Session in its UI; this script reads Phoenix only.
