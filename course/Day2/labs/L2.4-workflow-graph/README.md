# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> **Status: UNTESTED draft 2026-11-15** — kagent v1.0.1 / agentgateway v1.7.0 (ADR-0008 stack, accepted 2026-11-27; revised 2026-11-27). Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md).
> No cluster, no model, no network at run time. Go module download needs the network once.
> ADK Go `v2.5.0` on disk: the lock-file pin is `v2.6.0` (kagent v1.0.1 links it), so this standalone lab is one minor behind and will move to `v2.6.0` (`go.mod` not edited yet) (it also passes on v2.6.0). What was run: `go vet`, `go test` (5 tests) and a piped console session in a scratch copy (Go 1.27.4, 2026-11-15), `observed locally`. This is the author's local run, **not** a recorded dry run: the course label stays UNTESTED.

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
go mod tidy          # go.mod pins google.golang.org/adk/v2 v2.5.0 (will move to v2.6.0)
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

## Checkpoint

- `go test ./...` passes; the console run printed `refund issued` after `yes`.
- You can name the four validator errors and the two rules you must enforce yourself.
- You can say why this graph does not run on the managed kagent harness yet.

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
