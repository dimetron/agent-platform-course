# Day 4 labs — observability, evals, operations, capstone

> Українською: [README.uk.md](README.uk.md). Pins: kagent `v1.0.1`, Substrate fork `v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` with node `v1.37.0`; every other component is the version in your Platform repo's lock file. No lab has a recorded run.

**Nothing is installed on Day 4.** The trace store, agentevals and one shared OTel Collector have run since Day 1, installed by ArgoCD from your Platform repo. These labs read, configure by pull request, gate on and operate them.

`platform.sh`, `versions.env`, the template repository, checker scripts and the CI runner do **not exist yet**. Files in the lab folders dated 2026-11-15 (`01-prereqs.sh`, `03-install-langfuse.sh`, `04-install-collector.sh`, `02-secrets.sh`, the `kagent install` steps, `04-uninstall.sh`) were written for the old "install it on Day 4" design. They are **superseded: do not run them**. They stay in the folder as reference for what the Platform repo must express, until the labs are rewritten (open item in `SLIDE-TODO-2026-11-27.md`).

## Update 2026-12-18 — the trace store is Phoenix; L4.1 is rewritten for it

The Platform's default trace store is Phoenix (`http://phoenix.localhost:8080`, project `kagent`), with seven evaluators; `langfuse` and `tempo` are the other choices of `OBSERVABILITY_PROVIDER`. **Which lab needs which store:** L4.1 to L4.5 run on the default Platform (L4.2's score call and the steps of L4.4 that name the store are written for it or say what differs); **L4.6 calls Langfuse's API and needs `OBSERVABILITY_PROVIDER=langfuse`** until it is ported (`research/proposals/PROPOSAL-2026-12-28-l46-on-phoenix.md`). L4.1 is rewritten for Phoenix and starts with how Phoenix was installed and how to check it. L4.2 to L4.4 and the capstone brief say "your trace store"; **the steps about an in-cluster CI runner are a plan**, and the descriptions further down this page were written before the change: where they say Langfuse, read your trace store. Two demo folders run on the Platform as they are: [demos/D1-linked-trace](../demos/D1-linked-trace/README.md) (one turn and the spans of its trace, the shortest way through L4.1) and [demos/D2-phoenix-evaluators](../demos/D2-phoenix-evaluators/README.md) (the scores Phoenix writes on one turn). Homework 4 is L4.3: two fault drills and a runbook table in `homework/hw4/`. L4.3 has eight drills, seven with a file in `L4.3-fault-injection/drills/`, all run on 2026-12-18; the simplest is an Agent that names a ModelConfig that does not exist (`kubectl describe agent` then shows `ResolvedRefs=False` with the missing object named). [demos/D6-ask-what-is-broken](../demos/D6-ask-what-is-broken/README.md) asks an agent the same question. The live session is 150 minutes, not 180: the plan is in [Lecture.md](../Lecture.md), "Update 2026-12-18".

## Update 2026-12-07 — two new labs, two demos become recordings

ADR-0020 adds blocks 5 and 6 to the live Day and two optional homework labs, **L4.5** (a declarative CEL agent) and **L4.6** (an optimisation loop with Langfuse). The Kagent Admin Agent demo and the Client apps demo are recordings now, not shown live. Langfuse and one OTel Collector **are** installed by ArgoCD on Day 1 and reachable at `http://langfuse.localhost:8080`; the gateway's span for a model call was seen there on 2026-12-07, agent-runtime spans were not, and agentevals and the CI runner are still not built (details: [Lecture.md](../Lecture.md), "Update 2026-12-07"). Where the 2026-12-04 update below says there is no Collector or Langfuse, read it as superseded.

## Update 2026-12-04 — what the first recorded run changes for Day 4

