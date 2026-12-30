name: cnpg-postgres
description: Install, configure or debug PostgreSQL on CloudNativePG in the Platform under course/platform (the cnpg-operator and postgres ArgoCD Applications). Use when adding a database for a component, changing a Cluster, the setup Job, connection Secrets or NetworkPolicies, or when a client cannot connect to kagent-pg, substrate-pg, keycloak-pg or langfuse-pg.

# PostgreSQL on CloudNativePG in the Platform

Chart and image versions are in `platform-lock.json` (`charts.cnpg`, `images.postgres`); `AGENTS.md` wins on pins.

Status: `observed` on 2026-12-04 (kagent-pg, substrate-pg) and 2026-12-06 (plus keycloak-pg): Clusters healthy, the upstream `setup.sql` files run unmodified. `langfuse-pg` has no recorded run.

## How it is installed here

Files: `course/platform/apps/templates/wave0-foundations.yaml` (`cnpg-operator`), `wave1-5-substrate.yaml` (`postgres`), `components/postgres/` (`values.yaml`, `templates/cluster.yaml`, `networkpolicy.yaml`, `setup.yaml`, `files/*.sql`).

| Item | Value |
|---|---|
| Operator | Application `cnpg-operator`, wave 0, chart `charts.cnpg`, namespace `cnpg-system`, prune on, `Delete=false` |
| Databases | Application `postgres`, wave 2, one Helm chart for every Cluster, prune off and `Delete=false` (a pruned Cluster takes its data with it) |
| Every Cluster | `instances: 1`, image `images.postgres`, `storage: 1Gi`, requests 50m CPU and 192Mi |

Two kinds of entry in `components/postgres/values.yaml`:

