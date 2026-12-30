#!/usr/bin/env bash
# Lab helper (read-only): prints the version of each tool and flags the ones that are missing or too old.
# Pins: course/platform/platform-lock.json. This script installs nothing.
set -u
need() { # name, version command...
  local name=$1; shift
  if command -v "$name" >/dev/null 2>&1; then
    printf '%-11s ok   %s\n' "$name" "$("$@" 2>&1 | head -n1)"
  else
    printf '%-11s MISSING\n' "$name"; missing=1
  fi
}
optional() {
  local name=$1; shift
  if command -v "$name" >/dev/null 2>&1; then
    printf '%-11s ok   %s\n' "$name" "$("$@" 2>&1 | head -n1)"
  else
    printf '%-11s absent (optional)\n' "$name"
  fi
}
missing=0
# The pinned versions come from the lock file, so this script cannot fall behind it.
LOCK="$(cd "$(dirname "$0")/../../../platform" && pwd)/platform-lock.json"
pin() { jq -er "$1" "$LOCK" 2>/dev/null || echo unknown; }
KIND_PIN="$(pin .kind.version)"; ATE_PIN="$(pin .kubectlAte.version)"; KAGENT_PIN="$(pin .kagentCli.version)"
# The Go version the course's own code declares: the newest "go" line of the go.mod files under course/.
GO_PIN="$(grep -rhs --include=go.mod -E '^go [0-9]' "$(dirname "$LOCK")/.." | awk '{print $2}' | sort -V | tail -n1)"; GO_PIN="${GO_PIN:-unknown}"
echo "--- needed by the Production install ---"
need docker  docker --version
need kind    kind version
need kubectl kubectl version --client
need git     git --version
need jq      jq --version
need curl    curl --version
echo "--- needed for the labs ---"
need go      go version                   # agents are written in Go with ADK; also installs kind and task
if command -v go >/dev/null 2>&1 && [ "$GO_PIN" != unknown ]; then
  gov="$(GOTOOLCHAIN=local go env GOVERSION 2>/dev/null | sed 's/^go//')"
  if [ "$(printf '%s\n' "$GO_PIN" "$gov" | sort -V | head -n1)" != "$GO_PIN" ]; then
    # An older Go is enough when it may download the toolchain a go.mod asks for (Go 1.21 or newer, GOTOOLCHAIN not "local").
    if [ "$(go env GOTOOLCHAIN 2>/dev/null)" != local ] && [ "$(printf '%s\n' 1.21 "$gov" | sort -V | head -n1)" = 1.21 ]; then
      echo "go          ok   $gov is older than $GO_PIN, and Go downloads $GO_PIN at the first build (GOTOOLCHAIN=$(go env GOTOOLCHAIN)); this needs the network once"
    else
      echo "go          TOO OLD: $gov; install Go $GO_PIN or newer"; missing=1
    fi
  fi
fi
need kubectl-ate sh -c 'command -v kubectl-ate'   # the Substrate CLI: course/platform/bootstrap/install-kubectl-ate.sh
need kagent  sh -c "kagent version --client 2>/dev/null || kagent version"   # client for L1.4/L1.5: course/platform/bootstrap/install-kagent-cli.sh
if command -v kagent >/dev/null 2>&1 && [ "$KAGENT_PIN" != unknown ]; then
  have="$(kagent version --client 2>/dev/null | jq -r '.kagent_version // empty' 2>/dev/null)"
  if [ "$have" != "${KAGENT_PIN#v}" ]; then
    echo "kagent      WRONG VERSION: found '${have:-unknown}', the Platform needs the ${KAGENT_PIN#v} CLI (another one cannot talk to it): course/platform/bootstrap/install-kagent-cli.sh"; missing=1
  fi
fi
echo "--- optional ---"
optional task   task --version            # short names for the commands: Taskfile.yml at the repo root and in course/platform
optional helm   helm version --short      # only for reading charts; ArgoCD renders them
echo "target (platform-lock.json): kind $KIND_PIN | kubectl for node $(pin .kind.nodeImage | sed 's/.*://') | go >= $GO_PIN | kubectl-ate $ATE_PIN | kagent $KAGENT_PIN"
docker info >/dev/null 2>&1 || { echo "docker   daemon is NOT running"; missing=1; }
port="${HOST_PORT:-$(jq -r .access.hostPort "$LOCK" 2>/dev/null || echo 8080)}"
if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
  echo "port     $port on 127.0.0.1 is in use (fine if your Platform cluster is already running)"
else
  echo "port     $port on 127.0.0.1 is free"
fi
exit $missing
