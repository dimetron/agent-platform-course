# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> **Part B added 2026-12-07 (ADR-0020): code for the LLM node (`CLASSIFIER=llm`); loop and tool node are design; UNTESTED.** Part A below is unchanged and needs no model.
> **Status: UNTESTED draft 2026-11-15** — kagent v1.0.1 / agentgateway v1.8.1 (ADR-0008 stack, accepted 2026-11-27; revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> No cluster, no model, no network at run time. Go module download needs the network once.
> ADK Go `v2.9.0` since 2026-12-07 (kagent v1.0.1's managed harness links `v2.6.0`; this lab's own code uses `v2.9.0`). What was run: `go vet`, `go test` (5 tests) and a piped console session in a scratch copy (Go 1.27.4, 2026-11-15), `observed locally`. This is the author's local run, **not** a recorded dry run: the course label stays UNTESTED.

> **Preview.** Accepted inside the fixed Day 2 but marked preview: the ADK workflow API, the validator rules and the local `adk.declarative/v0.2` design may still change. It is course-authored and independent of the Platform (no install, no cluster).

## Goal

Build and run a small workflow graph in ADK Go with: routing (`StringRoute`), parallel fan-out and a join, and a human-in-the-loop step. Then break the graph in four ways and read what the validator says.

## Why this is local

The managed kagent harness does **not** run a graph. It runs an LlmAgent tree from `ADKConfig`. To host a graph on kagent you ship it as a `byo` image (L2.3 wiring) or wait for a graph-capable harness. The declarative `adk.declarative/v0.2` format shown in `demos/harness-adk-go-workflow/` is a local design, **not** an upstream ADK feature `[UNVERIFIED]`; this lab uses the Go API, which is in `google.golang.org/adk/v2/workflow` since v2.0.0 (`documented`).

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

Two rules ADK does **not** enforce (`documented` in the join node doc, plus course guidance):

1. **Convergent routes.** Mutually exclusive routed branches may converge on a non-join node and pass ADK validation (the fan-in check counts only unconditional edges). The harness design in `demos/harness-adk-go-workflow/` forbids it to be safe; keep branches separate.
2. **Fan-out without gather.** A fan-out whose branches never meet in a join leaves several terminal outputs. Whether a top-level graph then fails or reports only one is `[UNVERIFIED]`; sub-workflows forward exactly one terminal output (`ErrMultipleOutputs`). Gather what you fan out.

Conditional routing into a join is the nastiest: the join waits for a predecessor that never fires, and the run can report success with the downstream skipped (`documented` in the design note, `[UNVERIFIED]` here).

### 4. Extend (homework)

Add a `LoopBack` conditional edge from `approve` to `prepare` when the reply is `retry`. You need a route on a node that decides; keep it conditional or the validator rejects the cycle.

## Checkpoint (Part A)

- `go test ./...` passes; the console run printed `refund issued` after `yes`.
- You can name the four validator errors and the two rules you must enforce yourself.
- You can say why this graph does not run on the managed kagent harness yet.

## Part B (UNTESTED, added 2026-12-07): an LLM node replaces `classify`; the loop and the tool node stay design

> **Code exists for the LLM node; the refinement loop and the tool node are design only.** `main.go` on ADK Go `v2.9.0`. `observed locally` 2026-12-07 (Go 1.27.4): `go test` passes (the 5 Part A tests and 5 new ones, which use a fake model). It was **not** run against the Platform gateway with a real model: everything is UNTESTED (ADR-0020). Background: [Lecture](../../Lecture.md) sections 8.1 and 8.2. Part A is unchanged, and `CLASSIFIER` unset gives the offline graph.

**Goal.** Replace the keyword `classify` with an LLM node, then read how the two patterns Part A lacks (router with an LLM label, iterative refinement loop) would extend it. **Version:** the course's lab code uses ADK Go `v2.9.0`; kagent v1.0.1's managed harness links `v2.6.0`.

**Needs a model.** The only Day 2 step that does. `CLASSIFIER=llm` builds `openaimodel` at `OPENAI_BASE_URL` (default: the Platform gateway, `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1`) with `MODEL_NAME` (default `gpt-5-mini`). No API key is read: the gateway injects it. From your laptop that URL does not resolve; reaching the gateway (port-forward or the `*.localhost:8080` entry point) is `[UNVERIFIED]`.

### B1. Router: an LLM node replaces `classify` (code)

```bash
CLASSIFIER=llm OPENAI_BASE_URL=<gateway url> go run . console
```

With `CLASSIFIER=llm`, `classify` is a `single_turn` LLM agent node (`llmagent.ModeSingleTurn`, `workflow.NewAgentNode`), registered in `workflowagent.Config.SubAgents`. A function node `route_key` (`normalizeKey`) maps the model's word onto `REFUND`, `BUG` or `OTHER` and sets `Event.Routes`. **An off-script reply falls to `OTHER`.** The three `StringRoute` edges and the rest of the graph are Part A's.

**Expected (design for a live run):** the Part A inputs reach the same three branches; an ambiguous one (`my invoice page crashed`) may differ between runs, because the model is the only non-deterministic part. **Offline (observed locally by the lab-code author):** the tests `TestLLMGraphIsValid`, `TestLLMClassifierDrivesTheRoute`, `TestLLMClassifierRefundBranch`, `TestLLMClassifierOffScriptFallsToOther` and `TestNormalizeKey` pass with a fake `model.LLM`.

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

### Part B evidence

| Claim | Label | Source | Run result |
|---|---|---|---|
| LLM node, `route_key`, off-script fallback: tests pass with a fake model on ADK v2.9.0 | `observed locally` | `go test`, 2026-12-07, Go 1.27.4 | pass (scratch) |
| `NewAgentNode` runs an agent `single_turn` by default as a graph node | `observed` | `workflow/agent_node.go`, `agent/llmagent/llmagent.go` (v2.9.0) | not run live |
| A live run through the Platform gateway classifies correctly | `[UNVERIFIED]` | none | `[ ]` |
| A conditional back-edge passes the validator; an unconditional one is rejected | `observed` (rule), `[UNVERIFIED]` (this graph, no code) | `workflow/validation.go` | `[ ]` |
| `NewNamedToolNode` wraps a function tool | `observed` | `workflow/tool_node.go` (v2.9.0) | no code |

## Troubleshooting

| Symptom | Cause |
|---|---|
| `go: ... requires go >= 1.27.3` | old toolchain |
| console shows a web URL or exits | use `go run . console`; other launcher modes exist |
| prompt text appears twice | console prints the request and the pending state; expected |
| `ErrDuplicateNodeName` | node names must be unique; an agent node's name is the agent's name |
| after HITL the run starts over | the console launcher keeps session state in memory; a restart loses the paused run |

## Evidence table

| Claim | Label | Source | Run result |
|---|---|---|---|
| Node types and routes exist in `workflow` since v2.0.0 | `documented` | `demos/harness-adk-go-workflow/DESIGN.md`, adk-go tree | — |
| The four validator rules reject as described | `observed locally` | `go test`, ADK Go v2.5.0 (also v2.6.0), 2026-11-15 | pass (scratch) |
| Console run: route, fan-out, join, HITL, reply | `observed locally` | piped console, 2026-11-15 | as above |
| Convergent routes pass ADK validation | `documented` | `workflow/validation.go` `validateFanIn` (v2.5.0) | `[ ]` |
| Fan-out without gather behaviour at top level | `[UNVERIFIED]` | — | `[ ]` |
| Managed kagent harness does not run a graph | `documented` | `configuration-and-compilation.md` (kagent harness compiles `ADKConfig`) | — |
