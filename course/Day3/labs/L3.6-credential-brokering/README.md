# L3.6 — Credential brokering at the egress gateway: Secret, then Actor JWT, then 401 → 201 → 403

**New 2026-11-27, updated 2026-12-13.** The six steps ran on the Platform on 2026-12-13 with kagent's own `EgressPolicy` (the first section below). The **course adapter that runs the book's own scripts against the Platform's Substrate is not built**, and nothing of the book-based sections further down was run on the Platform. The step results come from the book's own recorded run on its own cluster. Ukrainian: [README.uk.md](README.uk.md). Pins: ADR-0008 (kagent `v1.0.1`, fork `v1.0.1`, agentgateway `v1.8.1`).

Sits next to [L3.3](../L3.3-keycloak-authz/README.md) on purpose: L3.3 is **human** identity (a Keycloak JWT, validated by the course's agentgateway); L3.6 is **workload** identity (the Actor JWT, minted by Substrate and injected at the egress gateway). Time: about 45 min `inferred`.

## On the Platform, with kagent's own objects (ran 2026-12-13)

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder.

The book's scripts still need an adapter that is not built. But kagent `v1.0.1` has the same mechanism in its own `EgressPolicy`: `destinations[].authentication` with `secretKeyRef` or `actorJwt`. With the files in [`platform/`](platform/) the six steps run on the Platform as it is.

Prerequisites: the image of L3.2 where the cluster can pull it; then
```bash
kubectl create namespace l36
TOKEN=$(openssl rand -hex 16)
kubectl -n l36    create secret generic svc-token         --from-literal=MCP_AUTH_TOKEN="$TOKEN"
kubectl -n kagent create secret generic l36-publish-token --from-literal=token="$TOKEN"; unset TOKEN
kubectl apply -f platform/00-services.yaml -f platform/10-workbench.yaml     # put your image name in 00-services.yaml first
kubectl -n kagent wait --for=condition=Ready sandboxtemplate/l36-workbench --timeout=300s
K=../../../platform/bootstrap/kagent-cli.sh
ID=$($K sandbox create l36-workbench --request-id l36-$(date +%s) --name l36 | awk 'NR==2{print $1}')
call() { $K sandbox exec $ID -- python -c "$(cat platform/call.py)" $1 2>&1 | grep -v ^Process; }
```

| Step | Do | Seen |
|---|---|---|
| 1 | `call echo` (the policy does not name that host yet) | `no answer: … Name or service not known`: nothing leaves the sandbox |
| 2 | `call publish` (the policy names the host only) | `publish: HTTP 401 unauthorized`: the service got the word `placeholder` |
| 3 | `kubectl apply -f platform/20-policy-secret.yaml`, wait 10 s, `call publish` | `publish: HTTP 200`, in the same running sandbox |
| 4 | `kubectl apply -f platform/40-policy-missing-secret.yaml`, `call publish` | the template reports `EgressPoliciesApplied=False`, `InvalidEgressPolicy: … secrets "no-such-secret" not found`, and the host no longer resolves |
| 5 | `kubectl apply -f platform/30-policy-actor-jwt.yaml`, wait 10 s, `call echo` | `echo saw a JWT: {"iss": "https://idp.ate-system.svc", "sub": "actor/kagent/session-<id>", "aud": ["l36-echo"]} lifetime 600 s` |
| 6 | `$K sandbox suspend $ID`, `$K sandbox resume $ID`, `call publish` | `publish: HTTP 200` again |

What differs from the book's run: the Secret is in the policy's own namespace (no grant across namespaces, so no `403` of step 4 as the book has it); the service answers `200`, not `201`; the Actor here is a standalone sandbox, not an agent. The limits in "Limits you must teach" below were not re-checked on the Platform.

## Lab ID
`L3.6` is the next free ID in the Day 3 scheme; no folder is renumbered. L3.4 keeps the `EgressPolicy`/`SandboxTemplate` basics and the ADR-0013 rules. The OpenBao variant is bonus material, proposed as `L3.7`, and lives at the end of this README until someone builds it.

## Source and licence
`solo-io/substrate-book-src` (Apache-2.0), commit `e655c83` (read locally in `github/substrate-book-src`): `docs/credential-brokering-walkthrough.md` and `demo/policies/{1-allow,2-inject,4-assert}.yaml`. Learners clone the book at that commit; the course **references** these files by path. Copy a file only where the adapter cannot do the job, with a NOTICE. The book's `setup-kind.sh` is **never** run: it would build a second, imperative cluster. Michael Levan's repositories have no licence: cite only, copy nothing.

## What you prove
An Actor publishes a file to an internal service that needs a bearer token, and **never holds the token**. It sends `Authorization: placeholder`. The egress gateway swaps the value only if (1) the Actor's policy asks for it, (2) the Atespace was granted that Secret's namespace, (3) the request carries the header. A second header carries a Substrate-minted **Actor JWT** that the service verifies. The policy follows the Actor across Suspend and resume.

|  | Human identity (L3.3) | Workload identity (L3.6) |
|---|---|---|
| Token | Keycloak access token (`iss`, `aud`, `realm_access.roles`) | Actor JWT, `sub: actor/<atespace>/<name>` plus Atespace, name, UID |
| Issued by | Keycloak | Substrate's IdP, `https://idp.ate-system.svc` |
| Checked by | course agentgateway (JWKS, CEL per tool) | the destination service (ES256 signature, audience) |
| Where it is attached | the caller sends it | the egress gateway injects it into a header the Actor sent as `placeholder` |

**Honest framing of "one gateway".** Both identities meet on one request path built on agentgateway, but in two instances: L3.3 validates on the course's agentgateway (`agentgateway-system`); the credential and Actor JWT injection happens on Substrate's own egress gateway `atenet-egress` in `ate-system` (the same split as lecture section 1).

## What the adapter has to do (design, not built)
Spec from `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md` section 5.2. Until it exists, this lab is a read-and-compare exercise.
1. Point the book's scripts at the Platform's Substrate: a settable kube context instead of `kind-<name>`; drop the book's lock-file digest assertions or aim them at the Platform's lock file; a `kubectl-ate` that matches the installed fork.
2. **Platform repo values** (not the adapter): `credentialProvider.namespacePolicies` with `{atespace: book-workbench, allowedNamespaces: [workbench-secrets]}`; `atenetRouter.ingressAllowedSPIFFEIDs` including `spiffe://cluster.local/ns/book-workbench/sa/repo-workbench-webapp`.
3. Three images by digest (`BOOK_AGENT_IMAGE`, `BOOK_WEBAPP_IMAGE`, `BOOK_SOURCE_CONTROL_IMAGE`) built and published by the course; the book publishes none.
4. Cluster-scoped objects (a ClusterRole/Binding and a Role in `ate-system`) go into the Platform repo, not an imperative apply (ArgoCD self-heal).
5. Names: keep the book's (`book-workbench`, `workbench-secrets`) unless they collide.

## Walkthrough (book sections 0-8)
`kubectl ate ... -a book-workbench` commands and the `publish` helper are the book's; `publish` runs inside the book's workbench webapp. The policy YAML for each step is the matching file in `demo/policies/`.

| Step | What you do | Expected (book) | What it teaches |
|---|---|---|---|
| 0-2 | create an Actor, resume, fast-forward to the publish step | Actor `done`, note its UID | the UID you will match later |
| 3 | `publish` with **no policy** | `status: null`, DNS error `Name or service not known`; 0 log lines in `atenet-egress` | denied before it leaves the sandbox |
| 4 | policy with a hostname rule only (`1-allow.yaml`) | **401**, `Authorization header is not a bearer token`; the service saw the word `placeholder` | allowing a destination and granting a credential are separate decisions |
| 5 | add `replaceHeaders` with `credentialUri: ate-secret://k8s.io/default/workbench-secrets/git-token/token` (`2-inject.yaml`) | **201**, Actor still sees `placeholder`; service records `authenticatedAs: repo-workbench-bot` and the token fingerprint (match the first 16 hex of SHA-256 of the Secret) | three views of one request: Actor, service, gateway log |
| 6 | point the URI at a namespace the Atespace was **not granted** | **403**, body `actor egress policy denied`; reason only in the gateway log; service receives nothing new | the provider boundary: the grant decides, not whether the Secret exists |
| 7 | add a second header source `Actor-Assertion` with `actorJwt{audiences, expirationSeconds: 600}` (`4-assert.yaml`) | **201**, service shows `actor/book-workbench/<name>` with the same UID as step 2; without the header, nothing is injected; a placeholder not replaced gives **401** `Actor-Assertion rejected: malformed token` | workload identity, verified by the destination |
| 8 | Suspend sync, resume, publish again; then start a second Actor with no policy | **201**, same UID; second Actor gets the DNS error even on the same Worker | the policy belongs to the Actor, not the Worker |

`kubectl ate update egress-policy` needs the stored `uid` and `version`; the book deletes and recreates the policy. A new policy takes a few seconds to reach the DNS relay and the gateway: repeat `publish` if you get the DNS error right after a change.

The shape of the key rule (from `demo/policies/2-inject.yaml`, Apache-2.0, attribution to the book):
```yaml
rules:
- http:
    hostnames:
    - source-control.book-workbench.svc.cluster.local
    effects:
      replaceHeaders:
      - header: Authorization
        prefix: "Bearer "
        credentialUri: ate-secret://k8s.io/default/workbench-secrets/git-token/token
```

## Limits to say out loud
- **The grant is coarse.** `credentialProvider.namespacePolicies` says Atespace X may resolve Secrets in namespaces Y and Z: whole namespace, every key; subject is the Atespace, not the Actor; no TTL, expiry or revocation handle; loaded when the provider starts.
- **Three decisions gate one injected request**, none with a lifetime: who may write the policy (`ate-api-server`, OpenFGA roles), which Atespace may resolve which namespace (provider grant), and whether the provider may read the Secret (Kubernetes RBAC).
- **Caching.** In the book's measured run the gateway cached a resolved Secret for 300 s per Actor and URI, so rotation and revocation take up to five minutes; the minted Actor JWT is cached for two thirds of its life. The gateway keys the cache by Atespace and Actor **name**, not UID: a recreated Actor can inherit its predecessor's JWT.
- **Cleartext HTTP only.** HTTPS interception is not covered by the book's walkthrough. Compare with L3.3: the same hole on the kagent side (`RemoteMCPServer.tls` has `disableVerify` only).
- **Two API surfaces.** The book works on raw Substrate (`kubectl ate ... egress-policy`, rules with `hostnames` and `replaceHeaders`); kagent's `EgressPolicy` CRD (L3.4) uses `destinations[].origin`.

## Optional: rotate the token (book section 9)
Rotate the token in both Secrets without touching the Actors, then `publish` every 15 s. Book's measured run: the first two publishes still `201`, a `401` window of about 30 s, and `201` again about four minutes after rotation. Tie it to L3.3: an expiring Keycloak token for `agent-svc` has the same shape of failure.

## Failure signals (book Troubleshooting)
DNS error right after a policy change: wait and repeat. Unexpected 403: the Actor only sees `actor egress policy denied`; read `error=` in the matching `atenet-egress` log line. 403 "no credential provider configured": the gateway config lost its `credentialProviders`. 403 naming your Atespace on a granted namespace: the provider loads grants at start; check its Pod age. 503: provider or control plane unreachable (fail closed, retryable). "signing key unavailable": the service cannot reach or trust `https://idp.ate-system.svc`.

## Bonus (proposed L3.7, instructor demo): the OpenBao variant
Two brokers, `openbao` (the provider logs in with its own ServiceAccount, scopes paths per Atespace, names the Actor in a header OpenBao audits) and `openbao-actor` (logs in as the Actor with a Substrate-minted Actor JWT). Reference only: `docs/openbao-credential-walkthrough.md`, `demo/policies/openbao*`. Reasons it is not a required lab: the provider has no published image (built with `ko` from a sibling checkout `credprovider-openbao` at `64b76a2c`), OpenBao is a dev server (in-memory, root token `root`), `setup-openbao.sh` patches the egress gateway ConfigMap with an `awk` bridge that any later `helm upgrade` removes, which fights ArgoCD self-heal, and the Platform is already heavy. All `documented`; not run.

## Checkpoint
- [ ] You can say which of the three results (401, 201, 403) shows which decision: destination allowed, credential injected, grant refused.
- [ ] You can show that the Actor never held the token: its transcript shows `placeholder`, the service shows the fingerprint.
- [ ] You can tell the Keycloak JWT from the Actor JWT: who issues it, who checks it, where it attaches.
- [ ] You can state why a Suspend and resume does not lose the policy.
- [ ] You can name two limits of the grant (whole namespace, no TTL) and the cache.
