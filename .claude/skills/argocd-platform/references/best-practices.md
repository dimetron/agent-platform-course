# Argo CD best practices, as the Platform needs them

Read 2026-12-07 from the `stable` docs (the 3.6 line: the upgrade list on the site ends at "v3.5 to 3.6"). Summaries are in my own words; the quotation marks mark the one short quote. Where the text I got back from the extraction tool dropped lists or code (it did for some bullet lists in sync-waves and cluster-bootstrapping), I say so and do not fill the gap.

Pages fetched (all read): best_practices, sync-waves, resource_hooks, sync-options, cluster-bootstrapping, secret-management, health, helm, diffing.
Not readable as a page: `resource_hooks` is now a stub that says "This page has moved" and points to sync-waves; its content is in sync-waves.

## 1. The official Best Practices page

Source: https://argo-cd.readthedocs.io/en/stable/user-guide/best_practices/ (three sections only).

1. **Separate config from source code.** Keep manifests in their own repo. Reasons given: change config without a build, a clean audit log, one deployable made from several code repos, separate commit access, and no build loop when CI pushes manifests. In this Platform: the Platform repo is separate from the course repo by design (ADR-0002).
2. **Leave room for imperativeness.** Not everything has to be in Git. Example: if an HPA owns `replicas`, leave `replicas` out of the manifest. A controller-owned field is not a Git field.
3. **Make a Git revision truly immutable.** Helm and kustomize can change meaning without a commit of yours when the upstream moves. A remote kustomize base at HEAD is the bad example; a tag or commit SHA (`?ref=v0.11.1`) is the fix.

## 2. Sync phases, hooks and waves

Source: https://argo-cd.readthedocs.io/en/stable/user-guide/sync-waves/ (hooks live here now).

- Hook types: `PreSync`, `Sync` (runs with the manifests, after PreSync succeeded), `PostSync` (after Sync hooks succeeded, the manifests applied and **all resources Healthy**), `SyncFail`, `Skip`, `PreDelete`, `PostDelete`. A hook is any resource kind with the `argocd.argoproj.io/hook` annotation; in practice a Job.
- Hooks do not run during a selective sync.
- Delete policies: `HookSucceeded`, `HookFailed`, `BeforeHookCreation`. With no policy, `BeforeHookCreation` is assumed. It is meant to be used with a fixed `metadata.name`.
- Waves: the annotation `argocd.argoproj.io/sync-wave` holds an integer; lowest first; the default is 0; negative is allowed. Between two waves Argo waits (2 seconds by default, `ARGOCD_SYNC_WAVE_DELAY`) so controllers can react and health is not read from a stale object.
- Order inside a sync: phase first, then wave, then kind (the precedence list was dropped by the extraction; not reproduced).
- "Because an application can have resources that are unhealthy in the first wave, it may be that the app can never get to healthy." A wave only advances when the previous one is Healthy.
- Pruning runs in reverse wave order.
- Documented use of hooks: a PreSync check that stops a bad deploy, a PostSync smoke test, a DB migration Job in PreSync.
- A hook that Kubernetes never finishes blocks the sync ("waiting for completion of hook ..."); the docs show a `hook: Skip` workaround for a Helm chart.

## 3. Sync options

Source: https://argo-cd.readthedocs.io/en/stable/user-guide/sync-options/

