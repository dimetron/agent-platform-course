# Day 3 — Governed traffic, enterprise security and extensions

**Crash Course: Enterprise Agent Platform on Kubernetes and Agent Substrate** (FWDays Academy). Mentor: Дмитро Рашко, Platform Architect.
Ukrainian twin: [Lecture.uk.md](Lecture.uk.md). Deck: [slides.html](slides.html). Labs: [labs/README.md](labs/README.md).

**Status: UNTESTED, updated 2026-11-27** to the accepted ADRs in `docs/adr/` (ADR-0001, -0004, -0008, -0012, -0013, -0017, -0019) and the accepted Extensions block. Nothing here was run on a cluster. Times: Europe/Prague. Evidence labels: `documented`, `observed` (read in source), `inferred`, `[UNVERIFIED]`.

## Update 2026-12-04 — what the first recorded run changes for Day 3

Day 1's Production install ran once on the target pin (Local deploy, macOS arm64): [DRY-RUN-GA-2026-12-04](../../research/dry-runs/DRY-RUN-GA-2026-12-04.md). **No Day 3 lab was run; every lab here stays UNTESTED.** What the run adds:

- **"Day 3 installs nothing" is not true yet.** The Platform repo ([`course/platform/`](../platform/README.md)) installs agentgateway but **not Keycloak**. L3.3 and every SSO step have nothing to configure until Keycloak is added to the Platform repo (ADR-0004).
- **The gateway objects exist and are accepted** (`observed`): Gateway `agentgateway-proxy` (Programmed), `AgentgatewayBackend` `openai` with `policies.auth.secretRef` (Accepted), HTTPRoute `openai` for `/v1/chat/completions` and `/v1/responses`, all in `agentgateway-system`. No request was sent through them: no provider key was set in the run.
- **A real default-deny to teach from.** The `substrate` chart puts ten NetworkPolicies on `ate-system`, with `default-deny-ingress` first. The run hit it: a CloudNativePG database in that namespace was unreachable, `ate-api-server` hung with no log line and failed its startup probe, until a NetworkPolicy for the database was added. It is a short, true story for the egress and policy block.
- **The Agent condition `EgressPoliciesApplied`** exists and read "All requested egress grants are admitted" on a test Agent whose only origin is the gateway Service (`observed`). Whether the Actor then reaches that Service is `[UNVERIFIED]`.
- **Not in the Platform repo yet:** the ADR-0013 rules (no wildcard `EgressPolicy`, the NetworkPolicy for `169.254.169.254/32`), and any `RemoteMCPServer`.

## Stack (pin: ADR-0008, accepted 2026-11-27)

The pin is kagent `v1.0.1`, fork `kagent-dev/substrate v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` with node `v1.37.0` (ADR-0008 as amended). `AGENTS.md` still names alpha14 and `PROPOSAL-2026-11-27-ga-pin.md` does not exist yet; the ADR says that proposal must carry the evidence and fix `AGENTS.md`. Source of the version facts: [GA-STACK-FACTS-2026-11-15](../../research/notes/GA-STACK-FACTS-2026-11-15.md).

**Day 3 installs nothing (ADR-0001).** Everything below, Keycloak and agentgateway included, has been running since Day 1 from your Platform repo through ArgoCD. Day 3 configures it.

| Component | Version | Evidence |
|---|---|---|
| kagent | `v1.0.1` | tag read |
| Substrate fork | `kagent-dev/substrate v1.0.0` (what kagent v1.0.1 pins) | `observed` |
| agentgateway | `v1.7.0` | tag read |
| Keycloak | `26.8.2`, through the Keycloak Operator (kustomize, ADR-0004); image digest read from quay.io API 2026-11-15 | `documented` + `observed` |
| MCP Go SDK | `go-sdk v1.8.0` (linked by kagent; tag verified by `git ls-remote`) | `observed` |
| A2A Go SDK | `a2a-go/v2 v2.7.0` (linked by kagent) | `observed` |
| ADK Go | kagent v1.0.1 links `adk/v2 v2.6.0` (the facts note said `v2.5.0`; corrected); latest tag `v2.7.1` | `observed` / `[UNVERIFIED]` for 2.7.x |
| Go | `1.27.3` (kagent `go.mod`) | `observed` |
| kind / node | kind `v0.33.0`, `kindest/node:v1.37.0` (ADR-0008 amendment). Never run with kagent `v1.0.1` + fork `v1.0.0`; fallback kind `v0.31.0` + node `v1.35.0` | `documented` (ADR); `[UNVERIFIED]` on a cluster |

CRDs are all `api.kagent.dev/v1alpha3`: a GA release with an alpha API version, so field names may still change.

## Outcomes

After Day 3 a learner can:

