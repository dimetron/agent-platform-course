name: istio-ambient-mesh
description: General knowledge of Istio ambient mesh (ztunnel, istio-cni, istiod, waypoints) at the 1.30 line. Use when explaining how ambient works, installing it from the Helm charts, enrolling or removing a namespace or pod, writing mTLS or AuthorizationPolicy for it, making it work with Kubernetes NetworkPolicy, hook Jobs, hostNetwork pods or another CNI, proving a connection used mTLS, debugging a pod that is not captured, upgrading or uninstalling, or syncing the charts with ArgoCD. For how this Platform installs it, read the Platform's own Istio Add-on skill.

# Istio ambient mesh (1.30 line)

Source: the Istio docs at `istio.io/v1.30/docs/...` (the pages say "Istio 1.30.4 is now available" when read; the newest chart on the registry is `1.30.9`), the chart values and templates of `oci://gcr.io/istio-release/charts/{base,istiod,cni,ztunnel}` at `1.30.9` (read with `helm show values` and `helm template`), the Istio 1.30 upgrade notes, the `istio/istio` wiki page "Troubleshooting Istio Ambient" and `istio/ztunnel` `ARCHITECTURE.md` at tag `1.30.9`. URLs in "Sources" at the end. Evidence markers: `documented` (read in a primary source), `inferred`.

Status: written from reading only, on 2026-12-13. For this file: Nothing here was run on a cluster; nothing is `observed` or `TESTED`.

Two things to know before anything else:

- Istio 1.30 lists Kubernetes 1.32 to 1.36 as supported. Kubernetes v1.37 is outside that list. It may work; nobody at Istio says so.
- Istio 1.30 builds against Gateway API `v1.5.1`. The docs say the CRDs must be `v1.5.x` or newer-compatible for TLSRoute and ReferenceGrant to be seen.

## Pieces

| Piece | Kind and chart | What it does |
|---|---|---|
| `ztunnel` | DaemonSet, chart `ztunnel`, Rust | L3/L4 proxy per node. mTLS, SPIFFE identity, L4 AuthorizationPolicy, L4 telemetry. Never parses HTTP. Gets config and certificates from istiod over xDS. One process serves every ambient pod on the node, with one logical proxy per pod. `documented` |
| `istio-cni` | DaemonSet `istio-cni-node`, chart `cni` | A node agent plus a chained CNI plugin. Watches pods and namespaces, enters the pod's network namespace, writes iptables redirect rules there, then hands the netns file descriptor to ztunnel over a Unix socket. Required for ambient. `documented` |
| `istiod` | Deployment, chart `istiod` | Control plane. Pushes ambient workload config to ztunnels, signs workload certificates (its CA), runs the Gateway API controller that builds waypoints, patches its own webhooks. `documented` |
| `base` | chart `base` | CRDs, cluster roles, the default-revision `ValidatingWebhookConfiguration` `istiod-default-validator`. Install first. `documented` |
| waypoint | Envoy Deployment made from a `Gateway` of class `istio-waypoint` | Optional L7: HTTP AuthorizationPolicy, RequestAuthentication, VirtualService/HTTPRoute routing, L7 telemetry. Not installed by the four charts. `documented` |

Ports: inside each enrolled pod's netns ztunnel listens on 15001 (outbound capture), 15006 (inbound plaintext), 15008 (inbound HBONE), 15053 (DNS). On the ztunnel pod itself: 15021 readiness, 15000 admin (localhost only), 15020 metrics.

HBONE is HTTP/2 CONNECT inside mTLS on TCP 15008. One tunnel per (source identity, destination identity) pair; many app connections share it. `documented`

### Difference from sidecars

|  | Sidecar | Ambient |
|---|---|---|
| Proxy | Envoy in every pod | one ztunnel per node, optional waypoint per namespace or service |
| Enrol | label namespace, restart pods | label namespace or pod, no restart, no extra container |
| L7 | always available | only through a waypoint |
| Policy enforced at | the destination sidecar | the destination ztunnel (L4) or the destination waypoint (L7) |
| Upgrade blast radius | per pod | ztunnel upgrade touches the whole node |

Both modes can coexist. If a pod is set up for both, sidecar wins. `documented`

