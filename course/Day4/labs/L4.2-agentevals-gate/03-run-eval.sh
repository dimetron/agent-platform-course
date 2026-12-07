#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.2 step 3: score a recorded trace against the eval set. The exit code is the gate.
# Flags observed in agentevals v0.13.0 src/agentevals/cli.py: -e/--eval-set, -m/--metric, -t/--threshold,
# --trajectory-match-type EXACT|IN_ORDER|ANY_ORDER, -o/--output table|json|summary, -f/--format jaeger-json|otlp-json,
# --group-by. Exit 1 if any metric FAILED or errored.
set -uo pipefail
TRACE="${1:-traces/candidate.jsonl}"
EVAL_SET="${EVAL_SET:-eval-set.json}"
AE="${AGENTEVALS:-.venv-evals/bin/agentevals}"

"$AE" run "$TRACE" -f otlp-json --eval-set "$EVAL_SET" \
  -m tool_trajectory_avg_score --trajectory-match-type IN_ORDER --threshold 1.0 \
  -o json > result.json
code=$?
python3 -I -c 'import json;d=json.load(open("result.json"));print(json.dumps(d,indent=1)[:1500])' || true
echo "agentevals exit code: $code   (0 = gate passes, 1 = regression)"
exit $code
