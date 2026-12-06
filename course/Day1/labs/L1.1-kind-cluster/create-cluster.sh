#!/usr/bin/env bash
# SUPERSEDED 2026-12-04 by course/platform/ (bootstrap/bootstrap.sh, kind/kind-config.yaml). Old 2026-11-15 draft, node v1.35.0, never run.
# Lab helper: creates the kind cluster "kagent" on the pinned node image and checks the feature gates took effect.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
KIND_NODE_IMAGE="kindest/node:v1.35.0"   # kagent v1.0.1 scripts/kind/setup-kind.sh KIND_IMAGE_VERSION (observed)

kind create cluster --config "$HERE/kind-config.yaml" --image "$KIND_NODE_IMAGE" --wait 120s
kubectl config use-context kind-kagent

echo "--- API groups (expect certificates.k8s.io/v1beta1) ---"
kubectl api-versions | grep '^certificates.k8s.io'
echo "--- resources (expect podcertificaterequests, clustertrustbundles) ---"
kubectl api-resources --api-group=certificates.k8s.io
