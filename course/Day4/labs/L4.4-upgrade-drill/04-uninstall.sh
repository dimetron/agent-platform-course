#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# L4.4 step 5: tear the platform down with `kagent uninstall`. Destructive. Run only on the lab cluster.
# Order the CLI follows (go/core/pkg/install/uninstall.go at v1.0.1, observed):
#   1 SandboxTemplates (the controller finalizes them, so first)   2 `kagent` release (holds the WorkerPool)
#   3 Substrate SandboxConfigs   4 `substrate` release   5 `substrate-atelet` release
#   6 bundled PostgreSQL (and its PVC)   7 `substrate-podcert`   8 `substrate-crds`   9 `kagent-crds`
#   10 the ate.dev/api-access label   11 namespaces ate-system and the podcert namespace   12 ClusterTrustBundles
# Kept: the kagent namespace and external databases. It stops before deleting anything if you own extra WorkerPools
# (rerun with --delete-worker-pools). It refuses a mismatched --namespace.
set -euo pipefail
kagent uninstall --namespace kagent ${DELETE_WORKER_POOLS:+--delete-worker-pools}
echo "To remove the namespace and everything left in it:  kubectl delete namespace kagent"
echo "Langfuse, the collector and cert-manager are NOT touched; see labs/README.md cleanup."
