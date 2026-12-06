#!/usr/bin/env bash
# Build and lint the course sketch diagrams.
#   course/diagrams/build.sh                      # every Day*/diagrams/*.yaml
#   course/diagrams/build.sh course/Day1/diagrams/*.yaml   # one Day (from repo root)
#   course/diagrams/build.sh Day1/diagrams/x.yaml # one spec, relative to course/
#   STILLS=2.5,6,12 course/diagrams/build.sh ...  # also write PNG stills next to the spec
# Needs: uv (for PyYAML), node >= 20, Google Chrome. Lint must print [] for every diagram.
set -euo pipefail
# Resolve spec paths against the caller's directory, falling back to course/,
# so both `course/Day1/diagrams/*.yaml` (repo root) and `Day1/diagrams/x.yaml` work.
course="$(cd "$(dirname "$0")/.." && pwd)"
specs=()
for a in "$@"; do
  if [ -f "$a" ]; then specs+=("$(cd "$(dirname "$a")" && pwd)/$(basename "$a")")
  elif [ -f "$course/$a" ]; then specs+=("$course/$a")
  else echo "no such spec: $a" >&2; exit 2; fi
done
cd "$course"
TOOL=../.claude/skills/sketch-diagram-animation/tool/lib
export CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
built=$(uv run -q --with pyyaml python3 diagrams/build.py ${specs[@]+"${specs[@]}"})
status=0
for h in $built; do
  if [ -n "${STILLS:-}" ]; then
    out=$(node --no-warnings --experimental-websocket "$TOOL/capture.mjs" "$h" "${h%.html}-stills" 1600 15 --stills "$STILLS")
  else
    out=$(node --no-warnings --experimental-websocket "$TOOL/capture.mjs" "$h" /dev/null 1600 15 --lint-only)
  fi
  lint=$(printf '%s' "$out" | tr -d '\n ' | sed -n 's/.*"lint":\(\[.*\]\)}.*/\1/p')
  fonts=$(printf '%s' "$out" | tr -d '\n ' | sed -n 's/.*"fontsLoaded":\(\[[^]]*\]\).*/\1/p')
  printf '%-48s lint=%s fonts=%s\n' "$h" "$lint" "$fonts"
  [ "$lint" = "[]" ] || status=1
done
exit $status
