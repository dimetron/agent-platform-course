# L3.7 An ADK Workflow on the governed Platform: tool node, denial route, guard, human approval

> **Status: UNTESTED on the Platform, 2026-12-07** (ADR-0020). Homework. Ukrainian: [README.uk.md](README.uk.md). Index: [../README.md](../README.md). Lecture: [../../Lecture.md](../../Lecture.md) section 4d.
> **What was run (`observed locally`, 2026-12-07, Go 1.27.4 darwin/arm64, ADK Go `v2.9.0`, MCP Go SDK `v1.8.0`, genai `v1.74.0`):** `go vet ./...` clean, `go test ./...` 9 tests pass, with `GOFLAGS=-mod=readonly GOPROXY=off` after one module download. The code runs against a **fake MCP server inside the test process** that copies the L3.3 rules. It proves the ADK side only. **Nothing here ran on a cluster, through agentgateway, with Keycloak, or as a `byo` Actor.**

**Versions.** kagent `v1.0.1` links ADK `v2.6.0`; the course uses `v2.9.0`; `v2.9.0` `byo` image with the `v1.0.1` controller is `[UNVERIFIED]` (`model.LLM` needs `Capabilities()` since `v2.9.0`; the scripted model implements it.)

## Goal

Yesterday's workflow graph (Day 2, L2.4) meets today's controls. After this lab you can show, in code, five things:

1. A workflow whose tool step calls an MCP server through a gateway URL, and which credential that call carries.
2. A **denied tool call** that comes back as an error and **routes** to a failure node instead of crashing the run.
3. A `BeforeToolCallback` as a second, in-process guard, and why the gateway stays the authority.
4. A **human approval node** in front of a destructive tool (`purge-cache` from L3.2), and what happens when nobody answers.
5. That the model calls of the same workflow need no extra code to be governed (a base URL, section "Model calls" below).

## Prerequisites

- L3.2 (the MCP server and its three tools), L3.3 part 1 (Keycloak roles and the gateway rules: `echo` for all, `get-sum` for `mcp-user`, `purge-cache` for `mcp-admin`), L2.4 (the workflow graph) and L2.3 (a `byo` Harness) from Day 2.
- Go `1.27.3` or newer. Part 1 needs no cluster, no key and no network once the modules are cached.

## The graph

```
Start → plan → approve → decide ─approved─→ call_tool ─ok──────→ report_ok
                            └rejected─→ report_rejected  ├denied──→ report_denied
                                                          ├blocked─→ report_blocked
                                                          └Default─→ report_error
```

| Node | Kind | What it does |
|---|---|---|
| `plan` | function (stands in for an LLM node) | turns the request into a tool call |
| `approve` | emitting function, `RerunOnResume` | pauses for a human only when the tool is destructive |
| `decide` | function, routes `approved` / `rejected` | |
| `call_tool` | function node around the MCP toolset | runs the tool; **never fails on a tool error**, it turns the error into a status and the status into a route |
| `report_*` | function | one terminal per route; no two routed branches converge (Day 2 review rule) |

Why `call_tool` is not a `workflow.NewToolNode`: in ADK Go `v2.9.0` a `ToolNode` that gets a tool error yields it as the node's error (`workflow/tool_node.go`, `observed`), so the run fails instead of routing. To route on a denial, catch the error in a function node first.

## Part 1 — run it offline (15 min)

```bash
cd course/Day3/labs/L3.7-adk-workflow-governed
go vet ./... && go test -v ./...
go run .
```

Expected (`observed locally`, 2026-12-07; lines trimmed):

```
== alice (mcp-admin) asks to purge; a human approves
  PAUSE (a long-running input request; A2A input-required is [UNVERIFIED]): Approve purge-cache(map[cache:edge])? (approve/reject)
  human answers: approve
  result: report_ok: purge-cache map[output:map[result:purged edge]]

== bob (mcp-user) asks to purge; a human approves; the gateway denies
  result: report_denied: purge-cache Tool execution failed. Details: tool "purge-cache" denied for this caller

== bob asks for a sum; no approval needed
  result: report_ok: get-sum map[output:map[result:5]]
```

Read the code in this order and answer the question next to each:

1. `connect` and `platformToolset`: where does the gateway URL go, and where does the credential go?
2. `callTool` and `classify`: what turns a tool error into a route? What would you change if the real gateway answers with HTTP 403 instead of an MCP error result?
3. `guard` and `beforeTool`: the same `guard` is attached twice. Why does `TestWithoutTheGuardTheGatewayIsTheAuthority` still pass without it?
4. `approve`: why must nothing with a side effect run before `ResumeOrRequestInput`? (`RerunOnResume` re-enters the node from the top.)

## Part 2 — on the Platform (design; not built, UNTESTED)

No manifest and no image for this part exist yet. It is the target design; every step below is `[UNVERIFIED]` until a dated run.

