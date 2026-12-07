# L3.4 — EgressPolicy, SandboxTemplate and the sandbox CLI

**UNTESTED, updated 2026-11-27** — kagent `v1.0.1` (pin: ADR-0008, accepted 2026-11-27); fork `v1.0.1`. Runs on the Platform from Day 1; installs nothing (ADR-0001). Next lab on the same egress gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.md). Ukrainian: [README.uk.md](README.uk.md).

## Goal
Extension point 2 of 3: `SandboxTemplate` (an environment on Substrate), and the network rule that governs it, `EgressPolicy`. Default is deny: a standalone sandbox has no egress. Time: 45 min.

## Platform rules for egress (ADR-0013) and why
Two rules hold in the Platform repo, and this lab teaches the reason behind them:
1. **No `EgressPolicy` may allow `*`.** List explicit hostnames, as `10-egresspolicy-pypi.yaml` does.
2. **A NetworkPolicy blocks `169.254.169.254/32`** (the cloud metadata address) from every agent namespace.

**Why.** The kagent fork `kagent-dev/substrate v1.0.0` does not have the egress hardening that upstream `agent-substrate/substrate v1.0.1` added (`documented`, nightly 2026-11-20/21; `observed` as 0 hits of `resolved_address_filter` in the fork's `atenet-egress.yaml` against 2 in upstream v1.0.1). Upstream v1.0.1 makes the egress gateway refuse to dial loopback, link-local, unspecified or cloud-metadata addresses **after** DNS resolution (#3881). Before that fix, an actor with a `*` rule could reach the metadata server or Envoy's admin port through the gateway, by a hostname, Host header or SNI that resolves to such an address. Our pin runs the fork, so the Platform closes the gap itself instead of waiting. The gap is `inferred` from the missing filter; it was **not reproduced on a cluster** `[UNVERIFIED]`. Do not tell learners that "kagent v1.0.1 includes Substrate v1.0.1": it does not (the fork at `v1.1.0-alpha1` still lacks it too). <!-- pin:evidence -->

Teach it as an upstream fact plus a fork gap, not as something the course fixed. Two limits to say out loud:
- `ateworker` already drops link-local packets that leave the *sandbox* (`documented`, `network-egress.md`). The gap is about addresses the *gateway* resolves and dials itself. Whether a NetworkPolicy in the agent namespace covers that gateway-originated dial is `[UNVERIFIED]`: the gateway runs in `ate-system`, not in the agent namespace.
- Whether the Platform's CNI on kind enforces NetworkPolicy at all is `[UNVERIFIED]`.

Shape of the rule (a **sketch** `inferred`, not applied by this lab; the Platform repo owns the real manifest). NetworkPolicy has no "deny", so the block is an allow-all-except:
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: block-cloud-metadata}
spec:
  podSelector: {}
  policyTypes: [Egress]
  egress:
  - to:
    - ipBlock: {cidr: 0.0.0.0/0, except: [169.254.169.254/32]}
```
Caution: a policy that selects pods and lists `Egress` also cuts off everything not listed. The `0.0.0.0/0` entry keeps the other destinations open; DNS and Substrate callers must still work. Test on a throwaway namespace first.

**Checkpoint additions.** Open the Platform repo, find (a) a search that returns no `EgressPolicy` with `*` and (b) the NetworkPolicy for `169.254.169.254/32` in the agent namespace; write down which one you could not find.

## Known gaps checkpoints (ADR-0019)
Two probes that show the fork's real limits next to the ADR-0013 rules. **UNTESTED**: no probe was run; expected results come from `modules/ax-kagent-substrate-integration/PROPOSAL-2026-11-20.md` and are `inferred` or `[UNVERIFIED]`. No command is given because none has been run; write the command you used in your evidence table. The pool and gateway names on your install are `[UNVERIFIED]`.

**Probe 1: egress loopback.**
- Setup: a throwaway actor with an egress rule that allows one test hostname resolving to `127.0.0.1` (a public wildcard-DNS name; choose one and record it, `[UNVERIFIED]`). Use a `*` rule nowhere outside this probe (ADR-0013 forbids it in the Platform repo) and delete the actor afterwards. On kind there is no cloud metadata server, so loopback is the meaningful target.
- Upstream: Substrate `v1.0.1` refuses loopback, link-local and metadata addresses after DNS resolution (#3881; cherry-picked to release-1.0 as #3969). Expected: HTTP 403 with body `egress gateway does not connect to loopback, link-local or metadata addresses` (`documented` in the proposal).
- Fork `v1.0.0`: does **not** have #3881 or #3969 (`observed` 2026-11-27: fork tag `563df06` of 2026-11-06 predates #3881's merge on 2026-11-18; `resolved_address_filter` is absent at the tag and on fork `main` of 2026-11-23; no fork PR carries it, per `github/kagent.dev/substrate/`). Expected on the fork: the gateway does not refuse (`inferred`; this is the gap).
- Read the result: if the fork refuses, ADR-0013 is **extra protection**, not a gap fix, and the lecture sentence "the fork lacks the filter" must be corrected. If it does not refuse, ADR-0013 is the gap fix.

**Probe 2: resume timeout (upstream #3361).**
- Setup: oversubscribe the worker pool (the proposal points to backlog #72, `demos/parking`) and record the status a client gets when resume exceeds the budget.
- Upstream `v1.0.1`: `503 actor <ref> is still resuming, retry`. Fork `v1.0.0`: expected an empty 504 or gRPC `Unavailable` (`[UNVERIFIED]`).
- Why it is here: a client should retry on 503 with a message but cannot tell what an empty 504 means; the course's A2A client (L3.5) and the Suspend and resume demos (L1.5, L3.6) depend on this behaviour.

**Checkpoint.** Write down, for each probe: the status and body you got, the version of the fork you ran (chart version and `ateworker-gvisor` image tag), and whether it matched the expected result.

## Steps
1. `kubectl apply -f 20-sandboxtemplate.yaml`; wait for `Ready` (`kubectl -n kagent get sandboxtemplate py-tools -o yaml`). Golden snapshot preparation can take minutes; failures retry with backoff and report `ActorTemplateRetrying`.
2. `./sandbox-session.sh` walks through: create a sandbox, probe `https://pypi.org` (expect **blocked**), apply `10-egresspolicy-pypi.yaml` + `21-sandboxtemplate-with-egress.yaml`, create a second sandbox, probe again (expect `pypi status 200`), upload and read a file under `/data/workspace`, delete both.
3. `kubectl -n kagent get sandboxtemplate py-tools -o jsonpath='{.status.conditions[?(@.type=="EgressPoliciesApplied")]}'` — expect `True / Applied`. Break it: reference a missing policy name and read `EgressPolicyNotFound`.
4. For an Agent: apply `30-agent-with-egress.yaml` (egress is selected on the Agent, not on the template).
5. Optional: `11-egresspolicy-credential.yaml` shows header injection with a placeholder value.

