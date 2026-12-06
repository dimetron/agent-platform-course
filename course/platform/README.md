# Platform repo (seed of the course template)

**Status: PARTLY TESTED 2026-12-06, Local deploy only (macOS arm64).** One recorded run from scratch installed everything in the table below, signed the `learner` in to ArgoCD, the kagent UI and the agentgateway UI through Keycloak, and brought a test Agent to Ready: 44 checkpoints passed, none failed, one skipped. Not tested: the Codespace, a GitHub-hosted Platform repo. Five Platform components are not in this repo yet: cert-manager, the OTel Collector, Langfuse, agentevals and the CI runner.
Ukrainian: [README.uk.md](README.uk.md). Decisions: [ADR-0002](../../docs/adr/0002-argocd-production-install-from-day-1.md), [ADR-0003](../../docs/adr/0003-learner-environments-local-and-codespace.md), [ADR-0004](../../docs/adr/0004-keycloak-operator-and-config-cli.md), [ADR-0005](../../docs/adr/0005-cloudnativepg-for-all-postgres.md), [ADR-0008](../../docs/adr/0008-ga-stack-pin.md), [ADR-0009](../../docs/adr/0009-substrate-bootstrap-under-argocd.md). Recorded runs: [DRY-RUN-GA-2026-12-06](../../research/dry-runs/DRY-RUN-GA-2026-12-06.md) (current), [DRY-RUN-GA-2026-12-04](../../research/dry-runs/DRY-RUN-GA-2026-12-04.md).

This folder is what a learner's **Platform repo** contains. ArgoCD installs the Platform from it (the **Production install**). It becomes the course template repository once every Platform component is in it; until then it lives here.

## What it installs today

| Wave | Application | What it is |
|---|---|---|
| 0 | `namespaces`, `kagent-crds`, `substrate-crds`, `cnpg-operator`, `gateway-api-crds`, `agentgateway-crds`, `keycloak-operator` | namespaces, CRDs, operators |
| 1 | `substrate-bootstrap`, `sso-secrets` | a Job that creates Substrate's 5 CA pools, the JWT pool, `actor-id-ca-certs`, the `ate-api-authentication` ConfigMap and the RustFS credentials; a Job that creates the OIDC client secrets, the cookie secrets and the learner's password. Both only create what is missing |
| 2 | `substrate-podcert`, `postgres` | the pod-certificate controller; three CloudNativePG Clusters (`kagent-pg`, `substrate-pg`, `keycloak-pg`), the upstream setup SQL and the four connection Secrets |
| 3 | `trust-bundle-gate`, `keycloak` | waits until the three pod-certificate trust bundles are live; Keycloak and the realm `platform` (user `learner`, group `platform-admins`, one client per UI) |
| 4 | `substrate-atelet` | the node agent |
| 5 | `substrate` | the Substrate control plane, its gateways and RustFS (bucket `ate-snapshots`) |
| 6 | `kagent`, `agentgateway` | kagent with the WorkerPool `kagent-default`, the three default Harnesses and oauth2-proxy in front of its UI; the gateway controller |
| 7 | `agentgateway-routes`, `ingress` | the Gateway `agentgateway-proxy`, the route to Ollama Cloud and the agentgateway UI behind oauth2-proxy; the Gateway `platform-ingress` with one route per UI |

Before ArgoCD, `bootstrap.sh` installs **Gitea** in the cluster and pushes this working tree to it. ArgoCD reads the Platform repo from there, unless you set `PLATFORM_REPO_URL`.

**Not in this repo yet** (so not installed, and not tested): cert-manager, the OTel Collector, Langfuse, agentevals, the self-hosted CI runner, keycloak-config-cli (ADR-0004), the dev container for Codespaces, and image digests in the lock file (it pins chart versions and chart digests only). The S3 store is the RustFS that the `substrate` chart ships; Langfuse does not use it yet.

## The way in: `http://<name>.localhost:8080`

kind maps port `8080` of your machine (`127.0.0.1` only, ADR-0003) to the Gateway `platform-ingress`. A browser resolves any `*.localhost` name to your own machine, so there is nothing to add to `/etc/hosts` and no port-forward to keep running.

