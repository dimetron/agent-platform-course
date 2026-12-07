# Langfuse self-hosting configuration (summary)

Read 2026-12-07 from the Markdown form of the docs (`<page>.md` on langfuse.com), docs label "Version: v4". Paraphrased, not copied; the pages are the source. Langfuse in the Platform is chart `langfuse` 2.3.2, appVersion 4.88.0 (`course/platform/platform-lock.json`), so v4 semantics apply. Evidence level: `documented` unless a row says otherwise.

Pages read (all returned content, none failed):
- CFG = https://langfuse.com/self-hosting/configuration
- HELM = https://langfuse.com/self-hosting/deployment/kubernetes-helm
- CH = https://langfuse.com/self-hosting/deployment/infrastructure/clickhouse
- PG = https://langfuse.com/self-hosting/deployment/infrastructure/postgres
- CACHE = https://langfuse.com/self-hosting/deployment/infrastructure/cache
- BLOB = https://langfuse.com/self-hosting/deployment/infrastructure/blobstorage
- INIT = https://langfuse.com/self-hosting/administration/headless-initialization
- SSO = https://langfuse.com/self-hosting/security/authentication-and-sso
- OTEL = https://langfuse.com/docs/opentelemetry/get-started
- Also read: https://langfuse.com/self-hosting/security/telemetry (TEL), https://langfuse.com/self-hosting/configuration/health-readiness-endpoints (HEALTH), and the chart's `values.yaml` at https://github.com/langfuse/langfuse-k8s/blob/main/charts/langfuse/values.yaml (VALUES, `main` branch, so it can be newer than chart 2.3.2; check the pinned version before relying on a key).

Variables must be set on every application container (web and worker) unless a row says otherwise (CFG).

## Core

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `NEXTAUTH_URL` | yes | | Public (browser) URL of web. Used for auth and for links in emails and integrations. Keep it the public URL on web and worker. | CFG |
| `NEXTAUTH_SECRET` | yes | | Validates login session cookies. At least 256 bits of entropy (`openssl rand -base64 32`). | CFG |
| `SALT` | yes | | Salt for hashed API keys (`openssl rand -base64 32`). | CFG |
| `ENCRYPTION_KEY` | yes | | Encrypts sensitive data. Exactly 256 bits as 64 hex characters (`openssl rand -hex 32`). | CFG |
| `PORT` | no | 3000 web, 3030 worker | Listen port. | CFG |
| `HOSTNAME` | no | `localhost` | Set to `0.0.0.0` where the container must be reachable from outside (for example Cloud Run). | CFG |
| `LANGFUSE_LOG_LEVEL` | no | `info` | `trace`..`fatal`. | CFG |
| `LANGFUSE_LOG_FORMAT` | no | `text` | `text` or `json`. | CFG |
| `LANGFUSE_CACHE_API_KEY_ENABLED` / `_TTL_SECONDS` | no | `true` / 300 | API key cache in Redis (hashed or encrypted keys only). | CFG |
| `LANGFUSE_CACHE_PROMPT_ENABLED` / `_TTL_SECONDS` | no | `true` / 300 | Prompt cache. | CFG |
| `LANGFUSE_CSP_ENFORCE_HTTPS` | no | `false` | CSP headers allow HTTPS only. | CFG |
| `LANGFUSE_DISABLE_SIGNUP_ONBOARDING` | no | `false` | From v4.61.0, on web: skip the newsletter step after sign-up (no browser request to langfuse.com). | CFG |

## PostgreSQL

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `DATABASE_URL` | yes | | Postgres connection string. Alternative: `DATABASE_HOST`, `DATABASE_USERNAME`, `DATABASE_PASSWORD`, `DATABASE_NAME`, `DATABASE_ARGS`. | CFG |
| `DIRECT_URL` | no | `DATABASE_URL` | Connection used for migrations (different user, or when `DATABASE_URL` goes through a pooler). Give it long timeouts on big databases. | CFG |
| `SHADOW_DATABASE_URL` | no | | Needed only if the user lacks `CREATE DATABASE` (Prisma shadow database). | CFG |
| `LANGFUSE_AUTO_POSTGRES_MIGRATION_DISABLED` | no | `false` | `true` turns off automatic Postgres migrations at container start. Docs: not recommended. | CFG |