1. **Package the workflow as a `byo` Harness** the way L2.3 does (image by digest, `Harness` plus `Agent`). Replace `connect` with `platformToolset("$GATEWAY_MCP_URL", token)`. The in-cluster URL, Service name and port of the MCP route in your Platform repo are `[UNVERIFIED]`; use what you set in L3.3.
2. **Choose the identity** the toolset sends, and write the choice down:

   | Option | Header the gateway sees | Status at kagent `v1.0.1` |
   |---|---|---|
   | Service token (L3.3 step 5) | `agent-svc` Keycloak JWT, from a Secret | works for `RemoteMCPServer` through `headersFrom` (`documented`); for a `byo` image you supply the token yourself |
   | The caller's token | the end user's Keycloak JWT | `RemoteMCPServer.tokenPassthrough` exists and the kagent Go runtime applies it (`observed`, `go/adk/pkg/mcp/registry.go`); a `byo` image is not that runtime, so you must read the caller's `Authorization` yourself, and whether the controller forwards it to a `byo` Actor is `[UNVERIFIED]` |
   | The Actor's identity | an Actor JWT | `actorJwt` on `RemoteMCPServer` exists, is mutually exclusive with `tokenPassthrough` (`observed`, `go/api/v1alpha3`); the gateway would have to trust the Substrate IdP as a second issuer: `[UNVERIFIED]` |

   ADK itself carries only a `UserID` on the context, not a token, and states that it does not authenticate it (`agent/common_context.go`, `observed`).
3. **Record the denial.** Call `purge-cache` as `bob`. Write down the exact response: an MCP result with `isError`, a JSON-RPC error, or HTTP 403. Then make `classify` match it. This is the same `[UNVERIFIED]` item as L3.3.
4. **Pause and resume.** Start the workflow with an A2A client (L3.5). Record what the client receives at the pause: a Task state, and whether it is `input-required`. ADK's A2A executor documents that a long-running tool call produces `TaskStateInputRequired` (`server/adka2a/v2/executor.go`, `observed`), and `NewRequestInputEvent` sets `LongRunningToolIDs` (`observed`), so the mapping is `inferred`. Whether kagent's `byo` path carries it to the client is `[UNVERIFIED]`. Send the answer as a reply to the same Task and record the result.
5. **Model calls.** Point the model at the gateway the same way Day 1 does, with a base URL (`openaimodel.ClientConfig.BaseURL`, `observed`, `model/openaimodel/openaimodel.go`). Break the primary provider as in L3.1 and run the workflow: failover and the gateway's trace apply with no change to the graph (`inferred`).

## Model calls

Every LLM node of a workflow is an `AgentNode` over an `llmagent`, and its model is a Go value. A gateway-governed model is the same value with another base URL. So failover (D1) and tracing need no workflow code. Which provider answers is the Platform's choice: one of five, set at bootstrap (`course/platform/README.md`, "The model" section).

## Checkpoint

- [ ] Part 1: `go test ./...` passes; you can name, for each of the nine tests, which control it demonstrates.
- [ ] You can say why a gateway denial must be a **route** and not a crash, and why `NewToolNode` does not give you that in `v2.9.0`.
- [ ] You can say why the in-process guard does not replace the gateway rule (a rewritten or bypassed agent has no guard; the gateway sees every call).
- [ ] You can say what the human approval does not give you: it is not authorization, and the approver's identity is not checked by ADK.
- [ ] Part 2: you wrote down which identity your toolset sends, and what you will record to turn `[UNVERIFIED]` into `observed`.

## Failure signals

| Symptom | Likely cause |
|---|---|
| `go test` cannot download modules | first run needs the network once; then `GOFLAGS=-mod=readonly GOPROXY=off` |
| The run ends with an error instead of `report_denied` | the denial is not matched by `classify` (a different text or an HTTP error); record the real shape |
| The workflow never leaves `approve` | no answer was sent as a reply to the paused Task; `TestParkedWithoutAnAnswer` shows the parked state |
| Two runs share an approval | `InterruptID` is not unique per run; keep the invocation id in it |

## Evidence table

| Claim | Evidence |
|---|---|
| Fake MCP server, workflow routes, guard, human pause and resume work on ADK Go `v2.9.0` | `observed locally` 2026-12-07 (this folder, `go test`) |
| `mcptoolset` with `Endpoint` and `Auth` sends `Authorization: Bearer <token>` on every request | `observed locally` 2026-12-07 (`TestEndpointAuthPutsTheBearerTokenOnTheWire`, HTTP test server) |
| Run through agentgateway | not run |
| Run with the user's Keycloak JWT forwarded | not run |
| Run with an Actor JWT | not run |
| Denied-call response shape from agentgateway | not run |
| Run as a `byo` Actor on the Platform | not run |
| `input-required` reaches an A2A client through kagent | not run |
| Failover and trace apply to the workflow's model calls | not run |

## Cleanup

Part 1 leaves nothing. For Part 2 remove only what you added: the `Harness` and `Agent` of the workflow, and any Secret you created for a token.

## Sources

- ADK Go `v2.9.0` module (`google.golang.org/adk/v2`; names first read in `v2.6.0`, the version kagent `v1.0.1` links): `tool/mcptoolset/set.go`, `tool/mcptoolset/tool.go`, `auth/providers.go`, `auth/credential.go`, `agent/llmagent/llmagent.go` (`BeforeToolCallback`), `workflow/tool_node.go`, `workflow/request_input.go`, `workflow/edgebuilder.go`, `server/adka2a/v2/executor.go`, `agent/common_context.go`, `model/openaimodel/openaimodel.go`.
- kagent `v1.0.1`: `go/adk/pkg/mcp/registry.go`, `go/core/internal/translator/credentials.go`, `go/api/v1alpha3/remotemcpserver_types.go`.
- Provenance: the human-approval node and the guard idea are adapted from the owner's own course (`dimetron/prometheus-courses`, `adk2_patterns` examples E1 and X, written against ADK `v2.8.0`) and were re-checked and re-written against `v2.6.0` and re-run on `v2.9.0`. The owner asked for this reuse on 2026-12-07 (ADR-0020).
