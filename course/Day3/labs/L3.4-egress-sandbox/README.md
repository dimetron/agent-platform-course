# L3.4 — EgressPolicy, SandboxTemplate and the sandbox CLI

Runs on the Platform from Day 1; installs nothing. Next lab on the same egress gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.md). Ukrainian: [README.uk.md](README.uk.md).

**What ran on 2026-12-13** (a cluster installed from scratch). First a defect: `SandboxTemplate` `py-tools` stayed not Ready, "sandbox workload and guest images must be pinned by sha256 digest", because the kagent chart leaves `config.sandboxes.guestImage` empty. The Platform now sets it (`images.sandboxGuest` in the lock file); with it the template was Ready in about a minute. Then, with the kagent CLI: a sandbox from `20-sandboxtemplate.yaml` could not reach `https://pypi.org` (the probe exited 1); after `10-egresspolicy-pypi.yaml` and `21-sandboxtemplate-with-egress.yaml` a new sandbox printed `pypi status 200`; a file upload wrote 22 bytes. No `EgressPolicy` had a `*`. `kagent sandbox create` prints a table whose first column is the ID. Not run: `sandbox-session.sh` as a script (it asks for the IDs), the credential policy `11`, the Go and Java templates, the two known-gaps probes.

**Recording:** [recording.gif](recording.gif) (blocked, then allowed by an `EgressPolicy`), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape) on 2026-12-13, on a cluster installed from scratch. To record again: `vhs recording.tape` in this folder.

## Goal
Extension point 2 of 3: `SandboxTemplate` (an environment on Substrate), and the network rule that governs it, `EgressPolicy`. Default is deny: a standalone sandbox has no egress. Time: 45 min.

## Platform rules for egress and why
Two rules hold in the Platform repo, and this lab teaches the reason behind them:
1. **No `EgressPolicy` may allow `*`.** List explicit hostnames, as `10-egresspolicy-pypi.yaml` does.
2. **A NetworkPolicy blocks `169.254.169.254/32`** (the cloud metadata address) from every agent namespace.

