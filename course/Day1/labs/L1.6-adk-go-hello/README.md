# L1.6 — The same agent in ADK Go

**Status: UNTESTED, updated 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.7.0` / fork `v1.0.0`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md).

> **Role: unchanged, optional.** It is the last item of Day 1 and no later Day depends on it. It only needs a reachable gateway: your Platform's gateway through a port-forward, or the standalone gateway from L1.3 Part A. The lock-file pin is ADK Go `v2.6.0` (what kagent v1.0.1 links, `observed`). The code on disk still targets `v2.5.0` and will move to `v2.6.0`; `go.mod` is not edited yet.

## Goal
Write the hello agent as code with ADK Go (`google.golang.org/adk/v2 v2.5.0`), pointed at the gateway. Same shape as L1.4: a model, a prompt, one tool, no provider key in the process.

## Why
`Agent` YAML covers the common case. When you need code (custom tools, workflow graphs, your own runtime), you use ADK Go, and on Day 2 you run it as a `byo` Harness. The Go ADK is also what kagent's own runtime is built on (`kagent.runtime=adk-go`).

## Steps
1. Read [main.go](main.go) and [go.mod](go.mod).
2. Fetch dependencies: `go mod tidy` (needs network; creates `go.sum`).
3. Make the gateway reachable:
   - Standalone (L1.3 A): `export OPENAI_BASE_URL=http://localhost:4000/v1`
   - Kubernetes (L1.3 B): `kubectl -n agentgateway-system port-forward svc/agentgateway-proxy 8090:80 &` then `export OPENAI_BASE_URL=http://localhost:8090/v1`
4. Run: `go run . console` and ask "Tell me about the cluster named kagent".
5. Compare: what did `Agent` YAML give you that this code does not (Session, snapshot, sandbox)?

## Expected output (inferred)
An interactive console; the model calls `describe_cluster` and answers with the one-line summary.

## Checkpoint
The console answers using the `describe_cluster` tool output, and the gateway log (or curl-free proof: you hold no key) shows the request.

## Troubleshooting
| Symptom | Fix |
|---|---|
| `set OPENAI_BASE_URL...` | Export it (step 3) |
| `go: ... requires go >= 1.26.6` | Upgrade Go; `GOTOOLCHAIN` may fetch it |
| Missing go.sum entries | `go mod tidy` |
| 401 | The gateway has no key: re-check L1.3 |

## Evidence
| Item | Status |
|---|---|
| `go build` and `go vet` pass with ADK Go v2.5.0 | observed 2026-11-15, scratch module, Go 1.27.4. Compile only |
| The program runs and calls a tool | [UNVERIFIED]: never run |
| kagent v1.0.1 links ADK Go **v2.6.0**; latest tag `v2.7.1` | observed / `[UNVERIFIED]` for 2.7: course choice open |
| `openaimodel.NewModel` with `ClientConfig{BaseURL, API}` | observed (compiled) |
