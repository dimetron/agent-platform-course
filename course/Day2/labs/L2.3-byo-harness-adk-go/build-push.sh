#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
#
# Build the BYO image and push it to the kind local registry; print the digest-pinned reference.
# Usage:  KAGENT_SRC=$HOME/src/kagent-v1.0.1 ./build-push.sh
# Needs: docker with buildx, the registry from kagent's scripts/kind/setup-kind.sh on localhost:5001.
set -euo pipefail

: "${KAGENT_SRC:?set KAGENT_SRC to a checkout of kagent tag v1.0.1}"
REGISTRY="${REGISTRY:-localhost:5001}"
IMAGE="${IMAGE:-day2-adk-byo}"
TAG="${TAG:-l2-3}"          # a tag is only a handle for the push; the Harness uses the digest
HERE="$(cd "$(dirname "$0")" && pwd)"

# The checkout must be the tag the controller runs. A mismatch breaks bootstrap at runtime.
git -C "$KAGENT_SRC" describe --tags --exact-match 2>/dev/null | grep -qx 'v1.0.1' \
  || { echo "KAGENT_SRC is not at tag v1.0.1" >&2; exit 1; }

# Layout expected by go.mod's replace directive, only needed for a local 'go build'.
[ -e "$HERE/../_kagent" ] || ln -s "$KAGENT_SRC" "$HERE/../_kagent"

# kind nodes on Apple silicon are arm64; on x86 Linux they are amd64. Match the node architecture.
PLATFORM="${PLATFORM:-linux/$(docker info --format '{{.Architecture}}' | sed 's/x86_64/amd64/;s/aarch64/arm64/')}"

docker buildx build \
  --build-context "kagent=$KAGENT_SRC" \
  --platform "$PLATFORM" \
  --tag "$REGISTRY/$IMAGE:$TAG" \
  --push \
  "$HERE"

# The digest the Harness must carry. 'imagetools inspect' reads it from the registry.
DIGEST="$(docker buildx imagetools inspect "$REGISTRY/$IMAGE:$TAG" --format '{{json .Manifest}}' | sed -n 's/.*"digest": *"\(sha256:[a-f0-9]\{64\}\)".*/\1/p' | head -1)"
[ -n "$DIGEST" ] || { echo "could not read digest" >&2; exit 1; }
echo "IMAGE_REF=$REGISTRY/$IMAGE@$DIGEST"
