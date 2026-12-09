#!/usr/bin/env bash
# kagent v1.0.1 / ADK Go v2.9.0. The baked-document path ran on 2026-12-07 (kind platform, with a wf- renamed copy of the manifest); the ConfigMap path (DOCUMENT_FILE) was not run.
#
# Render manifests/harness-and-agent.yaml with the digest-pinned image and apply it.
# Usage:  IMAGE_REF=localhost:5001/workflow-agent@sha256:<64 hex> ./apply.sh
#
# The document comes from the image (baked at build time). To deliver a document from a ConfigMap instead,
# set DOCUMENT_FILE; the script creates the ConfigMap and applies manifests/agent-from-configmap.yaml:
#         DOCUMENT_FILE=examples/writer-critics.yaml IMAGE_REF=... ./apply.sh
# The environment variables and the model are explained in README.md.
set -euo pipefail
: "${IMAGE_REF:?set IMAGE_REF to the digest-pinned reference printed by build-push.sh}"
case "$IMAGE_REF" in *@sha256:*) ;; *) echo "IMAGE_REF must be pinned by digest, not a tag" >&2; exit 1;; esac
HERE="$(cd "$(dirname "$0")" && pwd)"
NS="${NS:-kagent}"
AGENT=workflow-agent

render() {
  sed -e "s|REPLACE_IMAGE_REF|$IMAGE_REF|" "$1"
}

if [ -n "${DOCUMENT_FILE:-}" ]; then
  [ -f "$DOCUMENT_FILE" ] || { echo "no such file: $DOCUMENT_FILE" >&2; exit 1; }
  AGENT=workflow-agent-cm
  kubectl create configmap workflow-document -n "$NS" --from-file=agent-system.yaml="$DOCUMENT_FILE" \
    --dry-run=client -o yaml | kubectl apply -n "$NS" -f -
  render "$HERE/manifests/agent-from-configmap.yaml" | kubectl apply -n "$NS" -f -
else
  render "$HERE/manifests/harness-and-agent.yaml" | kubectl apply -n "$NS" -f -
fi
kubectl wait --for=condition=Ready "agent/$AGENT" -n "$NS" --timeout=300s
kubectl get agent "$AGENT" -n "$NS" \
  -o jsonpath='{.status.latestSuccessfulRevision}{"  "}{.status.workloadImage}{"\n"}'
