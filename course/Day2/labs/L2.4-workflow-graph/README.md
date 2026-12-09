# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> **Part B LLM node run live 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`, one run, through a port-forward to the Platform gateway, model `gpt-oss:120b`; run note): all three routes and the human step worked. Loop and tool node are design.** Part B code added 2026-12-07. Part A below is unchanged and needs no model.
> — kagent v1.0.1 / agentgateway v1.8.1 (revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> No cluster, no model, no network at run time. Go module download needs the network once.
> ADK Go `v2.9.0` since 2026-12-07 (kagent v1.0.1's managed harness links `v2.6.0`; this lab's own code uses `v2.9.0`). What was run: `go vet`, `go test` (5 tests) and a piped console session in a scratch copy (Go 1.27.4, 2026-11-15), `observed locally`.

> **Preview.** Accepted inside the fixed Day 2 but marked preview: the ADK workflow API, the validator rules and the local `adk.declarative/v0.2` design may still change. It is course-authored and independent of the Platform (no install, no cluster).

## Goal

Build and run a small workflow graph in ADK Go with: routing (`StringRoute`), parallel fan-out and a join, and a human-in-the-loop step. Then break the graph in four ways and read what the validator says.

## Why this is local

The managed kagent harness does **not** run a graph. It runs an LlmAgent tree from `ADKConfig`. To host a graph on kagent you ship it as a `byo` image (L2.3 wiring) or wait for a graph-capable harness.

## The graph

```mermaid
flowchart LR
  S([START]) --> C[classify]
  C -- REFUND --> P[prepare]
  C -- BUG --> B[handle_bug]
  C -- OTHER --> O[handle_other]
  P --> PO[check_policy]
  P --> HI[check_history]
  PO --> J{{gather: join}}
  HI --> J
  J --> A[approve: HITL]
  A --> F[finish_refund]
```

## Steps

### 1. Run

```bash
go mod tidy          # go.mod pins google.golang.org/adk/v2 v2.9.0
go vet ./... && go test ./...
go run . console
```

At the prompt type `refund for invoice 42`, then answer the question with `yes`.

**Observed locally (piped stdin, 2026-11-15)** — the console prints `User ->` prompts and does not echo piped input:

```text
User -> 
Agent -> 
Agent -> Approve refund? (policy: refunds under 100 EUR need no manager (request: refund for invoice 42) | history: customer has 0 refunds in 90 days (request: refund for invoice 42)) Answer yes or no.
User -> 
Agent -> refund issued
```

With `no` the last line is `refund declined`. With `the app crashed` the output is `bug queue: the app crashed`; with `hello` it is `general queue: hello`. The Join output arrives in `approve` as `map[string]any` keyed by predecessor name (`check_policy`, `check_history`).

`go test` output: `ok  example.invalid/day2-workflow` (observed locally).

### 2. Read the code

| Piece | Code | Rule |
|---|---|---|
| routing | `workflow.NewEmittingFunctionNode` emits `Event.Routes = []string{...}`; edge `Route: workflow.StringRoute("REFUND")` | each exclusive branch ends in its **own** terminal node |
| parallel | two unconditional edges `prepare -> check_policy`, `prepare -> check_history` | both always run |
| join | `workflow.NewJoinNode("gather")` | barrier over **all** incoming edges; never route conditionally into it |
| HITL | emit `workflow.NewRequestInputEvent(...)` with a fresh `InterruptID`, return `workflow.ErrNodeInterrupted` | the reply becomes the successor's input; the run needs persisted session events to resume |
| host | `workflowagent.New` + `full.NewLauncher()` | the launcher gives `console` and a web UI |

### 3. Break it: four validator rules

`main_test.go` builds four invalid graphs. Read it, then try each by hand in `main.go`:

| Mistake | What ADK does | Test |
|---|---|---|
| two unconditional edges into a non-join node (`a -> c`, `b -> c`) | rejected, `ErrUnsupportedFanIn` ("use a JoinNode to converge branches") | `TestFanInWithoutJoinIsRejected` |
| `a -> b -> a` with no route | rejected, `ErrUnconditionalCycle`; a loop needs a **conditional** back-edge | `TestUnconditionalLoopIsRejected` |
| an agent node with `Mode: ModeTask` | rejected; task agents are used as sub-agents of a chat coordinator or via `RunNode` from a function node | `TestTaskModeNodeIsRejected` |
| a node not reachable from START | rejected | `TestUnreachableNodeIsRejected` |

Two rules ADK does **not** enforce:

1. **Convergent routes.** Mutually exclusive routed branches may converge on a non-join node and pass ADK validation (the fan-in check counts only unconditional edges). The harness design in `demos/harness-adk-go-workflow/` forbids it to be safe; keep branches separate.
2. **Fan-out without gather.** A fan-out whose branches never meet in a join leaves several terminal outputs. Gather what you fan out.

Conditional routing into a join is the nastiest: the join waits for a predecessor that never fires, and the run can report success with the downstream skipped.

### 4. Extend (homework)

Add a `LoopBack` conditional edge from `approve` to `prepare` when the reply is `retry`. You need a route on a node that decides; keep it conditional or the validator rejects the cycle.

## Checkpoint (Part A)

- `go test ./...` passes; the console run printed `refund issued` after `yes`.
- You can name the four validator errors and the two rules you must enforce yourself.
- You can say why this graph does not run on the managed kagent harness yet.

## Part B (code added 2026-12-07; the LLM node ran live 2026-12-07; the loop and the tool node stay design)

> **Code exists for the LLM node; the refinement loop and the tool node are design only.** `main.go` on ADK Go `v2.9.0`. `observed locally` 2026-12-07 (Go 1.27.4): `go test` passes (the 5 Part A tests and 5 new ones, which use a fake model). It was run against the Platform gateway with a real model once (`observed 2026-12-07, kind platform, macOS arm64`, `gpt-oss:120b`; see B1). The loop and the tool node were not run (no code). Background: [Lecture](../../Lecture.md) sections 8.1 and 8.2. Part A is unchanged, and `CLASSIFIER` unset gives the offline graph.

**Goal.** Replace the keyword `classify` with an LLM node, then read how the two patterns Part A lacks (router with an LLM label, iterative refinement loop) would extend it. **Version:** the course's lab code uses ADK Go `v2.9.0`; kagent v1.0.1's managed harness links `v2.6.0`.

**Needs a model.** The only Day 2 step that does. `CLASSIFIER=llm` builds `openaimodel` at `OPENAI_BASE_URL` (default: the Platform gateway, `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1`) with `MODEL_NAME` (default `gpt-5-mini`). No API key is read: the gateway injects it. From your laptop that URL does not resolve. A port-forward works (`observed 2026-12-07, kind platform, macOS arm64`): `kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80`, then `OPENAI_BASE_URL=http://localhost:18080/v1 MODEL_NAME=gpt-oss:120b` (the Platform's model; the default `gpt-5-mini` is not what the Platform serves). The `*.localhost:8080` entry point was not tried.

### B1. Router: an LLM node replaces `classify` (code)

```bash
CLASSIFIER=llm OPENAI_BASE_URL=http://localhost:18080/v1 MODEL_NAME=gpt-oss:120b go run . console
```

With `CLASSIFIER=llm`, `classify` is a `single_turn` LLM agent node (`llmagent.ModeSingleTurn`, `workflow.NewAgentNode`), registered in `workflowagent.Config.SubAgents`. A function node `route_key` (`normalizeKey`) maps the model's word onto `REFUND`, `BUG` or `OTHER` and sets `Event.Routes`. **An off-script reply falls to `OTHER`.** The three `StringRoute` edges and the rest of the graph are Part A's.

**Expected:** the Part A inputs reach the same three branches; an ambiguous one (`my invoice page crashed`) may differ between runs, because the model is the only non-deterministic part. **Observed live 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`, stdin piped as in step 1):**

| Input | Console output | Route |
|---|---|---|
| `refund for invoice 42`, then `yes` | `Agent -> REFUND`, then `Approve refund? (policy: ... \ | history: ...) Answer yes or no.`, then `refund issued` | REFUND; both checks and the join ran (both texts are in the question); the run paused and resumed |
| `refund for invoice 43`, then `no` | the same, then `refund declined` | REFUND |
| `the app crashed when I opened the settings page` | `Agent -> BUG` | BUG |
| `what are your opening hours?` | `Agent -> OTHER` | OTHER |
| `my invoice page crashed` | `Agent -> BUG` | BUG (not `REFUND`): the model decides the ambiguous case |

**A difference from Part A:** with `CLASSIFIER=llm` the console does **not** print the terminal text of the BUG and OTHER branches (`bug queue: ...`, `general queue: ...`); offline it does. The node did run: a log line added to `handle_bug` and `handle_other` in a scratch copy fired. Why the console drops it was not investigated. Read the route from the `Agent -> BUG` line. **Offline (observed locally by the lab-code author):** the tests `TestLLMGraphIsValid`, `TestLLMClassifierDrivesTheRoute`, `TestLLMClassifierRefundBranch`, `TestLLMClassifierOffScriptFallsToOther` and `TestNormalizeKey` pass with a fake `model.LLM`.

### B2. Iterative refinement loop on the bug branch (design only: no code)

Replace `handle_bug` by a loop: `draft_reply` (LLM node) then `review` (LLM node or function). If `review` says `REVISE`, a **conditional** back-edge returns to `draft_reply`; on `DONE`, or when a counter reaches 3, a second route leaves to `bug_done`, a terminal of its own.

```go
// review emits Routes = []string{"REVISE"} or {"DONE"}; a counter in State bounds the loop
edges = append(edges,
    workflow.Edge{From: review, To: draft, Route: workflow.StringRoute("REVISE")},
    workflow.Edge{From: review, To: bugDone, Route: workflow.StringRoute("DONE")})
```

The bound is yours: count iterations in State (`ctx.State()`), route `DONE` at 3, set `NodeConfig.Timeout` on the LLM nodes. ADK has no sentinel error for an exhausted loop. Since ADK v2.7 a run is also capped at 500 model calls (`RunConfig.MaxLLMCalls`, `ADK_MAX_LLM_CALLS`); do not rely on it as your bound. **Expected (design):** the validator accepts the graph because the back-edge is conditional; an unconditional one is rejected with `ErrUnconditionalCycle` (Part A, step 3).

### B3. Optional: a tool node (design only: no code was added)

```go
lookup, _ := functiontool.New(functiontool.Config{Name: "lookup_invoice", Description: "Look up an invoice"}, lookupInvoice)
lookupNode, _ := workflow.NewNamedToolNode("lookup_invoice", lookup, workflow.NodeConfig{})
```

**Expected (design):** the node runs with no model call; its output is the tool result and becomes the input of `prepare`.

### Part B checkpoint

- `go test ./...` passes; with `CLASSIFIER=llm` the same three inputs reach the same three branches, and an off-script reply goes to `OTHER`.
- You can say why the label is normalised in code before it becomes a route.
- You can say which of the four patterns decide with the code, the model or the human.

## Troubleshooting

| Symptom | Cause |
|---|---|
| `go: ... requires go >= 1.27.3` | old toolchain |
| console shows a web URL or exits | use `go run . console`; other launcher modes exist |
| prompt text appears twice | console prints the request and the pending state; expected |
| `ErrDuplicateNodeName` | node names must be unique; an agent node's name is the agent's name |
| after HITL the run starts over | the console launcher keeps session state in memory; a restart loses the paused run |