1. Draw the traffic path client → gateway → agent → MCP and name the credential on every arrow.
2. Route model traffic across providers through agentgateway and explain alias, priority group, health eviction.
3. Authorize each MCP tool call by JWT claim with CEL `mcpAuthorization.rules`, and say what is enforced at the agent, the gateway and the server.
4. Change a role in the already-running Keycloak realm through Git (keycloak-config-cli via ArgoCD), see the tool list change, read the kagent UI SSO setup and state the `trusted-proxy` trust boundary.
5. Name who can call the Substrate control plane and the kagent controller, and why clients must not.
6. Show kagent used as an MCP server by other clients (`list_agents`, `invoke_agent`; `[UNVERIFIED]` at v1.0.1). The other extension points (`RemoteMCPServer` for your own server, `SandboxTemplate`, `byo` harness) are in the bonus pack (ADR-0019).
7. Restrict network access with `EgressPolicy`, state the Platform's two egress rules (no `*`; block `169.254.169.254/32`), why the fork needs them, and read the two "known gaps" probes (egress loopback, resume timeout).
8. Call an agent from a client over A2A through the gateway with the client's own token.
9. Explain credential brokering: the egress gateway injects a Secret and then an Actor JWT, the 401 → 201 → 403 sequence, and why the policy follows the Actor across Suspend and resume; and tell human identity (Keycloak JWT) from workload identity (Actor JWT).
10. Describe the tenancy model: one namespace per team, `allowedNamespaces` for shared models and MCP servers, kagent's owned-resource RBAC (`[UNVERIFIED]` at v1.0.1).

## Timing (180 min live; labs are homework)

Retimed 2026-11-27 to fit 180 minutes (ADR-0019). Extensions shrinks to the kagent-as-MCP-server demo; the rest of Extensions is in the bonus pack. Keycloak, credential brokering (4b / L3.6), egress and A2A keep their slots.

| Min | Section | Type |
|---|---|---|
| 0–5 | 1. Why governed traffic; the traffic path | lecture |
| 5–20 | 2. Models: aliases, multi-provider routing, failover | lecture + demo D1 (demo-only; L3.1 is homework) |
| 20–45 | 3. MCP: tools, allowlist, per-tool authorization | lecture + demo D2 |
| 45–55 | break | — |
| 55–85 | 4. Identity: Keycloak (configured, not installed), UI SSO, TLS, who may call what; 4b. workload identity and credential brokering | lecture + demos D3, D6 |
| 85–95 | 4c. Tenancy: one namespace per team | short lecture + one checkpoint |
| 95–105 | break | — |
| 105–135 | 5. Extensions: kagent as an MCP server (`list_agents`, `invoke_agent`) | lecture + demo D7 |
| 135–155 | 5b. Egress: EgressPolicy, Platform rules, known gaps | lecture + demo D4 + two probes |
| 155–170 | 6. Clients over A2A through the gateway | lecture + demo D5 |
| 170–180 | Checkpoint, caveats, homework, Q&A | wrap-up |

