#!/usr/bin/env bash
# Asks Grafana every query of every dashboard and prints one line per query. Exit 1 when a query fails; a query
# without data is only reported as "empty" (no traffic yet, or a scrape that is missing).
# Usage: check-dashboards.sh [http://grafana.localhost:8080]     (needs curl and jq; changes nothing)
set -euo pipefail
url="${1:-http://grafana.localhost:8080}"
fail=0
uids="$(curl -sf --max-time 10 "$url/api/search?type=dash-db" | jq -r '.[].uid')" || { echo "error: no answer from $url" >&2; exit 2; }
[ -n "$uids" ] || { echo "error: $url has no dashboards" >&2; exit 2; }
for uid in $uids; do
  dashboard="$(curl -sf --max-time 10 "$url/api/dashboards/uid/$uid")"
  echo "== $(jq -r .dashboard.title <<<"$dashboard")"
  # Every variable stands for "All" here.
  while IFS= read -r target; do
    title="$(jq -r .title <<<"$target")"
    body="$(jq -c '{from:"now-15m",to:"now",queries:[{refId:"A",datasource:{type:"prometheus",uid:"prometheus"},instant:true,
      expr:(.expr|gsub("\\$__rate_interval";"2m")|gsub("\\$(namespace|pg|pool|node)\\b";".*"))}]}' <<<"$target")"
    answer="$(curl -s --max-time 15 -H 'content-type: application/json' -d "$body" "$url/api/ds/query")"
    state="$(jq -r '.results.A as $r | if ($r.error != null) or ($r.status != 200) then "FAIL  \($r.error // .message // "no answer")"
      elif ([$r.frames[]?.data.values[1:][]?[]?] | length) == 0 then "empty" else "ok" end' <<<"$answer" 2>/dev/null || echo "FAIL  no JSON")"
    [[ "$state" != FAIL* ]] || fail=1
    printf '  %-6s %s\n' "$state" "$title"
  done < <(jq -c '.dashboard.panels[] | .title as $t | .targets[]? | {title: $t, expr}' <<<"$dashboard")
done
exit "$fail"
