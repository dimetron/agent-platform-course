# L1.1 — Cluster, ArgoCD and the Production install

**Status: PARTLY TESTED 2026-12-06 (Local deploy, macOS arm64); the Codespace is UNTESTED.** Pins: kagent `v1.0.1` / fork `v1.0.1` / agentgateway `v1.8.1`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md). Recorded run: [DRY-RUN-GA-2026-12-06](../../../../research/dry-runs/DRY-RUN-GA-2026-12-06.md). Before you start: [PREREQUISITES](../../PREREQUISITES.md).

> **What the recorded run proved:** Parts A to D below, including the three SSO logins. **What it did not prove:** a model call (done separately, on the running cluster), Part E as a checkpoint, Langfuse, agentevals and the CI runner. cert-manager, the OTel Collector, Langfuse, agentevals and the runner are **not in the Platform repo yet**, so this lab cannot install them.
>
> `create-cluster.sh` and `kind-config.yaml` in this folder are the 2026-11-15 versions (node `v1.35.0`, no ArgoCD). They are superseded by [`course/platform/`](../../../platform/README.md); do not use them for this lab.

## Goal
A kind cluster in your Learner environment, and ArgoCD installing the Platform from the Platform repo in sync-wave order. At the end every `Application` is `Synced` and `Healthy`, you can name what each wave did, and you are signed in to ArgoCD, the kagent UI and the agentgateway UI with one Keycloak login.

## Part A — cluster and ArgoCD (one command)

```bash
cd course/platform
export OPENAI_API_KEY=...        # or OLLAMA_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY: one is enough; only in your shell or in .env (see .env.example); never a file in Git
./bootstrap/bootstrap.sh         # the same as: task up
```

The script does the only imperative steps of the Platform (`observed`, 77 s in the recorded run):

1. `kind create cluster --name platform` on `kindest/node:v1.37.0` with [`kind/kind-config.yaml`](../../../platform/kind/kind-config.yaml). **No feature gates**: Kubernetes 1.37 serves `ClusterTrustBundle` and `PodCertificateRequest` from `certificates.k8s.io/v1`. The config maps port `8080` of your machine (`127.0.0.1` only) into the cluster.
2. `docker exec <node> sysctl -w net.ipv4.conf.all.proxy_arp=1` on each node. gVisor pod-to-pod traffic needs it and kind does not set it.
3. ArgoCD `v3.6.4`, with three changes: a health check for `Application` (so a sync wave waits for the Applications of the wave before it), health checks for the Keycloak Operator's objects, and the SSO settings (Dex asks Keycloak; the group `platform-admins` is ArgoCD admin).
4. **Gitea** in the namespace `gitea`, and a push of your working tree to it. ArgoCD reads the Platform repo from this Gitea.
5. The Secret `llm-secret` in `agentgateway-system` from the key of one provider (`LLM_PROVIDER` picks it; otherwise the first key found, in the order Ollama Cloud, OpenAI, Anthropic, Gemini, OpenRouter; see [the Platform README](../../../platform/README.md)). Without a key the Platform still installs, but no agent can reach a model.
6. The root `Application` named `platform`, which points at `apps/` in the Platform repo.

With your own repository instead of Gitea: `PLATFORM_REPO_URL=https://github.com/<you>/<repo>.git ./bootstrap/bootstrap.sh` (`[UNVERIFIED]`: not run).

kind switches your current `kubectl` context to `kind-platform`. Every command below names the context explicitly.

## Part B — watch the waves

```bash
kubectl --context kind-platform get applications -n argocd -w      # or: task watch
```

| Wave | Applications | What to see |
|---|---|---|
| 0 | `namespaces`, `kagent-crds`, `substrate-crds`, `cnpg-operator`, `gateway-api-crds`, `agentgateway-crds`, `keycloak-operator` | namespaces, CRDs, operators |
| 1 | `substrate-bootstrap`, `sso-secrets` | two Jobs that create what must never be in Git: Substrate's CA pools and JWT pool; the OIDC client secrets and the learner's password. Both create only what is missing |
| 2 | `substrate-podcert`, `postgres` | the pod-certificate controller; CNPG Clusters `kagent-pg`, `substrate-pg` and `keycloak-pg`, the setup SQL, four connection Secrets |
| 3 | `trust-bundle-gate`, `keycloak` | a Job that waits for the three live ClusterTrustBundles; Keycloak and the realm `platform` |
| 4 | `substrate-atelet` | the `atelet` DaemonSet |
| 5 | `substrate` | `ate-api-server`, `ate-controller`, `ate-idp-server`, `atenet-router`, `atenet-egress`, RustFS and the bucket `ate-snapshots` |
| 6 | `kagent`, `agentgateway` | kagent controller and UI, oauth2-proxy in front of the UI, the WorkerPool `kagent-default`, three Harnesses; the gateway controller |
| 7 | `agentgateway-routes`, `ingress` | the Gateway `agentgateway-proxy`, the backend `llm` and route to the chosen model provider, the agentgateway UI behind oauth2-proxy; the Gateway `platform-ingress` with one route per UI |

