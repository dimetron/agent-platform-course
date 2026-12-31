name: istio-addon
description: Install, configure or debug the optional Istio Add-on of the Platform under course/platform (the istio-base, istiod, istio-cni, ztunnel, istio-mesh and kiali ArgoCD Applications; ambient mode with waypoints, off by default). Use when turning the Add-on on or off, adding or removing a namespace from the mesh, when a call into a mesh namespace times out, when asked whether traffic between two pods is mutual TLS, when Kiali at kiali.localhost is empty or does not answer, or when changing the Istio or Kiali version.

# The Istio Add-on in the Platform

How Istio ambient itself works (ztunnel, HBONE, waypoints, policies, upgrade order) is in the skill `istio-ambient-mesh`; read it before changing anything here that is not in the tables below. Versions are `charts.istioBase`, `charts.istiod`, `charts.istioCni`, `charts.ztunnel`, `charts.kiali` and `images.prometheus` in `platform-lock.json`; `AGENTS.md` wins on pins.

Status: `TESTED` on 2026-12-13, Local deploy on macOS arm64, on an existing Platform: turned on, turned off, turned on again, through `bootstrap.sh` and the installer TUI, and across a restart of the node. When on: six Applications Synced and Healthy, 21 pods in the mesh (also the kagent controller, UI, tools and the Substrate workers), two waypoints Programmed, mutual TLS seen in ztunnel's log, HTTP request metrics in Kiali's Prometheus, Kiali answering, install test PASS 83, four Agents answering a real turn. An install from scratch with the Add-on on ran once that night (install test PASS 83; rule 15). ADR-0021, accepted 2026-12-14, supersedes ADR-0012 for it. No Day depends on it.

## How it is installed here

| Piece | Where | What it does |
|---|---|---|
| The switch | `istio.enabled` in `apps/values.yaml`, default `false` | `bootstrap.sh` sets it to `true` when `ISTIO=true` (shell or `.env`); the installer TUI has the row "Istio Add-on" under "Optional components" (`tui/model.go`, `rowIstio`) |
| `istio-base` (wave 0) | `apps/templates/wave1-8-istio.yaml`, upstream chart `base` | Istio's CRDs and the default validating webhook |
| `istiod` (wave 1) | upstream chart, `profile: ambient`, no autoscaler, requests 100m / 256Mi | the control plane; signs the workload certificates |
| `istio-cni` (wave 1) | upstream chart `cni`, `profile: ambient` | the node agent that redirects the traffic of mesh pods to ztunnel |
| `ztunnel` (wave 2) | upstream chart, requests 50m / 128Mi | the per-node proxy: mutual TLS on port 15008 (HBONE), one SPIFFE identity per ServiceAccount |
| `istio-mesh` (wave 3) | `components/istio` | one waypoint proxy (a `Gateway` of class `istio-waypoint`, named `waypoint`) per namespace of `istio.waypointNamespaces`; and, with `istio.prometheus.enabled` or `istio.kiali.enabled` (both default `true`), one Prometheus pod that scrapes the annotated pods of `istio-system`, the waypoint pods (their `istio_*` series only) and the state of the cluster (`files/cluster-scrape.yml`; rules in `files/prometheus-rules.yml`), 24 hours on the volume `prometheus-data`, no route |
| `kiali` (wave 4) | upstream chart `kiali-server` | the mesh console, `auth.strategy: anonymous`, `view_only_mode: true`, `web_root: /`, refresh 15 s, its own metrics off. Only with `istio.kiali.enabled` (default `true`) |
| Which namespaces get a waypoint | `istio.waypointNamespaces`, default `keycloak`, `observability` (never `agentgateway-system`, rule 11) | the same kustomize patch adds `istio.io/use-waypoint: waypoint`; ztunnel then sends the traffic for that namespace's Services through its waypoint |
| `mesh-repair` (in `istio-mesh`) | `components/istio/templates/mesh-repair.yaml`, `files/mesh-repair.sh`; `repair.enabled`, default on | one pod (the tools image) that every 120 s (`repair.intervalSeconds`) compares the pods of the mesh namespaces with ztunnel's own list and deletes a pod that was missing three times in a row (rule 12). It may list namespaces and pods, delete pods, and exec in `istio-system` |
| The route | `components/ingress` (`kiali: true` from the app-of-apps) | `http://kiali.localhost:8080` to the Service `kiali:20001` in `istio-system` |
| `grafana` (wave 4), optional | `components/grafana`, only with this Add-on and `GRAFANA=true` | dashboards over the same Prometheus: skill `grafana-platform` |
| Which namespaces join | `istio.ambientNamespaces`, default `agentgateway-system`, `keycloak`, `observability`, `kagent` | the `namespaces` Application gets a kustomize patch (in `wave0-foundations.yaml`) that adds `istio.io/dataplane-mode: ambient` |
| The namespace | `components/namespaces/namespaces.yaml` | `istio-system` exists on every Platform, empty while the Add-on is off |

