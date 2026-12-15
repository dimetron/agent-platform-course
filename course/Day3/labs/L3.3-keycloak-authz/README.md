# L3.3 — Keycloak: configure the running realm, validate JWTs, authorize each tool by claim

**Parts 1 (with step 5) and 2 ran on 2026-12-13: on an existing cluster, and part 1 again on a cluster installed from scratch. Of part 3, the sign-in of `alice` to the kagent UI ran on a second cluster installed from scratch (the controller there is in `insecure` mode); the NetworkPolicy step did not. Rewritten 2026-11-27, updated 2026-12-13** to match ADR-0001, ADR-0004 and ADR-0008 — kagent `v1.0.1` / agentgateway `v1.8.1` / Keycloak `26.8.2`. Ukrainian: [README.uk.md](README.uk.md). Next lab on the same gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.md) (workload identity next to this human identity).

**The NetworkPolicy step ran later on 2026-12-13** (an existing cluster, Istio Add-on on): with `kagent/networkpolicy-ui-controller.yaml` (rewritten with the Platform's pod labels) a pod in the namespace `default` could no longer connect to the kagent controller (`HTTP 200` before, no connection after) or to the UI; `task health` stayed OK with all 11 Agents answering, and the A2A route through the gateway still answered `200`. With the policies on, a call from inside the oauth2-proxy pod to the UI answered `200`. Not checked: a signed-in browser session through oauth2-proxy with the policy on. The policies were removed afterwards: the Platform still installs none.

**Recording:** [recording.gif](recording.gif) (parts 1 and 2: per-tool rules, then a role granted through Git with `task users`), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape) on 2026-12-13, on a cluster installed from scratch. To record again: `vhs recording.tape` in this folder.

## Nothing is installed here
Keycloak has been running since Day 1: the Keycloak Operator installed by ArgoCD, with its PostgreSQL on CloudNativePG. Day 3 only **configures** it. `keycloak/install.sh` (plain Deployment, realm from a ConfigMap, written for the 2026-11-15 draft) is **superseded by the Platform's operator install**. It stays in the folder for reference; do not run it on the Platform.

Same for the kagent UI SSO: the Platform already has it on from Day 1. Part 2 below is about reading it, not turning it on.

## Goal
Roles become tool permissions: the gateway validates a Keycloak JWT and evaluates CEL rules (`mcpAuthorization`) on `mcp.tool.name` and claims. And you change those roles the production way: through Git, not through the Admin UI. Time: 75 min. Needs L3.1 (k8s Gateway) and L3.2.

## How the realm is managed
| Stage | Mechanism | Why |
|---|---|---|
| First creation | `KeycloakRealmImport` (Keycloak Operator) | It only **creates** realms: "does not update or delete those" |
| Later changes to realm roles and users | the list `realmConfig` in `course/platform/components/keycloak/values.yaml`; the Job `keycloak-realm-config` (keycloak-config-cli `6.6.0`) applies it after every sync of the ArgoCD Application `keycloak` | Roles follow Git; otherwise the per-tool authorization below drifts from what Git says. **Clients and mappers are not covered yet**: they still come only from the realm import |
| Each Client app | its own public OIDC client (PKCE, no secret) in the **same** realm as the kagent UI | Same login; each app holds its own token and can be revoked alone. Mention only; L3.5 shows the token use |

`observed` 2026-12-13 on an existing cluster: the realm is `platform`, Keycloak's Service is `keycloak-service.keycloak.svc:8080`, the public issuer is `http://keycloak.localhost:8080/realms/platform`, the roles `mcp-user` and `mcp-admin` and the users `alice` (both roles) and `bob` (`mcp-user`) exist, and their password is `task password-users` (the Secret `keycloak/platform-realm-secrets`, key `REALM_USERS_PASSWORD`). Not in the Platform yet: the audience mapper `mcp-gateway`, the service client `agent-svc`, `keycloak/realm-course.json` (written for the old install, realm `course`) is not used.