In the recorded run all 20 Applications were `Synced` and `Healthy` 282 s after the start, on a fast connection with 12 CPUs and most images already cached. Your time will differ, and a first run downloads several gigabytes; a Codespace was never measured.

## Part C — sign in

Every UI is at `http://<name>.localhost:8080`. Your browser resolves `*.localhost` to your own machine; there is nothing to configure and no port-forward to keep open.

```bash
kubectl --context kind-platform get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d    # or: task password
```

| Open | Sign in | You should see |
|---|---|---|
| `http://argocd.localhost:8080` | **Log in via Keycloak**, user `learner` | the 20 Applications. You are admin because `learner` is in the group `platform-admins` |
| `http://kagent.localhost:8080` | **Sign in with SSO**; Keycloak does not ask again | the kagent UI with your name |
| `http://agentgateway.localhost:8080` | no question: the Keycloak session is reused | the gateway's admin UI, read-only: listeners, routes, policies |
| `http://gitea.localhost:8080/platform/platform` | none needed to read | the Platform repo that ArgoCD is reading |

That is single sign-on: one login at Keycloak, three applications. ArgoCD asks Keycloak through its own Dex; the other two are behind oauth2-proxy.

## Part D — verify

```bash
k="kubectl --context kind-platform"
$k get applications -n argocd                     # 20 lines, all Synced / Healthy
$k get secrets -n podcertificate-controller-system   # 3 CA pools
$k get secrets -n ate-system | grep -E 'pool|ca-certs'   # 2 CA pools, the JWT pool, actor-id-ca-certs
$k get clusters.postgresql.cnpg.io -A             # kagent-pg, substrate-pg, keycloak-pg: "Cluster in healthy state"
$k get keycloak,keycloakrealmimport -n keycloak
$k get workerpools,harnesses,modelconfigs -n kagent
$k get gateway,httproute -A
kubectl ate get actors -a kagent --context kind-platform      # the Substrate CLI from the prerequisites
```

Or run every check at once: `CLUSTER=platform REUSE=1 ../e2e/test-day1-install.sh` (the same as `task test`). The test on its own throwaway cluster, [`../e2e/test-day1-install.sh`](../e2e/test-day1-install.sh) without arguments, needs port 8080 free, so it cannot run next to your Platform.

Still to come in this part, when the component exists (`[UNVERIFIED]`, not built): the CI runner showing as registered (ADR-0015).

## Part E — change Git, watch the sync

Edit a file under `course/platform/`, for example a label in `components/namespaces/namespaces.yaml`, then:

```bash
./bootstrap/push-to-gitea.sh        # or: task push
```

ArgoCD notices the new commit (up to three minutes, or press **Refresh** on the Application) and applies it. From here on every lab changes the Platform this way. This loop was used while the Platform repo was built; it is not a checkpoint of the install test.

## Expected output (observed 2026-12-06)
```
NAME                  SYNC STATUS   HEALTH STATUS
agentgateway          Synced        Healthy
...
keycloak              Synced        Healthy
...
platform              Synced        Healthy
...
trust-bundle-gate     Synced        Healthy

NAME                                PROVIDER   MODEL
modelconfig/default-model-config    OpenAI     gpt-oss:120b
```

## Checkpoint
A screenshot of ArgoCD at `http://argocd.localhost:8080`, signed in as `learner`, with every `Application` `Synced` and `Healthy`; or the `PASS` lines of `test-day1-install.sh`.

