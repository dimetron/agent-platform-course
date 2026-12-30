#!/usr/bin/env bash
# Which cluster is the Platform's? Prints the kubectl context of a cluster you already have, or nothing for
# the kind cluster kind-$CLUSTER. bootstrap.sh, the Taskfile and the scripts here ask it, so they agree.
#   1. KUBE_CONTEXT, from the shell or from .env (ENV_FILE)
#   2. CLUSTER in the shell names a kind cluster: nothing is printed
#   3. the current kubectl context, when that cluster is k3s
# So with a k3s cluster as the current context, kind is skipped. To get kind anyway: CLUSTER=platform task up
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"

context="${KUBE_CONTEXT:-}"
if [[ -z "$context" && -r "$ENV_FILE" ]]; then
  context="$(sed -n 's/^[[:space:]]*\(export[[:space:]]\{1,\}\)\{0,1\}KUBE_CONTEXT=//p' "$ENV_FILE" | tail -n1 | tr -d "\"'")"
fi
if [[ -z "$context" && -z "${CLUSTER:-}" ]] && current="$(kubectl config current-context 2>/dev/null)"; then
  version="$(kubectl --context "$current" version --request-timeout=5s 2>/dev/null || true)"
  [[ "$version" == *"Server Version"*"+k3s"* ]] && context="$current"
fi
printf '%s\n' "$context"
