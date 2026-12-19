#!/usr/bin/env bash
# Day 4, demo 2: the scores Phoenix's evaluators wrote on the spans of one Session's trace.
#   ./scores.sh SESSION_ID
# PHOENIX defaults to http://phoenix.localhost:8080, PROJECT to kagent. Prints one line per score.
# A code evaluator scores within seconds; an LLM judge needs one model call more, so the script waits
# until no new score has arrived for 15 s (at most 90 s).
set -euo pipefail
sid="${1:?usage: scores.sh SESSION_ID}"
px="${PHOENIX:-http://phoenix.localhost:8080}"; project="${PROJECT:-kagent}"
tid=""
for _ in $(seq 1 12); do
  tid="$(curl -fsS --max-time 10 "$px/v1/sessions/$sid" 2>/dev/null | jq -r '.data.traces[0].trace_id // empty')"
  [ -n "$tid" ] && break; sleep 5
done
[ -n "$tid" ] || { echo "no trace for Session $sid in Phoenix yet" >&2; exit 1; }
spans="$(curl -fsS --max-time 10 "$px/v1/projects/$project/spans?trace_id=$tid&limit=1000" |
  jq -c --arg t "$tid" '[.data[] | select(.context.trace_id == $t) | {id: .context.span_id, name}]')"
query="$(printf '%s' "$spans" | jq -r 'map("&span_ids=" + .id) | join("")')"
last=-1; quiet=0; scores='[]'
for _ in $(seq 1 18); do
  scores="$(curl -fsS --max-time 10 "$px/v1/projects/$project/span_annotations?limit=1000$query" | jq -c .data)"
  n="$(printf '%s' "$scores" | jq length)"
  if [ "$n" -gt 0 ] && [ "$n" = "$last" ]; then quiet=$((quiet + 1)); else quiet=0; fi
  [ "$quiet" -ge 3 ] && break
  last="$n"; sleep 5
done
echo "trace $tid"
printf '%s' "$scores" | jq -r --argjson spans "$spans" '
  ($spans | map({key: .id, value: .name}) | from_entries) as $names
  | sort_by(.annotator_kind, .name)[]
  | "  \(.annotator_kind | ascii_downcase)  \(.name) = \(.result.label)   on: \($names[.span_id])"
    + (if (.result.explanation // "") != "" then "\n        \(.result.explanation | gsub("\\s+"; " ") | .[0:150])" else "" end)'