- `Prune=false` (resource) keeps a resource at prune time; the app then reports `OutOfSync` because Argo expected a prune. Docs suggest pairing with compare options (`IgnoreExtraneous`). `Prune=confirm` and `Delete=confirm` require a manual approval (annotation `argocd.argoproj.io/deletion-approved`) and are aimed at Namespaces.
- `Delete=false` keeps a resource when the **Application** is deleted (the docs' example is a PVC). Resource-level setting overrides the Application-level one.
- `PruneLast=true`: prune as a final implicit wave.
- `ServerSideApply=true`: use `kubectl apply --server-side --force-conflicts`. Use it for objects over the 262144-byte annotation limit (big CRDs), to patch objects Argo does not fully own, and for field-level ownership. `Replace=true` wins over it and is destructive. `Force=true` deletes and recreates.
- `ClientSideApplyMigration` (on by default) moves field ownership from `kubectl apply` to Argo's SSA manager.
- `RespectIgnoreDifferences=true`: apply `ignoreDifferences` at sync time too; by default they only affect the diff. Effective only when the object already exists.
- `CreateNamespace=true` creates `destination.namespace`; `managedNamespaceMetadata` sets labels and annotations. A Namespace manifest in the same Application overrides `managedNamespaceMetadata`. Namespaces are not tracked by Argo by default, so Argo does not delete them.
- `SkipDryRunOnMissingResource=true` when the CRD is created by something other than the same sync.
- `FailOnSharedResource=true` fails when another Application already applied the same object.
- `ApplyOutOfSyncOnly=true`: apply only changed objects; hooks still run. `PrunePropagationPolicy` and `Validate=false` exist too.

## 4. Cluster bootstrapping and app-of-apps

Source: https://argo-cd.readthedocs.io/en/stable/operator-manual/cluster-bootstrapping/

- The recommended way to install many apps into a new cluster is an **ApplicationSet** (cluster generator, git generator). App-of-apps is the documented alternative.
- Warning, verbatim in meaning: **app of apps is an admin-only tool.** Creating Applications in arbitrary Projects is an admin capability; only admins should push to the parent repo, and reviewers must watch the `project` field. A Project with access to Argo's own namespace is effectively admin.
- Helm example: one template per child Application, with the `resources-finalizer.argocd.argoproj.io` finalizer so deleting the parent deletes the children's resources. The example uses `automated.prune: true`. Pin the child's revision to a commit SHA if you want the parent to be the only thing that changes children; `HEAD` or a branch name is allowed.
- Parent Application shows Synced while children are OutOfSync until synced. To bootstrap in waves, restore the Application health check (see 6).
- Since 3.2, deleting a child from the UI is consistent, with a non-cascading (orphan) choice.
- To allow manual changes to children (for example turning auto-sync off for debugging), use `ignoreDifferences` on `kind: Application` for `/spec/syncPolicy/automated`, with `RespectIgnoreDifferences=true`.

## 5. Secret management

Source: https://argo-cd.readthedocs.io/en/stable/operator-manual/secret-management/

- Two styles. **Destination-cluster** secret management (Sealed Secrets, External Secrets Operator, Secrets Store CSI driver, Vault Secrets Operator): Argo never sees the secret, and secret updates are decoupled from app syncs. The docs "strongly recommend" this.
- **Manifest-generation** secret management (a plugin such as argocd-vault-plugin injects secrets while rendering): "strongly caution against". Argo then needs the secrets, caches rendered manifests in plaintext in Redis, couples secret changes to syncs, and breaks the rendered-manifests pattern. If you must, lock down network access to Redis and the repo-server.
- Consequence for this Platform: Secrets made by a hook Job on the cluster are the same style (destination cluster), but done by script instead of an operator.

## 6. Resource health

Source: https://argo-cd.readthedocs.io/en/stable/operator-manual/health/

- Built-in checks cover Deployment/ReplicaSet/StatefulSet/DaemonSet, Service, Ingress, Job, PVC, Pod and more. For other kinds, `argocd-cm` key `resource.customizations.health.<group>_<Kind>` holds a Lua script that returns `status` and `message`.
- **The health check for the `argoproj.io/Application` kind was removed in Argo CD 1.8.** If you order child Applications with sync waves (app-of-apps), restore it with a custom check in `argocd-cm`. This is what `bootstrap/argocd-cm-patch.yaml` does.
- Guidance for custom checks: read the controller's own docs, prefer kstatus, and use `observedGeneration` so a stale status is not read as healthy. There is a rule for terminating resources and wildcard support.
- A CR without any check counts as Healthy as soon as it exists; so a wave never waits for it.

## 7. Helm sources

Source: https://argo-cd.readthedocs.io/en/stable/user-guide/helm/

- Argo only runs `helm template`; the Helm release lifecycle is Argo's, so `helm ls` shows nothing. In Argo CD 3.5 and later the renderer is Helm v4.
- Value precedence: `parameters` > `valuesObject` > `values` > `valueFiles` > chart `values.yaml`. Later `valueFiles` win over earlier ones; globs expand in lexical order. A Helm chart sees no live cluster, so `lookup` returns nothing.
- Release name defaults to the Application name; overriding it can clash with the `app.kubernetes.io/instance` label Argo injects.
- Helm hooks are mapped to Argo hooks (`pre-install`/`pre-upgrade` to PreSync, `post-install`/`post-upgrade` to PostSync, `hook-weight` to sync-wave). **If you define any Argo hook, all Helm hooks are ignored.** Argo cannot tell install from upgrade: every operation is a sync. Hook tips: make hooks idempotent; use `before-hook-creation` so it runs on every sync.
- **Random data:** a chart that uses `randAlphaNum` renders a new value on every comparison and is `OutOfSync` forever. Set the value explicitly, or point the chart at an existing Secret.
- CRDs in a chart's `crds/` folder are installed by default; `--skip-crds` exists.

## 8. Diffing customization

Source: https://argo-cd.readthedocs.io/en/stable/user-guide/diffing/

- Differences appear when a controller or a mutating webhook changes an object after it was applied. Handle them with `spec.ignoreDifferences` on the Application (`jsonPointers`, `jqPathExpressions`, or `managedFieldsManagers`), or system-wide in `argocd-cm` (`resource.customizations.ignoreDifferences.<group>_<Kind>`, or `.all`).
- Typical cases: `/spec/replicas` under an HPA, webhook `caBundle`, defaults added to CRDs, RBAC aggregated roles.
- `ignoreDifferences` alone only changes the diff; add `RespectIgnoreDifferences=true` to also keep the field out of the apply.
- JQ expressions have a one-second timeout by default.

## Pages not fetched

Declarative setup, ApplicationSet, Projects, auto-sync, resource tracking and Argo CD's own Keycloak/Dex pages were not part of this read. Any statement about them in the Platform review is `inferred` or `[UNVERIFIED]`.
