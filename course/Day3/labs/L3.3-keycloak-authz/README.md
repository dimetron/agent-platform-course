# L3.3 — Keycloak: configure the running realm, validate JWTs, authorize each tool by claim

**UNTESTED, rewritten 2026-11-27** to match ADR-0001, ADR-0004 and ADR-0008 — kagent `v1.0.1` / agentgateway `v1.8.1` / Keycloak `26.8.2`. Ukrainian: [README.uk.md](README.uk.md). Next lab on the same gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.md) (workload identity next to this human identity).

## Nothing is installed here
Keycloak has been running since Day 1: the Keycloak Operator installed by ArgoCD (ADR-0004), with its PostgreSQL on CloudNativePG (ADR-0005). Day 3 only **configures** it. `keycloak/install.sh` (plain Deployment, realm from a ConfigMap, written for the 2026-11-15 draft) is **superseded by the Platform's operator install** (ADR-0004). It stays in the folder for reference; do not run it on the Platform.

Same for the kagent UI SSO: the Platform already has it on from Day 1 (ADR-0001). Part 2 below is about reading it, not turning it on.

## Goal
Roles become tool permissions: the gateway validates a Keycloak JWT and evaluates CEL rules (`mcpAuthorization`) on `mcp.tool.name` and claims. And you change those roles the production way: through Git, not through the Admin UI. Time: 75 min. Needs L3.1 (k8s Gateway) and L3.2.

## How the realm is managed (ADR-0004, `documented`)
| Stage | Mechanism | Why |
|---|---|---|
| First creation | `KeycloakRealmImport` (Keycloak Operator) | It only **creates** realms: "does not update or delete those" (keycloak.org, as cited in ADR-0004) |
| Every later change (roles, clients, mappers) | keycloak-config-cli, run as an ArgoCD sync hook from the Platform repo | Roles and clients follow Git; otherwise the per-tool authorization below drifts from what Git says |
| Each Client app | its own public OIDC client (PKCE, no secret) in the **same** realm as the kagent UI | Same login; each app holds its own token and can be revoked alone. Mention only; L3.5 shows the token use |

`[UNVERIFIED]`: keycloak-config-cli compatibility with Keycloak 26.8; whether `keycloak/realm-course.json` (written for the old install) imports unchanged; the namespace, Service and Secret names of the Keycloak in your Platform repo. Read them from your repo; this README does not guess them.

## Part 1 — the gateway checks tokens, roles become tool permissions
1. Find the issuer. `iss` in the token must equal the gateway's `issuer` exactly (the #1 failure is an issuer mismatch). Read the realm URL from the Keycloak resource in your Platform repo and use that string in `gateway/mcp-authz.k8s.yaml`. The old lab pinned `http://keycloak.keycloak.svc.cluster.local:8080/realms/course` through `KC_HOSTNAME`; whether the Platform uses the same hostname is `[UNVERIFIED]`. Reaching it from your shell goes through a port-forward or a Codespaces forwarded port (ADR-0003); an `/etc/hosts` entry only helps if the issuer is that in-cluster name.
2. Get a token for `alice` and `bob`. `./get-token.sh` reads Secret `keycloak-lab` from the **old** install script; on the Platform those passwords live where the Platform repo puts them, so adapt the script's `sec()` function first. The scripts are outside this change; see follow-ups in `../../SLIDE-TODO-2026-11-27.md`. Inspect the token: `... | cut -d. -f2 | base64 -d 2>/dev/null | jq '{iss,aud,realm_access}'`. Expect `aud` with `mcp-gateway`, and `realm_access.roles` with `mcp-admin` for `alice`.
3. Apply the gateway policy (Kubernetes variant): `kubectl apply -f gateway/mcp-authz.k8s.yaml` after creating the server-token Secret named in its header comment. Standalone variant: `gateway/mcp-authz.standalone.yaml`.
4. `kubectl -n agentgateway-system port-forward deployment/agentgateway-proxy 8088:80`, then `./test.sh`.

Expected (design; the denial format is `[UNVERIFIED]`): no token → `401`; `bob` lists `echo`, `get-sum`; `bob` calling `purge-cache` is refused; `alice` lists all three and may purge.

5. Re-point kagent: create the Secret from the `agent-svc` token and apply `gateway/remotemcpserver-via-gateway.yaml`; point the `tools-demo` AgentTemplate at `course-tools-gw`. The agent now authenticates as a service client with role `mcp-user`. Mind the token lifetime (3600 s in the old realm file).