- **"Nothing is installed on Day 4" is not true yet.** The Platform repo ([`course/platform/`](../../platform/README.md)) has **no OTel Collector, Langfuse, agentevals or CI runner**. L4.1 and L4.2 have nothing to read or gate on until those are added to the Platform repo.
- **The lock file exists:** `course/platform/platform-lock.json` holds the chart versions and chart digests that ArgoCD installs. The upgrade drill (L4.4) is a change to that file and a sync. No bump was run. Image digests are not in it yet.
- **CA rotation has a concrete shape.** The run created the seven Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` in `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` in `ate-system`. The Job in the `substrate-bootstrap` Application creates only what is missing, so rotation would be: delete the six CA Secrets, sync that Application, restart the Substrate and kagent workloads (not run).
- **Substrate already tries to export telemetry.** With no Collector, `ate-api-server` logs "failed to upload metrics … 127.0.0.1:4317: connection refused". The `substrate` and `substrate-atelet` charts have an `otel.endpoint` value for the Collector; setting it was not run.
- **A pattern for checks:** `course/Day1/labs/e2e/test-day1-install.sh` writes one ledger line per checkpoint and exits non-zero on a failure. The fault-injection lab (L4.3) and the eval gate can reuse that shape.

## Index

| Lab | What | Time | Folder |
|---|---|---|---|
| L4.1 | Read and verify the running collector and the trace store (Phoenix); one linked trace; content capture on and off | ~1.5 h | [L4.1-otel-langfuse](L4.1-otel-langfuse/README.md) |
| L4.2 | Eval gate: GitHub Actions on the in-cluster runner, scores to the trace store, judge through the gateway | ~2 h | [L4.2-agentevals-gate](L4.2-agentevals-gate/README.md) |
| L4.3 | Fault injection and the debugging runbook | ~2 h | [L4.3-fault-injection](L4.3-fault-injection/README.md) |
| L4.4 | Operations: lock-file patch-bump PR, CA pool rotation plan, restore order | ~1.5 h | [L4.4-upgrade-drill](L4.4-upgrade-drill/README.md) |
| L4.5 | Declarative CEL agent: run the course's workflow-agent `byo` harness (`course/harness/workflow-agent/`) on stock `v1.0.1`, break the document, preview `workflowFrom`. | ~2 h | [L4.5-declarative-cel-agent](L4.5-declarative-cel-agent/README.md) |
| L4.6 | Optimisation loop on Langfuse (needs `OBSERVABILITY_PROVIDER=langfuse`): dataset, scorer, prompt versions, acceptance rule, patch. | ~1 h | [L4.6-langfuse-optimisation-loop](L4.6-langfuse-optimisation-loop/README.md) |
| L4.2 Part C | Nightly eval as a `ScheduledRun` (instructor demo 2b; learner optional) | ~20 min | [L4.2-agentevals-gate](L4.2-agentevals-gate/README.md) |
| Recording | Kagent Admin Agent (`admin-mcp`, write approval), **not shown live**. No Day 4 lab; the build lab is an Add-on. `admin-mcp` does not exist in this repo yet | ~10 min | `research/proposals/PROPOSAL-kagent-admin-agent.md` |
| Recording | The hosted platform with the Client apps, **not shown live**; optional two-provider relay | ~5 min | [demo-a2a-providers](demo-a2a-providers/README.md) |
| Capstone | Your own always-on agent team (optional, self-paced, ~8 h) | ~8 h | [CAPSTONE.md](CAPSTONE.md) |

## Prerequisites

- The Day 1-3 Platform, running in your Learner environment (Local deploy or Codespace), synced by ArgoCD from your Platform repo. Both Learner environments are reached on localhost only.
- Tools: `kubectl`, `git`, `jq`, `gh` (for the runner token), the `argocd` CLI or UI, `kagent` CLI `v1.0.1`.
- Your own model API key, held as a Secret the Platform already uses. Costs are yours.

## Live timing (180 min)

Recap 5, telemetry 25, break 10, evals 25 (gate plus nightly `ScheduledRun`), operations 15, failure injection 20, break 10, declarative agents 25 (demo 4), optimisation loop 20 (demo 5), capstone brief and wrap 15, Q&A 10. Full table in `../Lecture.md`. The Admin Agent and Client apps demos are recordings. Nothing moved to the bonus pack.

## Order

L4.1 then L4.2 (needs traces) then L4.3 (needs traces to read) then L4.4. The capstone reuses all four. L4.5 and L4.6 are optional homework after Day 4; L4.6 reads the document that L4.5 produces. The order no longer follows an install sequence, because nothing is installed.

## Skip-ahead

A failed lab must not block the next one. The ADR-0001 design is that the Platform is up from Day 1, so skip-ahead is now about the lab, not the install.

| If this failed | Do this |
|---|---|
| L4.1 (no trace in Phoenix) | Read the collector `debug` exporter log instead; L4.2 and L4.3 can use a saved trace file. |
| L4.2 runner does not register | Do the offline part (agentevals `samples/`) and read the workflow; the gate concept is the same. |
| L4.3 gateway fault config | Break things with kagent only: `missing-key`, a bad image digest, the egress drill. |
| L4.4 | Do the lock-file PR as a dry diff only; write the CA rotation plan on paper. |
| L4.5 | Do Part A offline (tests, the `examples/anti/` documents) and read Part B; skip the image build if Docker or a registry the atelet can pull from (ClusterIP name; the Platform has none) is not available. |
| L4.6 | Run offline (`go test ./...`) and read `out/run-2026-12-07.txt`; skip the live run (about 20 to 30 model calls) and any step that needs a running agent or a pull request. |

## Cleanup

Per-lab cleanup is in each README. Day 4 leaves the Platform running: revert any scratch change through Git, do not `helm uninstall` Platform components. Switch message content capture off again if you used real data.
