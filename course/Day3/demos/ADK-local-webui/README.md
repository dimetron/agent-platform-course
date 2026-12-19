# Demo — a writer and three parallel critics in a loop, in the ADK web UI on your machine

Day 3, beside section 4d (ADK Workflows). ADK Go `v2.9.1`, Go `1.27.5`. Ran 2026-12-17 on macOS arm64 with the Platform's model; Ukrainian: [README.uk.md](README.uk.md).

ADK Go has the development web UI inside the program: no image, no Harness, no deploy. You change the code, start it again and read every event, state change and trace in the browser.

```
START → topic ─WRITE─→ writer ─┬→ critic_clarity ──┐
          │              ↑     ├→ critic_accuracy ─┼→ gather → decide ─DONE────→ publish
          └─ASK─→ ask    │     └→ critic_style ────┘            ├─GIVE_UP─→ give_up
                         └───────────────REVISE─────────────────┘
```

The agent first asks what the story should be about; every later message is the topic of a story. The writer drafts it and three critics read the draft at the same time: clarity, accuracy, style. `gather` waits for all three, and `decide` counts the approvals. With fewer than three, the notes go back to the writer. A story is published only when all three critics approve; after five drafts without that, the agent hands the decision to a person. It writes and answers in Ukrainian.

The writer and the critics are LLM agents; the other nodes are plain Go. It is the declarative workflow [`writer-critics`](../../../platform/components/agents/workflows/writer-critics.yaml) of the Platform, written in Go. Two differences: the Go version asks for the topic first, and the YAML also publishes at the turn limit, when not every critic has approved. See also the patterns [B2](../../../adk/patterns/b2_fan_out_gather/README.en.md) and [D1](../../../adk/patterns/d1_review_critique/README.en.md).

## Run

Needs Go and [Task](https://taskfile.dev). `task web` also needs `kubectl` and a running Platform.

```bash
task web            # the Platform's model through agentgateway
task web:offline    # a scripted model: no cluster, no key
```

Open <http://localhost:8090/ui/> (or `task open` in a second terminal). Ctrl-C stops the server and the port-forward. `task console` runs the same agent in the terminal; `task test` runs the tests offline.

`task web` opens a port-forward to agentgateway and reads the model name and a **virtual key** of the gateway from the cluster. The provider key stays in the gateway.

## Show

1. Send `Привіт`. The agent asks: `Привіт! Про що написати історію?`
2. Send a topic: `Про інженера, який уперше запустив AI-агента в production`. Each draft is another round of four model calls; a story with three drafts took 26 seconds.
3. **Events:** a draft, three answers (`APPROVE` or `REVISE: …`), `gather`, `decide`, and the next draft. At the end: `Усі три критики схвалили чернетку …`.
4. The **State** tab: `topic`, `draft`, `drafts_reviewed`.
5. **Traces:** the three critics overlap in time; `decide` starts after the slowest one.
6. Open [`writer-critics.yaml`](../../../platform/components/agents/workflows/writer-critics.yaml) beside `main.go`: the same graph as data and as code.

What to say:

- The model gives opinions, plain Go decides. An answer that does not start with `APPROVE` counts as a refusal.
- The limit of five drafts is in the code, not in a prompt: ADK accepts a loop with a route and does not limit it.
- The critics do not see each other, and three critics take as long as the slowest one, not the sum.
- The writer gets the rules of all critics with the notes, so that a fix for one does not break another's rule.
- This is a development tool: no sign-in, sessions in memory, only on `127.0.0.1`. On the Platform the same agent runs as a `byo` Harness ([L2.3](../../../Day2/labs/L2.3-byo-harness-adk-go/README.md)).

## The command behind the task

```bash
go run . web -port 8090 \
  api -webui_address localhost:8090 -include_debug_api \
  webui -api_server_address http://localhost:8090/api
```

The default port is 8080, which the Platform already uses. With another port you must name it three times, because the browser calls the API itself. `-include_debug_api` fills the Traces and graph panels; without it they stay empty. Never set it in production.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `Port 8081 is in use` | `GATEWAY_PORT=8082 task web` |
| `bind: address already in use` | `PORT=9000 task web` |
| `The Platform on kind-platform does not answer` | start the Platform, or `CLUSTER=<name> task web`, or `task web:offline` |
| the graph panel shows four agents without arrows | expected: in ADK Go it draws the agents, not the workflow edges; use **Traces** |
| an empty last event after the answer | expected: it marks the end of the node `publish` |
