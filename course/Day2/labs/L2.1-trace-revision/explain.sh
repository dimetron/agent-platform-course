#!/usr/bin/env bash
# kubectl explain: let the installed CRD schemas answer "which field exists?" before you write YAML.
set -euo pipefail
# The case statement is outside any $( ) on purpose: the bash 3.2 of macOS cannot parse a case inside $( ).
for path in agent.spec agent.status harness.spec harness.spec.substrate harness.spec.workload \
            agenttemplate.spec workerpool.spec; do
  case "$path" in
    workerpool*) api=ate.dev/v1 ;;
    *)           api=api.kagent.dev/v1alpha3 ;;
  esac
  printf '\n===== kubectl explain %s\n' "$path"
  kubectl explain "$path" --api-version="$api" 2>&1 | head -40
done