Postgres facts (PG): v4 needs PostgreSQL 15 minimum, 16 recommended; Langfuse uses the `public` schema; infrastructure must default to UTC (Postgres and ClickHouse timezone overrides are unsupported).
Chart (VALUES): `postgresql.deploy`, `postgresql.host`, `.port`, `.args` (for example `sslmode=require`), `.auth.*`, `postgresql.migration.autoMigrate`.

## ClickHouse

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `CLICKHOUSE_URL` | yes | | HTTP(S) endpoint, `http(s)://host:8123` or `:8443`. | CFG, CH |
| `CLICKHOUSE_MIGRATION_URL` | yes | | Native TCP endpoint for migrations, `clickhouse://host:9000` or `:9440`. | CFG, CH |
| `CLICKHOUSE_MIGRATION_SSL` | no | `false` | TLS for the migration connection. A "bad connection" error at web start points here (CH troubleshooting). | CFG, CH |
| `CLICKHOUSE_USER` / `CLICKHOUSE_PASSWORD` | yes in `password` mode | | Credentials. The user needs DDL grants as well as SELECT/INSERT, because migrations run as the same user (CH "user permissions"). | CFG, CH |
| `CLICKHOUSE_AUTH_MODE` | no | `password` | `jwt` for ClickHouse Cloud token auth. | CFG |
| `CLICKHOUSE_DB` | no | `default` | Database name. | CFG |
| `CLICKHOUSE_CLUSTER_ENABLED` | no | `true` | Run DDL `ON CLUSTER` and use ReplicatedMergeTree. `false` for single-node. Cluster name is fixed to `default`; other names need manual migrations with `LANGFUSE_AUTO_CLICKHOUSE_MIGRATION_DISABLED=true`. | CFG, CH |
| `LANGFUSE_AUTO_CLICKHOUSE_MIGRATION_DISABLED` | no | `false` | Disable automatic ClickHouse migrations at startup. | CFG, CH |
| `CLICKHOUSE_READ_ONLY_URL` | no | `CLICKHOUSE_URL` | Optional read endpoint for UI and public-API reads. | CFG |
| `CLICKHOUSE_MIGRATION_USER` / `_PASSWORD` | no | | Password user for migrations when using JWT mode. | CH |

Chart (VALUES): `clickhouse.deploy` (default true: renders `ClickHouseCluster` and `KeeperCluster`, needs the ClickHouse operator CRDs), `clickhouse.crdCheck` (disable for `helm template` and GitOps), `clickhouse.auth.existingSecret` / `existingSecretKey`, `clickhouse.migration.{url,ssl,autoMigrate}`, `clickhouse.cluster.*`, `clickhouse.keeper.*` (odd replica count; 3 for HA). HELM: needs Kubernetes 1.28 or newer, cert-manager and the ClickHouse operator installed once per cluster when `clickhouse.deploy: true`.
Note: the docs name no URL-encoding rule for the ClickHouse password. A password with `/`, `@`, `:` or `%` in a URL-form variable is a general URL-parsing hazard (`inferred`); the Platform uses a password without such characters.

## Redis / Valkey

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `REDIS_CONNECTION_STRING` | yes | | Connection string. Alternative: `REDIS_HOST`, `REDIS_PORT`, `REDIS_USERNAME`, `REDIS_AUTH`. | CFG |
| `REDIS_AUTH` | no | | Password. | CFG |
| `REDIS_TLS_ENABLED` | no | `false` | TLS; a `rediss://` string also enables it. More `REDIS_TLS_*` knobs (CA, cert, key, servername, reject-unauthorized) exist. | CACHE |
| `REDIS_CLUSTER_ENABLED` / `REDIS_CLUSTER_NODES` | no | `false` | Cluster mode, nodes `host:port,...`. | CFG |
| `REDIS_SENTINEL_*` | no | | Sentinel mode; cannot be combined with cluster mode. | CFG |
| `REDIS_SOCKET_TIMEOUT_MS` | no | 30000 | Socket timeout; positive values must be at least 10000 (BullMQ blocking ops). | CFG |

Requirement (CACHE): Redis 7 or newer (7.2 recommended for v4) or Valkey 8 or newer, with `maxmemory-policy=noeviction`, so queue jobs are never evicted. Redis is used as cache and as the job queue.
Chart (VALUES): `redis.deploy`, `redis.auth.existingSecret` / `existingSecretPasswordKey`, `redis.dataStorage.requestedSize`.

