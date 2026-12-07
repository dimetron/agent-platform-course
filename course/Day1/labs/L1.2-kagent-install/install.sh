#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Lab helper: installs the kagent CLI at the pinned tag (if missing) and runs the development-path install.
# Requires OPENAI_API_KEY in the environment; the key is never written to a file by this script.
set -euo pipefail
: "${OPENAI_API_KEY:?export OPENAI_API_KEY first}"
KAGENT_VERSION="v1.0.1"

kubectl config use-context kind-kagent   # kagent install and helm act on the CURRENT context

if ! command -v kagent >/dev/null; then
  curl -fsSL "https://raw.githubusercontent.com/kagent-dev/kagent/${KAGENT_VERSION}/scripts/get-kagent" \
    | bash -s -- --version "${KAGENT_VERSION}"
fi
kagent version --client

# Optional: preview what would be installed, without touching the cluster.
#   kagent install --dry-run --output-dir ./kagent-install-preview

kagent install --provider OpenAI