## Part 2 — change a role through Git, and watch the tool list change
This is the lesson of ADR-0004 in one loop. Do not use the Keycloak Admin UI for it: a UI edit is not in Git and the next sync can overwrite it `inferred`.
1. In your Platform repo, find the keycloak-config-cli input that defines the realm roles and user-role mappings. Give `bob` the `mcp-admin` role there. Commit and push.
2. Let ArgoCD sync (UI, or the `argocd app sync` command for your Keycloak application; the application name is in your repo). The config-cli hook Job runs. Read its log; a failure here is the main `[UNVERIFIED]` of this part.
3. Get a **new** token for `bob` (the old one still carries the old roles until it expires) and repeat `./test.sh`. Expected: `bob` now sees `purge-cache` and may call it.
4. Revert the commit, sync, and confirm `bob` loses it again. State in one sentence why the roles are no longer in a ConfigMap you edit by hand.

## Part 3 — SSO for the kagent UI: read it, do not enable it
SSO is on from Day 1 (ADR-0001). Do not run `kagent install --dry-run` or re-render values: the Platform is installed through ArgoCD and the chart (ADR-0002), and the old steps of this lab no longer apply. `kagent/values-oidc.yaml`, `kagent/create-oidc-secret.sh` and `kagent/networkpolicy-ui-controller.yaml` are kept as the **reference** for the values the Platform repo should contain.
1. Read the kagent values in your Platform repo: `oauth2-proxy.enabled`, `config.server.auth.mode: trusted-proxy`, `userIdClaim`. Compare with `kagent/values-oidc.yaml` (`observed` in kagent `v1.0.1` docs and values).
2. Open the UI through the proxy and sign in as `alice` (port-forward name and port from your repo).
3. **Trust boundary:** `trusted-proxy` decodes the JWT **without verifying the signature**. The controller and the UI must be reachable only through the proxy. The chart installs no NetworkPolicy. Check that your Platform repo has one, on a CNI that enforces it; if not, `kagent/networkpolicy-ui-controller.yaml` is the starting point (adapt pod labels; allow Substrate callers first).

## TLS end to end — what is actually possible
- Gateway listener TLS: `listeners[].protocol: HTTPS` + `tls.cert/key` (`examples/mcp-tls/config.yaml`, `observed`); not in these files.
- kagent → TLS endpoint: `RemoteMCPServer.spec.tls` and `ModelConfig.spec.tls` expose only `disableVerify`; custom CA fields are **deferred and absent from the served CRDs** (`credential-injection.md`). A private-CA gateway therefore cannot be trusted by the agent runtime; the platform trust bundle is the Substrate egress CA. Lab shortcut: plain `http://` in-cluster, or a publicly trusted certificate.
- Production: terminate TLS at the Ingress/Gateway with a public CA. Inside the cluster the docs allow `http://` for services "secured by a service mesh"; the course has no mesh (ADR-0012, Istio is theory only), so the Platform keeps `http://` in-cluster and relies on NetworkPolicy.

## Checkpoint
- [ ] Two tokens, two different `tools/list` results.
- [ ] You captured the exact response to `bob` + `purge-cache` (record it; it is the main `[UNVERIFIED]` item).
- [ ] You changed a role in Git, synced, and saw the tool list change for a fresh token.
- [ ] You can say why an expired `agent-svc` token stops the agent, and what `actorJwt` changes (L3.6 shows `actorJwt` at the egress gateway).

## Evidence
| Claim | Label |
|---|---|
| Keycloak via operator; realm created by `KeycloakRealmImport`; later changes via keycloak-config-cli as an ArgoCD hook | `documented` (ADR-0004, accepted 2026-11-27); not run |
| keycloak-config-cli works with Keycloak 26.8 | `[UNVERIFIED]` |
| Each Client app has its own PKCE client in the same realm | `documented` (ADR-0004); not run |
| `mcp.policies.jwtAuth` + `mcpAuthorization.rules[]` CEL, `jwt.sub`, `jwt.nested.key` | `observed` in `examples/mcp-authorization/config.yaml` v1.7.0 |
| `jwt.realm_access.roles.exists(...)` over Keycloak's list claim | `[UNVERIFIED]` |
| k8s: `backend.mcp.authorization.policy.matchExpressions`, `traffic.jwtAuthentication`, `backend.auth.secretRef` | `observed` in types and controller testdata; not run |
| Cross-namespace JWKS `backendRef` | `[UNVERIFIED]` |
| Realm JSON imports as written; `${ENV}` substitution; hostname v2 fixed URL | `[UNVERIFIED]` (documented, not run) |
| oauth2-proxy values, `trusted-proxy`, `userIdClaim` | `observed` in v1.0.1 docs/values |
| A role change in Git reaches a fresh token after an ArgoCD sync | `inferred`; the first thing to record |
| CLI: no bearer-token flag, only `--user-id` | `observed` in `go/core/cli/internal/connection/flags.go` |
