# L4.4 — Operations drill: lock-file upgrade PR, CA pool rotation plan, restore order

> Українською: [README.uk.md](README.uk.md). Nothing here was run. Time: about 1.5 h. This lab replaces the old "export, diff, uninstall" drill: the Platform is a Production install under ArgoCD, so operations are "change Git, watch the sync", and nothing is uninstalled.

**Goal.** Practise operating what is already running: (1) a patch bump in the lock file as a pull request, synced by ArgoCD; (2) a rotation plan for the Substrate CA pools before their one-year expiry; (3) a written restore order and a backup check.

> **Superseded files.** `01-export-and-diff.sh`, `02-live-vs-export.sh`, `03-backup.sh` (partly), `04-uninstall.sh`, `values-*.yaml` and `cli-config*.yaml` belong to the Simple install (`kagent install --dry-run`, `kagent uninstall`). Those are the Day 1 fallback only; do not run `04-uninstall.sh` on this Platform: it would remove the Platform you keep using.

## What the sources say

- **GA release, alpha API.** All kagent CRDs are `api.kagent.dev/v1alpha3` at `v1.0.1`: fields may still change. Read the diff of `go/api/v1alpha3` before any kagent bump.
- **One lock file pins everything.** Chart versions with checksums and image digests for kagent, the fork, agentgateway, Keycloak, CNPG, cert-manager, the S3 store, Langfuse, agentevals, the OTel Collector, the CI runner and the rest. ArgoCD enforces digests through kustomize `images:`, because it cannot run a Helm post-renderer.
- **Move the pieces together.** kagent and the Substrate CRDs, control plane and workers; controller and runtime images; snapshots of older runtime images are recreated.
- **Substrate before release has no upgrade path between development schemas**: a database change is not rolled back by reverting Git. Back up first.
- **CA pools.** Created by a PreSync hook Job; they expire after one year; rotation recreates 6 of the 7 secrets.
- **Substrate ingress:** the kagent namespace carries `ate.dev/api-access=true` and the router allowlist contains the controller's SPIFFE ID; an empty list denies all actor traffic.

## Steps

1. **Find the lock file and read it (10 min).** In your Platform repo locate the lock file. List which components it pins and which have digests.
2. **The upgrade drill: a patch bump in the lock file (30 min).** Do **not** pick the versions in advance and do not take a version from this README: choose a component that has a newer **patch** release in its upstream release list, and bump only that entry in the lock file, with its checksum or digest. Only a **patch** bump, never a minor or major. Open a pull request. Read the diff, read upstream release notes for that patch, merge, and watch ArgoCD sync (UI or `argocd app get`). Expected: the Application goes `OutOfSync` then `Synced` and `Healthy`; for an agent component, `desiredRevision == latestSuccessfulRevision` afterwards. Record the version, the sync result and the time.
3. **Roll back by Git (10 min).** Revert the pull request, watch ArgoCD sync back. Note any step that Git alone cannot undo.
4. **CA pool rotation plan (20 min, paper).** Find the expiry of the CA secrets in your cluster. Decide the calendar reminder, for example 60 days before expiry.
5. Write what you would lose if the cluster vanished.
6. **Restore order, on paper (10 min).** Lock file at the old commit; ArgoCD from the Platform repo; CNPG clusters from backup; Substrate sync waves; kagent; secrets; wait for `desiredRevision == latestSuccessfulRevision`.

## Checkpoint

1. A merged (or draft) pull request that bumps one patch entry in the lock file, with the ArgoCD sync result.
2. A written CA rotation plan with the real expiry date from your cluster.
3. A restore order and a one-line risk entry: "GA release, alpha API (`v1alpha3`)".

## Failure signals

| Symptom | Cause |
|---|---|
| ArgoCD stays `OutOfSync` after the merge | wrong checksum or digest in the lock file; read the sync error |
| Image pull fails after the bump | a digest that does not exist; kustomize `images:` entry wrong |
| Agent not Ready after a kagent bump | revision not rebuilt, or a `v1alpha3` field changed; read conditions (L4.3) |
| Revert does not restore behaviour | a database migration ran; restore from the backup |
| Cannot read CA expiry | secret names differ from the book's; list secrets in the Substrate namespaces |

## Cleanup

Nothing to uninstall. Revert or merge the pull request; keep the Platform running.

## Sources

ADR-0002, 0005, 0008, 0009, 0010. kagent `v1.0.1` `helm/README.md`, `docs/installation.md`. `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`. Revised 2026-11-27, Europe/Prague.
