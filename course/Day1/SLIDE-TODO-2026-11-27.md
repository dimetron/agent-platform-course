# Day 1 slide and diagram TODO — 2026-11-27 (internal, English only)

Not learner-facing. Source: the Day 1 rewrite of `Lecture.md` and `labs/` against ADR-0001, 0002, 0003, 0008 (as amended), 0009. `slides.html` and `diagrams/` were **not** touched. Rules: tokens only, no hex values; diagrams build with `course/diagrams/build.sh`; rules in `course/design-system/README.md`. Evidence labels apply to slide claims too. Everything is UNTESTED; the template repo, dev container and lock file do not exist.

## 1. Diagrams

> **Done 2026-11-27** (built with `course-slide-diagrams`, lint clean, stills read, slides wired with Ukrainian notes):
> - 1.1 → `diagrams/install-production` (replaces `install-dev-vs-helm`, which is deleted). The Simple install appears as the last step of the right column, not as a second half. 1.2 `sync-waves` is folded into it: the six waves fill the cluster.
> - 1.3 → `diagrams/learner-environments`.
> - New, not in this list: `diagrams/platform-layers`, the five-Layer map with the path of one chat (slide after the "stack" divider).
> - 1.6 → `suspend-at-turn-end` punchline now says "suspended / resumes".
>
> - 1.4 → `agent-compile-pipeline` now says Golden Tag ("the golden snapshot" as the small line). 1.5 → `actor-gateway-key` has Layer colours, the Langfuse trace path and the egress note. 1.6 → `idle-cost` says "suspended Actor" and names the S3 store.
> - Section 2 (plain slides) is done in `slides.html`: outcomes, timing, the Layers stack, the cluster slide, demo 1 "read the sync", SSO, the Simple install fallback, AX as an Add-on, caveats, labs. The deck has 37 slides.
>
> Still open: the demo slides show `kubectl` and `kagent` commands from the old design (hello Agent manifest path, session invoke); check them against the Platform repo when it exists. Section 3 (lab titles) and section 4 (stale scripts) are unchanged.

### 1.1 `diagrams/install-dev-vs-helm` — rewrite and rename (main item)
Current content (file `install-dev-vs-helm.yaml`): "kagent install is the development path: one command, whole stack" versus "Plain Helm installs kagent only". It is now wrong in both halves (ADR-0002, 0005).

Proposed new diagram, id `install-production-vs-simple`:
- **Title:** "Production install: Git is the installer. Simple install: the fallback."
- **Left column (large), "Production install (ArgoCD)":** Platform repo (template, app-of-apps) → ArgoCD → waves, with the nodes in the wave order of Lecture 3.3: namespaces + CRDs + operators; **PreSync Job** (`make-ca-pool` ×5, `make-jwt-pool` ×1); `substrate-crds` → `substrate-podcert` → `substrate-atelet` → `substrate`; CNPG Clusters ×5; kagent; agentgateway, Keycloak, OTel Collector, Langfuse, agentevals, CI runner.
- **Right column (small), "Simple install (`kagent install`)":** one command → CRDs, bundled PostgreSQL ("not for production"), Substrate, kagent. A dashed arrow from the Production column labelled "sync fails live" to this column; label "replaces only kagent, Substrate and its DB; ArgoCD still syncs the rest (ADR-0019)".
- **Punchline:** "Production is the default. Simple is the fallback."
- Remove the claim "Plain Helm is the production path" everywhere (also in `Lecture` of Day 4, outside this scope).
- Keep the `[UNVERIFIED]` marker for the hook Job on the slide (small tag), since nobody has run it.
- Update the header comments (sources: ADR-0002, 0005, 0009, BOOK-EXAMPLES-DEEP-DIVE section 4).
- Suggested file rename: `install-dev-vs-helm.*` to `install-production-vs-simple.*`; also rename references in `slides.html`.

### 1.2 New: `diagrams/sync-waves` (Substrate bootstrap under ArgoCD)
A left-to-right wave strip from ADR-0009 and Lecture 3.3: wave 0 CRDs/operators, wave 1 PreSync pool Job, wave 2 podcert + trust-bundle gate, wave 3 CNPG, wave 4 atelet then substrate, wave 5 kagent, wave 6 rest of the Platform. Mark "illustrative numbers; order is `observed` in the book's `setup-kind.sh`; the ArgoCD form is `[UNVERIFIED]`". Could be an animation (waves light up in order) to run during the first 30 minutes.

### 1.3 New: `diagrams/learner-environments`
Two boxes (Local deploy on kind, Codespace with dev container + docker-in-docker) running the same Platform repo and checkpoints, both exposed on localhost only; a greyed "Tailscale Add-on (not Day 1)" arrow to a phone/Client app. Source: ADR-0003.

### 1.4 Update `diagrams/agent-compile-pipeline`
Check only: no change expected. Add "Golden Tag" wording if the slide still says "golden snapshot" only (GLOSSARY).

### 1.5 Update `diagrams/actor-gateway-key`
Add the Langfuse path (gateway/OTel Collector to Langfuse) and a small "no wildcard egress; metadata IP blocked" note (ADR-0013, 0006). Collector placement is `[UNVERIFIED]`.

### 1.6 Update `diagrams/suspend-at-turn-end` and `diagrams/idle-cost`
Use the GLOSSARY term "Suspend" (not "sleep"/"scale to zero"), mention the S3 store (`ate-snapshots`) and CNPG instead of "PostgreSQL" alone. Snapshot fidelity: write "VOLUMES fidelity", never bare "memory".

## 2. Slides (`slides.html`)

