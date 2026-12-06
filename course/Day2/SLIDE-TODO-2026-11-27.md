# Day 2 slide and diagram changes needed (2026-11-27)

Internal, English only. Not learner-facing. Written because `slides.html` and `diagrams/` were out of scope for the Lecture and labs pass. Source of the decisions: ADR-0001, 0008 (amended), 0010, 0017; `GLOSSARY.md`; `Lecture.md` sections 3.1 to 3.3. Slide numbers are not given because the deck was not edited; locate by the quoted text. Everything stays UNTESTED.

Rules to apply: no hex values (design tokens only, `course/design-system/README.md`); build diagrams with `course/diagrams/build.sh`; every claim keeps a label (documented, observed, inferred, [UNVERIFIED]); the UK speaker notes in `<aside class="notes">` change in the same pass as the English slide text.

## Slides that are now wrong or stale

| Where in `slides.html` | Problem | Change |
|---|---|---|
| Line 10 comment and the title/stack slide "Stack: GA candidate, pending approval" (line 20) | pin text is stale; ADR-0008 is accepted | retitle "Stack (ADR-0008)"; kind `v0.33.0` + node `v1.37.0`, fallback `v0.31.0` + `v1.35.0`; keep a visible note that `AGENTS.md` still says alpha14 until `PROPOSAL-2026-11-27-ga-pin.md` exists |
| Recap slide (Day 1 state) | implies `kagent install` and a skip-ahead path | say "everything is already running, Day 2 installs nothing" (ADR-0001); delete any skip-ahead mention |
| Demo 1 slide (line 44, `cd labs/L2.1-trace-revision`) | still valid (folder kept, now part B) | relabel "L2.1 part B" |
| "Lab L2.1 and L2.2" slide (line 81) | L2.1 is no longer a trace-only lab | L2.1 = Book chapters 3-5 through adapters (not built, UNTESTED) + part B trace; L2.2 unchanged |
| Actor states slide (line 57) and its notes (line 58) | says "no Pause" | see diagram section; rewrite to the glossary meaning with the open conflict |
| Snapshot fidelity slide (line 65) and notes | uses plain "MEMORY"/"VOLUMES" | write "MEMORY fidelity", "VOLUMES fidelity"; add the S3 store (bucket `ate-snapshots`) as where snapshots land |
| Sessions, checkpoints, forks (line 77) | "Only VOLUMES" | "Only VOLUMES fidelity checkpoints can be forked" |
| Workflows divider (line 126) "module M-W (proposed)" | status changed | "preview" |
| Caveats (line 174) | "GA candidate, pending approval" | pin per ADR-0008; add: book adapters not built, Pause conflict open, nobody has run this stack on 1.37 |
| Checkpoint (line 178) and Next/homework (line 182) | old question set and lab order | use the six questions in `Lecture.md` section 10; homework order L2.1 (book chapters through adapters, then trace) -> L2.2 -> L2.3 -> L2.4 (preview) -> optional L2.5 |
| Timing slide, if present | old block minutes | recap 10, pipeline 20, Substrate objects 40, isolation 10, sessions 10, break 10, harness 25, byo 15, workflows 25, subagents 10, wrap-up 5 = 180 |

## New slides