Total: 160 min of content plus 20 min of breaks. Models and MCP lose time against the older plan; if a section runs over, cut D1 to a config walk-through first. Headroom and Cross-App Access stay as one slide each. L3.6 stays in its slot as a demo (D6), hands-on only as homework. A2A stays in Day 3 (the 11-04 proposal's move to Day 4 was not accepted).

## 1. Why governed traffic

An agent is a loop that calls models and tools with credentials. Without a control point, every agent holds provider keys, every tool trusts whoever connects, and nobody can answer "who called what". Day 3 puts **two gateways** on the path and keeps them distinct:

- **Substrate's egress gateway** (installed with Substrate): enforces the per-Actor allowlist (`EgressPolicy`) and **injects credentials** by destination. The runtime holds only an inert placeholder (`credential-injection.md`, `observed`).
- **agentgateway** (the course's gateway, `agentgateway-system`): terminates client auth, routes models, validates JWTs and authorizes each MCP tool call.

```mermaid
flowchart LR
    C["Client<br/>web UI / CLI / mobile"] -->|"HTTPS, client token"| P["oauth2-proxy<br/>or agentgateway"]
    P -->|"A2A JSON-RPC /agents/ns/name"| K["kagent controller<br/>A2A gateway :8083"]
    K -->|"private, actor identity"| A["Actor<br/>agent runtime in sandbox"]
    A -->|"placeholder header"| E["Substrate egress gateway<br/>allowlist + credential injection"]
    E -->|"HTTP, model alias"| G["agentgateway<br/>LLM + MCP"]
    G -->|"provider key"| M["Model providers<br/>OpenAI / Anthropic"]
    G -->|"MCP Streamable HTTP, per-tool CEL"| S["Go MCP server<br/>/mcp, server token"]
```

Teaching point: the arrow labels are the course. A client never gets a control-plane credential; an agent never gets a provider key or a tool token.

## 2. Models: aliases, routing, failover (L3.1)

- **Alias.** Standalone `llm.models[]`: `name: smart` maps to a provider and model; `anthropic/*` with a CEL `stripPrefix` maps a family. kagent's `ModelConfig` names `smart` and a `baseUrl`; changing provider is a gateway edit (`examples/llm-basic`, `observed`).
- **Failover.** `AgentgatewayBackend.spec.ai.groups[]` are priority groups; `AgentgatewayPolicy.spec.backend.health` with `unhealthyCondition` and `eviction{duration, consecutiveFailures, restoreHealth}` removes a failing provider. Without `eviction` a failure only lowers a health score (field doc, `observed`). The standalone route form has the same fields under `ai.groups[].providers[].policies.health`.
- **Keys** live in gateway Secrets (`auth.secretRef`, key `Authorization`) or env vars, not in kagent.
- `[UNVERIFIED]`: that 401/429 trigger eviction when added to the expression, and that an OpenAI-format request is translated for an Anthropic fallback. The only upstream failover test uses two OpenAI-type providers.
- **✏️ EDIT 2026-11-15 (Headroom):** the gateway can tell you how many tokens went through it, but it does not make the prompt smaller. A compression proxy such as Headroom (`headroom-ai` `v0.44.0`, Apache-2.0) shrinks tool results and history *before* the gateway: harness → `headroom proxy` → agentgateway → provider. The upstream is set with `OPENAI_TARGET_API_URL`, and the provider key stays in the gateway. A single-run third-party test (Maniak, 2026-06-22, Enterprise agentgateway) found savings of up to 63% on large payloads. On small payloads cost went *up* by 49%, because rewritten prompts break the provider's prefix cache. Commit SHAs were also mangled. Gateway token metrics then count compressed tokens. The test stacked compression with `toolMode`, which is Enterprise-only and absent from OSS `v1.7.0`. Thoughtworks Technology Radar Vol. 35 (November 2026) puts "naive context compression" in Caution and names Headroom, for the same reasons. Teach this as "measure first", not as a default. Notes: `research/notes/AGENTGATEWAY-HEADROOM-2026-11-15.md`.

## 3. MCP: tools, allowlist, per-tool authorization (L3.2, L3.3)

Three layers, each answers a different question:

| Layer | Where | Question | Config |
|---|---|---|---|
| Agent allowlist | kagent | what *may the model see*? | `AgentTemplate.spec.tools[].mcp.tools` (empty = all tools) |
| Gateway authorization | agentgateway | who may *call* it? | `mcpAuthorization.rules` (CEL on `mcp.tool.name`, `jwt.*`) |
| Server check | the MCP server | is the caller the gateway? | bearer token from a Secret |

Rules are alternatives (any true rule allows). Example (`observed` shape in `examples/mcp-authorization`; the list-claim CEL is `[UNVERIFIED]`):

```yaml
mcpAuthorization:
  rules:
  - 'mcp.tool.name == "echo"'
  - 'mcp.tool.name == "get-sum" && jwt.realm_access.roles.exists(r, r == "mcp-user")'
  - 'mcp.tool.name == "purge-cache" && jwt.realm_access.roles.exists(r, r == "mcp-admin")'
```

Per the agentgateway docs a denied tool is filtered out of `tools/list`; the response to a denied `tools/call` is `[UNVERIFIED]` and is the first thing L3.3 must record.

### The credential flow

```mermaid
sequenceDiagram
    autonumber
    participant U as Client (alice)
    participant KC as Keycloak
    participant R as Agent runtime (Actor)
    participant E as Substrate egress gateway
    participant G as agentgateway
    participant S as Go MCP server
    U->>KC: password grant (lab) / OIDC login
    KC-->>U: access token (iss, aud=mcp-gateway, realm_access.roles)
    Note over R: runtime knows only a placeholder
    R->>E: tools/call, Authorization: placeholder
    E->>G: same request, Authorization: Bearer agent-svc token (from Secret via headersFrom)
    G->>KC: JWKS fetch (cached)
    G->>G: verify iss/aud/exp; evaluate CEL on mcp.tool.name + claims
    G->>S: allowed call, Authorization: Bearer server token (backendAuth)
    S-->>G: result
    G-->>R: result (or denial)
```

Key facts (all `documented` in kagent `credential-injection.md`):
- `RemoteMCPServer.headersFrom` with a Secret: the Secret holds the **full header value**; Substrate's gateway replaces the placeholder. The agent never sees it.
- `headersFrom` cannot supply `Authorization` when `tokenPassthrough` or `actorJwt` is set. Different credentials for the same origin + header are rejected; credential cache refresh is up to five minutes.
- A static Keycloak token expires. Options: refresh the Secret; `tokenPassthrough` (forward the caller's token; Go runtime only); `actorJwt` (Substrate mints and refreshes an Actor token the destination validates). L3.3 uses the first; L3.6 shows the egress-gateway mechanics behind the third, from the book's run; in practice they are `[UNVERIFIED]` on the Platform.

## 4. Identity: Keycloak, UI SSO, TLS, who may call what (L3.3, L3.6)

- **Keycloak** (26.8.2) is the authorization server; agentgateway is the resource server that validates tokens; MCP servers stay token-unaware. Fix the issuer: `iss` must equal the gateway's `issuer` exactly. Roles reach the token through a mapper (`realm_access.roles`); the audience through an audience mapper.
- **Keycloak is already running; Day 3 configures it (ADR-0001, ADR-0004).** The Keycloak Operator is installed by ArgoCD. The realm is created once with `KeycloakRealmImport`, which only creates realms ("does not update or delete those", keycloak.org, `documented`). Every later change, roles and clients, goes through keycloak-config-cli as an ArgoCD sync hook from Git, so that the per-tool authorization by JWT claim taught here cannot drift from what Git says. keycloak-config-cli with Keycloak 26.8 is `[UNVERIFIED]`. The old `install.sh` of L3.3 is superseded. Each Client app gets its own public PKCE client (no secret) in the same realm as the kagent UI: the same login, each app with its own revocable token (mention only; L3.5 uses a token).
- **kagent UI SSO** (on from Day 1; L3.3 part 3 reads it): `oauth2-proxy.enabled: true` + `config.server.auth.mode: trusted-proxy` + `userIdClaim`. The proxy owns sign-in, cookies and token refresh; the controller **decodes JWT claims without verifying the signature**. Therefore the controller and UI must be reachable only through the proxy: the chart installs no NetworkPolicy. Authorization defaults to `NoopAuthorizer`; "roles → tool permissions" is enforced at the gateway, not by kagent.
- **TLS end to end**: gateway listeners can serve HTTPS (`examples/mcp-tls`), but kagent's `RemoteMCPServer.tls` and `ModelConfig.tls` expose only `disableVerify`; custom CA fields are deferred and absent from the CRDs. Use a public CA at the edge and, inside the cluster, either a mesh or `http://`. The Platform has no mesh (see the Istio block below), so it keeps `http://` in-cluster and relies on NetworkPolicy.
- **Who may call the control plane**: users and clients through the controller's authenticated API/A2A/MCP listener (default mode `insecure`: trusts `X-User-Id`; do not expose). Actors authenticate with **actor JWTs**, verified and bound to the current session; an invalid actor credential cannot fall back to user auth. Control-plane MCP calls cannot authenticate as an Actor. The Substrate `Control` API has its own access policies.
- `[UNVERIFIED]` at the current pin: an open finding recorded at the old pin (fork `v0.5.0-alpha2`, 2026-10-24) said `Control.MintActorJWT` and `MintActorCertificate` carry `TODO(authz)`, i.e. no authorization rule. Not re-checked at fork `v1.0.0`. Teach it as a question to ask, not a fact.
- **✏️ EDIT 2026-11-15 (Cross-App Access):** **Cross-App Access (XAA)**, IETF `draft-ietf-oauth-identity-assertion-authz-grant-06` (a draft, not an RFC), lets the agent act for the signed-in user with no second consent screen. The enterprise IdP swaps the user's SSO ID token for a short-lived **ID-JAG** scoped to one target app (RFC 8693 token exchange). The target app's authorization server swaps the ID-JAG for its own access token (RFC 7523 `jwt-bearer` grant). The MCP profile of this flow is the extension `io.modelcontextprotocol/enterprise-managed-authorization`. agentgateway `v1.7.0` can run both exchanges for a backend (`AgentgatewayPolicy` `backend.auth.crossAppAccess`, `documented` in source). That would replace the static server token with a per-user token minted at call time. Stock Keycloak `26.8.2` can only *accept* an ID-JAG (experimental feature `identity-assertion-jwt`); issuing one is still open (keycloak#48818). So this is a concept block, not a lab. Whether the caller's token reaches the gateway through kagent is `[UNVERIFIED]`. Notes: `research/identity/2026-11-15-cross-app-access-id-jag.md`.

**Istio: theory only (ADR-0012).** Istio 1.32 in ambient mode shows up in every candidate stack of the nightly proposals, but it is neither a Platform component nor an Add-on, and no Day depends on a mesh. Teach it as the answer to one question: "who secures pod-to-pod traffic inside the cluster, which `RemoteMCPServer.tls` (only `disableVerify`) cannot?" A mesh can give workload-to-workload mTLS identity without changing the agent; agentgateway already covers the traffic topics of this Day, and the Platform is heavy for a Codespace (ADR-0003). What a mesh would add on top of Substrate's own pod-certificate identity is `[UNVERIFIED]`; the Istio documentation was not read for this course. No lab installs Istio.

### 4b. Workload identity: credential brokering at the egress gateway (L3.6, book Chapter 6, ADR-0017)

Human identity is the Keycloak JWT (above). **Workload identity** is the **Actor JWT**: Substrate mints it for one Actor, and the destination verifies it. L3.6 puts them side by side. The lab comes from Chapter 6 of the Agent Substrate book (`solo-io/substrate-book-src`, Apache-2.0, commit `e655c83`), reused by reference through a course adapter. **The adapter is not built, so this lab is UNTESTED**; all results below are from the book's own run on its own cluster (`documented`, not `observed` by us).

The Actor sends `Authorization: placeholder` and never holds the token. The egress gateway (`atenet-egress`, Substrate's own, not the course's agentgateway) swaps the value, in this order:

| Step | Actor's policy | Result (book) | Decision shown |
|---|---|---|---|
| 1 | none | DNS error, `status: null` | no policy, denied before leaving the sandbox |
| 2 | hostname rule only | **401** `Authorization header is not a bearer token` | allowing a destination is not granting a credential |
| 3 | `replaceHeaders` with `credentialUri: ate-secret://k8s.io/default/workbench-secrets/git-token/token` | **201**, service sees the real token's fingerprint, Actor still sees `placeholder` | the Secret is injected |
| 4 | same, URI in a namespace the Atespace was not granted | **403** `actor egress policy denied` | the provider's grant decides, not whether the Secret exists |
| 5 | add header `Actor-Assertion` with `actorJwt{audiences, expirationSeconds: 600}` | **201**, service shows `actor/<atespace>/<name>` and the Actor's UID | workload identity |
| 6 | Suspend, resume, publish again | **201**, same UID | the policy belongs to the Actor, not the Worker |

```mermaid
sequenceDiagram
    autonumber
    participant R as Actor (sends placeholder)
    participant E as atenet-egress (Substrate egress gateway)
    participant P as credential provider (grant check)
    participant I as Substrate control plane (mints Actor JWT)
    participant S as destination service
    R->>E: publish, Authorization: placeholder, Actor-Assertion: placeholder
    E->>E: find the Actor's EgressPolicy (none: DNS refused; hostname only: 401 at the service)
    E->>P: FetchSecret ate-secret://k8s.io/... (Atespace grant for the namespace?)
    P-->>E: token over mTLS (or refusal: 403 to the Actor, reason only in the gateway log)
    E->>I: mint Actor JWT for audience, 600 s
    I-->>E: ES256 JWT, sub actor/atespace/name
    E->>S: Authorization: Bearer token, Actor-Assertion: JWT
    S->>S: verify the JWT against the Substrate IdP, check audience
    S-->>R: 201
```

Same ideas as L3.3, different mechanics: there the caller sends a Keycloak token that the course's gateway validates; here the Actor sends nothing real and the gateway attaches both credentials after the request left the sandbox. "One gateway" is true only as one request path built on agentgateway, in two instances (the course's agentgateway for L3.3, `atenet-egress` for L3.6); whether one instance can do both is `[UNVERIFIED]`.

Limits to teach (`documented` by the book): the grant is per Atespace and covers a whole namespace, with no TTL or revocation handle; the gateway caches a resolved Secret (300 s in the book's run, per Actor and URI) and the minted JWT, keyed by name not UID, so a recreated Actor can inherit a JWT; HTTPS interception is not covered. Upstream `v1.0.1` shortens the provider cache to a 10 s default; the fork lacks it (`[UNVERIFIED]` for the Platform). The OpenBao variant (credentials from OpenBao instead of a Kubernetes Secret) is bonus material, proposed as L3.7.

### 4c. Tenancy: one namespace per team (about 10 min, ADR-0019)

Concept, then one checkpoint. No lab.

- **Boundary.** One Kubernetes namespace per team holds that team's Agents, `AgentTemplate`s, Secrets and `EgressPolicy` objects. The namespace is already the sharing boundary for egress policies and their credentials (`documented`, see section 5b).
- **Sharing in.** A platform namespace owns the shared `ModelConfig` and MCP servers. A tenant namespace can reference them only if the target's `allowedNamespaces` lists it. `RemoteMCPServer.allowedNamespaces` is `observed` as a field in kagent's v1alpha3 types (GA-STACK-FACTS-2026-11-15). Cross-namespace references from Agents to `ModelConfig` and `RemoteMCPServer` came in kagent #3382 (merged to main 2026-10-28; `documented` in `PROPOSAL-2026-10-29-crosscutting.md`); Secrets and ConfigMaps stay local. Whether #3382 is in `v1.0.1` is `[UNVERIFIED]`.
- **Revocation caveat** (from #3382, `documented` for main): when a reference is denied, the last good revision keeps serving new sessions until a replacement is prepared. Plan revocation as "remove the reference, then replace the revision", not "remove the reference".
- **Owned-resource RBAC.** What kagent creates for an Agent (its owned resources) carries its own RBAC, so a team's Agent does not need cluster-wide rights. The exact objects and verbs at `v1.0.1` are `[UNVERIFIED]`: do not teach a list.
- **Reading material, not live:** the controller RBAC audit. At rc1 the controller granted core `"*"`; kagent #3378 (main) narrows it (`documented` in `PROPOSAL-2026-11-02-crosscutting.md`; `[UNVERIFIED]` at `v1.0.1`).
- **Whether all of this exists at `v1.0.1` is `[UNVERIFIED]`.** Say it on the slide.

**Checkpoint (one question, written answer).** In your Platform repo, name the namespace that holds the shared model and MCP server, name the `allowedNamespaces` entry that lets a team namespace use them, and write down what you expect kagent to report when you remove that entry (the condition or event name is `[UNVERIFIED]`; record what you observe later).

## 5. Extensions: kagent as an MCP server (30 min live; ADR-0019)

Extensions shrinks to one demo. The rest of the block (own MCP server as an extension, `SandboxTemplate`, `byo` harness, the `mcp-desktop-demo` case study) is in the bonus pack: see "Bonus pack" below. L3.2 and L3.4 stay as homework labs.

**The idea.** kagent exposes its own MCP endpoint. Another harness (Cursor, Claude Code, pi-go) can list the Agents it may see and start or continue a conversation with one, through the same A2A creation path and authorization scope. Two tools:
- `list_agents`: lists Agents.
- `invoke_agent`: a client passes `agent: {namespace, name}` to start a conversation, or `session_id` to continue one.

Evidence: kagent #3486 (merged to main 2026-11-02) added `list_agents` and renamed `invoke_session` to `invoke_agent` (`documented`, `PROPOSAL-2026-11-02-crosscutting.md`). **Whether these tools exist at `v1.0.1`, and under these names, is `[UNVERIFIED]`**: the 11-02 research flagged it as main-only, not on the rc1 pin, and the source at the `v1.0.1` tag has not been read for this. Do not teach the names as fact until it is read. No command is given here because none was run (`UNTESTED`).

**Demo D7 (about 10 min), only if the tools exist at the pin:** point an MCP client at kagent's MCP endpoint, call `list_agents`, then `invoke_agent` for one Agent, and show that the caller's authorization scope applies (a tenant sees its own namespace, tie back to 4c). Fallback: one slide with the tool shapes above, marked `[UNVERIFIED]`.

Plan for 30 min: 5 min the idea, 10 min the traffic path (client token, gateway, kagent MCP, A2A creation path), 10 min demo D7 or fallback, 5 min what this does and does not authorize.

## 5b. Egress: EgressPolicy, Platform rules and known gaps (L3.4; 20 min)

**Platform egress rules (ADR-0013).** No `EgressPolicy` in the Platform repo may allow `*`, and a NetworkPolicy blocks `169.254.169.254/32` (cloud metadata) from every agent namespace. Teach the reason, not just the rule: the fork `v1.0.0` lacks the egress hardening that upstream `agent-substrate/substrate v1.0.1` added (the gateway refuses to dial loopback, link-local and metadata addresses after DNS resolution, #3881; `documented`, nightly 2026-11-20). In the fork, an actor with a `*` rule could in principle reach the metadata server or Envoy's admin port through the gateway; that is `inferred` from the missing filter and not reproduced on a cluster (`[UNVERIFIED]`). `kagent v1.0.1` does not include Substrate `v1.0.1`. Whether a NetworkPolicy in the agent namespace covers the gateway's own dial is `[UNVERIFIED]`.

**EgressPolicy** (L3.4): `destinations[].origin` = scheme + DNS name (+port); no paths, IPs or non-HTTP; wildcard = exactly one label; up to 16 policies per workload, 256 final rules; references are additive; selected on the **Agent** or `SandboxTemplate`, not on template or Harness. Condition `EgressPoliciesApplied` reports `Applied` / `EgressPolicyNotFound` / `InvalidEgressPolicy` / `EgressGrantConflict`. Policy edits update running actors without a new revision; convergence is asynchronous. The namespace is the sharing boundary for policies and their credentials.

**Known gaps checkpoints (ADR-0019; details and steps in L3.4).** Two probes show the fork's real limits next to the ADR-0013 rules. Both are `UNTESTED`; the expected results are `inferred` or from a research proposal, not from a run.
1. **Egress-loopback probe.** A throwaway actor with a rule that allows a test hostname resolving to `127.0.0.1`. Upstream Substrate `v1.0.1` (#3881, cherry-picked to release-1.0 as #3969) refuses loopback, link-local and metadata addresses: expected HTTP 403 `egress gateway does not connect to loopback, link-local or metadata addresses`. Fork `v1.0.0` does **not** have that fix (`observed` 2026-11-27: fork tag `563df06` of 2026-11-06 predates #3881's merge on 2026-11-18; `resolved_address_filter` is absent at the tag and on fork `main` of 2026-11-23; no fork PR carries it, per `github/kagent.dev/substrate/`), so the expected result on the fork is "not refused by the gateway" (`inferred`). ADR-0013 closes a real gap at the pin.
2. **Resume-timeout probe** (upstream #3361). Oversubscribe the pool and record what a client gets when resume exceeds the budget. Upstream `v1.0.1`: `503 actor <ref> is still resuming, retry`. Fork `v1.0.0`: expected empty 504 or gRPC `Unavailable` (`[UNVERIFIED]`).

### Bonus pack: the other extension points (not taught live)

Bonus pack, not in the 30-minute slot (ADR-0019). The Extensions block of `PROPOSAL-2026-11-04-workflows-and-extensions.md` is **accepted (2026-11-27) as content inside Day 3** (ADR-0001 keeps the four Days fixed). That proposal sketched about 75 minutes and a reference case study, `dimetron/mcp-desktop-demo` (heavy: Chromium, Xvfb, multi-arch images; show as a reference, not a lab). Its other changes were not accepted: A2A stays in Day 3. "Extension" means anything you add without forking the platform: an MCP server, a sandbox environment, a harness. Build order in the proposal: a tiny Go MCP server (L3.2) → register it with `headersFrom` (agents never see the token) → govern it by claim (L3.3) → the same image as a `SandboxTemplate` (L3.4). Sandboxes have no port forwarding, so the server must bind to loopback there `[UNVERIFIED]` at this pin.

```mermaid
flowchart TB
    subgraph Agent["Agent = AgentTemplate + Harness (+ egressPolicyRefs)"]
      T["AgentTemplate<br/>tools[].mcp.tools allowlist"]
      H["Harness<br/>kagent | codex | claude | byo"]
    end
    RM["RemoteMCPServer<br/>TOOLS: url, headersFrom"] --> T
    SB["SandboxTemplate<br/>ENVIRONMENT: image@sha256, workerPoolRef"] -.->|"kagent sandbox / MCP tools"| Agent
    BYO["byo Harness<br/>LOOP: your image@sha256 + command"] --> H
    EG["EgressPolicy<br/>NETWORK: origins, credentials"] --> Agent
    EG --> SB
```

| Point | Resource | What you ship | Constraint |
|---|---|---|---|
| Tools | `RemoteMCPServer` | an MCP server (Streamable HTTP `/mcp`) | `description` required; `tools[]` allowlist on the template |
| Environment | `SandboxTemplate` | a tools image **by digest** | no startup command; no egress by default; literal env only |
| Loop | `byo` Harness | your agent image **by digest** + command | covered on Day 2 (L2.3) |

**Sandbox CLI** (`observed`): `kagent sandbox templates | create TEMPLATE --request-id ID | list | exec ID -- CMD | upload | download | get | suspend | resume | delete`.


## 6. Clients over A2A through the gateway (L3.5)

Clients (web UI, CLI, mobile) call `POST /agents/{ns}/{name}` with **their own** token. The card is at `/agents/{ns}/{name}/.well-known/agent-card.json`; `contextId` is the Session id; header `A2A-Version: 1.0`. A2A stays in Day 3 (the 11-04 proposal's move to Day 4 was not accepted). Put agentgateway (or oauth2-proxy) in front; never expose the controller port or an Actor. The Client apps (pi-bot, kagent-mobile) each use their own PKCE client from the same realm (ADR-0004); this section only mentions that. The `kagent` CLI has `--gateway-url` and `--user-id` but no bearer-token flag in `v1.0.1` source: a token-based client uses the SDK or HTTP. Routes in agentgateway for kagent's A2A endpoint (`a2a: {}` policy, `appProtocol: agentgateway.dev/a2a`) are `[UNVERIFIED]`.

## Demo script

Each demo: one command, expected output, timebox, fallback. All are `UNTESTED`. D6 depends on an adapter that does not exist yet; its `live-demo.sh` is the book's presenter-paced script (`documented`, read, not run).

| # | Command | Expected | Time | Fallback |
|---|---|---|---|---|
| D1 | `agentgateway -f labs/L3.1-llm-routing/gateway-failover.yaml`, break `OPENAI_API_KEY`, `labs/L3.1-llm-routing/test.sh` three times | 200 from the fallback after the primary is evicted | 10 min | show the config and the `failover_eviction.yaml` upstream test |
| D2 | `labs/L3.2-go-mcp-server/test.sh` | `401` without token; three tools; `{"sum":5}` (observed locally) | 8 min | screenshot of the 2026-11-15 local run |
| D3 | `labs/L3.3-keycloak-authz/test.sh`, then change `bob`'s role in the Platform repo, sync, fetch a new token | bob lists 2 tools and is refused `purge-cache`; alice gets 3; after the Git change bob gets 3 | 12 min | decode both tokens and read the CEL rules aloud |
| D4 | `labs/L3.4-egress-sandbox/sandbox-session.sh`, then the two known-gaps probes from L3.4 | probe blocked, then `pypi status 200`; probe results recorded as observed or `[UNVERIFIED]` | 10 min | `kubectl get egresspolicy,sandboxtemplate -o yaml` walk-through; read the expected results aloud |
| D5 | `labs/L3.5-a2a-client/curl-a2a.sh` | card JSON, Task with answer, `401` without token | 8 min | show the SDK request body |
| D6 | the book's `live-demo.sh --broker k8s` through the **course adapter (not built)** | 401, 201, 403, then the Actor JWT claims and the same policy after Suspend and resume | 10 min | walk the 6-step table in 4b from the book's walkthrough; no live run |
| D7 | kagent MCP endpoint: `list_agents`, then `invoke_agent` (no command written; `[UNVERIFIED]` at v1.0.1) | the Agent list and one reply, within the caller's scope | 10 min | one slide with the tool shapes |

## Checkpoint (end of live session)

- [ ] Draw the path and label each arrow with its credential.
- [ ] Name the three layers of tool control and what each prevents.
- [ ] Say why `trusted-proxy` needs a NetworkPolicy.
- [ ] Say what `list_agents` and `invoke_agent` do, and that their presence at `v1.0.1` is `[UNVERIFIED]`.
- [ ] Describe one namespace per team: what `allowedNamespaces` allows and the revocation caveat.
- [ ] State the two Platform egress rules and why the fork needs them, and the two known-gaps probes with their expected results.
- [ ] Tell the Keycloak JWT from the Actor JWT, and say what 401, 201 and 403 each showed in L3.6.
- [ ] State what is `[UNVERIFIED]` and what would verify it.

Homework: L3.1–L3.6 in order of the skip-ahead table (L3.6 only as far as the adapter exists); record the exact denial response (L3.3) and the `EgressPoliciesApplied` condition (L3.4) in an evidence table.

## Caveats

- All of it is **UNTESTED**; the pin is accepted (ADR-0008) but `AGENTS.md` and `PROPOSAL-2026-11-27-ga-pin.md` are not yet aligned; CRDs are `v1alpha3`. L3.6 depends on an adapter that is not built.
- `[UNVERIFIED]`: kind node `v1.37.0` with this stack; keycloak-config-cli with Keycloak 26.8; the Keycloak realm file importing unchanged; CNPG serving the book's `verify-full` connection; one agentgateway instance doing both Keycloak validation and Actor JWT injection; NetworkPolicy covering the gateway's own dial to `169.254.169.254`; failover trigger and cross-provider translation; CEL over a Keycloak list claim; denied-call response; gateway routes for kagent A2A and streaming; OCI chart path for agentgateway `v1.7.0`; `MintActorJWT` authorization at fork `v1.0.0`; the credential-provider namespace grant; `kagent-default` WorkerPool and snapshot location on your install; sandbox `guestImage`.
- v1.7.0 behaviour changes: dynamic backends cannot reach loopback/link-local; standalone always encrypts MCP sessions; error responses hide internals.
- `[UNVERIFIED]` additions 2026-11-27: kagent-as-MCP-server tools at `v1.0.1`; tenancy (`allowedNamespaces`, owned-resource RBAC) at `v1.0.1`; the 503 versus 504 resume-timeout results.
- Not implemented in kagent v1.0.1: dedicated agent bindings, policy-enforced cross-Session delegation, checkpoint sharing, multi-replica gateway coordination.

## Sources

- `research/notes/GA-STACK-FACTS-2026-11-15.md`; kagent `v1.0.1` `docs/architecture/{mcp,credential-injection,egress-policies,sandboxes,oidc-proxy-authentication,a2a-gateway,a2a-transports}.md`, `go/api/v1alpha3/*`, `go/core/cli/internal/**`, `helm/kagent/values.yaml`.
- agentgateway `v1.7.0`: `examples/{llm-basic,mcp-authorization,mcp-authentication,mcp-tls,traffic-a2a}`, `schema/config.md`, `controller/api/v1alpha1/agentgateway/*`, `controller/test/e2e/testdata/aibackend/failover_eviction.yaml`.
- `research/notes/KEYCLOAK-MCP-AUTHZ-2026-10-24.md`, `INSTALL-SETUP-keycloak-2026-10-24.md`, `INSTALL-SETUP-agentgateway-2026-10-24.md` (alpha14/v1.6.0 era), `research/identity/2026-11-11-keycloak-26.8.2-security-release.md`; Cross-App Access: <https://oauth.net/cross-app-access/>, `research/identity/2026-11-15-cross-app-access-id-jag.md`, agentgateway `v1.7.0` `examples/traffic-cross-app-access/`; Headroom: <https://github.com/headroomlabs-ai/headroom> @ `5023c84`, <https://maniak.io/articles/2026-06-22-headroom-agentgateway-mcp-token-stacking/>, `research/notes/AGENTGATEWAY-HEADROOM-2026-11-15.md`.
- `research/internals-daily/kagent/KAGENT-MCP-AUTH-2026-10-24.md`, `KAGENT-A2A-2026-10-24.md`; `research/internals-daily/components/ATEAPI-2026-10-24.md` (MintActorJWT finding at the old pin).
- `research/case-studies/2026-11-06-uber-securing-ai-agents.md` (behavioural security context only; not evidence about this stack).
- ADRs `docs/adr/0001, 0004, 0008, 0012, 0013, 0017, 0019`; kagent #3486, #3382, #3378 via `research/proposals/PROPOSAL-2026-11-02-crosscutting.md` and `PROPOSAL-2026-10-29-crosscutting.md`; `modules/ax-kagent-substrate-integration/PROPOSAL-2026-11-20.md` (probes); `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md` (Chapter 6, section 3.4 and 5.2); `solo-io/substrate-book-src` @ `e655c83` `docs/credential-brokering-walkthrough.md`, `demo/policies/` (Apache-2.0); `research/proposals/PROPOSAL-2026-11-04-workflows-and-extensions.md` (M-E, accepted as content inside Day 3); `research/proposals/PROPOSAL-2026-11-20-crosscutting.md`, `PROPOSAL-2026-11-21-crosscutting.md` (egress hardening gap). Michael Levan's repositories have no licence and are cited only.
- `demos/day3/` (alpha14-era manifests; field shapes re-checked at v1.0.1).