## S3 / blob storage

Three independent uses, each with its own set of variables: events (raw ingestion data, required), media (multi-modal), batch export. Replace `X` with `EVENT_UPLOAD`, `MEDIA_UPLOAD` or `BATCH_EXPORT` (BLOB, CFG).

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `LANGFUSE_S3_X_BUCKET` | yes | | Bucket name. | CFG |
| `LANGFUSE_S3_X_PREFIX` | no | `""` | Sub-path; must end with `/`. | CFG |
| `LANGFUSE_S3_X_REGION` | no | | Bucket region. | CFG |
| `LANGFUSE_S3_X_ENDPOINT` | no | | S3 endpoint. For media it must be reachable by browsers and SDKs (presigned URLs). | CFG, BLOB |
| `LANGFUSE_S3_X_ACCESS_KEY_ID` / `_SECRET_ACCESS_KEY` | no | | Credentials; List, Get and Put permissions. | CFG |
| `LANGFUSE_S3_X_FORCE_PATH_STYLE` | no | | Path-style requests. Required for SeaweedFS and MinIO. | CFG, BLOB |
| `LANGFUSE_S3_MEDIA_UPLOAD_INTERNAL_ENDPOINT` | no | | Endpoint the Langfuse pods use when the public media endpoint is unreachable from them. | CFG, BLOB |
| `LANGFUSE_S3_BATCH_EXPORT_ENABLED` | no | `false` | Must be `true` to allow batch exports. | CFG |
| `LANGFUSE_S3_BATCH_EXPORT_EXTERNAL_ENDPOINT` | no | | Endpoint used to build presigned URLs. | CFG |
| `LANGFUSE_S3_DELETE_OBJECTS_CHECKSUM_ALGORITHM` | no | SDK default (CRC32) | Set `MD5` for stores that reject DeleteObjects (MinIO before RELEASE.2025-02-03 returns `MissingContentMD5`). | CFG, BLOB |
| `LANGFUSE_S3_SOCKET_IDLE_TIMEOUT_MS` | no | 2000 | Close idle keep-alive sockets; keep below the store's idle timeout or expect `ECONNRESET`. | CFG |
| `LANGFUSE_S3_CONCURRENT_WRITES` / `_READS` | no | 50 | Concurrency caps. | CFG |

Chart (VALUES): `s3.deploy: false` for an external store, then `s3.bucket`, `s3.region`, `s3.endpoint`, `s3.forcePathStyle`, `s3.accessKeyId` / `s3.secretAccessKey` (value or `secretKeyRef`), and `s3.mediaUpload.endpoint`. The bucket must exist; Langfuse does not create it (BLOB shows creating it by hand).

## Authentication and SSO

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `AUTH_KEYCLOAK_CLIENT_ID` | for Keycloak SSO | | OIDC client id. | SSO |
| `AUTH_KEYCLOAK_CLIENT_SECRET` | for Keycloak SSO | | OIDC client secret. | SSO |
| `AUTH_KEYCLOAK_ISSUER` | for Keycloak SSO | | Realm issuer URL, `https://<host>/realms/<realm>`. | SSO |
| `AUTH_KEYCLOAK_SCOPE` | no | `openid email profile` | Scopes. | SSO |
| `AUTH_KEYCLOAK_ID_TOKEN` | no | `true` | `false` reads claims from the userinfo endpoint instead of the id token. | SSO |

Redirect URL to register in the IdP: `<NEXTAUTH_URL>/api/auth/callback/keycloak`. Provider name for IdP-initiated SSO: `KEYCLOAK`. The SSO page also lists generic options (`AUTH_DISABLE_USERNAME_PASSWORD`, `AUTH_DISABLE_SIGNUP`, `AUTH_DOMAINS_WITH_SSO_ENFORCEMENT`, `AUTH_IGNORE_ACCOUNT_FIELDS`, `AUTH_SESSION_MAX_AGE` and similar) under "Additional configuration"; this summary did not copy them, read the page before using one.
Platform state: Langfuse is NOT behind Keycloak yet; it uses the headless-init user.

## Headless initialization

