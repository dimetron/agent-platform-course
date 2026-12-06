# Demo — two agents, two providers, one platform (A2A)

> Українською: [README.uk.md](README.uk.md). **Status: UNTESTED draft, revised 2026-11-27.** kagent v1.0.1 / agentgateway v1.7.0 (ADR-0008). **Optional extension.** The Day 4 final demo is now the hosted platform with the Client apps (ADR-0007; see `Lecture.md` section 5); this two-provider relay is kept as a cut-list extra, ~10 min. Both providers must be reached through agentgateway (Day 3); the agents run on your Platform and their traces go to your self-hosted Langfuse (ADR-0006).

**What it shows.** One kagent installation runs an OpenAI-backed agent and an Anthropic-backed agent. Each is addressable as an A2A endpoint (`/agents/{namespace}/{name}`, `documented`), and in Langfuse the two traces differ by `gen_ai.provider.name`.

**What it does not show.** Agent-to-agent delegation. "Dedicated agent tools" (an Agent invoking another Agent over A2A in its own Session) are deferred in kagent v1.0.1 (`docs/architecture/a2a-subagents.md`); the `agentRef` field is not in the served API. The Go and Python ADK runtimes contain a remote A2A tool, but how to configure it from an `Agent` is `[UNVERIFIED]`. Policy-enforced cross-Session delegation is listed as not implemented. The demo therefore relays through the shell.

## Run
1. Create the two Secrets from env vars (commands in the header of [`agents.yaml`](agents.yaml)); `kubectl apply -f agents.yaml`; wait for both agents `DESIRED == LATEST`.
2. Port-forward `kagent-controller` to `:8083`; run `./relay.sh`.
3. In Langfuse open both traces: compare `gen_ai.provider.name`, token counts, duration.

## Expected
Two answers printed (the drafter's summary, the reviewer's `PASS`/`FAIL` with a reason) and two traces. Fallback: show a pre-recorded trace screenshot, and run only one agent.

## Cleanup
`kubectl delete -f agents.yaml`; delete the two Secrets.
