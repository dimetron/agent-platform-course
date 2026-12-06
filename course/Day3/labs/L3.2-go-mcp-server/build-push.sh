#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# Build, push and print the image reference BY DIGEST. Needs: docker (buildx), crane, and a registry you can push to.
# Usage: REGISTRY=ghcr.io/<you> ./build-push.sh        -> writes k8s/.rendered/ with the digest filled in
set -euo pipefail
: "${REGISTRY:?set REGISTRY, for example ghcr.io/<your-user>}"
TAG=0.1.0
IMG="$REGISTRY/course-tools-mcp"
cd "$(dirname "$0")"
docker buildx build --platform linux/amd64,linux/arm64 -t "$IMG:$TAG" --push .
DIGEST=$(crane digest "$IMG:$TAG")
REF="$IMG@$DIGEST"
echo "image by digest: $REF"
mkdir -p k8s/.rendered
sed "s#REPLACE_WITH_REGISTRY/course-tools-mcp@sha256:REPLACE_WITH_DIGEST#$REF#" k8s/10-deployment.yaml > k8s/.rendered/10-deployment.yaml
echo "rendered k8s/.rendered/10-deployment.yaml (git-ignored)"