| Kind | Clusters | What you get |
|---|---|---|
| `databases` (the consumer ships a `setup.sql`) | `kagent-pg` in `kagent` (database `kagent`, schema `kagent`), `substrate-pg` in `ate-system` (database `atepg`, schema `substrate`) | owner `<database>_admin`, `enableSuperuserAccess: true`, a NetworkPolicy, and a PostSync Job `<name>-setup` that runs the upstream SQL and writes two Secrets: `<prefix>-postgres-owner` (key `ownerConnectionString`) and `<prefix>-postgres-readwrite` (key `readWriteConnectionString`), each a DSN with a password and `sslmode=require` |
| `plainDatabases` (the consumer only needs a database and its owner) | `keycloak-pg` in `keycloak`, `agentgateway-pg` in `agentgateway-system` (the gateway's request log; it reads key `uri`), `langfuse-pg` in `langfuse` | owner named like the database; the consumer reads the Secret `<name>-app` that CloudNativePG writes (keys `username`, `password`). No Job, no extra Secret |

Service name for clients: `<name>-rw.<namespace>.svc:5432`.

## Add a database for a new component

1. If the component only needs a database and an owner, add an entry under `plainDatabases` and point the component at `<name>-app`. This is the default.
2. If it ships its own roles-and-schema SQL, add an entry under `databases` with `prefix`, `schema` and `sqlFile`, and put the upstream file under `files/` unmodified, with its licence header and the tag it came from in the ConfigMap comment.
3. The namespace must exist in `components/namespaces/namespaces.yaml` (wave -1). The `postgres` Application has no namespace of its own.
4. The consumer's Application must be at wave 3 or later.
5. Add the Cluster to the install test's list (step 4 of `course/Day1/labs/e2e/test-day1-install.sh`).

## Rules that bite

1. **CloudNativePG accepts TLS connections only.** Every client needs `sslmode=require` (kagent and Substrate DSNs, Langfuse `postgresql.args`); without it the server answers "no pg_hba.conf entry ... no encryption".
2. **Passwords never reach Git and are reused.** The setup Job's init container reads the password back out of an existing connection Secret before it makes a new one, so a second sync does not rotate it and break the consumer.
3. **The setup Job is a PostSync hook and connects as `postgres`.** That is why `enableSuperuserAccess: true` is set on those Clusters; the superuser Secret is `<name>-superuser`. It is bounded: `backoffLimit: 6`, `activeDeadlineSeconds: 600`.
4. **A hook runs only when a sync runs.** The SQL is in a ConfigMap, so changing the file makes the Application `OutOfSync` and the Job runs again; the SQL must stay safe to run twice. kagent's file says so itself ("each login's password is set to its variable on every run"); check the same before replacing either file.
5. **A default-deny namespace needs a rule per Cluster.** `templates/networkpolicy.yaml` admits pods of the same namespace on 5432 and the namespace `cnpg-system` on 8000 (the instance manager's status port). It is rendered for `databases` only; a `plainDatabases` Cluster in a default-deny namespace would need the same.
6. **No bundled PostgreSQL anywhere.** Charts are told to use the external database (`clientCertificate(s).enabled: false`, `postgresql.deploy: false`); the install test fails if a pod labelled `app=postgres` exists.
7. **Prefer the operator's CRs over more shell.** A database, schema or login role can be a CloudNativePG `Database` or `Cluster.spec.managed.roles`; only default privileges and `REVOKE` need SQL (`argocd-platform`, the operator table).
8. **Since CloudNativePG `1.31.0` a new database does not let every role connect** (`CONNECT` is revoked from `PUBLIC`). A consumer whose users are not the owner needs `GRANT CONNECT`: the setup Job grants it to `<prefix>_owner_user` and `<prefix>_readwrite_user` after the consumer's SQL. Without it the consumer fails with "permission denied for database". A database made by an older operator keeps the old grant.

## Known failures

- **A client hangs at start with no database error**: a NetworkPolicy in the Cluster's namespace blocks 5432 or the operator's 8000. See rule 5.
- **`<name>-setup` Job fails on `pg_isready` until the deadline:** the Cluster is not up. `kubectl get cluster.postgresql.cnpg.io -A` and the operator log in `cnpg-system`.
- **Consumer gets "password authentication failed" after a connection Secret was deleted**: the next run makes a new password, writes the Secret and sets it on the role, but a running consumer still holds the old one. Sync the `postgres` Application, then restart the consumer.
- **`postgres` Application stays `Progressing`:** a setup Job is still running or retrying; `kubectl get jobs -A | grep setup`.

## How to verify

Read-only, from the install test (step 4):

```sh
C="--context kind-platform"
kubectl $C -n argocd get applications.argoproj.io cnpg-operator postgres
kubectl $C get cluster.postgresql.cnpg.io -A        # STATUS "Cluster in healthy state" for every Cluster
kubectl $C -n kagent get secret kagent-postgres-owner kagent-postgres-readwrite
kubectl $C -n ate-system get secret substrate-postgres-owner substrate-postgres-readwrite
kubectl $C -n keycloak get secret keycloak-pg-app; kubectl $C -n langfuse get secret langfuse-pg-app
kubectl $C get pods -A -l app=postgres              # must be empty
```

Render without a cluster: `helm template t course/platform/components/postgres --set toolsImage=x --set postgresImage=x`. Never print a connection string: it holds the password. A change is `TESTED` only after `task test` and a dated record in `research/dry-runs/` (`course-lab-testing`).

## Backups: `postgres-backup`

On unless `postgresBackup.enabled` is false (`apps/values.yaml`: schedule, retention, bucket). The `postgres` chart adds `barmanObjectStore` to every Cluster (WAL archive and base backups to `s3://postgres-backups/` in RustFS, `http://rustfs.ate-system.svc:9000`). The Application `postgres-backup` (wave 6, `components/postgres-backup`) makes, in sync-wave order:

1. `-1`: the NetworkPolicy `rustfs-from-postgres` in `ate-system`, and the ServiceAccount and Roles of the Job.
2. `0`: the Sync hook Job `postgres-backup-s3` in `cnpg-system`: copies the RustFS credentials to each database namespace as `postgres-backup-s3` and creates the bucket.
3. `1`: one ScheduledBackup `<cluster>-daily` per Cluster, `immediate: true`.

What bites, on a new Platform: the Clusters (wave 2) start before their Secret `postgres-backup-s3` exists, and the instance manager never reads it later: `ContinuousArchiving` False, `failed to get envs: cache miss`, the first backups end `walArchivingFailing`. The Job therefore restarts every Cluster whose archiving does not work (annotation `kubectl.kubernetes.io/restartedAt`) and waits until it works. Also: with the ScheduledBackups in the same wave as the Job, the immediate backups ran before the bucket existed and failed (`NoSuchBucket`, 2026-12-28). A failed Backup stays failed: delete it and its ScheduledBackup and ArgoCD makes them again. Verify: `kubectl get backups -A` all `completed`, and the Cluster's log has `Archived WAL file`. A restore was not tested.