## Install with Helm

Order: `base`, then `istiod`, then `cni`, then `ztunnel`. Namespace `istio-system`. The docs install `cni` before `ztunnel`; ztunnel's chart has no dependency on it, but a pod added before both run is not captured (see "Known failures").

| Step | Chart | Docs command |
|---|---|---|
| 1 | `base` | `helm install istio-base istio/base -n istio-system --create-namespace --wait` |
| 2 | `istiod` | `helm install istiod istio/istiod -n istio-system --set profile=ambient --wait` |
| 3 | `cni` | `helm install istio-cni istio/cni -n istio-system --set profile=ambient --wait` |
| 4 | `ztunnel` | `helm install ztunnel istio/ztunnel -n istio-system --wait` |

`profile: ambient` is a values file inside the chart (`files/profile-ambient.yaml`, read at 1.30.9). For `istiod` and `cni` it sets `PILOT_ENABLE_AMBIENT=true`, `ISTIO_META_ENABLE_HBONE=true`, `global.variant: distroless`, `cni.ambient.enabled: true` (so `AMBIENT_ENABLED: "true"` in the `istio-cni-config` ConfigMap). The `ztunnel` chart takes no profile in the docs. Exact values and the reasons are in `references/chart-values-1.30.9.md`.

Facts that matter:

