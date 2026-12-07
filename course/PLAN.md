# Course build plan — 4 Days under `course/` (2026-11-15)

**Status:** draft. Every lab is **UNTESTED**; no run is recorded. Times are Europe/Prague.
**Ukrainian:** [PLAN.uk.md](PLAN.uk.md).

This plan organizes the existing course materials into one draft per Day: `Lecture.md` (+ `Lecture.uk.md`), `slides.html`, and `labs/` with installation steps and code. It is the output of a research pass, a review of the project skills and a review of the proposed materials.

## 1. Research summary

Facts and evidence: [`research/notes/GA-STACK-FACTS-2026-11-15.md`](../research/notes/GA-STACK-FACTS-2026-11-15.md) (shallow clones of kagent `v1.0.1`, agentgateway `v1.7.0`, fork `v1.0.0`). <!-- pin:evidence -->

| Question | Answer | Evidence |
|---|---|---|
| Which pin do the drafts teach? | **GA candidate stack**, labelled *pending approval*: kagent `v1.0.1`, fork `kagent-dev/substrate v1.0.0`, agentgateway `v1.7.0`, kind node `v1.35.0`, agentevals `v0.13.0`, Langfuse `v4.80.0`, pi-go `v0.4.0`. | Dmytro's GA-only rule for new material (PROPOSAL-2026-11-07); stack from PROPOSAL-2026-11-13 <!-- pin:evidence --> |
| What is the recorded course pin? | kagent `v1.0.0-rc1` + fork `v1.0.0-rc1` (PIN-MOVE-2026-11-02). `AGENTS.md` still says alpha14 — **stale**. Not changed here. | `research/notes/PIN-MOVE-2026-11-02-rc1.md` |
| Did the Agent shape change since the old demos? | The `template` + `harnessRef` shape is unchanged since alpha14. GA adds default Harnesses (`kagent-default`, `codex-default`, `claude-default`), `default-model-config`, `EgressPolicy`, `SandboxTemplate`, `ModelProviderConfig`. All CRDs stay `api.kagent.dev/v1alpha3`. | `observed` at v1.0.1 |
| How do learners install? | `kagent install` (development path: Substrate, atelet, bundled Postgres, kagent). Plain Helm needs your own Substrate and Postgres; that is taught as the production path. | `observed` |
| What is new in agentgateway v1.7.0? | Standalone `llm.models[]` config, CEL `mcpAuthorization.rules`, CRDs `AgentgatewayBackend`/`Policy`/`Model`; loopback blocked for dynamic backends. | `observed` <!-- pin:evidence --> |
| ADK Go version | kagent v1.0.1 links ADK Go `v2.6.0` (corrected 2026-11-15 during the Day 1 build); the latest tag is `v2.7.1`. Code samples target `v2.5.0` (they compile; Day 1 `go build` passed) until a course choice is made. | `observed` + `[UNVERIFIED]` for 2.7 |

## 2. Review of project skills

| Skill | Used for in this build | Finding |
|---|---|---|
| `course-research` | Pin check, facts note | Fit. Its pin check still defaults to alpha14 — update with the pin decision. |
| `course-design` | Lecture shape (outcome → concept → demo → lab → checkpoint) | Fit. Its template targets `modules/<module>/`; the Day layout under `course/` is new and recorded here. |
| `course-slides` | House style, density rules, session arc | Fit, but its toolchain is Marp. The Day decks are `slides.html` (requested format) on the course design system ([`design-system/`](design-system/README.md), 2026-11-15): kagent.dev look, same density rules. |
| `course-diagrams` | Mermaid in `Lecture.md` | Fit; slides draw diagrams in HTML (`.flow`, `.stack`) so the deck needs no renderer. |
| `course-review` | Final pass: pins, evidence labels, EN/UK parity | Its `check-pins.sh` treats alpha14 as the pin, so it flags GA tags as drift. Expected until the pin moves. |
| `course-lab-testing` | Not run (no cluster in this session) | Labs stay UNTESTED; each lab has a "Checkpoint" a future dry run can record. |
| `github-pr-cite`, `github-pr-harvest` | Not needed for drafts | — |
| `sketch-diagram-animation` (moved from the `skills/` snapshot into `.claude/skills/` on 2026-11-15) | Animated diagrams in the decks | Fit; engine reused unchanged via `course/diagrams/build.sh` with the kagent theme. The other snapshot skills carry `/workspace/...` paths; not used. |

## 3. Review of proposed materials and where they land