## Part 1 — the gateway checks tokens, roles become tool permissions
1. The issuer. `iss` in the token must equal the gateway's `issuer` exactly (the #1 failure is an issuer mismatch). On the Platform it is `http://keycloak.localhost:8080/realms/platform`, also for a token a pod asks for through the Service; the gateway must fetch the keys from the Service URL (`http://keycloak-service.keycloak.svc:8080/realms/platform/protocol/openid-connect/certs`), because `*.localhost` in a pod points at the pod itself. Put both in `gateway/mcp-authz.k8s.yaml`, which still names the old realm `course`.
2. Get a token for `alice` and `bob` through the public client `platform-cli`: `curl -s -d grant_type=password -d client_id=platform-cli -d username=bob --data-urlencode "password=$(task -d ../../../platform password-users)" http://keycloak.localhost:8080/realms/platform/protocol/openid-connect/token | jq -r .access_token`. Inspect it: `... | cut -d. -f2 | base64 -d 2>/dev/null | jq '{iss,aud,realm_access}'`. `realm_access.roles` is there; `aud` has no `mcp-gateway` yet, so either leave `audiences` out of the gateway policy or add the mapper by hand and note that it is not in Git. `./get-token.sh` still reads the Secret `keycloak-lab` of the **old** install script and does not work on the Platform.
3. Apply the gateway objects: create the Secret named in the header comment of `gateway/mcp-authz.k8s.yaml`, then `kubectl apply -f gateway/mcp-authz.k8s.yaml`. They live in `agentgateway-system`, because the listener `mcp` of `agentgateway-proxy` only takes routes from its own namespace; the route is `/mcp/course-tools`. Check: `kubectl -n agentgateway-system get agentgatewaypolicy course-tools-authn-authz -o jsonpath='{.status.ancestors[0].conditions[*].message}'` says "Policy accepted" and "Attached to all targets". Standalone variant: `gateway/mcp-authz.standalone.yaml` (not run).
4. `./test.sh` (it opens its own port-forward to the listener `mcp`, sends the gateway's virtual key `mcp` as `x-api-key` and the Keycloak token as `Authorization: Bearer`).

Observed 2026-12-13: no virtual key → `401`; virtual key and no Keycloak token → `401 authentication failed`; `bob` lists `echo`, `get-sum`; `bob` calling `purge-cache` gets the JSON-RPC error `{"code":-32602,"message":"unknown resource"}` (HTTP 400): for him the tool does not exist; `alice` lists all three and `purge-cache` answers `{"purged":"reports"}`.

5. Re-point kagent: create the Secret `gateway-mcp-auth` from a user's token (the command is in the header of `gateway/remotemcpserver-via-gateway.yaml`), apply that file, and make an Agent whose tool server is `course-tools-gw`. `observed` 2026-12-13 with `bob`'s token: the RemoteMCPServer reported "Discovered 2 MCP tools", an Agent on it answered 42 for `get-sum` 20+22, and had no `purge-cache`. The token lives 300 s; after that the gateway answers 401. The realm has no service client (`agent-svc`) yet, so there is no token that outlives a demonstration.

## Part 2 — change a role through Git, and watch the tool list change
This is the lesson of ADR-0004 in one loop. Do not use the Keycloak Admin UI for it: a UI edit is not in Git and the next sync can overwrite it `inferred`.
1. Give `bob` the role in Git. Either edit `realmConfig` in `components/keycloak/values.yaml` of your Platform repo by hand, or let the Go command do the edit: `task -d ../../../platform users -- grant bob mcp-admin`. Look at the difference first: `task -d ../../../platform users -- status` shows `bob` as DIFFERENT (Git has the role, Keycloak does not).
2. Apply it: commit and push, or on the Local deploy `task -d ../../../platform users -- apply` (it pushes to the cluster's Gitea, waits for the PostSync Job `keycloak-realm-config` and prints the status). `observed` 2026-12-13: the Job was complete 21 to 24 s after the push. Its log: `kubectl -n keycloak logs job/keycloak-realm-config`.
3. Get a **new** token for `bob` (the old one keeps its roles until it expires, 300 s) and read `realm_access.roles`: `mcp-admin` is there. With part 1 in place, repeat `./test.sh`: `bob` now lists three tools (a token issued before the change still listed two).
4. Revert the commit, push, and confirm `bob` loses the role again. Then two experiments from the recorded run: take the role from `bob` in the Keycloak admin console and see that nothing puts it back until the next sync; remove a user from the list and see that the user still exists and can sign in. State in one sentence what "the realm follows Git" does and does not promise.

## Part 3 — SSO for the kagent UI: read it, do not enable it
SSO is on from Day 1. Do not run `kagent install --dry-run` or re-render values: the Platform is installed through ArgoCD and the chart, and the old steps of this lab no longer apply. `kagent/values-oidc.yaml`, `kagent/create-oidc-secret.sh` and `kagent/networkpolicy-ui-controller.yaml` are kept as the **reference** for the values the Platform repo should contain.
1. Read the kagent values in your Platform repo: `oauth2-proxy.enabled`, `config.server.auth.mode: trusted-proxy`, `userIdClaim`. Compare with `kagent/values-oidc.yaml`.
2. Open the UI through the proxy and sign in as `alice` (port-forward name and port from your repo).
3. **Trust boundary:** `trusted-proxy` decodes the JWT **without verifying the signature**. The controller and the UI must be reachable only through the proxy. The chart installs no NetworkPolicy. Check that your Platform repo has one, on a CNI that enforces it; if not, `kagent/networkpolicy-ui-controller.yaml` is the starting point (adapt pod labels; allow Substrate callers first).

## TLS end to end — what is actually possible
- Gateway listener TLS: `listeners[].protocol: HTTPS` + `tls.cert/key`; not in these files.
- kagent → TLS endpoint: `RemoteMCPServer.spec.tls` and `ModelConfig.spec.tls` expose only `disableVerify`; custom CA fields are **deferred and absent from the served CRDs** (`credential-injection.md`). A private-CA gateway therefore cannot be trusted by the agent runtime; the platform trust bundle is the Substrate egress CA. Lab shortcut: plain `http://` in-cluster, or a publicly trusted certificate.
- Production: terminate TLS at the Ingress/Gateway with a public CA. Inside the cluster the docs allow `http://` for services "secured by a service mesh"; the Platform keeps `http://` in-cluster and relies on NetworkPolicy by default. Since 2026-12-13 there are two options, both off by default: an HTTPS listener on `platform-ingress` with a cert-manager certificate (`INGRESS_TLS=true`) and the Istio Add-on in ambient mode, which gives mutual TLS between the pods of `agentgateway-system`, `keycloak`, `observability` and `kagent` (`ISTIO=true`; see `course/platform/README.md`). The mesh does not cover `ate-system`, so not the Substrate egress gateway.

## Checkpoint
- [ ] Two tokens, two different `tools/list` results.
- [ ] You captured the exact response to `bob` + `purge-cache` and compared it with the one recorded above.
- [ ] You changed a role in Git, synced, and saw the tool list change for a fresh token.
- [ ] You can say why an expired `agent-svc` token stops the agent, and what `actorJwt` changes (L3.6 shows `actorJwt` at the egress gateway).