There is no Istio ingress gateway: the Platform's gateways stay agentgateway. istiod creates the GatewayClasses `istio`, `istio-waypoint` and `istio-remote`; only `istio-waypoint` is used.

**What Kiali can show depends on who reports.** ztunnel reports TCP only (`istio_tcp_sent_bytes_total` and the like, with `connection_security_policy="mutual_tls"`): bytes per second and who talks to whom. A waypoint reads HTTP and reports `istio_requests_total` with the response code and both identities (`reporter="waypoint"`): request rate, error rate, latency. Without a waypoint a namespace's edges in Kiali are TCP only.

## How to change the configuration

Every change is a change to the Platform repo, then `task push` (Gitea) or a Git push; ArgoCD syncs it.

| To do this | Change | Then |
|---|---|---|
| Turn the Add-on on | `ISTIO=true` in `course/platform/.env` (or the shell) | `task up`; `task status` shows six more Applications |
| Turn it off | remove the variable (or uncheck the row in the TUI) | `task up`. `observed`: the label left the namespaces at once, the six Applications and their pods were gone in about a minute, Keycloak stayed reachable. The 15 `istio.io` CRDs and the namespace `istio-system` stay. The first Session after the change failed once (rule 13) |
| Add a namespace to the mesh | its name in `istio.ambientNamespaces` | push. Running pods join without a restart. First check every NetworkPolicy in that namespace (rule 1) |
| Take a namespace out | remove its name | push; its pods leave the mesh |
| Take one pod out | label `istio.io/dataplane-mode: none` on the pod template | the pod's own chart or manifest |
| Leave Kiali out | `istio.kiali.enabled: false` in `apps/values.yaml` | push; `kiali` and the route are pruned. The Prometheus stays unless `istio.prometheus.enabled` is `false` too; then its volume and the history go as well. |
| Leave the waypoints out | `istio.waypointNamespaces: []` | push; the Gateways and the label go, Kiali shows TCP only. |
| Give a namespace a waypoint | its name in `istio.waypointNamespaces` (it must be in `ambientNamespaces` too) | push; one more Envoy pod, about 35 Mi |
| Require mutual TLS for a namespace | a `PeerAuthentication` with `mtls.mode: STRICT` in it | only when every caller of that namespace is in the mesh (rule 3). Not rendered by this repo |
| Change a version | the entries in `platform-lock.json` | needs a dated proposal and Dmytro's approval first; all four Istio charts move together |

## Rules that bite

