#!/usr/bin/env bash
# Day 4, demo 2: the evaluators that Phoenix (the Platform's default trace store) runs on new spans.
#   ./evaluators.sh
# PHOENIX defaults to http://phoenix.localhost:8080, PROJECT to kagent. Prints one line per evaluator.
set -euo pipefail
px="${PHOENIX:-http://phoenix.localhost:8080}"; project="${PROJECT:-kagent}"
printf '%-26s %-6s %-9s %s\n' EVALUATOR KIND SAMPLING "RUNS ON"
curl -fsS --max-time 10 "$px/v1/projects/$project/evaluators?limit=1000" |
  jq -r '.data | sort_by(.evaluator_type, .name)[] | [.name, .evaluator_type, (.sampling_rate | tostring),
    (if (.filter_condition | test("execute_tool")) then "a tool call"
     elif (.filter_condition | test("POST /v1/")) then "a model call at the gateway"
     else "the final answer of an agent" end)] | @tsv' |
  while IFS=$'\t' read -r name kind rate where; do printf '%-26s %-6s %-9s %s\n' "$name" "$kind" "$rate" "$where"; done
