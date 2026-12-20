# L3.5 — A2A client through the gateway, with its own token

Runs on the Platform from Day 1; installs nothing. Ukrainian: [README.uk.md](README.uk.md).

**What ran on 2026-12-13** (a cluster installed from scratch): the two curl calls of `curl-a2a.sh`, sent straight to the kagent controller (`kubectl -n kagent port-forward svc/kagent-controller 8083`, `GW=http://localhost:8083`), not through agentgateway: the Platform has no A2A route on the gateway. The Agent Card at `/agents/kagent/tools-demo/.well-known/agent-card.json` lists a JSON-RPC and a gRPC interface; `SendMessage` with the body of this lab returned a task whose artifacts hold the `get-sum` call and `{"sum":5}`. The controller runs in `insecure` mode, so no token was needed and none was checked. Not run: the Go client, anything through the gateway, the `401` without a token.

**Through the gateway, later on 2026-12-13** (an existing cluster): `kubectl apply -f gateway/a2a-route.k8s.yaml` (rewritten for the Platform: the objects are in `agentgateway-system`, the route is `/agents/` on the listener `mcp`, the JWT issuer is the realm `platform`). Then, with `kubectl -n agentgateway-system port-forward svc/agentgateway-proxy 18091:8080`, `GW=http://127.0.0.1:18091`, `VKEY` set to a virtual key of the gateway and `TOKEN` to a Keycloak token of `bob` (`../L3.3-keycloak-authz/get-token.sh bob`): no key answers `401`; a key without a token answers `401 authentication failed`; with both, the Agent Card comes back with the gateway's address in its interface URLs, and `SendMessage` returns a completed task. The lab's recording shows this path. The Go client ran through the gateway too (2026-12-14), with `A2A_VKEY` set: a completed task; with `A2A_STREAM=1` eight events (`Task`, a status update, four artifact updates, `Task`); with a wrong token `401 Unauthorized`. Not run: a check of the token's audience. The controller behind the route is still in `insecure` mode: the gateway checks the token, the controller does not use it.

**Recording:** [recording.gif](recording.gif) (the route applied, then `curl-a2a.sh` through the gateway as `bob`), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape) on 2026-12-14, on an existing Platform. To record again: `vhs recording.tape` in this folder.

## Goal
Clients (web UI, CLI, mobile app) reach agents over A2A through the gateway, carrying **their own** token. They never use control-plane credentials, never reach the Actor or an agent port. Time: 45 min.

## What kagent exposes (observed, `docs/architecture/a2a-transports.md`)
- `GET /agents/{namespace}/{name}/.well-known/agent-card.json`; `POST /agents/{namespace}/{name}` (JSON-RPC, streaming included), on the controller port `8083`.
- Methods: `SendMessage`, `SendStreamingMessage`, `GetTask`, `ListTasks`, `CancelTask`, `SubscribeToTask`, `GetExtendedAgentCard`. Header `A2A-Version: 1.0` is required for raw callers; the Go SDK adds it.
- `contextId` is the Session id; omitting it creates a conversation. Retry `KAGENT_SEND_NOT_ACCEPTED` only with the same message.

## Steps
1. Expose the route: Kubernetes `kubectl apply -f gateway/a2a-route.k8s.yaml`, or standalone `gateway/a2a-route.standalone.yaml` with `kubectl -n kagent port-forward svc/kagent-controller 8083:8083` (service name assumed).
2. `export TOKEN=$(../L3.3-keycloak-authz/get-token.sh alice)`; `GW=http://localhost:3001 AGENT=kagent/tools-demo ./curl-a2a.sh` (adapt `GW` to your port-forward). Expect: a card JSON; a Task with `state` and the answer; `401` without a token.
3. Go client: `cd client && A2A_URL=$GW/agents/kagent/tools-demo A2A_TOKEN=$TOKEN go run .` — prints `task=... state=...` and the text. Same message with `A2A_CONTEXT_ID=<contextId>` continues the Session.
4. Negative tests: a token for another audience; an expired token; a direct request to `:8083` from outside — each must fail or be impossible. One exception on purpose: the Platform's route `http://kagent-api.localhost:8080` goes straight to `:8083` without a key or token, for the kagent CLI on your own machine. It is bound to `127.0.0.1`, so it reaches no further than a port-forward; a production Platform would not have it.

## Client apps (mention only)
Each Client app (pi-bot, kagent-mobile) gets its **own** public PKCE client (no secret) in the same Keycloak realm as the kagent UI: the same login, but each app holds its own token and can be revoked on its own. This lab uses `alice`'s token from L3.3 instead; the per-app clients are created by the realm configuration in Git (see L3.3), not here. `documented`; not run.

## Checkpoint
- [ ] A client request carries only the client's token.
- [ ] You can draw why the controller must not be exposed directly (`insecure` mode trusts `X-User-Id`).
- [ ] The CLI caveat is clear: `kagent` CLI has `--gateway-url` and `--user-id`, no bearer-token flag in `v1.0.1` source, so for a token-based client use the SDK or HTTP.
