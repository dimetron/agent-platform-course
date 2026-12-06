# L3.2 — A Go MCP server, registered without a fork

**UNTESTED, updated 2026-11-27** — kagent `v1.0.1` / agentgateway `v1.7.0` (pin: ADR-0008, accepted 2026-11-27). Runs on the Platform from Day 1 (ADR-0001); installs nothing. Ukrainian: [README.uk.md](README.uk.md).

## Goal
Extension point 1 of 3: `RemoteMCPServer` (tools). Build a Streamable HTTP MCP server in Go, ship it as an image **by digest**, register it with `headersFrom` so the platform injects `Authorization` (the agent never sees it), and expose only two of three tools to the agent. Time: 60 min.

## Part 1 — local (no cluster) — this part was run on 2026-11-15
```bash
./test.sh
```
Expected (observed locally): HTTP `401` without a token; `tools/list` returns `echo`, `get-sum`, `purge-cache`; `get-sum` 2+3 returns `{"sum":5}`. Code: `main.go` uses `github.com/modelcontextprotocol/go-sdk v1.8.0`, `mcp.NewStreamableHTTPHandler` (stateless) at `/mcp`, bearer check with constant-time compare, token from `MCP_AUTH_TOKEN`.

## Part 2 — image by digest
```bash
REGISTRY=ghcr.io/<you> ./build-push.sh     # buildx push, crane digest, renders k8s/.rendered/10-deployment.yaml
```
The `Dockerfile` pins the builder by digest (`golang:1.27.3@sha256:e519...`) and ships a `scratch` image running as UID 65532. Substrate requires digest-pinned images for Harness and SandboxTemplate workloads; we apply the same rule to our own Deployment.

## Part 3 — cluster
```bash
./k8s/00-secrets.sh                                  # random token -> two Secrets (raw token; "Bearer <token>")
kubectl apply -f k8s/.rendered/10-deployment.yaml
kubectl apply -f k8s/20-remotemcpserver.yaml -f k8s/30-agent.yaml
kubectl -n kagent get remotemcpserver course-tools -o jsonpath='{.status.discoveredTools[*].name}{"\n"}'
CLUSTER=1 ./test.sh
```
Expected: `echo get-sum purge-cache` discovered; Agent `tools-demo` Ready. Then ask the agent "add 2 and 3" (`kagent agent session create --agent tools-demo -n kagent`, then `kagent agent invoke --session ID --task "add 2 and 3"`). Ask it to purge the cache: it must not have that tool (allowlist), even though the server offers it.

## Checkpoint
- [ ] You can explain the three layers: server checks a token; kagent exposes `tools: [echo, get-sum]`; the gateway (L3.3) authorizes per call.
- [ ] `kubectl get remotemcpserver course-tools -o yaml` shows no token; `kubectl -n kagent get secret course-tools-auth` is the only place it lives.
- [ ] Image reference in the Deployment contains `@sha256:`.

## Evidence
| Claim | Label |
|---|---|
| Server builds, serves `/mcp`, rejects missing token, lists and calls tools | `observed` (local run 2026-11-15, Go 1.27.4) |
| `RemoteMCPServer` fields; `headersFrom` + Secret-backed injection by the Substrate egress gateway | `observed` in v1.0.1 types and `credential-injection.md`; not run |
| `tools[].mcp.tools` allowlist (omitted or empty = all tools) | `observed` in `agenttemplate_types.go` |
| Controller discovery sends the Secret header; plain `http://` in-cluster is accepted | `[UNVERIFIED]` |
| Credential-provider namespace grant (`credentialProvider.namespacePolicies`) is set in the Platform's Substrate values (ADR-0009), not by `kagent install` (the Simple install is only the Day 1 fallback, ADR-0002) | `[UNVERIFIED]` for the exact value on the Platform |