## Language-specific templates (added 2026-11-27)

The Python template is one of three. Each pairs an image, pinned by digest, with exactly the origins that language's package manager needs. **UNTESTED**; digests resolved with `crane digest` on 2026-11-27 (tags move: re-resolve before use).

| Language | Files | Image | EgressPolicy origins |
|---|---|---|---|
| Python | `10-egresspolicy-pypi.yaml`, `21-sandboxtemplate-with-egress.yaml` | `python:3.13-slim` | `https://pypi.org`, `https://files.pythonhosted.org` |
| Go | `22-sandboxtemplate-go.yaml` | `golang:1.27.3` | `https://proxy.golang.org`, `https://sum.golang.org` (the `GOPROXY` and `GOSUMDB` defaults) |
| Java | `23-sandboxtemplate-java.yaml` | `eclipse-temurin:25-jdk` | `https://repo.maven.apache.org` (Maven Central) |

A private proxy or mirror replaces these origins. Whether a build needs further hosts is `[UNVERIFIED]`: add an origin only when a fetch fails, and never a `*` origin (ADR-0013).

## Checkpoint
- [ ] You saw the same probe fail, then succeed, and can name the object that changed (policy + template reference).
- [ ] You can state three limits: no IPs, no paths, wildcard = exactly one label; references are additive.
- [ ] You know the namespace is the sharing boundary for policies and their credentials.
- [ ] You can state both ADR-0013 rules and the one-sentence reason (the fork lacks upstream v1.0.1's post-resolution address filter; #3881/#3969 have not reached the fork, `observed` 2026-11-27).
- [ ] You recorded the result of the egress-loopback probe and the resume-timeout probe, or marked them not run.

## Evidence
| Claim | Label |
|---|---|
| EgressPolicy / SandboxTemplate fields and semantics | `observed` in `egress-policies.md`, `sandboxes.md`, v1alpha3 types |
| CLI commands and flags (`templates`, `create --request-id`, `exec`, `upload`, `download`, `delete`) | `observed` in `go/core/cli/internal/commands/sandbox` |
| Upstream #3881 (cherry-picked to release-1.0 as #3969) refuses loopback, link-local and metadata addresses | `documented` (research proposal 2026-11-20 and the 2026-11-27 scoping brief); #3969 not re-read here |
| Fork `v1.0.0` carries #3881/#3969 | No: `observed` 2026-11-27 (tag predates the merge; filter absent at the tag and on fork `main` of 2026-11-23) |
| Resume timeout returns 503 upstream `v1.0.1`, empty 504 or `Unavailable` on the fork | upstream `documented`; fork `[UNVERIFIED]` |
| Fork `v1.0.0` lacks the post-resolution address filter that upstream `v1.0.1` has | `observed` (grep of `atenet-egress.yaml`, 2026-11-20/21 research); behaviour on a cluster `[UNVERIFIED]` |
| A NetworkPolicy in the agent namespace stops the gateway's own dial to `169.254.169.254` | `[UNVERIFIED]` |
| `kagent-default` pool name and snapshot location equal chart defaults | `inferred`, `[UNVERIFIED]` on your install |
| `config.sandboxes.guestImage` is set by the Platform's kagent chart values (the Platform is installed through the chart, not `kagent install`, ADR-0002/0005) | `[UNVERIFIED]` |
| Python `urllib` trusts the injected MITM CA through `SSL_CERT_FILE` | `[UNVERIFIED]` |
