---
name: substrate-platform
description: Install, configure or debug Agent Substrate in the Platform under course/platform (the substrate-crds, substrate-bootstrap, substrate-podcert, trust-bundle-gate, substrate-atelet and substrate ArgoCD Applications, and the RustFS store). Use when changing the Substrate charts' values, the CA-pool bootstrap Job, the trust-bundle gate, the snapshot store, or when ate-api-server, atelet or the workers do not come up.
---

# Agent Substrate in the Platform

Source: the files below, ADR-0005, ADR-0008, ADR-0009, ADR-0010 and the recorded runs `research/dry-runs/DRY-RUN-GA-2026-12-04.md` and `-12-06.md`. The order is the one Substrate's own installer and the book's `scripts/setup-kind.sh` use (ADR-0009). To inspect Actors, workers and snapshots use the `kubectl-ate` skill; this skill is the install. Chart values not set in this repo: read them with `helm show values` at the version in `platform-lock.json`.

Status: all six Applications were `observed` Synced and Healthy on 2026-12-04 and 2026-12-06 with the fork at `v1.0.0`. If `platform-lock.json` names a newer version (a move to `1.0.1` is proposed in `research/proposals/PROPOSAL-2026-12-07-pin-bump.md`), no recorded run exists on it and the install is `UNTESTED` there. `AGENTS.md` wins on pins.

## How it is installed here

Files: `course/platform/apps/templates/wave0-foundations.yaml` (CRDs), `wave1-5-substrate.yaml`, `components/substrate-bootstrap/`, `components/trust-bundle-gate/`, `components/postgres/`, `bootstrap/bootstrap.sh` (proxy ARP), `kind/`.