1. **Reuse the book (ADR-0017).** Credit and link `https://github.com/solo-io/substrate-book-src`, licence Apache-2.0, commit `e655c83`, "by reference, not copied". Say: learners clone it, run chapters 3-5 through course adapters, never run `setup-kind.sh`. Keep the credit on screen.
2. **Chapters 3-5 map.** One slide, three columns: Ch 3 WorkerPool, ActorTemplate, golden Tag; Ch 4 capacity, router, 503, parking; Ch 5 snapshot fidelity, Suspend, Pause, forks. Each with the objects and the two or three checkpoints from `Lecture.md` section 3.1 (labelled documented, from the book verifier).
3. **The deterministic agent.** The 7 steps of Repo Workbench and "no LLM, so you watch Substrate, not the model".
4. **Adapters: not built; UNTESTED.** The 10 overrides from `labs/L2.1-trace-revision/README.md`, grouped: context and CLI gate, lock and images, Platform values, S3 listing, never-on-shared-Platform. State plainly that this cannot run today.
5. **Same objects under a kagent Agent.** Side by side: book ActorTemplate by hand vs compiled from Agent + Harness; MEMORY fidelity vs VOLUMES fidelity; Substrate Tag fork vs kagent checkpoint fork. A kagent Session runs as one Actor.
6. **Snapshots go to the shared S3 store (ADR-0010).** Bucket `ate-snapshots`, RustFS leading, maturity [UNVERIFIED]; the book's `kubectl exec deploy/rustfs` listing is an adapter job.
7. **Further reading (cite only).** Michael Levan, `Agentic-AI-The-Hard-Way/isolated-agent-substrate`: `microvm.md`, `multiplexing.md`, `worker-packing.md`, `cost-comparison.md`. No licence, so link only; not run by anyone here. Optional: put it on the isolation-classes slide instead.
8. **gVisor checkpoint and restore (ADR-0019).** One slide in the isolation block, after the isolation-classes slide. Say: a Substrate snapshot is a gVisor (`runsc`) checkpoint of the sandbox, and a restore brings the Actor back from it; MEMORY fidelity keeps process memory, VOLUMES fidelity keeps only the volumes. Link it to the Suspend/Resume demo. Evidence: the checkpoint mechanism in the fork at `v1.0.0` is `[UNVERIFIED]` until read from source; the book's MEMORY-fidelity snapshots are `observed` (12 snapshot objects). UK speaker notes in the same pass.

## Diagrams (`diagrams/`)

| File | Change |
|---|---|
| `actor-states.yaml` and `.html` | title and punchline say "no Pause" (lines 7, 8, 51) and the slide title says "and no Pause". Replace with: seven states; Suspend frees the Worker; **Pause is an operation (local snapshot on the same Worker), not a state**. Do not draw a Pause state. Mark "whether a Pause command exists at fork v1.0.0: [UNVERIFIED]". Add the book's CRASHED path: Worker pod deleted -> `CRASHED` -> `revert` -> `resume` (instructor demo only). |
| `snapshot-fidelity.yaml` and `.html` | rename node labels to "VOLUMES fidelity", "ROOTFS fidelity", "MEMORY fidelity". Add a callout: book `repo-workbench` template = MEMORY fidelity (12 snapshot objects), VOLUMES fidelity copy resets the step but keeps the file (DurableDir); kagent uses VOLUMES fidelity. Add the target "shared S3 store, bucket `ate-snapshots`". |
| `agent-to-golden-snapshot.yaml` | no change in logic; add the snapshot destination (shared S3 store) and say a kagent Session = one Actor. |
| `many-actors-few-workers.yaml` | reuse for Ch 4: one Worker, one running Actor fills it, the second Actor gets `ResourceExhausted`, the router answers 503 after the parking budget, suspending the first frees capacity. Label the book lab values (960 Mi Worker, 512 MiB Actor, 5 s budget) as the book's, not ours. |
| **new** `book-ch3-5-flow.yaml` (name suggestion) | one animated flow: create Actor (suspended) -> resume on Worker -> suspend -> fork from Tag. Source: `Lecture.md` 3.1. |

## Speaker notes to add or fix (Ukrainian `<aside class="notes">`)

- Say the book's credit and licence out loud at the reuse slide.
- The Pause slide note must match `Lecture.uk.md` section 3.3 (conflict open), not the old "у v1.0.0 його немає".
- Adapters slide: "ще не існують"; never imply the chapters can be run today.

## Open items the slides must not hide

- Adapters not built; L2.1 part A is UNTESTED.
- Pause: glossary term vs "no Pause at v1.0.0" reading; unresolved.
- kagent v1.0.1 + fork v1.0.0 on node v1.37.0 unobserved; fallback is v0.31.0 + v1.35.0. Whether 1.37 still needs the Pod Certificate feature gates is [UNVERIFIED].
- The Day 1 Platform may not provide the `localhost:5001` registry that L2.3 assumes; L2.3 is build-only until decided.
- Book numbers (960 Mi, 5 s) are the book lab's values.

## Done 2026-11-27 (diagrams)

All six Day 2 diagrams build with `lint=[] fonts=[true,true]`; stills read; `*-stills/` deleted. Specs list their sources in the header comment.