- **kind needs no Istio value.** The platform-prerequisites page has sections for GKE, EKS, k3d, K3s, MicroK8s, minikube, OpenShift, Cilium; none for kind, and the kind page only creates the cluster. The `cni` defaults (`cniBinDir=/opt/cni/bin`, `cniConfDir=/etc/cni/net.d`) are the ones kind uses (kindnet's conflist location was not read in a primary source).
- **CRDs live in the `base` chart as templates** (`base.enableCRDTemplates: true`, `base.enableIstioConfigCRDs: true`) so `helm uninstall` of `base` removes them. Upgrading from 1.23 or older by Helm can fail with "invalid ownership metadata"; the fix is labelling and annotating the CRDs for Helm.
- **Gateway API CRDs** are not part of any Istio chart. They are needed only for waypoints and Istio-run Gateways. L4-only ambient does not use them. The docs install them with `kubectl apply --server-side` from the `gateway-api` release.
- **No ingress gateway is needed.** The `gateway` chart is optional.
- **istio-cni runs as `system-node-critical`.** On GKE this needs a ResourceQuota; not an issue on kind.
- **Kernel modules** for ambient: `xt_connmark`, `xt_mark`, `ip_set`, `ip_set_hash_ip` plus the usual iptables modules. A Docker Desktop VM kernel may lack IPv6; if ztunnel or CNI fail on IPv6, set `IPV6_ENABLED=false` on ztunnel and `cni.ambient.ipv6=false`.
- Resource defaults: `istiod` requests `500m` CPU and `2048Mi`, plus an HPA (1 to 5). `ztunnel` requests `200m`, `512Mi`. `istio-cni` `100m`, `100Mi`. All three are heavy for one kind node; lower them.

## Enrol and remove

| Action | How | Effect on running pods |
|---|---|---|
| Enrol a namespace | `kubectl label ns <ns> istio.io/dataplane-mode=ambient` | no restart; the CNI agent redirects existing pods |
| Enrol one pod | label the pod (the pod label beats the namespace label) | same |
| Opt one pod out | pod label `istio.io/dataplane-mode=none` | pod stays outside |
| Remove | remove the label (or set `none`) | pod leaves the mesh without restart; open connections are closed |

Selection logic: the namespace is not in `cni.excludeNamespaces` (default `kube-system`); the pod or namespace has `=ambient`; the pod does not have `=none`; the pod has no `sidecar.istio.io/status` annotation; the pod is not `hostNetwork` (wiki). Since 1.30 the CNI agent honours `excludeNamespaces`: pods already enrolled in an excluded namespace are un-enrolled.

An enrolled pod gets the annotation `ambient.istio.io/redirection: enabled`. The value `pending` means redirect rules exist but ztunnel has not acknowledged the pod yet.

Waypoint labels: `istio.io/use-waypoint=<name>` on a namespace, Service or pod; `istio.io/waypoint-for` on the waypoint Gateway. Never put `istio.io/dataplane-mode` on a waypoint pod.

## mTLS and policy

| Topic | Fact |
|---|---|
| Default | all traffic between two enrolled pods is mTLS over HBONE; no policy needed. `documented` |
| PeerAuthentication | supported by ztunnel. Default is `PERMISSIVE`: accepts HBONE and plaintext. `STRICT`: only mTLS; plaintext from outside the mesh is denied. `DISABLE` is not possible and such policies are ignored. `documented` |
| Traffic from outside the mesh | arrives plaintext with no peer identity; the destination ztunnel enforces policy on it. A `STRICT` policy drops it. `documented` |
| Who enforces | the receiving ztunnel, for L4 rules. `documented` |
| Default action | no AuthorizationPolicy = allow. Once one selects a pod, only what is allowed gets in. `documented` |
| Policy scope | namespace of the policy plus optional `selector`; in the root namespace (`istio-system`) it covers all namespaces. `documented` |

Fields ztunnel can enforce: `from.source` `principals`, `notPrincipals`, `namespaces`, `notNamespaces`, `ipBlocks`, `notIpBlocks`; `to.operation` `ports`, `notPorts`; `when` keys `source.ip`, `source.namespace`, `source.principal`, `destination.ip`, `destination.port`.

Anything else (`methods`, `paths`, `hosts`, headers, JWT claims) is L7. If such a rule reaches a ztunnel it **fails closed**: the policy becomes `DENY`, and the client sees a reset (curl exit 56). To use L7 fields, deploy a waypoint, enrol the workload in it, and attach the policy to the waypoint with `targetRefs`. `documented`

With a waypoint in the path, the destination ztunnel sees the **waypoint's** identity, not the client's. A policy that matches the client principal must then be attached to the waypoint. A second policy on the workload can require "traffic must come from my waypoint". `documented`

Principal format in a rule: `cluster.local/ns/<ns>/sa/<serviceaccount>`. The trust domain is `cluster.local` unless set otherwise.

## Interactions

| With | Fact |
|---|---|
| Kubernetes NetworkPolicy | Istio never bypasses it. It is enforced on the host, outside the pod, so it sees HBONE: allow TCP **15008** ingress to enrolled pods, and egress on 15008 from them. Source and destination must both allow it (ztunnel `ARCHITECTURE.md`: "inbound and outbound traffic on port 15008 for all application pods"). |
| Kubelet probes | rewritten by SNAT on the node to source `169.254.7.127` (IPv6 `fd16:9254:7127:1337:ffff:ffff:ffff:ffff`) and skipped by redirection. With a default-deny policy, allow ingress from `169.254.7.127/32`. The page notes that depending on the CNI the probe may be exempt or blocked; for kindnet's NetworkPolicy behaviour nothing is documented. |
| ztunnel and istio-cni pods | they run `hostNetwork: false`, not enrolled themselves (the CNI DaemonSet carries `istio.io/dataplane-mode: none`, read in the rendered chart). ztunnel serves metrics on 15020 and readiness on 15021. |
| `hostNetwork: true` pods | not captured; the wiki lists `spec.hostNetwork=true` as a reason for no enrolment. They can still be called by mesh pods. Several workloads with the same IP, as with hostNetwork pods, were fixed in 1.24 (wiki). |
| Jobs and hook pods | no sidecar means no "zombie" Job pod waiting for a proxy to exit (the native-sidecars blog says ambient does not rely on sidecar containers). Enrolment happens at sandbox creation, so init containers already go through ztunnel. A short Job in an ambient namespace needs ztunnel and istio-cni to be Ready on its node first. |
| Other CNIs | the chained plugin follows the CNI spec and "should be compatible with any CNI". Special cases: Cilium needs `cni.exclusive=false`, BPF masquerade breaks probes, and a default-deny needs an allow for `169.254.7.127/32`; Calico before 3.29 with `bpfEnabled` breaks probes; EKS Pod Security Group strict mode breaks probes. kindnet is not mentioned anywhere. |
| gVisor / sandboxed runtimes | not documented. An open Istio issue (#58573, opened Dec 2025 on 1.28.1, labelled stale) reports that pods under gVisor `runsc` are marked in-mesh but get no inbound traffic, because the redirect rules land in the host-side netns, not gVisor's netstack. |
| Sidecar mesh | sidecars speak HBONE to ambient pods. A `STRICT` policy admits traffic from sidecars. `documented` |
| Ingress controllers | an ingress gateway or any non-mesh client may live outside the mesh; with `STRICT` it is denied, with `PERMISSIVE` it reaches the pod in plaintext. Such traffic does **not** go through a waypoint unless `istio.io/ingress-use-waypoint` is set. `documented` |

## How to verify

With `istioctl`. Match `istioctl` to the control plane's minor version.

```bash
istioctl x precheck                                  # before install or upgrade
istioctl ztunnel-config workloads                    # PROTOCOL HBONE = mTLS tunnel; TCP = plaintext; WAYPOINT column
istioctl ztunnel-config services                     # services, VIPs, waypoint, ready/total endpoints (alias: zc)
istioctl ztunnel-config certificates <ztunnel-pod>.istio-system   # SPIFFE leaf + root per identity on the node
istioctl ztunnel-config all -o json
istioctl zc log <ztunnel-pod> --level=info,access=debug
```

With only `kubectl`:

```bash
kubectl -n istio-system get pods -o wide                         # one istio-cni-node and one ztunnel per node, istiod
kubectl get pod <pod> -o jsonpath='{.metadata.annotations.ambient\.istio\.io/redirection}'   # expect: enabled
kubectl -n istio-system logs -l app=ztunnel | grep -E 'access|inpod'
kubectl -n istio-system logs -l k8s-app=istio-cni-node | grep -i 'AmbientEnabled\|adding pod'   # label from the rendered DaemonSet
kubectl debug -it <ztunnel-pod> -n istio-system --image=curlimages/curl -- curl localhost:15000/config_dump
kubectl debug --image istio/base --profile sysadmin -it <app-pod>   # then: iptables-save ; netstat -ntl
kubectl get crd | grep istio.io ; kubectl get gateways.gateway.networking.k8s.io -A
```

`iptables-save` in an enrolled pod shows `ISTIO_PRERT` and `ISTIO_OUTPUT` chains; `netstat -ntl` shows listeners on 15001, 15006, 15008 (wiki). The ztunnel pod's own admin port 15000 is bound to localhost; `kubectl port-forward` to it is `inferred` to work.

**Proving a connection used mTLS.** Make a request from one enrolled pod to another, then read the ztunnel logs on both nodes. Each connection logs when it **closes** (`access connection complete`), so a long-lived connection shows nothing until it ends. Look for:

- `direction="outbound"` on the source node with `dst.addr=<ip>:15008`, `dst.hbone_addr=<ip>:<app port>`, `src.identity="spiffe://cluster.local/ns/<ns>/sa/<sa>"` and `dst.identity=...`. Port 15008 plus both identities is the proof.
- `direction="inbound"` on the destination node with the same `src.identity`.
- `identity` is set only when mTLS was used; it is missing for plaintext and passthrough traffic (wiki).
- `dst.workload` naming a `waypoint-...` pod means the call went through a waypoint.
- `error=` field: `connection timed out, maybe a NetworkPolicy is blocking HBONE port 15008` is the NetworkPolicy sign.

`istioctl ztunnel-config workloads` showing `HBONE` for the destination is the cluster-side proof; the log line is the per-connection proof. Metrics: without a waypoint only `istio_tcp_*` metrics exist (`istio_tcp_sent_bytes_total`, `istio_tcp_received_bytes_total`, `istio_tcp_connections_opened_total`, `istio_tcp_connections_closed_total`).

## Known failures

| Sign | Cause and fix |
|---|---|
| New pod stuck in `ContainerCreating`, or events say the CNI plugin failed; log `no ztunnel connection` | the CNI plugin cannot reach ztunnel on that node. Check the ztunnel pod. Kubernetes retries by itself. `documented` (wiki) |
| Pods cannot start on a node while `istio-cni-node` restarts | by design: during an agent restart or upgrade, new pods wait until the agent is back, to avoid unsecured traffic. Already enrolled pods keep their rules. `documented` (upgrade page) |
| Pod has no `ambient.istio.io/redirection` annotation | not enrolled: wrong label, `=none`, sidecar annotation, `hostNetwork`, excluded namespace, or the CNI agent log says `AmbientEnabled: false` (then `profile=ambient` was missing on the `cni` chart). `documented` (wiki) |
| Pod created before ztunnel and the CNI agent were Ready is not captured | label it again or restart it. Install order and sync waves matter. `inferred` |
| Outbound `connection timed out ... NetworkPolicy ... 15008`, `bytes_sent=0` | a NetworkPolicy blocks 15008 on ingress or egress. Add the port on both sides. `documented` |
| Readiness probes fail right after enrolling | the SNAT'd probe from `169.254.7.127` is blocked by a policy or by the CNI. Allow that address. `documented` |
| `curl` exit 56 / reset only after adding an AuthorizationPolicy | the policy has an L7 field and the target has no waypoint, so ztunnel denies. Remove the L7 field or add a waypoint. `documented` |
| L7 policy or route has no effect | no waypoint, waypoint `Gateway` not `Programmed`, workload not labelled `istio.io/use-waypoint`, or `waypoint-for` mismatch (service vs workload). `istioctl zc services` shows `None` in WAYPOINT. `documented` (wiki) |
| `401` in an HBONE error | AuthorizationPolicy rejected it; `503` destination unavailable; `400` request invalid. `documented` (wiki) |
| `network is unreachable` warnings, IPv6 VIPs | IPv4-only cluster; harmless, or set `IPV6_ENABLED=false` on ztunnel. `documented` |
| TLS passthrough or `TLSRoute` ignored after moving to 1.30 | Gateway API CRDs older than `v1.5.x`. `documented` |
| Helm upgrade of `base` fails with "invalid ownership metadata" | CRDs came from an older install; label and annotate for Helm. `documented` |
| ztunnel logs `connection timed out (os error 110)` on long connections, bytes non-zero | keepalive or retransmit timeouts, not the handshake. `documented` (wiki) |
| `ServiceEntry` egress via waypoint fails | needs auto-allocated IPs (`PILOT_ENABLE_IP_AUTOALLOCATE`, default on since 1.25) and `cni.ambient.dnsCapture` (default `true`); restart workloads after changing it. `documented` (wiki) |

## Upgrade

Order: `base` (CRDs first), `istiod`, `istio-cni`, `ztunnel`, then gateways and waypoints. CNI and ztunnel at 1.x are compatible with a control plane at 1.x and 1.x+1, so the control plane goes first. The CNI does not support canary upgrades, even with revisions. A ztunnel upgrade in place briefly interrupts all ambient traffic on that node, mainly long-lived connections; the docs advise cordoning and draining nodes first. Run `istioctl x precheck` first. Use revision tags for waypoints and gateways.

## Uninstall

Order: delete waypoints and gateways, then `ztunnel`, `istio-cni`, `istiod`, `base`; then optionally the Istio CRDs (`kubectl get crd -oname | grep istio.io | xargs kubectl delete`) and the `istio-system` namespace.

What stays behind:

- The `istio.io/dataplane-mode` labels on namespaces and pods (yours), and the `istio.io/use-waypoint` labels.
- Pods enrolled at that moment: removing the CNI agent removes its chained entry from the CNI config on shutdown; in-pod iptables rules of running pods are not documented as removed. Restart enrolled pods after uninstall.
- `ConfigMap istio-ca-root-cert` in every namespace, CRDs if you skip step 7, and Gateway API CRDs (never owned by Istio).
- The `Gateway` objects of waypoints (and their Deployments) if you remove the controller before them.

## Under ArgoCD

`documented`: if GitOps tools render with `helm template` and apply with server-side apply, set `base.validationFailurePolicy=Fail` when rendering `base`. Without it, the chart and istiod's webhook controller both own `failurePolicy` on the `ValidatingWebhookConfiguration` and fight (Helm docs page, 1.30).

What istiod mutates after sync (read from the rendered charts; the comment in the chart says "the webhook controller will update this to `Fail` and patch in the `caBundle`"):

| Object | Chart | Field istiod changes | Action |
|---|---|---|---|
| `ValidatingWebhookConfiguration istiod-default-validator` | `base` | `webhooks[].failurePolicy` (rendered `Ignore` on first install), `clientConfig.caBundle` | set `base.validationFailurePolicy=Fail`; also ignore `/webhooks/0/failurePolicy` and caBundle |
| `ValidatingWebhookConfiguration istio-validator-istio-system` | `istiod` | `webhooks[rev.validation.istio.io].failurePolicy` (hard-coded `Ignore`), `caBundle` | `ignoreDifferences` on failurePolicy and caBundle (community pattern in `istio/istio#44285`) |
| `MutatingWebhookConfiguration istio-sidecar-injector` | `istiod` | `webhooks[].clientConfig.caBundle` | ignore caBundle |

```yaml
ignoreDifferences:
  - group: admissionregistration.k8s.io
    kind: ValidatingWebhookConfiguration
    jqPathExpressions:
      - .webhooks[]?.failurePolicy
      - .webhooks[]?.clientConfig.caBundle
  - group: admissionregistration.k8s.io
    kind: MutatingWebhookConfiguration
    jqPathExpressions:
      - .webhooks[]?.clientConfig.caBundle
syncPolicy:
  syncOptions: [ServerSideApply=true, RespectIgnoreDifferences=true]
```

`ServerSideApply=true` for `base` is advised because the CRDs are large (the client-side `last-applied` annotation has a size limit).

Sync waves: `base` (0) then `istiod` (1) then `istio-cni` (2) then `ztunnel` (3), and workload namespaces get the label after wave 3. Use health checks, not only waves: `istiod` must be Ready before the webhook is useful, and `ztunnel` and `istio-cni` must be Ready on the node before enrolled pods start. Put the namespace label in a later wave than the DaemonSets, or the first pods after the label have no redirect. Give `istio-system` a `PodSecurity` level that allows `NET_ADMIN`, `SYS_ADMIN` and hostPath (`istio-cni-node` and `ztunnel` add capabilities and mount `/opt/cni/bin`, `/etc/cni/net.d`, `/var/run/netns`, `/proc`, `/var/run/ztunnel`; read from the rendered chart), so use `privileged` there if the cluster enforces Pod Security Admission.

Helm releases deployed by ArgoCD are not Helm releases: `helm ls` shows nothing, so rely on `kubectl` and `istioctl` for state.

## Sources

- Overview and architecture: `istio.io/v1.30/docs/ambient/overview/`, `.../architecture/data-plane/`, `.../architecture/traffic-redirection/`, `.../architecture/hbone/`, `.../architecture/control-plane/`.
- Install and platform: `istio.io/v1.30/docs/ambient/install/helm/`, `.../install/platform-prerequisites/`, `istio.io/v1.30/docs/setup/install/helm/`, `.../setup/platform-setup/kind/`, `.../setup/additional-setup/cni/`, `.../ops/deployment/platform-requirements/`, `.../releases/supported-releases/`.
- Usage: `istio.io/v1.30/docs/ambient/usage/add-workloads/`, `.../usage/l4-policy/`, `.../usage/networkpolicy/`, `.../usage/waypoint/`, `.../usage/troubleshoot-ztunnel/`.
- Upgrade: `istio.io/v1.30/docs/ambient/upgrade/helm/`, `istio.io/v1.30/news/releases/1.30.x/announcing-1.30/upgrade-notes/`.
- Chart values and templates: `helm show values` and `helm template oci://gcr.io/istio-release/charts/<chart> --version 1.30.9` (chart digests in `references/chart-values-1.30.9.md`).
- Troubleshooting: `github.com/istio/istio/wiki/Troubleshooting-Istio-Ambient`; ztunnel ports and the 15008 note: `github.com/istio/ztunnel/blob/1.30.9/ARCHITECTURE.md`.
- gVisor: `github.com/istio/istio/issues/58573` (an issue, not documentation). ArgoCD webhook diffs: `github.com/istio/istio/issues/44285` and `github.com/argoproj/argo-cd/issues/9323` (community reports, not Istio docs).
- Pages marked "latest" at the time of reading described 1.31.2; 1.30 pages were used for every fact above. The ambient Helm page for 1.30 shows the same four charts and commands.