1. **A NetworkPolicy on a mesh pod must let TCP 15008 in.** A caller in the mesh arrives on 15008 whatever port it asked for; kindnet enforces NetworkPolicy. The Platform adds the port in three places: `components/agentgateway/templates/ui.yaml` (value `ambient`), `components/agentgateway/templates/mcp.yaml` (value `ambientKagent`, the policy of `workflow-validator`), `components/postgres/templates/networkpolicy.yaml` (value `ambientNamespaces`), and `components/keycloak/templates/ambient.yaml` (the policy `keycloak-ambient`, on every Platform, because the Keycloak Operator makes `keycloak-network-policy` itself and its CR has no field for a port; rule 14 says why it is not tied to the switch). A new namespace in the list with a NetworkPolicy of its own needs the same. The sign: a call that hangs for 10 s, and in ztunnel's log `connection timed out, maybe a NetworkPolicy is blocking HBONE port 15008`.
2. **With 15008 open, a NetworkPolicy no longer tells ports apart for callers in the mesh.** The policy of `agentgateway-proxy` lets only oauth2-proxy reach the admin port 15000; a mesh pod reaches every port through 15008. Port rules for mesh callers are then an Istio `AuthorizationPolicy` (ztunnel enforces the L4 fields).
3. **`PERMISSIVE` is the default and stays.** Two mesh pods talk mutual TLS; a pod outside the mesh still reaches a mesh pod in plain text. `STRICT` on `keycloak` or `agentgateway-system` cuts off ArgoCD's Dex and Substrate's egress gateway, so every agent (`argocd` and `ate-system` are not in the mesh). So the Add-on proves and encrypts what is inside the list; it does not guarantee that nothing is plain text.
4. **`ate-system` stays out; `kagent` is in.** With `kagent` in the mesh its 11 pods, the Substrate workers (`kagent-default`, gVisor) among them, kept working: chat turns, the linked trace and the sign-in passed. The workers talk to `atenet-router` and `atenet-egress` in `ate-system` on port 8443, outside the mesh, so that hop and the one from the egress gateway to agentgateway are not mutual TLS by this Add-on. `ate-system` (Substrate's own pod certificates and a default-deny NetworkPolicy) was not tried. To take the workers out again: `istio.io/dataplane-mode: none` under `template.labels` of the WorkerPool (the field exists). `kagent` has no waypoint: the NetworkPolicy of `workflow-validator` admits only the Gateway's pods, and with a waypoint the caller would be the waypoint.
5. **The label is put on a namespace by the `namespaces` Application, not by an Istio Application.** One object has one owner in ArgoCD. `components/namespaces/kustomization.yaml` exists only so that the app-of-apps can patch at render time; write namespaces in `namespaces.yaml`.
6. **istiod patches its validating webhooks** (`failurePolicy`, `caBundle`). The helper `platform.istioSync` in `apps/templates/_helpers.tpl` ignores those two fields with `RespectIgnoreDifferences=true`; without it ArgoCD writes the chart's values back at every sync.
7. **Kiali has no sign-in.** It is safe only because the listener is on `127.0.0.1` and Kiali is read-only. Do not add it to `tailscale.expose`, and do not switch `view_only_mode` off without putting a login in front.
8. **The Prometheus here is small on purpose.** It scrapes `istio-system`, the waypoints and what Grafana's dashboards show (`files/cluster-scrape.yml`: the kubelet, ArgoCD, agentgateway, PostgreSQL, Substrate), keeps 24 hours (at most 512MB) on the volume `prometheus-data` (an emptyDir was empty after a restart of the k3s node) and has no route. Recording rules and four alerts for CPU, memory and restarts are in `files/prometheus-rules.yml`. There is no Alertmanager: alerts show only in Prometheus. In the first 5 minutes after a start the `rate5m` rules read too low. Add a scrape only for a panel that needs it, and keep only its metrics (skill `grafana-platform`). Kiali needs a server that answers PromQL queries, so Prometheus in agent mode cannot replace it; a Prometheus-compatible store (VictoriaMetrics, Mimir, Thanos) is only worth it once the Platform wants one shared metrics store, and none was tried.
11. **No waypoint in `agentgateway-system`**. The Service `agentgateway` has the port `grpc-xds-agw` (9978), over which the Gateways fetch their configuration with TLS. A waypoint takes the name for plain gRPC and the Gateways fail with `XDS client connection error … InvalidContentType`. Connections that were open stay open, so nothing fails until the controller restarts (it did, on a lost leader election); from then on the Gateways serve their last configuration and miss every change. The sign that led to it: the route `kiali.localhost` kept pointing at a Kiali pod that no longer existed. The install test checks it (`5d-istio-gateway-xds`). Another lab (`github/solo-lab`, `platform/80-mesh-policy/mesh.yaml`, Istio `1.31.1`) keeps port 9978 of the controller at `PERMISSIVE` with a `PeerAuthentication` `portLevelMtls` for the same reason; that was not tried here.
10. **A waypoint is a proxy of the mesh, not a pod in it.** It has no `ambient.istio.io/redirection` annotation; do not count it as "not enrolled". A namespace labelled `istio.io/use-waypoint` whose waypoint is missing was not tried: on a new install the label is there from wave -1 and the Gateway from wave 3.
9. **The pin is Istio `1.32.1` since 2026-12-14** (`1.30.9` before; 1.30 reaches its end of life on 2026-12-16 and did not list Kubernetes 1.37). Istio 1.32 lists Kubernetes 1.33 to 1.37. The charts are in the Helm repository `https://blob.istio.io/istio-release/charts`, not in the OCI registry `gcr.io/istio-release/charts`, which stops at 1.30: `helm show chart oci://…` answers "not found" for 1.31 and later. The lock entries carry the chart's `sha256` from that repository's index. Upgrade and downgrade between `1.30.9` and `1.32.1` through Git each took about a minute on a running cluster with no manual step, although Istio only tests upgrades of one minor version at a time. A Job that runs in a mesh namespace in the first minutes of an install can start before ztunnel is ready and fail once: `sso-secrets` did, and its pod now carries `istio.io/dataplane-mode: none` (it only talks to the Kubernetes API). Do the same for a new early Job that does not need the mesh.

12. **After the node or Docker restarts, some pods come up outside the mesh and nothing repairs them**. Pods that start before the `istio-cni` agent is ready get no redirection, but keep the annotation `ambient.istio.io/redirection: enabled` from before, and istiod still tells every other pod to reach them on 15008. Calls to them from mesh pods are refused or reset. Seven of 21 pods were hit; the kagent controller crash-looped (`tls error … connection reset by peer` to `kagent-pg`) and `agentgateway-proxy` never became ready (`Connection refused` to its controller). The agent's log says it: `failed to reconcile inpod rules for pod, try restarting the pod`. The pod `mesh-repair` now does the repair by itself: it compares the pods of the mesh namespaces with ztunnel's own list (`workloadState` of its admin `config_dump`) and deletes the ones ztunnel does not serve. With it, a restart of the node ended with every Application healthy after 6.5 minutes (first version) and after 271 s (the patient version, rule 16) with no command by hand. `task mesh` reports the same comparison and `task mesh-repair` does it once by hand (`course/platform/tools/meshctl`, a small Go command: `meshctl check`, `meshctl repair`). The annotation is not proof of enrolment; ztunnel's list is.
13. **The first Session after `kagent` joins or leaves the mesh fails once**, and the next one works. Wait a minute after turning the Add-on on or off before you judge the agents.
14. **Nothing that the Add-on's switch adds may live in an Application that does not prune.** `keycloak` (prune off) kept the NetworkPolicy `keycloak-ambient` when the Add-on was turned off, stayed `OutOfSync` and held up the root Application, so the Kiali route was never removed. That policy is therefore on every Platform now. `postgres` is also prune off: its 15008 rule is a field of a policy that always exists, which is fine.

15. **On a new install Keycloak is minutes slower with the Add-on**: the Keycloak Operator's pod starts in wave 0, before the `istio-cni` agent, and is pulled into the mesh while running; it then made the StatefulSet 2.5 minutes and the realm import 6.5 minutes after their objects existed (about 45 s without the mesh). The install waits and goes on. `inferred`: its watch connections were cut and came back on a timeout. If it bites, take the operator out of the mesh with `istio.io/dataplane-mode: none` on its pod (a kustomize patch in `components/keycloak-operator`; not tried).
16. **The repair pod is patient on purpose:** three checks in a row and nothing in the first two minutes of a ztunnel. After a restart of the node it deleted 11 pods and the Platform was healthy in 271 s.

## Known failures

- **An install with the Add-on takes about 19 minutes instead of 8, and Keycloak is the wave that waits:** a pod that already runs when its namespace joins the mesh can lose the connections it had. The Keycloak operator (wave 0) lost its watches on the API server when `keycloak` joined in wave 3 and saw the Keycloak object 6.5 minutes late. Since that day its pod carries `istio.io/dataplane-mode: none` (`components/keycloak-operator/kustomization.yaml`). The same can hit any controller that starts before wave 3 in a namespace of the mesh: keep such a pod out of the mesh, or start it after.

- **After a restart of the machine or of Docker, the kagent controller crash-loops or `agentgateway-proxy` is not ready for more than a few minutes:** rule 12. `kubectl -n istio-system logs deploy/mesh-repair`; `task mesh`, then `task mesh-repair`.
- **After the Add-on is turned off the root Application stays `Progressing`:** rule 14; look for an Application that is `OutOfSync` because it cannot prune.
- **A sign-in or any call into a mesh namespace hangs for 10 seconds, then fails**: rule 1. `kubectl -n istio-system logs ds/ztunnel | grep 15008`.
- **A new pod in a mesh namespace does not start**: the `istio-cni-node` pod on that node is not ready. `kubectl -n istio-system get pods -o wide`.
- **A route of `platform-ingress` answers 503 or times out after a pod was replaced, or a new model or MCP route never appears:** the Gateways lost their controller (rule 11). `kubectl -n agentgateway-system logs deploy/platform-ingress --since=2m | grep -i xds`; the controller's log says `"clients":0`.
- **Kiali's graph is empty:** no traffic in the chosen time range, or the wrong namespaces selected, or the pod `prometheus` in `istio-system` is not ready.
- **Kiali shows only TCP edges for a namespace:** it has no waypoint (`istio.waypointNamespaces`), or the waypoint is not Programmed: `kubectl get gateway waypoint -n <namespace>`. `kubectl -n istio-system get pods`; the graph needs about a minute of traffic after the first scrape.
- **`istiod` or `istio-base` flips between Synced and OutOfSync**: rule 6 was removed or the webhook got a new patched field.

## How to verify

Read-only. The same checks are step `5d` of the install test.

```sh
C="--context kind-platform"
kubectl $C -n argocd get applications.argoproj.io istio-base istiod istio-cni ztunnel istio-mesh kiali
kubectl $C get ns -L istio.io/dataplane-mode,istio.io/use-waypoint
kubectl $C get gateway -A | grep waypoint
(cd course/platform && task mesh)                                    # every pod of the mesh namespaces is served by ztunnel
kubectl $C get pods -A -o json | jq -r '.items[] | select(.metadata.annotations["ambient.istio.io/redirection"]=="enabled") | "\(.metadata.namespace)/\(.metadata.name)"'
# Mutual TLS: a line with both identities and a destination on port 15008.
kubectl $C -n istio-system logs ds/ztunnel --since=10m | grep 'src.identity=' | grep 'dst.identity=' | tail -3
curl -s --max-time 10 http://kiali.localhost:8080/api/status | jq '{kiali: .status["Kiali version"], warnings: .warningMessages}'
```

Render without a cluster: `helm template platform course/platform/apps -f course/platform/platform-lock.json --set repoURL=http://x/p.git --set istio.enabled=true` and `helm template t course/platform/components/istio --set prometheusImage=x --set 'waypointNamespaces={keycloak}'`. A change is `TESTED` only after `task test` and a dated record in `research/dry-runs/` (`course-lab-testing`).

## On a cluster of your own (k3s, `KUBE_CONTEXT`)

The CNI agent must write into the folders the node's containerd reads. On `cluster.distribution=k3s` the Platform sets the chart's k3s profile (`global.platform: k3s`: `/var/lib/rancher/k3s/agent/etc/cni/net.d`, `/var/lib/rancher/k3s/data/cni`). A node whose containerd is not k3s's own reads other folders: `bootstrap.sh` reads `bin_dirs` and `conf_dir` of the CRI CNI section from the node's containerd config and passes them as `istio.cni.binDir` and `istio.cni.confDir` (`ISTIO_CNI_BIN_DIR`, `ISTIO_CNI_CONF_DIR` in `.env` win).

What bites (2026-12-28, k3s in gVisor, containerd with `bin_dirs = ['/usr/libexec/cni']`): with the wrong bin folder the agent adds `istio-cni` to the chain but containerd cannot find the plugin. Every new pod fails with `failed to find plugin "istio-cni"`, and every failed try keeps its IP, until Flannel says `no IP addresses available in range set`. Repair from a host-network privileged pod: put the plugin where containerd looks, then delete the files under `/var/lib/cni/networks/cbr0` whose IP no running pod has.