Creates resources at startup if they do not exist (INIT). Dependencies: a project and a user need an organization; keys belong to a project.

| Env var | Required to create | What it does | Source |
|---|---|---|---|
| `LANGFUSE_INIT_ORG_ID` | yes | Organization id. | INIT |
| `LANGFUSE_INIT_ORG_NAME` | no | Organization name. | INIT |
| `LANGFUSE_INIT_PROJECT_ID` | yes | Project id. | INIT |
| `LANGFUSE_INIT_PROJECT_NAME` | no | Project name. | INIT |
| `LANGFUSE_INIT_PROJECT_RETENTION` | no | Retention in days; blank keeps data forever. | INIT |
| `LANGFUSE_INIT_PROJECT_PUBLIC_KEY` | yes | Public key, `pk-lf-...`. | INIT |
| `LANGFUSE_INIT_PROJECT_SECRET_KEY` | yes | Secret key, `sk-lf-...`. | INIT |
| `LANGFUSE_INIT_USER_EMAIL` | yes | First user's email. | INIT |
| `LANGFUSE_INIT_USER_NAME` | no | First user's name. | INIT |
| `LANGFUSE_INIT_USER_PASSWORD` | yes | First user's password. | INIT |

Docs warning: in Docker Compose do not double-quote the values.
Whether changing a `LANGFUSE_INIT_*` value after the first start updates the existing row is not stated on the page; "if they don't already exist" suggests it does not (`inferred`).

## Telemetry

| Env var | Required | Default | What it does | Source |
|---|---|---|---|---|
| `TELEMETRY_ENABLED` | no | on | `false` stops the anonymous usage statistics sent to Langfuse; set on all application containers. | TEL |
| chart `langfuse.features.telemetryEnabled` | no | `true` | Chart switch for the same thing. | VALUES |

## OTLP ingestion (OTEL)

| Item | Value | Source |
|---|---|---|
| Base endpoint | `<langfuse-url>/api/public/otel` (self-hosted from v3.22.0) | OTEL |
| Traces path | `/api/public/otel/v1/traces` | OTEL |
| Transport | OTLP over HTTP, `HTTP/protobuf` and `HTTP/JSON`. gRPC is not supported. | OTEL |
| Auth | HTTP Basic, `base64(public_key:secret_key)` of the project's API keys | OTEL |
| Header `x-langfuse-ingestion-version: 4` | Needed on v4 for real-time ingestion; without it data appears with a delay of minutes | OTEL |
| Collector exporter | `otlphttp/langfuse` with `endpoint`, `Authorization: Basic ...` and the version header | OTEL |
| Legacy | `POST /api/public/ingestion` is deprecated in favour of OTLP | OTEL |

## Health

| Container | Endpoint | Meaning | Source |
|---|---|---|---|
| web | `/api/public/health` | Process up; add `?failIfDatabaseUnavailable=true` to include Postgres. | HEALTH |
| web | `/api/public/ready` | Ready for traffic. | HEALTH |
| worker | `/api/health` (port 3030) | Up and connected to the database. | HEALTH |

## Helm chart facts that matter

| Fact | Source |
|---|---|
| Chart assumes it is installed as release `langfuse`. | HELM |
| Salt and encryption key left empty are generated and kept in the `<release>-app` Secret; under `helm template` tools (Argo CD) the chart cannot read it, so generated values change on every sync. Pin them with `secretKeyRef`. HELM says this explicitly for the gateway keys, VALUES for salt and encryption key. | HELM, VALUES |
| `langfuse.deployment.strategy`, `langfuse.web.deployment.strategy`, `langfuse.worker.deployment.strategy` exist, default `{}`. | VALUES |
| `langfuse.replicas` default 1. | VALUES |
| `postgresql.migration.autoMigrate` and `clickhouse.migration.autoMigrate` default true. | VALUES |
| Upgrade within a chart major: `helm upgrade`. v1 to v2 chart replaced the Bitnami sub-charts; finish it before moving to Langfuse v4 when ClickHouse is bundled. | HELM |

## Not found in the docs

- A built-in lock or leader election that stops two pods from running ClickHouse migrations at the same moment: not described on any page read (`[UNVERIFIED]`).
- Whether the worker also runs migrations at start: CH troubleshooting speaks of the web container only (`[UNVERIFIED]` for the worker).
