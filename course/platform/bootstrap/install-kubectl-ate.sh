#!/usr/bin/env bash
# Installs the pinned kubectl-ate (the Agent Substrate CLI, used as `kubectl ate ...`) for this machine.
# Version and SHA-256 come from platform-lock.json; the binary comes from the fork's GitHub release.
# Usage:  ./bootstrap/install-kubectl-ate.sh              # into ~/.local/bin
#         INSTALL_DIR=/usr/local/bin ./bootstrap/install-kubectl-ate.sh
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOCK="$ROOT/platform-lock.json"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "error: unsupported architecture $(uname -m)" >&2; exit 1 ;;
esac
version="$(jq -er .kubectlAte.version "$LOCK")"
want="$(jq -er --arg p "$os-$arch" '.kubectlAte.sha256[$p]' "$LOCK")" \
  || { echo "error: no kubectl-ate checksum for $os-$arch in platform-lock.json" >&2; exit 1; }
sha() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }

target="$INSTALL_DIR/kubectl-ate"
if [[ -x "$target" && "$(sha "$target")" == "$want" ]]; then
  echo "kubectl-ate $version is already in $INSTALL_DIR"; exit 0
fi
tmp="$(mktemp)"; trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 3 --connect-timeout 15 --max-time 120 -o "$tmp" "https://github.com/kagent-dev/substrate/releases/download/$version/kubectl-ate-$os-$arch"
got="$(sha "$tmp")"
[[ "$got" == "$want" ]] || { echo "error: checksum mismatch for kubectl-ate-$os-$arch: got $got, want $want" >&2; exit 1; }
mkdir -p "$INSTALL_DIR"
install -m 0755 "$tmp" "$target"
echo "installed kubectl-ate $version to $target"
case ":$PATH:" in *":$INSTALL_DIR:"*) ;; *) echo "note: $INSTALL_DIR is not on your PATH; add it so that 'kubectl ate' works" ;; esac