| Slide | Diagram | Change |
|---|---|---|
| 5 | `run-layer-zoom` (new, layers + overlay) | zoom into Day 1's "3 · run" Layer: kagent over Agent Substrate, S3 and PostgreSQL below; overlay Agent -> ActorTemplate -> Golden Tag -> Session = one Actor on a Worker. Inserted after the first divider. |
| 7 | `agent-to-golden-snapshot` | S3 destination (bucket `ate-snapshots`), "Session = one Actor"; title and punchline reworded |
| 11 | `book-ch3-5-flow` (new, flow) | create -> resume -> suspend -> fork from Tag; "adapters not built, UNTESTED" on canvas |
| 12 | `many-actors-few-workers` | reused for book Ch 4: fit, `ResourceExhausted`, router 503, suspend frees; book lab values labelled as the book's |
| 13 | `actor-states` | "no Pause" removed; seven states; Suspend and Pause explained per glossary; no Pause command drawn; REVERTING -> SUSPENDED edge added |
| 15 | `snapshot-fidelity` | "VOLUMES / ROOTFS / MEMORY fidelity" labels; S3 store target; book template callout |

Speaker notes (UK) and iframe titles for these six slides were rewritten in `slides.html`. Existing slides were kept.

## Done 2026-11-27 (plain slides and diagram icons)

`slides.html` is now 49 slides. UNTESTED; UK notes rewritten with every changed slide. Rendered with `review-shots.sh Day2` (6 sheets, read); one overflow found (stack slide, six Layer rows under the caption) and fixed by folding the Go toolchain row into the ADK Go row.

| Item | Slide(s) |
|---|---|
| Header comment, pins line on the title slide | 1 |
| Outcomes, split in two (8 outcomes, at most 6 bullets per slide) | 2-3 |
| Timing table, 180 min, matches `Lecture.md` | 4 |
| Recap: everything already runs, Day 2 installs nothing (ADR-0001); skip-ahead removed | 5 |
| Stack (ADR-0008): kind v0.33.0 + node v1.37.0, fallback v0.31.0 + v1.35.0, AGENTS.md alpha14 note | 6 |
| Demo 1 relabelled "L2.1 part B" | 12 |
| New: reuse the book (credit, Apache-2.0, `e655c83`), chapters 3-5 map, deterministic agent, adapters not built | 14-17 |
| New: same objects under a kagent Agent (table) | 21 |
| New: snapshots in the shared S3 store (ADR-0010) | 24 |
| New: gVisor checkpoint and restore; Levan further reading (cite only) | 27-28 |
| Sessions slide: "VOLUMES fidelity checkpoints" | 29 |
| Labs slide: L2.1 A (not built), L2.1 B, L2.2 | 30 |
| Workflows divider: "preview" | 37 |
| Caveats split in two (11 items); checkpoint = the six questions; homework order, no skip-ahead | 46-49 |

Diagram icons (`icon:` from `course/diagrams/icons/`): Actor = `box` (book flow, many-actors, run-layer-zoom, golden snapshot), S3 store and PostgreSQL = `db`, Worker = `server` (run-layer-zoom only). All six diagrams build with `lint=[] fonts=[true,true]`; stills read; `*-stills/` deleted. Icons were left off where they collided with a label: the Worker container in `many-actors-few-workers` (label is at the top, icon landed on the Actor), the `Session = one Actor` node, and `actor-states` (states are not components). Nodes `pg`, `ac`, `fk` and the three Actors in `many-actors` were widened so label and icon fit.

## Still open

- Not played in the browser: only the `?built` sheets were read; deck.js step reveal and diagram playback were not tried.
- Chapters 3-5 slides repeat the book verifier's claims (`documented`), not re-run. The Pause command at v1.0.0 stays `[UNVERIFIED]` and off the canvas. "CRASHED, revert, resume" is `inferred`, instructor-only.
- gVisor checkpoint mechanism at fork v1.0.0 is `[UNVERIFIED]` until read from source (slide 27 says so).
- Worker has no icon in two diagrams (see above); Session has none. Revisit if the engine gains an icon offset.
- The `localhost:5001` registry that L2.3 assumes may not exist on the Day 1 Platform; the L2.3 slide still says "Registry from kind setup".
- The ADK Go samples on disk are still v2.5.0 (stack slide and Demo 2 caption say so); `AGENTS.md` still says alpha14.
- New `harness-claude-codex` (flow, slide 33, after "Four harness types"): the claude and codex harnesses side by side, the shared A2A front and TaskStore, the runtime that owns the loop and its MCP tools. Documented at v1.0.1, not run. Slides after it moved down by one.
