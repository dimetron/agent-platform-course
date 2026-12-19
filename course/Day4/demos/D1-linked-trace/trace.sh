#!/usr/bin/env bash
# Day 4, demo 1: the spans of one Session's trace, read from Phoenix (the Platform's default trace store).
#   ./trace.sh SESSION_ID
# PHOENIX defaults to http://phoenix.localhost:8080, PROJECT to kagent. Prints one line per span.
set -euo pipefail
sid="${1:?usage: trace.sh SESSION_ID}"
px="${PHOENIX:-http://phoenix.localhost:8080}"; project="${PROJECT:-kagent}"
tid=""
for _ in $(seq 1 12); do
  tid="$(curl -fsS --max-time 10 "$px/v1/sessions/$sid" 2>/dev/null | jq -r '.data.traces[0].trace_id // empty')"
  [ -n "$tid" ] && break; sleep 5
done
[ -n "$tid" ] || { echo "no trace for Session $sid in Phoenix yet" >&2; exit 1; }
echo "trace $tid"
curl -fsS --max-time 10 "$px/v1/projects/$project/spans?trace_id=$tid&limit=1000" |
  jq -r --arg t "$tid" '.data | map(select(.context.trace_id == $t)) | sort_by(.start_time)[] | "  \(.name)"' | uniq -c
