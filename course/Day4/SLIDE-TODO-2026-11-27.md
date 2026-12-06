# Day 4 slide and diagram changes needed (2026-11-27)

Internal, English. Source of truth: `docs/adr/` (ADR-0001, 0002, 0006, 0007, 0008, 0009, 0011, 0013, 0015, 0016, 0018) and the revised `Lecture.md`. `slides.html` plain slides were done later the same day (see "Done 2026-11-27 (plain slides)"). Slide numbers follow the `Lecture.md` timing table and may have drifted.

## Added 2026-11-27 (ADR-0019), timing now 180 min
Timing: recap 5, telemetry 35, break 10, evals 35, operations 20, failure injection 30, Admin Agent demo 10, Client apps demo 5, capstone 20, Q&A 10. Slide ranges in `Lecture.md` are provisional (recap 1-3, telemetry 4-11, evals 12-20, ops 21-24, failure 25-30, Admin Agent 31-32, Client apps 33, capstone 34-37).
- **Evals (add 2-3 slides):** agentevals UI by port-forward only, no custom `kagent-ui` image; nightly eval as a `ScheduledRun` next to the push-triggered gate (two triggers, one eval set; UTC cron with local time in a comment; fresh Session per run; API, not a CRD); **one** online-monitor slide, labelled `[UNVERIFIED]`, no release tags. Add a demo 2b slide (manual trigger, no waiting).
- **Operations:** state "patch bump through a lock-file PR synced by ArgoCD, then CA pool rotation" on the first slide of the block; no version numbers on slides.
- **New Admin Agent slides (2):** design (`admin-mcp` as `RemoteMCPServer`, read tools, approved write tools, scoped RBAC) and the demo/fallback screenshot. Mark `UNTESTED`; `admin-mcp` is not built.
- **Demo 3** shrinks to 10 min and **demo 4** to 5 min: trim their slides.
- **Capstone slides:** add "always-on defaults" (sleep automatic, wake external, 7-day idle cleanup stays, UTC schedules with local time in a comment). This is the "bots" explanation.
- **Diagram:** add a ScheduledRun branch to the eval-gate flow (cron in UTC to Session to trace to agentevals/Langfuse).

## Done 2026-11-27 (diagrams)
Built with `course/diagrams/build.sh`; all seven Day 4 specs print `lint=[] fonts=[true,true]`; stills were read and deleted. Slide numbers are positions in the current `slides.html` (37 slides) and will move when the deck is rewritten.
- New `observe-layer` (layers, slide 6): zoom into "5 · observe" with the Day 1 Layer colours; four emitters, one shared collector, Langfuse and agentevals; one-chat overlay.
- New `eval-gate-in-cluster` (flow, slide 15): push or PR, GitHub Actions, self-hosted runner in the cluster, agentevals, judge via agentgateway, scores to Langfuse over REST, hosted-runner contrast, nightly ScheduledRun as the second trigger.
- New `upgrade-and-ca-rotation` (fill, slide 22): lock-file patch-bump PR, ArgoCD sync waves, CA pool rotation as the second half; TARGET DESIGN / UNTESTED on the canvas; no versions.
- New `capstone-always-on-team` (flow, slide 36): ScheduledRun (UTC) to fresh Session to Actor to EgressPolicy and RemoteMCPServer, result to Client apps over the Tailscale Add-on, eval gate.
- Changed `otlp-one-collector` (slide 7): one shared collector with two outputs (self-hosted Langfuse, agentevals), Client app as a source, versions removed.
- Changed `triage-ready-trace-error` (slide 27): ADR-0013 note on the egress branch (add a host, never `*`, metadata stays blocked).
- Changed `agentevals-exit-code-gate` (slide 16): header and sources only (no "GA candidate", no pin); kept as the exit-code detail after the in-cluster gate.
- `slides.html`: four new `slide diagram` sections with full-sentence iframe titles and Ukrainian notes; existing slides kept; notes of the three changed diagrams updated.
- No existing diagram contained the "plain Helm is the production path" framing or Langfuse Cloud; the old pins and "GA candidate" wording are gone from all specs. The only Langfuse Cloud mention is the negative one in the new notes (ADR-0006).

Still open for diagrams: the online-monitor slide (no diagram), the admin-mcp design diagram (Admin Agent slides), a hosted-platform / Client apps diagram for demo 4, a ScheduledRun branch drawn into the telemetry flow, and the failed-sync / queued-runner drills. Nothing is rendered to GIF/MP4.