| Material | Status | Used in |
|---|---|---|
| `COURSE_INFO_V2.md` (4 days, decided 2026-11-04) | Program source of truth | All Days |
| `PROPOSAL-5-modules.md` | Draft, unapproved; module content reused, not its structure | Days 1–4 |
| `PROPOSAL-2026-11-04-workflows-and-extensions.md` (M-W workflows, M-E extensions) | Awaiting approval; already in COURSE_INFO_V2 program | Day 2 (workflows), Day 3 (extensions) — marked *proposed* |
| `demos/day1`–`day4` (alpha14 manifests, ADK Go samples) | UNTESTED; field shape still valid at GA | Lab code, updated to the GA defaults |
| `demos/harness-adk-go-workflow/` | Design + skeleton; `adk.declarative/v0.2` is `[UNVERIFIED]` upstream | Day 2 workflows (preview) |
| `modules/custom-harness-pi-go/` | Outline, lab sketch, patch | Day 2 BYO harness |
| `modules/substrate-deep-dive/`, `modules/kagent-v1-deep-dive/` | Decks + notes (alpha14) | Day 1–2 concepts |
| `modules/evals-module/` | Outline + lab sketch | Day 4 evals |
| `modules/ax-kagent-substrate-integration/` | AX not GA-pairable | Day 1 aside only, bonus |
| `research/notes/INSTALL-SETUP-*-2026-10-24.md` | Per-component install (alpha14) | Lab install sections, re-checked against GA |
| `research/notes/KEYCLOAK-MCP-AUTHZ-2026-10-24.md` | Design | Day 3 |
| `research/internals-daily/` | Lessons 001–016 | Day 2 reading list |

## 4. Day plan

Each Day: ~3 h live (lecture + demo), labs as homework between Days, skip-ahead so a failed lab does not block the next Day.

| Day | Theme | Labs |
|---|---|---|
| **1** | Platform foundations and the first sandboxed agent | L1.0 tools · L1.1 kind with Substrate feature gates · L1.2 `kagent install` and the pieces · L1.3 agentgateway in front of the model · L1.4 hello `Agent` through the gateway · L1.5 idle suspend/resume · L1.6 the same agent in ADK Go |
| **2** | Substrate internals, own harness on ADK Go, workflows | L2.1 trace an Agent to its revision and golden snapshot · L2.2 a custom `Harness` and a shared `AgentTemplate` · L2.3 a `byo` harness in ADK Go (build, digest-pin, deploy) · L2.4 ADK Go workflow graph with routing and HITL (local) · L2.5 bonus: pi-go v0.4.0 as `byo` |
| **3** | Governed traffic, security, extensions | L3.1 multi-provider routing and failover · L3.2 a Go MCP server + `RemoteMCPServer` with `headersFrom` · L3.3 Keycloak + per-tool authorization by JWT claim · L3.4 `EgressPolicy` and `SandboxTemplate` · L3.5 client access over A2A through the gateway |
| **4** | Observability, evals, operations, capstone | L4.1 OTel collector + Langfuse, linked traces · L4.2 agentevals v0.13.0 as a CI gate · L4.3 failure injection and the debug runbook · L4.4 upgrade drill with `kagent install --dry-run` · capstone brief |

## 5. File contract per Day

```
course/DayN/
  Lecture.md        EN lecture: outcomes, timing table, sections with Mermaid, demo script, checkpoint, sources
  Lecture.uk.md     UK twin, same headings and order; technical terms stay English
  slides.html       English deck, ../assets/deck.css + deck.js, Ukrainian speaker notes in <aside class="notes">
  labs/README.md    lab index, prerequisites, install, skip-ahead path (+ README.uk.md)
  labs/LN.M-<name>/README.md   steps, expected output, checkpoint, evidence table (+ README.uk.md)
  labs/LN.M-<name>/*           code: YAML, Go, shell, config — every file starts with an UNTESTED header
```

Rules for every file: GA candidate versions from §1, never `latest`; evidence labels `documented` / `observed` / `inferred` / `[UNVERIFIED]`; no reference to `platform.sh`, `versions.env` or checker scripts as if they existed; slides follow `course-slides` density (≤6 bullets, ≤10 code lines, one caveat slide per deck).

## 6. Open questions for Dmytro

1. Approve the GA candidate stack as the course pin (a `PIN-MOVE-2026-11-xx-ga.md` record), and update `AGENTS.md`/`README.md`, which still say alpha14.
2. ADK Go: keep samples on `v2.5.0`, align with `v2.6.0` (what kagent v1.0.1 links) or move to `v2.7.1`?
3. Approve PROPOSAL-2026-11-04 (workflows Day 2, extensions Day 3); the drafts include them as *proposed*.
4. Slide toolchain: HTML decks under `course/` (kagent.dev look, design system in `course/design-system/`) vs the FWDays Marp decks under `modules/` — keep both or converge? Is the kagent.dev look acceptable for FWDays Academy branding?
5. Record a fresh-cluster GA dry run (`course-lab-testing`) before any lab is called TESTED.
