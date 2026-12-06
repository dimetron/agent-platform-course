# Day 3 slide and diagram changes needed (internal, English)

Date: 2026-11-27 (Europe/Prague). Status: **UNTESTED**; the diagram pass and the plain-slide pass are applied (see "Done"); the Slides table below is kept as the original list. Not learner-facing, so no UK twin.
Why: `Lecture.md`, `Lecture.uk.md` and the lab READMEs were updated to the accepted ADRs (`docs/adr/0001, 0004, 0008, 0012, 0013, 0017`) and the accepted Extensions block. `slides.html`, `diagrams/`, the lab scripts and other Days were not touched (out of scope of that change).
Rules for the work: course design system, no hex values in slides, add a token (`course/design-system/README.md`); diagrams are built with `course/diagrams/build.sh`; slide notes in `<aside class="notes">` are Ukrainian today, keep that convention; every claim keeps its evidence label.

## Slides (`slides.html`)

| # | Slide (current heading) | Change |
|---|---|---|
| 1 | "Today you will be able to…" | Add outcomes 4 (change a role through Git), 7 (Platform egress rules and known gaps), 9 (credential brokering; human vs workload identity) and 10 (tenancy). Outcome 6 is now kagent-as-MCP-server. Keep the list readable; merge if needed. |
| 2 | "The stack: a GA candidate, not yet the pin" (line ~31-38) | Rename to the accepted pin. Replace the caption "Recorded pin is still v1.0.0-rc1..." with: kagent `v1.0.1`, fork `v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` / node `v1.37.0` (ADR-0008 as amended). Add a line "Day 3 installs nothing" (ADR-0001). Update the speaker note. Flag that `AGENTS.md` and `PROPOSAL-2026-11-27-ga-pin.md` still lag; do not claim the pin is final until that proposal exists. Keycloak row: "via the Keycloak Operator". Node row: v1.37.0, `[UNVERIFIED]`. |
| 3 | "Two gateways, two different jobs" | Keep. Add one sentence that `atenet-egress` is Substrate's, the course's agentgateway is separate (needed for 4b). |
| 4 | "Keycloak roles become tool permissions" | Rewrite for ADR-0004: Keycloak is already running; realm first made by `KeycloakRealmImport` (create-only); later role and client changes via keycloak-config-cli through Git and ArgoCD sync. Mention the per-Client-app PKCE client in one line (mention only). Remove any "install Keycloak" wording. |
| 5 | Demos D2 + D3 | D3: add the Git role change (bob gets `mcp-admin`, sync, new token, tool list changes). |
| 6 | "SSO for the kagent UI: oauth2-proxy + trusted-proxy" | Say SSO is on from Day 1 and Day 3 reads it; no re-render of values or `kagent install`. |
| 7 | "TLS end to end..." | Add the Istio sentence (ADR-0012): theory only, not in the Platform, no lab. One slide at most for the mesh question. |
| 8 | NEW, after "Who may call the control plane?" | "Human identity vs workload identity": Keycloak JWT vs Actor JWT (issuer, checker, where attached). Table from `Lecture.md` section 4b. |
| 9 | NEW | "Credential brokering: Secret, then Actor JWT": the 6-step table (no policy, 401, 201, 403, Actor JWT, Suspend and resume) and the sequence diagram (new diagram below). Label **UNTESTED, adapter not built; results are the book's run (`documented`)**. |
| 10 | NEW | "Limits of the grant": per-Atespace, whole namespace, no TTL; cache (300 s in the book's run); recreated Actor can inherit a JWT; cleartext HTTP only. |
| 11 | NEW (demo) | Demo D6: the book's `live-demo.sh --broker k8s` through the course adapter; fallback is the 6-step table with no live run. |
| 12 | "Three extension points, one network rule", "SandboxTemplate + EgressPolicy", "EgressPolicy rules to remember" | Superseded by row 20 (Extensions is now about 30 min, ADR-0019). Mark the section as the accepted Extensions block (inside Day 3). Add the case-study slide for `dimetron/mcp-desktop-demo` (reference only, not a lab). |
| 13 | NEW, in section 5 | "Platform egress rules (ADR-0013)": no `*`, NetworkPolicy for `169.254.169.254/32`, and the reason: the fork lacks upstream v1.0.1's post-resolution address filter (#3881). State `kagent v1.0.1` does not include Substrate `v1.0.1`. Mark the metadata reach as `inferred`, `[UNVERIFIED]` on a cluster. |
| 14 | Demo D4 | Add the ADR-0013 check (find no `*` EgressPolicy, find the NetworkPolicy). |
| 15 | "An A2A call with curl" | Keep A2A in Day 3. Add a one-line note on per-app PKCE clients. |
| 16 | "Caveats: what is not proven" | Add: L3.6 adapter not built; keycloak-config-cli with Keycloak 26.8; kind node v1.37.0; CNPG `verify-full`; one gateway instance for both identities; NetworkPolicy vs gateway-originated dial. Drop "GA candidate pending approval". |
| 17 | "Checkpoint: can you answer these?" | Add the three new checkpoint items from `Lecture.md`. |
| 18 | Timing / agenda (if present) | **Updated 2026-11-27 (ADR-0019):** use the 180-minute table in `Lecture.md` (intro 5, models 15, MCP 25, break, identity + 4b 30, tenancy 10, break, Extensions 30, egress 20, A2A 15, wrap 10). The "do not re-time" hold is lifted. |
| 19 | NEW, after the identity slides | "Tenancy: one namespace per team": `allowedNamespaces`, owned-resource RBAC, revocation caveat (#3382). Mark `[UNVERIFIED]` at v1.0.1. One checkpoint question. About 10 min. Controller RBAC audit goes in the notes as reading material. |
| 20 | Extensions slides (see row 12) | Cut to the kagent-as-MCP-server slides: idea, tool shapes (`list_agents`, `invoke_agent`, `[UNVERIFIED]` at v1.0.1), demo D7 or fallback. Move "Three extension points", "SandboxTemplate + EgressPolicy" (the SandboxTemplate part) and the `mcp-desktop-demo` case study to the bonus pack. Keep the EgressPolicy rules slide in the egress section. |
| 21 | NEW, in the egress section | "Known gaps": egress-loopback probe and resume-timeout probe next to the ADR-0013 rules; note upstream #3881 / #3969; fork v1.0.0 status `[UNVERIFIED]`; if present, ADR-0013 is extra protection. Expected results `inferred`, not run. |

## Diagrams (`diagrams/`, YAML + built HTML)

| Diagram | Change |
|---|---|
| `traffic-path` | Keep. Optionally add the Day 1 "already running" framing in the caption. |
| `credential-flow` | Check labels: keep Keycloak-to-agentgateway flow; add a pointer that the egress-gateway injection is the same pattern as the Substrate half (4b). Remove nothing that is still true. |
| NEW `credential-brokering` | Sequence per `Lecture.md` 4b: Actor (placeholder) -> `atenet-egress` -> credential provider (grant check) -> control plane mints Actor JWT -> destination service verifies. Annotate the three outcomes 401, 201, 403. Animate step by step; punchline: the Actor never holds the token. Use `sketch-diagram-animation` rules. |
| NEW `human-vs-workload-identity` (optional) | Two lanes: Keycloak JWT (human, course agentgateway, CEL per tool) vs Actor JWT (workload, `atenet-egress`, verified by the destination). |
| `deployment-shape-grants`, `deployment-shape-path` | Re-check against ADR-0013 and the Day 1 Platform shape; not reviewed in this pass. |
| `a2a-through-gateway` | Keep (A2A stays in Day 3). Add per-app PKCE client note if space allows. |
| `cross-app-access`, `headroom-compression` | Unchanged by the ADRs; candidates to shrink to one slide each if the timing cut needs it. |

## Done 2026-11-27 (diagrams only; all Day 3 specs build with `lint=[] fonts=[true,true]`, stills read, `*-stills/` deleted)

- NEW `credential-layers` (layers; zoom into Layer "4 · govern"; one tool-call overlay). Wired as slide 5, after the first divider. Keycloak roles via Git (ADR-0004) is on the Keycloak box and in the left column.
- NEW `credential-brokering` (flow; the 401 / 201 / 403 / Actor JWT / suspend-resume sequence from the book's run). Wired as slide 26, after "Who may call the control plane?". Replaces the planned `credential-brokering` row below; slide row 9 still needs its 6-step table.
- NEW `egress-defaults` (flow; ADR-0013, upstream v1.0.1 vs fork v1.0.0). Wired as slide 34, after "EgressPolicy rules to remember". Covers slide row 13 as a picture; the text slide and the "known gaps" slide (row 21) remain.
- CHANGED `credential-flow` (pointer note "same injection as credential brokering · 4b"; pin wording in the header), `a2a-through-gateway` (per-app PKCE client note, ADR-0004).
- Each new slide has a full-sentence iframe `title` and Ukrainian speaker notes. Existing slides kept.

## Done 2026-11-27 (plain slides, second pass; deck is now 57 slides)

Rows applied in `slides.html` (Ukrainian `<aside class="notes">` kept in step; UNTESTED and `[UNVERIFIED]` markers kept):
- Row 1 outcomes: ten outcomes merged into six bullets (full list in the notes). Row 18 timing: new slide "Three hours, two breaks, seven demos" from the 180-minute table.
- Row 2 stack: "The pinned stack runs since Day 1; Day 3 installs nothing" (kagent v1.0.1, fork v1.0.0, agentgateway v1.7.0, Keycloak 26.8.2 via the Operator, kind v0.33.0 / node v1.37.0 `[UNVERIFIED]`, fallback v0.31.0 / v1.35.0). "GA candidate, pending approval" and "recorded pin is rc1" removed from the slides and the file header. The note still says `AGENTS.md` and the GA-pin proposal lag.
- Row 3 two gateways: `atenet-egress` sentence. Row 4: new "Keycloak is already running: configure it through Git" (KeycloakRealmImport create-only, keycloak-config-cli, PKCE client mention); the roles slide keeps its content. Row 5: D2 and D3 split; D3 now has the Git role change. Row 6: SSO "on since Day 1", no re-render. Row 7: TLS slide drops "mesh" as a Works item; new "Istio: theory only" slide (ADR-0012).
- Rows 8-11: new "Human identity vs workload identity" table, the six-step brokering table, "Limits of the grant", Demo D6 (all labelled UNTESTED, adapter not built, book's run `documented`).
- Row 19: two tenancy slides plus a checkpoint slide, `[UNVERIFIED]`. Rows 12 and 20: Extensions cut to the divider, "kagent exposes its own MCP endpoint" and Demo D7; "Three extension points" slide removed (content stays in `Lecture.md` bonus pack). "One SandboxTemplate per language" kept unchanged, now in the egress section.
- Rows 13, 14, 21: new "Platform egress rules (ADR-0013)", "Known gaps: two probes", D4 extended with the ADR-0013 check and the probes. Row 15: PKCE note on the curl slide caption.
- Rows 16, 17: caveats slide matches `Lecture.md`; checkpoint split into two slides with the eight items; new "Labs L3.1 to L3.6" slide; closing slide says L3.1-L3.6.
- Diagrams: icons added to nodes in all ten Day 3 specs (box = Actor, gateway = agentgateway and the egress gateway, key = Keycloak, credential provider and IdP, user = client, model = model provider, mcp = MCP server, shield = policy, server = destination service, tools = tools). Icons were left off nodes that are too narrow for them (checked on stills; same component can therefore lack an icon in a tight diagram). All build with `lint=[] fonts=[true,true]`; stills read and deleted.

## Still open after 2026-11-27

- No diagram for Istio or Extensions (kagent as MCP server); optional `human-vs-workload-identity` not built (the table slide covers it).
- `credential-layers` is a simplification (see above); one-gateway-instance question stays `[UNVERIFIED]`.
- `egress-defaults` NetworkPolicy edge: whether it also stops a dial that starts at the egress gateway is `[UNVERIFIED]`.
- `traffic-path` caption and `deployment-shape-*` re-check against ADR-0013 not done.
- Row 12/20 bonus pack: the "Three extension points" and `mcp-desktop-demo` case-study slides were dropped, not moved; a bonus deck or backup slides do not exist yet.
- Notes mention "rc1" only as history (controller RBAC at rc1, #3486 not on rc1); not a pin claim.
- Day 2 and Day 4 have stale `*-stills/` folders (not touched here).

## Follow-ups outside this change (scripts and files not in scope)
- `labs/L3.3-keycloak-authz/get-token.sh`, `kagent/create-oidc-secret.sh`, `test.sh` read Secret `keycloak-lab` made by the superseded `keycloak/install.sh`. They need to read the Platform's Keycloak secrets (names `[UNVERIFIED]`).
- `labs/L3.3-keycloak-authz/keycloak/realm-course.json` and `gateway/*.yaml` assume the issuer `http://keycloak.keycloak.svc.cluster.local:8080/realms/course`; the Platform's hostname may differ. Decide whether the realm JSON becomes the `KeycloakRealmImport` content or the keycloak-config-cli input.
- `labs/L3.3-keycloak-authz/kagent/values-oidc.yaml` should move into the Platform repo template (ADR-0002), not be applied by hand.
- Add a NOTICE and a verify script for L3.6 when the adapter is built; update `AGENTS.md` ("checker scripts do not exist") then (ADR-0017).
- File headers in L3.1/L3.2/L3.5 yaml and shell still say "GA candidate, pending approval" in comments.
- `PROPOSAL-2026-11-27-ga-pin.md` must be written (ADR-0008).
