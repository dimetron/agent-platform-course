#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# L4.2 offline path (no cluster): the sample traces and eval set that ship in the agentevals repo at v0.13.0.
# Command from the agentevals README (observed). Shows a passing run, then a forced failure with a wrong tool name.
set -uo pipefail
SRC="${AGENTEVALS_SRC:?git clone --depth 1 --branch v0.13.0 https://github.com/agentevals-dev/agentevals and export AGENTEVALS_SRC=<path>}"
AE="${AGENTEVALS:-.venv-evals/bin/agentevals}"

"$AE" run "$SRC/samples/helm.json" --eval-set "$SRC/samples/eval_set_helm.json" -m tool_trajectory_avg_score --threshold 1.0
echo "exit: $?"

# Regression: rename the expected tool in a copy of the eval set; the trajectory no longer matches.
BAD="$(mktemp)"
sed 's/helm_list_releases/helm_list_releases_RENAMED/g' "$SRC/samples/eval_set_helm.json" > "$BAD"
"$AE" run "$SRC/samples/helm.json" --eval-set "$BAD" -m tool_trajectory_avg_score --threshold 1.0
echo "exit: $?   (expected 1)"