| Slide / section | Change |
|---|---|
| Title / agenda | "Install the whole Platform on Day 1"; add the 0:00 to 0:30 install budget; the new timing table (Lecture "Timing") |
| Stack table | Replace the "development stack" table: pins kagent `v1.0.1`, fork `v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` + node `v1.37.0` (fallback `v0.31.0` + `v1.35.0` + gates), "one lock file pins everything"; remove "GA candidate, pending approval" and the `v1.35.0` node row |
| "The stack, layer by layer" | Add ArgoCD, cert-manager (Langfuse ClickHouse operator only, not Substrate), Keycloak, CNPG, S3 store, OTel Collector, Langfuse, agentevals, CI runner; use "Layer" and "Platform" (GLOSSARY); drop "Keycloak, OTel later" |
| "Install on kind" | Replace with the Production install story: Platform repo from template, app-of-apps, sync waves, `proxy_arp=1` on each node (`setup-kind.sh:38`), PreSync Job for pools. Mark "target design, not built yet, UNTESTED". Use the new `install-production-vs-simple` and `sync-waves` diagrams |
| New slide | "Two Learner environments, localhost only; Tailscale is an Add-on" (`learner-environments`) |
| New slide | "Keycloak SSO login" (human identity vs Actor JWT: workload identity) |
| Demo 1 | "read the sync" in the ArgoCD UI (replaces "what did the installer create?"); keep the `kubectl get ns ... harnesses,modelconfigs` demo as Demo 2 |
| Hello agent | Add the Langfuse trace step and the ADR-0013 egress note; manifest comes from the Platform repo |
| Suspend and resume | Use "Suspend"; S3 store and CNPG in the speaker notes |
| New slide, 5 min | "Simple install: shown briefly, the fallback" (what it does, why it is not the course path: bundled PostgreSQL, imperative, no Keycloak/Langfuse) |
| ADK Go | Mark "optional (L1.6)" |
| Lab intro | New lab roles table, fallback rule, skip-ahead table |
| Caveats / closing | The unresolved list (fallback gap, 1.37 unrun, hook Job never run, external DB for kagent) |
| Speaker notes | Carry every `[UNVERIFIED]` from `Lecture.md`; add a cut list: drop the Simple install slide and ADK Go first |

## 3. Proposed lab renames (not done on disk; IDs are stable)

Keep the IDs; propose titles only, or add a mapping table (course-design rule):

| ID | Current folder | Proposed title |
|---|---|---|
| L1.0 | `L1.0-tools` | Learner environment and tools |
| L1.1 | `L1.1-kind-cluster` | Production install: cluster, ArgoCD, Platform repo, SSO |
| L1.2 | `L1.2-kagent-install` | Simple install (fallback) |
| L1.3 | `L1.3-agentgateway` | agentgateway in the Platform |
| L1.4 | `L1.4-hello-agent` | Hello Agent and its trace |
| L1.5 | `L1.5-suspend-resume` | unchanged |
| L1.6 | `L1.6-adk-go-hello` | unchanged (optional) |

Alternative if L1.1 is too heavy for one lab: split Part B (Production install) into a new lab, say `L1.1b`, and leave L1.1 as cluster only. Decision for Dmytro; it changes lab IDs, so it needs a dated proposal.

## 4. Code on disk that is now stale (outside this change's scope)

| File | Problem |
|---|---|
| `labs/L1.1-kind-cluster/create-cluster.sh` | node `v1.35.0`; no `proxy_arp` step; no ArgoCD |
| `labs/L1.1-kind-cluster/kind-config.yaml` | gates for 1.35; whether 1.37 needs them is `[UNVERIFIED]`; cluster name `kagent` |
| `labs/L1.0-tools/check-tools.sh` | kubectl `v1.35.x`, helm number; no lock file |
| `labs/L1.3-agentgateway/kubernetes/install.sh` | imperative install of what ArgoCD now installs |
| `labs/L1.4-hello-agent/hello.yaml`, `chat.sh` | Harness and gateway Service names of the old design; must be checked against the Platform repo |
| `demos/day1/` | alpha14 manifests |
| Day 2 to Day 4 | Any lab that installs Keycloak, Langfuse or plain Helm kagent (e.g. Day 3 `L3.3-keycloak-authz/keycloak/install.sh`, Day 4 "plain Helm is the production path") must change; other Days were not touched |

## 5. Open conflicts left for the owner

1. **Fallback gap:** a learner on the Simple install has no Keycloak, Langfuse or CI runner, but Days 3 to 4 treat them as running (ADR-0001). Need a rule (re-sync after Day 1, an instructor-shared cluster, or a recorded stand-in).
2. **Day 1 timing:** about 3 hours with the full Platform and install in the first 20–30 minutes; unmeasured. If the dry run exceeds it, either the Day grows (a published structure) or content moves.
3. **Whether `kagent install` and the Production install can ever share a cluster:** assumed no (`inferred`).
4. **ADK Go version:** lock-file pin `v2.6.0` (kagent v1.0.1 links it); lab disk is still `v2.5.0` and will move; latest `v2.7.1` is `[UNVERIFIED]`.
5. **AGENTS.md pins** still say alpha14; `PROPOSAL-2026-11-27-ga-pin.md` must land (ADR-0008).
6. **cert-manager is not for Substrate** (`documented`, ADR-0009 amendment: Substrate has its own `substrate-podcert` controller). It stays in the Platform for the Langfuse chart's ClickHouse operator (`observed`, `course/Day4/labs/L4.1-otel-langfuse/01-prereqs.sh:3`). Label it that way on the stack slide.
