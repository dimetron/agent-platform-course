#!/usr/bin/env bash
# kagent v1.0.1 / ADK Go v2.9.0. Run 2026-12-07 on kind platform, macOS arm64 (see README, "Build and deploy").
#
# Build the workflow-agent image and push it to the kind local registry; print the digest-pinned reference.
# Usage:  KAGENT_SRC=$HOME/src/kagent-v1.0.1 ./build-push.sh
#         WORKFLOW_DOCUMENT=examples/writer-critics.yaml KAGENT_SRC=... ./build-push.sh   # bake another document
# Needs: docker with buildx and a registry you can push to.
#
# Two names for one registry (observed 2026-12-07): the Substrate atelet pulls the image itself, from inside its own
# pod, so "localhost" there is the atelet pod, not the node. The name you PUSH to (REGISTRY, reachable from your host)
# and the name the atelet PULLS from (PULL_REGISTRY, reachable from the atelet pod) can differ; the digest is the same.
# The atelet speaks plain http only to localhost and RFC 1918 addresses (a ClusterIP such as 10.96.43.37 qualifies,
# a *.svc.cluster.local name does not). The IMAGE_REF printed at the end uses PULL_REGISTRY.
#   REGISTRY=localhost:30500 PULL_REGISTRY=<registry Service ClusterIP> KAGENT_SRC=... ./build-push.sh
set -euo pipefail

: "${KAGENT_SRC:?set KAGENT_SRC to a checkout of kagent tag v1.0.1}"
REGISTRY="${REGISTRY:-localhost:5001}"                 # where this script pushes (host side)
PULL_REGISTRY="${PULL_REGISTRY:-$REGISTRY}"            # where the atelet pulls the same image (cluster side)
IMAGE="${IMAGE:-workflow-agent}"
WORKFLOW_DOCUMENT="${WORKFLOW_DOCUMENT:-examples/llm-router.yaml}"   # a path inside this folder
TAG="${TAG:-$(basename "$WORKFLOW_DOCUMENT" .yaml)}"                 # a tag is only a handle for the push; the Harness uses the digest
HERE="$(cd "$(dirname "$0")" && pwd)"

# The checkout must be the tag the controller runs. A mismatch breaks bootstrap at runtime.
git -C "$KAGENT_SRC" describe --tags --exact-match 2>/dev/null | grep -qx 'v1.0.1' \
  || { echo "KAGENT_SRC is not at tag v1.0.1" >&2; exit 1; }
[ -f "$HERE/$WORKFLOW_DOCUMENT" ] || { echo "no such document: $HERE/$WORKFLOW_DOCUMENT" >&2; exit 1; }

# Layout expected by go.mod's replace directive, only needed for a local 'go build' (the folder is git-ignored).
[ -e "$HERE/_kagent" ] || ln -s "$KAGENT_SRC" "$HERE/_kagent"

# kind nodes on Apple silicon are arm64; on x86 Linux they are amd64. Match the node architecture.
PLATFORM="${PLATFORM:-linux/$(docker info --format '{{.Architecture}}' | sed 's/x86_64/amd64/;s/aarch64/arm64/')}"

docker buildx build \
  --build-context "kagent=$KAGENT_SRC" \
  --build-arg "WORKFLOW_DOCUMENT=$WORKFLOW_DOCUMENT" \
  --platform "$PLATFORM" \
  --tag "$REGISTRY/$IMAGE:$TAG" \
  --push \
  "$HERE"

# The digest the Harness must carry. 'imagetools inspect' reads it from the registry.
DIGEST="$(docker buildx imagetools inspect "$REGISTRY/$IMAGE:$TAG" --format '{{json .Manifest}}' | sed -n 's/.*"digest": *"\(sha256:[a-f0-9]\{64\}\)".*/\1/p' | head -1)"
[ -n "$DIGEST" ] || { echo "could not read digest" >&2; exit 1; }
echo "IMAGE_REF=$PULL_REGISTRY/$IMAGE@$DIGEST"