## Troubleshooting
| Symptom | Fix |
|---|---|
| `kind create cluster` fails with "port is already allocated" | Something on your machine uses `127.0.0.1:8080`. Find it with `lsof -iTCP:8080 -sTCP:LISTEN`, stop it and run the script again. A second Platform cluster on the same machine is not possible |
| `bootstrap.sh` seems to hang at "ArgoCD" | A download stalled (seen on 2026-12-06). The script now gives up after two minutes; run it again: every step is safe to repeat |
| `platform` shows `ComparisonError … failed to list refs` | ArgoCD cannot read the Platform repo. `kubectl --context kind-platform get pods -n gitea`, then `./bootstrap/push-to-gitea.sh` |
| `keycloak-operator` restarts with "Couldn't start informer" | A CRD of the operator is missing. The component must use the upstream kustomization at the pinned `?ref` (seen on 2026-12-06 with a hand-picked CRD list) |
| "Log in via Keycloak" in ArgoCD returns an error right after the install | Dex started before the realm existed. `kubectl --context kind-platform get job argocd-sso-reload -n keycloak`; when it is complete, try again |
| The browser cannot open `kagent.localhost` | Use Chrome, Edge or Firefox. Check from a terminal: `curl -s -o /dev/null -w '%{http_code}\n' http://keycloak.localhost:8080/realms/platform` must print `200` |
| `substrate` stays `Progressing`, `ate-api-server` is `1/2` and its startup probe fails | It cannot reach PostgreSQL. The `substrate` chart puts a default-deny ingress policy on `ate-system`; check that the NetworkPolicy `substrate-pg` exists there (seen in the 2026-12-04 run before that policy was added) |
| An `Application` in waves 1–5 stays `Progressing` | `kubectl get clustertrustbundles`; `kubectl logs job/substrate-bootstrap -n ate-system`. If the pool Secrets exist, **never** delete them: every certificate they signed stops working |
| gVisor pods cannot reach each other | `docker exec platform-control-plane sysctl net.ipv4.conf.all.proxy_arp` must print `1` |
| Slow or out of memory | The recorded run used 4.6 GiB of node memory. Langfuse is not in it yet |
| Sync still red after the time box | Use the Simple install: [L1.2](../L1.2-kagent-install/README.md) |
| Wrong context later | Pass `--context kind-platform`, or `kubectl config use-context kind-platform` |

## Cleanup
`kind delete cluster --name platform` (or `task down`) removes everything: the databases, the realm and the Gitea repository included.

## Evidence
| Item | Status |
|---|---|
| kind `v0.33.0` + node `v1.37.0`, no feature gates, with kagent `v1.0.1` and fork `v1.0.0` | observed in two runs (2026-12-04 and 2026-12-06, macOS arm64); fork `v1.0.1`, the pin since 2026-12-07, ran on an upgraded cluster <!-- pin:evidence --> |
| `proxy_arp=1` per node via `docker exec` | observed in a run; the effect of leaving it out was not tested |
| ArgoCD app-of-apps, 8 waves, 20 Applications Synced and Healthy | observed in a run (2026-12-06) |
| Gitea in the cluster as the Platform repo; push with `push-to-gitea.sh` | observed in a run |
| Bootstrap Jobs for the pools (ADR-0009) and for the SSO secrets | observed in a run |
| kagent, Substrate and Keycloak on CloudNativePG (ADR-0005) | observed in a run; `verify-full` with client certificates [UNVERIFIED] |
| Keycloak via its operator, realm `platform` (ADR-0004) | observed in a run; later realm changes through keycloak-config-cli: not built |
| SSO: ArgoCD through Dex, kagent UI and agentgateway UI through oauth2-proxy | observed in a run with a scripted browser flow, and once by hand in Chrome; Firefox, Edge, Safari not run |
| `http://<name>.localhost:8080` from the host | observed on macOS; Linux, WSL2 and Codespace [UNVERIFIED] |
| Test Agent Ready (golden snapshot) and a Session created | observed in a run |
| A model call through the gateway to Ollama Cloud | observed once (2026-12-06, checkpoint `6-chat` on the running cluster); not in a from-scratch run; tool calling not tested |
| A model call through the gateway to the other four providers | observed 2026-12-07 on the running cluster (one short chat each): Google AI Studio and OpenRouter answered; OpenAI (no credits, HTTP 429) and Anthropic (invalid test key, HTTP 401) were reached but no answer was observed; the install test was not re-run with them |
| kagent controller authentication (`trusted-proxy`) | not run: the controller still accepts unauthenticated calls |
| Platform repo on GitHub (`PLATFORM_REPO_URL`) | [UNVERIFIED]: not run |
| Fallback: kind `v0.31.0` + node `v1.35.0` + gates (`kind/kind-config-1.35.yaml`) | documented (ADR-0008); the file was written, never run |
| Langfuse, agentevals, CI runner | not built |
| Codespace | not run: UNTESTED |