| Address | What | Login |
|---|---|---|
| `http://argocd.localhost:8080` | ArgoCD | **Log in via Keycloak** (ArgoCD's Dex asks Keycloak); `platform-admins` is ArgoCD admin |
| `http://kagent.localhost:8080` | kagent UI | Keycloak, through oauth2-proxy |
| `http://agentgateway.localhost:8080` | agentgateway admin UI | Keycloak, through oauth2-proxy |
| `http://keycloak.localhost:8080` | Keycloak | the admin console uses the Secret `keycloak/keycloak-initial-admin` |
| `http://gitea.localhost:8080` | Gitea, the Platform repo | user `platform`, Secret `gitea/gitea-admin`; not on SSO |

One user for the three SSO logins: `learner`. The password is made in the cluster:

```bash
kubectl --context kind-platform get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d
```

Two things to know:

- **Pods cannot use the `.localhost` address.** Inside the cluster Keycloak is `http://keycloak-service.keycloak.svc:8080`. Tokens always carry the public issuer `http://keycloak.localhost:8080/realms/platform`; oauth2-proxy and Dex are configured with both addresses.
- **The kagent controller itself still accepts unauthenticated calls** (`config.server.auth.mode: insecure`). SSO protects the UI path only. Switching the controller to `trusted-proxy` and closing the direct path with a NetworkPolicy is a Day 3 step; it was not run, because the kagent CLI at `v1.0.1` has no way to send a token.

## The model: Ollama Cloud through the gateway

Every agent calls `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1`. The gateway adds the key and forwards to `ollama.com:443`, which speaks the OpenAI API. That is why the `ModelConfig` says provider `OpenAI` and names no Secret.

| Setting | Value | Where |
|---|---|---|
| Model | `gpt-oss:120b` | `apps/values.yaml`, `model.name` |
| API format | `chatCompletions` | `apps/values.yaml`, `model.apiFormat` |
| Host | `ollama.com` | `apps/values.yaml`, `model.host` |
| Key | Secret `ollama-secret` in `agentgateway-system`, from `OLLAMA_API_KEY` in your shell | `bootstrap.sh` |

Another model of Ollama Cloud: change `model.name`, then `task push`. The list: `curl -s https://ollama.com/api/tags | jq -r '.models[].name'`. The key can also come from an env file: `ENV_FILE=/path/to/.env ./bootstrap/bootstrap.sh`, or a `.env` in this folder (see `.env.example`; Git ignores it and `push-to-gitea.sh` leaves it out). Only `OLLAMA_API_KEY` is read from the file.

Observed 2026-12-06: with the key, a test Agent answered with the codeword through the gateway (checkpoint `6-chat`); without a key the same request gets Ollama Cloud's `401 Unauthorized`. Tool calling and streaming were not tested.

## Layout

| Path | Content |
|---|---|
| `platform-lock.json` | the one lock file: kind, ArgoCD, Keycloak, chart versions and digests, helper images, `kubectl-ate` checksums, the host port |
| `kind/` | the cluster config (Kubernetes 1.37, no feature gates, host port 8080) and the 1.35 fallback |
| `bootstrap/bootstrap.sh` | the only imperative steps: cluster, proxy ARP, ArgoCD and its SSO settings, Gitea, the provider key Secret, the root Application |
| `bootstrap/push-to-gitea.sh` | pushes the working tree to Gitea again after you change a file |
| `bootstrap/install-kubectl-ate.sh` | installs the pinned `kubectl-ate` on your machine, with a checksum |
| `Taskfile.yml` | short names for the above: `task up`, `task status`, `task urls`, `task push`, `task test` |
| `apps/` | the app-of-apps: one ArgoCD `Application` per component, ordered by sync wave; versions come from the lock file |
| `components/` | what the Applications point at when it is not an upstream chart |

## Use it

```bash
# from this folder; tools: ../Day1/PREREQUISITES.md
export OLLAMA_API_KEY=...            # optional: without it the Platform installs, but no agent can reach a model
./bootstrap/bootstrap.sh             # or: task up
kubectl --context kind-platform get applications -n argocd -w     # or: task watch
```

Change something and let ArgoCD apply it: edit a file, then `./bootstrap/push-to-gitea.sh` (or `task push`).

With your own Platform repo on GitHub: `PLATFORM_REPO_URL=https://github.com/<you>/<repo>.git ./bootstrap/bootstrap.sh`. Gitea is then not installed. A private repo needs a repository credential in ArgoCD first; that path was not run.

The whole install is checked by [`../Day1/labs/e2e/test-day1-install.sh`](../Day1/labs/e2e/test-day1-install.sh).

## Rules

- The provider key reaches the cluster from your shell (`ollama-secret` in `agentgateway-system`). It is never in Git.
- Database passwords, OIDC client secrets, cookie secrets and the learner's password are made inside the cluster by Jobs. They are never in Git.
- Never delete the CA pool Secrets to "fix" a sync: every identity they signed stops working. Rotation is a Day 4 topic.
- The realm is created once. `KeycloakRealmImport` does not update an existing realm (ADR-0004), so a later change to `components/keycloak/templates/realm.yaml` has no effect on a running Platform.
- Everything is plain http on `127.0.0.1`. Do not expose port 8080 to a network: the cookies are not marked Secure and there is no TLS.
- A version changes only in `platform-lock.json`, and only with a dated proposal (course pin rule).

## Sources reused

- Bootstrap steps: `solo-io/substrate-book-src` `scripts/setup-kind.sh` (Apache-2.0), rewritten as a Job.
- `components/postgres/files/kagent-setup.sql`: kagent `v1.0.1` `go/core/pkg/postgressetup/setup.sql` (Apache-2.0), unmodified.
- `components/postgres/files/substrate-setup.sql`: `kagent-dev/substrate` `v1.0.0` `pkg/postgressetup/setup.sql` (Apache-2.0), unmodified.
- Keycloak Operator: `keycloak/keycloak-k8s-resources` at `26.8.2`, used as a kustomize remote base (ADR-0004).
- oauth2-proxy in front of the kagent UI: the subchart that the kagent chart `1.0.1` ships; settings follow kagent's `docs/architecture/oidc-proxy-authentication.md`.
