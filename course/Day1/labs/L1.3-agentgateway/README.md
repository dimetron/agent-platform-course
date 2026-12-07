# L1.3 — agentgateway in front of OpenAI (the Platform's gateway)

**Status: UNTESTED, updated 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md).

> **Role changed.** In the Production install, agentgateway `v1.8.1` is a Platform component that ArgoCD installs from your Platform repo (ADR-0002). **Part B** therefore becomes "verify what ArgoCD installed". The imperative `kubernetes/install.sh` on disk is the 2026-11-15 way to install it by hand; it is superseded for the Production install and kept only for the Simple-install fallback cluster (`inferred`). **Part A (standalone)** is unchanged and works on any machine with Docker; it is a side exercise. Chart and binary sources remain `[UNVERIFIED]`. Egress rule for later labs: no `EgressPolicy` with `*`, and `169.254.169.254/32` is blocked (ADR-0013).

> **Update 2026-12-07.** The Platform's gateway already has one `AgentgatewayBackend` named `llm`, for the model provider chosen at bootstrap (Ollama Cloud, OpenAI, Anthropic, Google AI Studio or OpenRouter; [Platform README](../../../platform/README.md)), and the Secret `llm-secret`. Superseded in this lab: every place that says OpenAI is the only provider, the backend and Secret names in Part B (the Platform has `llm` and `llm-secret`, not `openai-secret`; the fallback `kubernetes/install.sh` still creates `openai-secret`). Read "OpenAI" as "the provider you chose". Part A (standalone) is unchanged. The rest of the text is not rewritten.

## Goal
One place that holds the provider key and receives all model traffic. Two ways to run the same idea: **standalone** (a single binary and a config file) and **Kubernetes mode** (Gateway API + `AgentgatewayBackend`).

## Part A — standalone (needs only a key)
1. `export OPENAI_API_KEY=...`
2. Get the `v1.7.0` binary. Both routes are [UNVERIFIED]: (a) the v1.7.0 GitHub release asset for your OS/arch, (b) the container image `cr.agentgateway.dev/agentgateway:v1.7.0` (the registry host is observed; the tag and entrypoint are not). Set `AGW_BIN` to the binary.
3. Read [standalone/config.yaml](standalone/config.yaml): `llm.port: 4000`, one model entry with `provider: openAI` and `apiKey: $OPENAI_API_KEY`.
4. Start: `standalone/run-gateway.sh` (flag spelling [UNVERIFIED]; see `--help`).
5. In a second terminal: `standalone/test.sh`. The client sends **no** key.

Expected output (inferred): one short greeting from the model. Container variant (unverified): `docker run --rm -p 4000:4000 -e OPENAI_API_KEY -v "$PWD/standalone:/cfg" cr.agentgateway.dev/agentgateway:v1.7.0 -f /cfg/config.yaml`.

## Part B — Kubernetes mode (the Platform's gateway; needs L1.1)
0. Production install: the gateway, Gateway, `AgentgatewayBackend` and `HTTPRoute` come from your Platform repo. Check them with step 2 below; where the provider key Secret comes from (values file or external secret, never a command line) is `[UNVERIFIED]`. Steps 1 and 3 apply on the Simple-install fallback only (step 1) or on both (step 3).
1. Fallback cluster only: `kubernetes/install.sh`: Gateway API CRDs, Helm charts `agentgateway-crds` and `agentgateway` at `v1.7.0`, a Secret `openai-secret`, then [kubernetes/gateway.yaml](kubernetes/gateway.yaml) (Gateway + `AgentgatewayBackend` + `HTTPRoute`).
2. `kubectl get gateway,httproute,agentgatewaybackend -n agentgateway-system`
3. `kubernetes/test.sh` (port-forward + curl).

## Checkpoint
A `curl` without an API key returns a chat completion, through the gateway (A or B). Show the request line and the first line of the reply.

## Troubleshooting
| Symptom | Fix |
|---|---|
| 401 / "incorrect API key" | Key not exported in the gateway's shell (A) or Secret key not named `Authorization` (B) |
| 404 | Path must be `/v1/chat/completions`; B route only matches `/v1/chat/completions` and `/v1/responses` |
| Backend rejected: `secretRef` unknown | v1.7.0 fixture uses `policies.auth.key`; see the [UNVERIFIED] note in `gateway.yaml` and inspect `kubectl explain agentgatewaybackend.spec.policies.auth` |
| Loopback / link-local destination refused | v1.7.0 breaking change for dynamic backends; use a DNS name, not 127.0.0.1 |
| Service `agentgateway-proxy` not found | The Service name is assumed to equal the Gateway name; run `kubectl get svc -n agentgateway-system` |
| Standalone gateway not reachable from the kind actor | Expected: it listens on your host. Use Part B for L1.4 |

## Evidence
| Item | Status |
|---|---|
| `llm.port`, `llm.models[]`, `provider: openAI`, `params.apiKey: $OPENAI_API_KEY` | observed (`examples/llm-basic/config.yaml` @ v1.7.0) |
| Charts `agentgateway-crds` / `agentgateway`, CRD kinds | observed (`controller/install/helm`) |
| `oci://cr.agentgateway.dev/charts/...` at version `v1.7.0` | [UNVERIFIED] |
| `AgentgatewayBackend` + `HTTPRoute` shape | observed (e2e `aibackend/setup.yaml` @ v1.7.0), auth field [UNVERIFIED] |
| Gateway API CRD version 1.6.0 | [UNVERIFIED] for v1.7.0 |
| Standalone binary acquisition and flags | [UNVERIFIED] |
| Any request sent | not run: UNTESTED |
