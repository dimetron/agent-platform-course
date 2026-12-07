#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Demo relay: agent A (OpenAI) -> shell -> agent B (Anthropic), each over kagent's A2A path via the CLI.
# This is NOT agent-to-agent delegation: "dedicated agent tools" (Agent invoking Agent over A2A, own Session) are deferred
# in kagent v1.0.1 (docs/architecture/a2a-subagents.md). The relay shows two providers, two traces, one platform.
# Needs kagent-controller port-forwarded to :8083.
set -euo pipefail
NOTES="${1:-db-primary failed over at 10:02; replica lag 40s; two checkout requests timed out}"
sa="$(kagent agent session create --agent drafter-openai    -n kagent -o json | jq -r .session.id)"
sb="$(kagent agent session create --agent reviewer-anthropic -n kagent -o json | jq -r .session.id)"
summary="$(kagent agent invoke --session "$sa" --task "$NOTES")"
echo "--- drafter (OpenAI): $summary"
kagent agent invoke --session "$sb" --task "$summary"
echo "sessions: $sa (openai) $sb (anthropic): compare gen_ai.provider.name on both traces in Langfuse"
