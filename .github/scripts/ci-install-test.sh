#!/usr/bin/env bash
# What the workflow platform-install runs in every job: the Day 1 install test on a new kind cluster, or on
# the k3s cluster that .github/scripts/k3s-containerd.sh started (bootstrap.sh has to find it by itself).
# When it failed, the state of the cluster goes to the job log. The flavour comes from the environment, as
# for a learner: OBSERVABILITY_PROVIDER, ISTIO, INGRESS_TLS (see course/platform/bootstrap/bootstrap.sh).
#
#   .github/scripts/ci-install-test.sh
#
# Evidence that is safe to keep goes to $WORK/public (the ledger, the Application and pod lists, the
# bootstrap log); the workflow uploads only that folder.
set -uo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../.."
export PATH="$HOME/.local/bin:$(go env GOPATH 2>/dev/null)/bin:$PATH"
K3S_CONTEXT="$(course/platform/bootstrap/kube-context.sh)"
[[ -n "$K3S_CONTEXT" ]] || export CLUSTER="${CLUSTER:-platform-e2e}"
CTX="${K3S_CONTEXT:-kind-${CLUSTER:-}}"
export KEEP_CLUSTER=1
export WORK="${WORK:-$PWD/.ci-evidence}" SYNC_TIMEOUT_S="${SYNC_TIMEOUT_S:-2400}" AGENT_READY_TIMEOUT_S="${AGENT_READY_TIMEOUT_S:-1200}"
k() { kubectl --context "$CTX" "$@"; }
group() { echo "::group::$1"; shift; "$@" 2>&1; echo "::endgroup::"; }

echo "machine: $(nproc) CPUs, $(free -g | awk '/^Mem:/ {print $2}') GiB memory, $(df -h / | awk 'NR==2 {print $4}') free on /"
[[ -n "$K3S_CONTEXT" ]] && echo "cluster: k3s, context $K3S_CONTEXT" ||
  echo "docker: $(docker info --format '{{.ServerVersion}}, data in {{.DockerRootDir}}, {{.Driver}}' 2>&1), $(df -h "$(docker info --format '{{.DockerRootDir}}' 2>/dev/null)" 2>/dev/null | awk 'NR==2 {print $4 " free there"}')"
echo "flavour: OBSERVABILITY_PROVIDER=${OBSERVABILITY_PROVIDER:-phoenix} ISTIO=${ISTIO:-false} INGRESS_TLS=${INGRESS_TLS:-false}"

mkdir -p "$WORK/public"
rc=0
if [[ -n "$K3S_CONTEXT" ]]; then
  # On a cluster of your own the test only checks, so the install comes first. KUBE_CONTEXT is not set for it.
  if course/platform/bootstrap/bootstrap.sh > "$WORK/bootstrap.log" 2>&1; then
    grep -q "distribution: k3s" "$WORK/bootstrap.log" || { echo "error: bootstrap.sh did not find k3s"; rc=1; }
  else
    rc=1; printf 'FAIL\t1-bootstrap\t%s\n' "$(tail -n 3 "$WORK/bootstrap.log" | tr '\n' ' ' | cut -c1-300)" | tee "$WORK/results.txt"
  fi
  export KUBE_CONTEXT="$K3S_CONTEXT"
fi
if (( rc == 0 )); then course/Day1/labs/e2e/test-day1-install.sh; rc=$?; fi

for f in results.txt preflight.txt applications.txt pods.txt bootstrap.log; do
  [[ -f "$WORK/$f" ]] && cp "$WORK/$f" "$WORK/public/"
done
if [[ -n "${GITHUB_STEP_SUMMARY:-}" && -f "$WORK/results.txt" ]]; then
  {
    echo "### ${FLAVOUR:-install}: PASS $(grep -c '^PASS' "$WORK/results.txt"), FAIL $(grep -c '^FAIL' "$WORK/results.txt"), SKIP $(grep -c '^SKIP' "$WORK/results.txt")"
    echo; echo '```'; grep -E '^(FAIL|SKIP|WARN|INFO)' "$WORK/results.txt" | cut -c1-400; echo '```'
  } >> "$GITHUB_STEP_SUMMARY"
fi

if (( rc != 0 )); then
  group "bootstrap log (last 40 lines)" tail -n 40 "$WORK/bootstrap.log"
  group "Applications" k get applications -n argocd
  group "pods that are not Running or Completed" bash -c "kubectl --context $CTX get pods -A -o wide | grep -v -E ' (Running|Completed) '"
  group "warning events (last 60)" bash -c "kubectl --context $CTX get events -A --field-selector type=Warning --sort-by=.lastTimestamp | tail -n 60 | cut -c1-400"
  if [[ -n "$K3S_CONTEXT" ]]; then
    group "k3s log (last 60 lines)" sudo tail -n 60 /var/log/k3s.log
    group "containerd log (last 40 lines)" sudo tail -n 40 /var/log/containerd.log
    group "node" bash -c "free -m; df -h /"
  else
    group "node" bash -c "for n in \$(kind get nodes --name $CLUSTER); do docker exec \$n df -h /; docker stats --no-stream --format '{{.Name}} {{.MemUsage}} {{.CPUPerc}}' \$n; done; free -m; df -h /"
  fi
fi
exit $rc