## Done 2026-11-27 (plain slides)
`slides.html` was rewritten to the revised `Lecture.md`: 54 slides (was 37), the seven diagram slides kept, speaker notes Ukrainian, nothing marked TESTED. Looked at as contact sheets (`review-shots.sh Day4`): one overflow (the 10-row timing table ran under the footer; now two 5-row tables), several titles wrapped to two lines and were shortened; no three-line titles, no cut-off cards or code.
- **Recap and outcomes:** new outcomes (5, as in the Lecture), a "Day 4 installs nothing" slide with three cards, the ADR-0008 stack slide (kagent v1.0.1, fork v1.0.0, agentgateway v1.7.0, kind v0.33.0 / node v1.37.0, fallback v0.31.0 / v1.35.0, "everything else: the lock file" `[UNVERIFIED]`). "GA candidate", rc1 and the old Langfuse/agentevals pins are gone everywhere (comment, caption, notes).
- **Timing:** the 180-minute table from the Lecture (two tables to fit).
- **Telemetry:** one collector, two destinations, self-hosted Langfuse (ADR-0006, ADR-0011); Helm keys now "set by your Platform repo"; content capture rewritten to ON by default with the off setting `[UNVERIFIED]`; new token-usage slide (Langfuse v4.77+, ADR-0016); demo 1 uses your own Langfuse. No install or chart-version slides.
- **Evals:** runner slide (ADR-0015, hand-made token as a Secret), scores over REST and judge through agentgateway (ADR-0016), two-triggers slide, nightly `ScheduledRun` slide (UTC cron with comment, fresh Session, API not CRD), agentevals UI by port-forward, one online-monitor slide `[UNVERIFIED]`, demo 2b. The rename and paused-turn slides kept, version-free except the v0.13.0 fact.
- **Operations:** divider states the lock-file patch bump synced by ArgoCD then CA rotation; the rc to GA, `--dry-run` export/diff, fresh-database and uninstall-order slides are replaced by the patch-bump-as-PR slide and a CA rotation plus restore-order slide. No versions named.
- **Failure injection:** new platform-level drills slide (failed sync, queued gate job, egress `*` and metadata address, expired CA `[UNVERIFIED]`); egress card now carries ADR-0013; demo 3 is 10 min.
- **Admin Agent:** divider, design slide (`admin-mcp` as `RemoteMCPServer`, read and approved write tools, scoped RBAC; `UNTESTED`), demo and fallback slide (10 min).
- **Client apps:** demo 4 replaced by the hosted-platform demo (5 min, placeholders, ADR-0007); two-provider relay is not on a slide.
- **Labs, caveats, checkpoint:** labs table matches `labs/README.md`; one caveat slide matches the Lecture; checkpoint slide added.
- **Capstone:** ADR-0018 slide, always-on defaults slide (sleep automatic, wake external, 7-day cleanup stays, UTC), the diagram, and the 100-point rubric table from `labs/CAPSTONE.md`. Levan's theme is in the notes only.
- **Diagram icons** (`diagrams/*.yaml`): `icon:` on the nodes where it fits (box = Actor, trace = Langfuse and the collector, gateway = agentgateway, git = Platform repo and lock file (golden eval set: none), server = runner, mcp = MCP, user = you and Client apps). Rebuilt: all seven print `lint=[] fonts=[true,true]`; stills read, then deleted. The `model` node (120 px wide) and the evals, ArgoCD, kagent nodes have no icon: the label collided or no icon was assigned.

## Still open (slides)
- Slide numbers in `Lecture.md` (ranges 1-37) no longer match: the deck now has 54 slides. Update the Lecture timing table when the deck is final.
- Admin Agent and demo 4 have no screenshot or recording: the slides name the fallback only.
- Online-monitor slide is text only. Everything is `UNTESTED`; no animation, GIF or MP4 was rendered; no speaker rehearsal for timing.
- Not re-checked in this pass: `slides.uk.md` does not exist (the deck is English, notes Ukrainian).

## Diagrams (`course/diagrams/`)
- Telemetry flow: one shared collector with two outputs, Langfuse (self-hosted) and agentevals; add the Client app as a source.
- Eval gate flow: GitHub Actions to self-hosted runner pod to agentevals to Langfuse scores and agentgateway judge (see the mermaid in `Lecture.md` section 2).
- New: ArgoCD lock-file PR sync loop; CA pool rotation timeline (expiry at one year).
- Decision tree: add the ADR-0013 wildcard/metadata note on the egress branch.
- New capstone architecture: Platform + Tailscale Add-on + Client apps + ScheduledRun agents + connectors behind EgressPolicy.

## Lab files superseded but not edited (out of scope)
`labs/L4.1-otel-langfuse/{01-prereqs,02-secrets,03-install-langfuse,04-install-collector}.sh`; `labs/L4.4-upgrade-drill/*` scripts and `cli-config*.yaml`; `labs/L4.2-agentevals-gate/agentevals-gate.yml.template` (needs `runs-on` for the in-cluster runner and a scores step); `labs/L4.2-agentevals-gate/collector-evals-overlay.yaml`. The READMEs mark them as superseded; delete or rewrite them in a later pass.
- Removed `otlp-one-collector` (2026-11-27): it repeated `observe-layer` in a different layout. Its protocol facts (OTLP gRPC in, OTLP HTTP with Basic auth to self-hosted Langfuse) moved onto `observe-layer` and into its notes. The deck is one slide shorter, so slide numbers after 7 in this file are one too high.
