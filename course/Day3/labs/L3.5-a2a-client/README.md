# L3.5 — A2A client through the gateway, with its own token

**UNTESTED, updated 2026-11-27** — kagent `v1.0.1` / agentgateway `v1.7.0` (pin: ADR-0008, accepted 2026-11-27). Runs on the Platform from Day 1 (ADR-0001); installs nothing. Ukrainian: [README.uk.md](README.uk.md).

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
4. Negative tests: a token for another audience; an expired token; a direct request to `:8083` from outside — each must fail or be impossible.

## Client apps (mention only)
Each Client app (pi-bot, kagent-mobile; ADR-0004, ADR-0007) gets its **own** public PKCE client (no secret) in the same Keycloak realm as the kagent UI: the same login, but each app holds its own token and can be revoked on its own. This lab uses `alice`'s token from L3.3 instead; the per-app clients are created by the realm configuration in Git (see L3.3), not here. `documented` (ADR-0004); not run.

## Checkpoint
- [ ] A client request carries only the client's token.
- [ ] You can draw why the controller must not be exposed directly (`insecure` mode trusts `X-User-Id`; `trusted-proxy` trusts unverified JWT claims).
- [ ] The CLI caveat is clear: `kagent` CLI has `--gateway-url` and `--user-id`, no bearer-token flag in `v1.0.1` source, so for a token-based client use the SDK or HTTP.

## Evidence
| Claim | Label |
|---|---|
| Paths, methods, header, `contextId` semantics | `observed` in docs and a2a-go v2.7.0 source |
| Go client builds (`go vet`, `go build`) | `observed` locally 2026-11-15; never run against a gateway |
| JSON body shape in `curl-a2a.sh` | `observed` by marshalling the SDK types locally; endpoint behaviour `[UNVERIFIED]` |
| Gateway routes for kagent A2A (standalone and k8s), streaming, token forwarding, card `publicUrl` | `[UNVERIFIED]` (no upstream example) |
| Service name `kagent-controller` | `inferred` |
