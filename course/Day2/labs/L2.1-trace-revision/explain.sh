#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
#
# kubectl explain: let the installed CRD schemas answer "which field exists?" before you write YAML.
set -euo pipefail
for path in agent.spec agent.status harness.spec harness.spec.substrate harness.spec.workload \
            agenttemplate.spec workerpool.spec; do
  printf '\n===== kubectl explain %s\n' "$path"
  kubectl explain "$path" --api-version="$( case $path in workerpool*) echo ate.dev/v1;; *) echo api.kagent.dev/v1alpha3;; esac )" 2>&1 | head -40
done
