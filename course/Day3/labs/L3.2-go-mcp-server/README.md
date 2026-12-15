# L3.2 — A Go MCP server, registered without a fork

Runs on the Platform from Day 1; installs nothing. Ukrainian: [README.uk.md](README.uk.md).

**What ran on 2026-12-13** (a cluster installed from scratch): the image was built from this `Dockerfile` and loaded into the kind node (`kind load docker-image`, not pushed and not by digest: `build-push.sh` was not run); `k8s/00-secrets.sh`; the Deployment and Service; `k8s/20-remotemcpserver.yaml` reported "Discovered 3 MCP tools"; the Agent `tools-demo` of `k8s/30-agent.yaml` reached Ready and answered 5 to "add 2 and 3" through `get-sum`. Not run: `test.sh` in the cluster, the registry push.

**Recording:** [recording.gif](recording.gif) (the server, its registration and one Agent turn), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape) on 2026-12-13, on a cluster installed from scratch. To record again: `vhs recording.tape` in this folder.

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
The `Dockerfile` pins the builder by digest (`golang:1.27.5@sha256:6db9523e...`) and ships a `scratch` image running as UID 65532. Substrate requires digest-pinned images for Harness and SandboxTemplate workloads; we apply the same rule to our own Deployment.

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
