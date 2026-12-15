# Chart values for ambient on kind, Istio 1.30.9

Source: `helm show values` and `helm template` of `oci://gcr.io/istio-release/charts/{base,istiod,cni,ztunnel}` at `1.30.9`, read 2026-12-13. Nothing was installed. Chart digests: base `sha256:4ec0a5ef4025b8e4d55cad0b95892ad12652b47690078e70662035443e2516e5`, istiod `sha256:32a31580d86f70c76c0c6872610bdd5d4296f3095bc0aa7be8bc591b740abd73`, cni `sha256:1ca170c5af26f848024ef0e7fcf560cbe419aab9b43fed30ee1b9c61b1be94cb`, ztunnel `sha256:c12479f6d01b00c5a33a0a4927e3620eac5d4f19341a26f1070b0123318f9d5d`. Images: `docker.io/istio/{pilot,install-cni,ztunnel}`, tag `1.30.9`, variant `distroless` under the ambient profile.

## Recommended values (one kind node, kindnet, ArgoCD)

`base`:

```yaml
defaultRevision: default
base:
  validationFailurePolicy: Fail     # documented: needed when GitOps renders with helm template + server-side apply
```

`istiod`:

```yaml
profile: ambient
autoscaleEnabled: false             # inferred: one node, one replica; the chart default makes an HPA of 1 to 5
replicaCount: 1
resources:
  requests: { cpu: 100m, memory: 512Mi }   # chart default 500m / 2048Mi; the lower numbers are a guess for kind
```

`cni`:

```yaml
profile: ambient
# kind needs no platform override; chart defaults stay:
#   cniBinDir /opt/cni/bin, cniConfDir /etc/cni/net.d, chained true, excludeNamespaces [kube-system]
resources:
  requests: { cpu: 50m, memory: 64Mi }     # chart default 100m / 100Mi
```

`ztunnel`:

```yaml
resources:
  requests: { cpu: 100m, memory: 256Mi }   # chart default 200m / 512Mi
# env: { IPV6_ENABLED: "false" }           # only if the node kernel has no IPv6 and logs show it
```

Reasons: `profile: ambient` is what turns on `PILOT_ENABLE_AMBIENT` in istiod and `AMBIENT_ENABLED` in the CNI ConfigMap; without it on `cni`, the agent logs `AmbientEnabled: false` and nothing is redirected. The `ztunnel` chart has no profile requirement in the docs. Every `resources` number is a guess to fit a laptop; the chart defaults are what the docs run.

Do not set: `global.platform` (no kind value exists), `cni.cniConfFileName`, `istioOwnedCNIConfig`, `taint.enabled` (needs nodes tainted `cni.istio.io/not-ready` by the infrastructure), `pilot.cni.enabled` (sidecar-only).

## What each chart renders (ambient profile)

| Chart | Cluster-scoped | Namespaced (`istio-system`) |
|---|---|---|
| `base` | 15 CRDs (`*.istio.io`), `ValidatingWebhookConfiguration istiod-default-validator` (reader RBAC is on by default, `global.enableReaderRBAC`) | a ServiceAccount |
| `istiod` | ClusterRoles and bindings, `ValidatingWebhookConfiguration istio-validator-istio-system`, `MutatingWebhookConfiguration istio-sidecar-injector` | Deployment `istiod`, Service, HPA, ConfigMaps `istio`, `istio-sidecar-injector`, `values`, Roles |
| `cni` | ClusterRoles `istio-cni`, `istio-cni-repair-role`, `istio-cni-ambient` and bindings | DaemonSet `istio-cni-node`, ConfigMap `istio-cni-config`, ServiceAccount `istio-cni` |
| `ztunnel` | none | DaemonSet `ztunnel`, ServiceAccount `ztunnel` |

Notes read from the rendered manifests:

- `istio-cni-node`: container `install-cni`, `system-node-critical`, tolerates everything, capabilities `NET_ADMIN NET_RAW SYS_PTRACE SYS_ADMIN DAC_OVERRIDE`, root user, not `privileged`, hostPath mounts `/opt/cni/bin`, `/proc`, `/var/run/ztunnel`, `/etc/cni/net.d`, `/var/run/istio-cni`, `/var/run/netns`; readiness `GET :8000/readyz`; pod labels `istio.io/dataplane-mode: none`, `sidecar.istio.io/inject: "false"`.
- `istio-cni-config` ConfigMap keys include `AMBIENT_ENABLED`, `AMBIENT_ENABLEMENT_SELECTOR` (pod label `ambient`, or namespace label `ambient` and pod label not `none`), `AMBIENT_DNS_CAPTURE: "true"`, `AMBIENT_IPV6: "true"`, `EXCLUDE_NAMESPACES: kube-system`, `REPAIR_REPAIR_PODS: "true"`, `CHAINED_CNI_PLUGIN: "true"`. The repair logic (`istio-validation` init container) is for sidecars; ambient uses `REPAIR_*` only as configured.
- `ztunnel`: container `istio-proxy`, `system-node-critical`, `INPOD_ENABLED` set, mounts `istio-token` (projected service-account token for the CA), `istiod-ca-cert`, hostPath `/var/run/ztunnel` (the Unix socket shared with the CNI agent). `CA_ADDRESS` and `XDS_ADDRESS` default to `istiod.istio-system.svc:15012`; `network`, `caAddress`, `xdsAddress`, `trustBundleName` are chart values.
- `istiod`: env `PILOT_ENABLE_AMBIENT=true`. Two webhooks it patches at runtime (see "Under ArgoCD" in `SKILL.md`).
- The istiod chart has `trustedZtunnelNamespace` and `trustedZtunnelName` (defaults: same namespace as istiod, name `ztunnel`). If ztunnel is installed elsewhere or renamed, set them, or istiod will not trust its certificate requests.
- `global.resourceScope` (`all`, `cluster`, `namespace`) splits cluster-scoped from namespaced objects across Helm releases. Not needed here.
- `defaultRevision: "default"` in `base` creates `istiod-default-validator`. A revisioned install sets `revision` on `istiod`, `cni`, `ztunnel`; none of that is needed for one cluster.
