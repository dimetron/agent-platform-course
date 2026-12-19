#!/usr/bin/env bash
# Day 4, demo 2: set how many final answers the two LLM judges on agent spans score.
#   ./sampling.sh 1      every answer (for a demo or a measurement: one more model call per judge and answer)
#   ./sampling.sh 0.1    one answer in ten (the Platform's default)
# The sampling rate is Phoenix's to keep: a sync from Git does not change it back.
set -euo pipefail
rate="${1:?usage: sampling.sh RATE (0 to 1)}"
px="${PHOENIX:-http://phoenix.localhost:8080}"; project="${PROJECT:-kagent}"
curl -fsS --max-time 10 "$px/v1/projects/$project/evaluators?limit=1000" |
  jq -r '.data[] | select(.name == "answers_question" or .name == "follows_instructions") | "\(.id) \(.name)"' |
  while read -r id name; do
    curl -fsS --max-time 10 -X PATCH "$px/v1/project_evaluators/$id" -H 'content-type: application/json' \
      -d "{\"sampling_rate\": $rate}" | jq -r '"\(.data.name): sampling \(.data.sampling_rate)"' 2>/dev/null || echo "$name: sampling $rate"
  done