**Why.** The kagent fork `kagent-dev/substrate v1.0.0` does not have the egress hardening that upstream `agent-substrate/substrate v1.0.1` added. Upstream v1.0.1 makes the egress gateway refuse to dial loopback, link-local, unspecified or cloud-metadata addresses **after** DNS resolution (#3881). Before that fix, an actor with a `*` rule could reach the metadata server or Envoy's admin port through the gateway, by a hostname, Host header or SNI that resolves to such an address. Our pin runs the fork, so the Platform closes the gap itself instead of waiting. Do not tell learners that "kagent v1.0.1 includes Substrate v1.0.1": it does not (the fork at `v1.1.0-alpha1` still lacks it too). <!-- pin:evidence -->

Teach it as an upstream fact plus a fork gap, not as something the course fixed. Two limits to say out loud:
- `ateworker` already drops link-local packets that leave the *sandbox*. The gap is about addresses the *gateway* resolves and dials itself.

Shape of the rule (the Platform repo owns the real manifest). NetworkPolicy has no "deny", so the block is an allow-all-except:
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

## Known gaps checkpoints
Two probes that show the fork's real limits next to the ADR-0013 rules. No command is given because none has been run; write the command you used in your evidence table.

**Probe 1: egress loopback.**
- Setup: a throwaway actor with an egress rule that allows one test hostname resolving to `127.0.0.1` (a public wildcard-DNS name). Use a `*` rule nowhere outside this probe and delete the actor afterwards. On kind there is no cloud metadata server, so loopback is the meaningful target.
- Upstream: Substrate `v1.0.1` refuses loopback, link-local and metadata addresses after DNS resolution (#3881; cherry-picked to release-1.0 as #3969). Expected: HTTP 403 with body `egress gateway does not connect to loopback, link-local or metadata addresses`.
- Fork `v1.0.0`: does **not** have #3881 or #3969 (`resolved_address_filter` is absent at the tag and on fork `main` of 2026-11-23; no fork PR carries it, per `github/kagent.dev/substrate/`). Expected on the fork: the gateway does not refuse (this is the gap).
- Read the result: if the fork refuses, ADR-0013 is **extra protection**, not a gap fix, and the lecture sentence "the fork lacks the filter" must be corrected. If it does not refuse, ADR-0013 is the gap fix.
- **Ran again 2026-12-27 on the fork `v1.0.1`** (a `SandboxTemplate` with an `EgressPolicy` for `http://localtest.me` and `http://169.254.169.254.nip.io`; a stand-in server on the node at `169.254.169.254:80`). From the sandbox: `http://localtest.me/` → `HTTP 405 invalid gRPC request method "GET"`, so the gateway still does **not** refuse a host that resolves to loopback (a `503 backend not allowed` that was reported for this probe did not show). `http://169.254.169.254.nip.io/` and the bare address → `No route to host`: the sandbox has no route to the link-local range, the stand-in server was not reached. A host outside the policy → `Name or service not known`. A plain pod of the namespace `kagent` did reach the stand-in server (`METADATA-REACHED`) until the NetworkPolicy `no-cloud-metadata` was applied; after it the call timed out. So the ADR-0013 NetworkPolicy matters for the ordinary pods, and the missing filter matters for loopback.

**Probe 2: resume timeout (upstream #3361).Ran 2026-12-14 on the Platform, with a pool of one worker** (a throwaway `WorkerPool` and `SandboxTemplate`; one worker takes 12 Actors of 1 CPU). With 12 sandboxes running, a 13th `sandbox create` failed in under a second with `rpc error: code = Unavailable desc = Sandbox operation failed`. A suspended sandbox whose place was taken failed to resume the same way; it stayed `RUNTIME_STATE_SUSPENDED` with the operation `RUNTIME_OPERATION_RESUME` and the note "Runtime operation is pending; retry the lifecycle request". After a place was freed it did not resume by itself within 60 s; a second `sandbox resume` succeeded at once. So on the fork a client sees `Unavailable` and must retry. What this is not: a resume that starts and exceeds its time budget (the case of #3361), and the HTTP status an A2A client gets, were not seen.
- Setup: oversubscribe the worker pool (the proposal points to backlog #72, `demos/parking`) and record the status a client gets when resume exceeds the budget.
- Upstream `v1.0.1`: `503 actor <ref> is still resuming, retry`. Fork `v1.0.0`: expected an empty 504 or gRPC `Unavailable`.
- Why it is here: a client should retry on 503 with a message but cannot tell what an empty 504 means; the course's A2A client (L3.5) and the Suspend and resume demos (L1.5, L3.6) depend on this behaviour.

**Checkpoint.** Write down, for each probe: the status and body you got, the version of the fork you ran (chart version and `ateworker-gvisor` image tag), and whether it matched the expected result.

## Steps
1. `kubectl apply -f 20-sandboxtemplate.yaml`; wait for `Ready` (`kubectl -n kagent get sandboxtemplate py-tools -o yaml`). Golden snapshot preparation can take minutes; failures retry with backoff and report `ActorTemplateRetrying`.
2. `./sandbox-session.sh` walks through: create a sandbox, probe `https://pypi.org` (expect **blocked**), apply `10-egresspolicy-pypi.yaml` + `21-sandboxtemplate-with-egress.yaml`, create a second sandbox, probe again (expect `pypi status 200`), upload and read a file under `/data/workspace`, delete both.
3. `kubectl -n kagent get sandboxtemplate py-tools -o jsonpath='{.status.conditions[?(@.type=="EgressPoliciesApplied")]}'` — expect `True / Applied`. Break it: reference a missing policy name and read `EgressPolicyNotFound`.
4. For an Agent: apply `30-agent-with-egress.yaml` (egress is selected on the Agent, not on the template).
5. Optional: `11-egresspolicy-credential.yaml` shows header injection with a placeholder value.

## Language-specific templates (added 2026-11-27)

The Python template is one of three. Each pairs an image, pinned by digest, with exactly the origins that language's package manager needs.

| Language | Files | Image | EgressPolicy origins |
|---|---|---|---|
| Python | `10-egresspolicy-pypi.yaml`, `21-sandboxtemplate-with-egress.yaml` | `python:3.13-slim` | `https://pypi.org`, `https://files.pythonhosted.org` |
| Go | `22-sandboxtemplate-go.yaml` | `golang:1.27.5` | `https://proxy.golang.org`, `https://sum.golang.org` (the `GOPROXY` and `GOSUMDB` defaults) |
| Java | `23-sandboxtemplate-java.yaml` | `eclipse-temurin:25-jdk` | `https://repo.maven.apache.org` (Maven Central) |

A private proxy or mirror replaces these origins.

## Checkpoint
- [ ] You saw the same probe fail, then succeed, and can name the object that changed (policy + template reference).
- [ ] You can state three limits: no IPs, no paths, wildcard = exactly one label; references are additive.
- [ ] You know the namespace is the sharing boundary for policies and their credentials.
- [ ] You can state both ADR-0013 rules and the one-sentence reason (the fork lacks upstream v1.0.1's post-resolution address filter).
- [ ] You recorded the result of the egress-loopback probe and the resume-timeout probe, or marked them not run.
