# Capstone brief — your own always-on agent team (optional, self-paced, ~8 h)

> Українською: [CAPSTONE.uk.md](CAPSTONE.uk.md). **Status: UNTESTED draft, revised 2026-11-27 to ADR-0018.** Pins per ADR-0008 as amended (kagent `v1.0.1`, fork `v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` / node `v1.37.0`; the rest from your Platform repo's lock file). `platform.sh`, `versions.env` and the template repository do not exist yet.

**Deadline:** 25 December 2026, the same as the homework (agreed with FWDays in the Tech Sync). Certificate: it needs homework 1 only (your own Platform and first agent); homework 2 to 4 and the capstone are optional. Homework is checked by the mentor.

## Always-on defaults (ADR-0019)

This capstone is the "bots" explanation: what makes an agent keep working when you are not in the chat. Three facts, all `observed` in `v1.0.1` source (`research/proposals/PROPOSAL-2026-11-22-crosscutting.md` section 3), cluster behaviour `[UNVERIFIED]`:

- **Sleep is automatic, wake is external.** A session is snapshotted (`VOLUMES`) at a turn boundary; it wakes on an A2A message, a push or a `ScheduledRun`. In-process memory, sockets and in-harness timers do not survive. Keep state in durable volumes or an external store.
- **The 7-day idle-session cleanup stays on.** kagent deletes idle Sessions after `idle_ttl` (default 7 days). A bot kept in one long chat Session loses its runtime state after a week of silence. Do not switch it off to hide this; design around it (a fresh Session per routine run, state outside the session). The Helm key name is `[UNVERIFIED]`.
- **`ScheduledRun` schedules are in UTC, with the local time in a comment.** Cron is 5 fields; `CRON_TZ` is allowed but we write UTC. Example (a cron string, not a command): `0 2 * * *   # 02:00 UTC = 03:00 Prague in winter, 04:00 in summer`. Each occurrence creates a fresh Session.

The Kagent Admin Agent (Day 4 demo) is an Add-on you may attach to your team. It earns no rubric points.

## The task

Build **your own always-on agent team on your own Platform** (ADR-0018): the pi-bot pattern, running every day after the course. You do not install a new cluster. The Platform you installed on Day 1 from your Platform repo is the target, and every change is a pull request to that repo. It uses every Layer: Substrate Actors, agentgateway, Keycloak identity, Langfuse, agentevals.

**The always-on agent may be a `byo` ADK workflow** (ADR-0020, added 2026-12-07): written in Go (Days 2 and 3) or as a declarative `adk.declarative/v0.2` document (Day 4 block 5, L4.5). On kagent `v1.0.1` a declarative document means a `byo` image with the document baked in; `AgentTemplate.spec.workflowFrom` exists only on a branch (preview), so do not depend on it. Show the graph in Git, a run, and its trace in Langfuse. The pass mark (70), the points and the deadline do not change. All of it is `UNTESTED`.

## Required

1. **Agents with routines.** At least two agents with different jobs, at least one with a routine, a `ScheduledRun`. Show a scheduled run firing and the Session it produced; the schedule is written in UTC with the local time in a comment. A nightly eval run (the L4.2 Part C pattern) counts as a routine. The exact `ScheduledRun` API and its fit with `v1.0.1` is `[UNVERIFIED]`; record what you found.
2. **Connectors.** At least two connectors, each a `RemoteMCPServer` behind an `EgressPolicy` with named destinations. No wildcard `*` anywhere (ADR-0013); the cloud metadata address stays blocked. Show one call denied for a destination you did not list.
3. **Client apps over the Tailscale Add-on.** Reach your Platform from a second device through the Tailscale Add-on (ADR-0003) with a Client app: pi-bot (desktop) or kagent-mobile (iOS) (ADR-0007). Both apps are **not public yet**: the repo has placeholder folders `apps/pi-bot/` and `apps/kagent-mobile/`. Until they are published, a learner without the apps may show the same path with the kagent web UI or a plain A2A client over Tailscale, and says so. Each app uses its own Keycloak OIDC client (ADR-0004). Needs a tailnet; a learner who cannot use Tailscale documents why and shows the localhost path (Day 1-3 style) instead, for partial credit.
4. **Governed traffic and identity.** Model calls through agentgateway, at least two providers or one failover demonstrated; Keycloak SSO with at least two roles that change tool access, one denial shown (Day 3).
5. **Observability.** One linked trace in your self-hosted Langfuse, covering a scheduled run or a Client app chat, and a saved Langfuse view of your choice. State whether message content capture is on or off and why (ADR-0011).
6. **Eval gate.** An eval set and a GitHub Actions workflow in your Platform repo, run on the self-hosted runner in your cluster (ADR-0015), that fails on a deliberate regression and passes on the golden trace. The GitHub token for the runner is made by hand and never committed. Scores appear in Langfuse (`POST /api/public/scores`, ADR-0016); a judge metric, if you use one, calls models through agentgateway.
7. **Operations.** A runbook with at least four drills from L4.3, a CA pool rotation plan (ADR-0009), and your lock-file patch-bump pull request from L4.4 (UNTESTED unless you recorded a run).
8. **Risk register (one page).** Exact versions from your lock file, the alpha API (`v1alpha3`), unpublished Client apps, an always-on target that is a Local deploy (a Codespace stops when idle, ADR-0003), rollback plan, and what you did not test.

### Alternative theme for SREs

Instead of a personal team, build a self-healing "Autonomous k8s engineer": agents that watch your cluster and propose or apply fixes. This is Michael Levan's demo idea (`agentic-demo-repo`). It has **no licence**: cite and link it, copy nothing (ADR-0017). Items 2 and 4-8 stay required; items 1 and 3 may use the cluster-watching agent and routine. Whether a theme-specific agent needs write access to the cluster must be justified in the risk register.

## Deliverables

- Your Platform repo (pull requests visible), with README, values, workflow and the lock file. No real secrets anywhere.
- A 5-minute video: a Client app (or the fallback) over Tailscale, a scheduled run, a denial, the trace and a feedback or eval score in Langfuse, the failing eval gate.
- A hosted demo URL with test credentials **if** you can host one; otherwise the recorded run.

## Rubric (100 points)

| Criterion | Pts | Full marks |
|---|---|---|
| Agents with routines | 15 | Two agents; a `ScheduledRun` shown firing; Session visible |
| (inside the 15) an agent that is a `byo` ADK workflow | 0 extra | the graph (Go or declarative document) in Git, one run, its trace in Langfuse; if used, this is how the first row is judged |
| Connectors and egress | 15 | Two `RemoteMCPServer`s behind `EgressPolicy`; no `*`; one denial shown |
| Client apps over Tailscale | 10 | App (or stated fallback) reaches the Platform from a second device |
| Governed traffic and identity | 10 | Gateway, two providers or failover; two roles, per-tool denial |
| Observability | 15 | One linked trace and a saved view; content capture stated |
| Eval gate | 15 | Workflow on the in-cluster runner fails on regression, passes on golden; score in Langfuse |
| Operations | 10 | Runbook with 4 or more drills; rotation plan; lock-file PR |
| Risk register and docs | 10 | Honest labels (`documented`/`observed`/`inferred`/`[UNVERIFIED]`); what is untested is stated |

Passing: 70 points. Partial credit for any requirement honestly documented as not working, with the evidence of what you tried.

## Rules

Your own API keys and costs. Secrets only through Kubernetes Secrets; the runner token and the Langfuse service-account key are never committed. Do not describe anything as tested unless you ran it and recorded the date.