| Wave | Application | What it does |
|---|---|---|
| 0 | `substrate-crds` | chart `charts.substrateCrds`, namespace `ate-system`, prune off, `Delete=false` |
| 1 | `substrate-bootstrap` | Sync hook Job in `ate-system` (prune off: its output is not in Git). Downloads `kubectl-ate` at `kubectlAte.version`, checks the SHA-256 from the lock file, then creates **only what is missing**: CA pools `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` (namespace `podcertificate-controller-system`); the JWT pool `actor-id-jwt-pool`, the CA pools `actor-id-ca-pool` and `egress-mitm-ca-pool` (both ECDSA P-256), Secret `actor-id-ca-certs`, ConfigMap `ate-api-authentication` (the cluster's own OIDC issuer, audience `api.ate-system.svc`) and Secret `rustfs-credentials` in `ate-system` |
| 2 | `substrate-podcert` | chart `charts.substratePodcert`, release `substrate-podcert`, namespace `podcertificate-controller-system` |
| 2 | `postgres` | CNPG Cluster `substrate-pg` (database `atepg`) and Secrets `substrate-postgres-owner`, `substrate-postgres-readwrite` (`cnpg-postgres`) |
| 3 | `trust-bundle-gate` | Sync hook Job: waits until a ClusterTrustBundle labelled `podcert.ate.dev/canarying: live` exists for each of the three signers `servicedns|podidentity|postgres.podcert.ate.dev/identity` (90 tries, 2 s apart) |
| 4 | `substrate-atelet` | chart `charts.substrateAtelet`, release `substrate-atelet`: the DaemonSet `atelet`. Object store: `backend: s3`, `endpoint: http://rustfs.ate-system.svc:9000`, `region: us-east-1`, `pathStyle: true`, `credentialsSecret: rustfs-credentials` |
| 5 | `substrate` | chart `charts.substrate`, release `substrate`, with `atelet.enabled: false` (wave 4 owns it), `postgres.clientCertificates.enabled: false` (the database is `substrate-pg`), and the access lists below |

Access lists in the `substrate` values: `ateApi.authorization.bootstrapOwners` = `spiffe://cluster.local/ns/kagent/sa/kagent-controller` and `system:serviceaccount:ate-system:ate-client`; `atenetRouter.ingressAllowedSPIFFEIDs` = the kagent controller; `credentialProvider.namespacePolicies` = atespace `kagent`, namespace `kagent`. Both charts set `preview: [PerTemplateSnapshotLocation, GoldenEgressPolicy]`.

The install test expects these Deployments in `ate-system`: `ate-api-server`, `ate-controller`, `ate-idp-server`, `atenet-router`, `atenet-egress`, `k8s-credential-provider`, `rustfs`; the DaemonSet `atelet`; `podcertificate-controller` in its own namespace; and the Job `rustfs-bucket-init` (bucket `ate-snapshots`) completed.

## Rules that bite

1. **A CA pool is never replaced.** Replacing a CA breaks every identity it signed, so the bootstrap script tests `kubectl get secret` first and prune is off. Rotation is a Day 4 topic and not built.
2. **The bootstrap is a `Sync` hook in its own Application, not a `PreSync` hook** (`observed` 2026-12-04): the wave already orders it. Its script is in a ConfigMap (`templates/script.yaml`) so a script change makes the Application `OutOfSync`.
3. **Keep three versions together:** the charts, `images.workerGvisor` and `kubectlAte` (version and four checksums) in `platform-lock.json`. The Job fails on a checksum mismatch by design.
4. **Kubernetes 1.37 needs no feature gates** (`observed` 2026-12-04); the Pod Certificate APIs are served from `certificates.k8s.io/v1`. The chart's install notes still ask for gates. The 1.35 fallback (`kind/kind-config-1.35.yaml`: three gates and `certificates.k8s.io/v1beta1`) was not run.
5. **gVisor needs proxy ARP on the node.** kind does not set it; `bootstrap.sh` runs `sysctl -w net.ipv4.conf.all.proxy_arp=1` on each node. A node created another way needs the same.
6. **`ate-system` denies all ingress by default** (the chart's NetworkPolicy; its own allow rule names only pods labelled `app=postgres`). Anything new that must be reached there needs its own NetworkPolicy: `substrate-pg` has one (`components/postgres/templates/networkpolicy.yaml`), Langfuse has one for RustFS (`components/observability/templates/s3.yaml`).
7. **One S3 store (ADR-0010).** RustFS is the Substrate chart's own, with the chart's lab credentials (`rustfsadmin`); other consumers copy `rustfs-credentials`, they do not create a second store.
8. **A namespace that calls the Substrate API carries `ate.dev/api-access: "true"`** (`components/namespaces/namespaces.yaml` does it for `kagent`), and its caller must be in the access lists above.
9. **The Job downloads from GitHub at run time.** A cluster without that egress cannot bootstrap; an image with the CLI inside is still an open item of ADR-0009.

## Known failures

- **`ate-api-server` hangs at start with no line about the database, then fails its startup probe** (`observed` 2026-12-04): the namespace's default-deny policy blocks the CNPG Cluster. Fix: the per-Cluster NetworkPolicy (clients in the namespace on 5432, the CNPG operator on 8000).
- **`trust-bundle-gate` times out:** the pod-certificate controller is not running, or the CA pools of wave 1 are missing. `kubectl get clustertrustbundles` and the three pool Secrets.
- **`substrate-bootstrap` fails on `sha256sum -c`:** `kubectlAte.version` and its checksums in the lock file do not belong together.
- **Workers never become ready:** proxy ARP not set on the node, or the worker image tag differs from the chart version. Then `kubectl-ate` for the Actor side.

## How to verify

Read-only, from the install test (step 3):

```sh
C="--context kind-platform"
kubectl $C -n argocd get applications.argoproj.io substrate-crds substrate-bootstrap substrate-podcert trust-bundle-gate substrate-atelet substrate
kubectl $C -n podcertificate-controller-system get secret service-dns-ca-pool pod-identity-ca-pool postgres-ca-pool
kubectl $C -n ate-system get secret actor-id-ca-pool egress-mitm-ca-pool actor-id-jwt-pool actor-id-ca-certs rustfs-credentials
kubectl $C -n ate-system get configmap ate-api-authentication -o jsonpath='{.data.authentication\.yaml}' | grep issuer
kubectl $C get clustertrustbundles -l podcert.ate.dev/canarying=live          # three, one per signer
kubectl $C -n ate-system get deploy,daemonset
kubectl $C -n ate-system wait --for=condition=complete job/rustfs-bucket-init --timeout=120s
```

Never print a pool Secret's data. A change is `TESTED` only after `task test` and a dated record in `research/dry-runs/` (`course-lab-testing`).
