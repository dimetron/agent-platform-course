#!/usr/bin/env bash
# kubectl explain: let the installed CRD schemas answer "which field exists?" before you write YAML.
set -euo pipefail
for path in agent.spec agent.status harness.spec harness.spec.substrate harness.spec.workload \
            agenttemplate.spec workerpool.spec; do
  printf '\n===== kubectl explain %s\n' "$path"
  kubectl explain "$path" --api-version="$( case $path in workerpool*) echo ate.dev/v1;; *) echo api.kagent.dev/v1alpha3;; esac )" 2>&1 | head -40
done
