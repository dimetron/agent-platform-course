name: agentgateway-platform
description: Install, configure or debug agentgateway in the Platform under course/platform (the gateway-api-crds, agentgateway-crds, agentgateway, agentgateway-routes and ingress ArgoCD Applications). Use when changing the model provider or route, the provider key, the tracing policy, the admin UI behind oauth2-proxy, the browser entry point http://<name>.localhost:8080, or when adding a route for a new UI.

# agentgateway in the Platform

For testing routes, MCP and policies in a lab use `course-lab-testing` (`references/agentgateway.md`); this skill is the install. Fields of agentgateway CRDs that this repo does not use are not described here: read the CRD (`kubectl explain`) or the chart at the version in `platform-lock.json`.

Pin since 2026-12-07: agentgateway `v1.8.1` and Gateway API `v1.7.0`. Status: `observed` on 2026-12-06 with agentgateway `v1.7.0` and Gateway API `v1.6.0`: both Gateways Programmed, the backend Accepted, one model call to Ollama Cloud, three browser sign-ins. On the new pins, `observed` 2026-12-07: install test PASS 51, the model call and the gateway span in Langfuse. CRD field paths and examples quoted below were read at `v1.7.0`. `AGENTS.md` wins on pins.

## How it is installed here

Files: `course/platform/apps/templates/wave0-foundations.yaml`, `wave6-kagent-gateway.yaml`, `apps/values.yaml` (`model`), `components/gateway-api/`, `components/agentgateway/`, `components/ingress/`, `components/observability/templates/referencegrant.yaml`, `bootstrap/bootstrap.sh` (the key), `kind/kind-config.yaml` (the host port).

| Wave | Application | What it does |
|---|---|---|
| 0 | `gateway-api-crds` | kustomize remote base: the Gateway API standard-channel `standard-install.yaml` at the tag in `components/gateway-api/kustomization.yaml`. Prune off, `Delete=false` |
| 0 | `agentgateway-crds` | chart `charts.agentgatewayCrds`, prune off, `Delete=false` |
| 6 | `agentgateway` | chart `charts.agentgateway`, release `agentgateway`, namespace `agentgateway-system`, no values: the controller and the GatewayClass `agentgateway` |
| 7 | `agentgateway-routes` | `components/agentgateway`: the model Gateway, backend, route, tracing policy and the admin UI |
| 7 | `ingress` | `components/ingress`: the browser Gateway and one HTTPRoute per UI |

Two Gateways on one controller:

| Gateway | Faces | Details |
|---|---|---|
| `agentgateway-proxy` (port 80, routes from the same namespace) | the model provider | `AgentgatewayBackend` `llm` (one provider), `HTTPRoute` `model` for `/v1/chat/completions` and `/v1/responses`. Agents call `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1` |
| `platform-ingress` (port `access.hostPort`, hostname `*.localhost`, routes from all namespaces) | the learner's browser | Service `platform-ingress-nodeport` (NodePort `access.nodePort`), which kind maps to `127.0.0.1:8080`. Routes: `argocd`, `keycloak`, `kagent` (to oauth2-proxy), `langfuse`, `agentgateway` (to oauth2-proxy), and `gitea` when `localGitea` is true |

**Model provider.** `apps/values.yaml` has `model.providers` (`ollama`, `openai`, `anthropic`, `gemini`, `openrouter`), each with a backend `type` (`openai`, `anthropic`, `gemini`), an optional `host` and `pathPrefix`, and a default model. `bootstrap.sh` picks `model.provider` from the first key it finds (`OLLAMA_API_KEY`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `OPENROUTER_API_KEY`, or `LLM_PROVIDER` to choose) and writes it to the Secret `agentgateway-system/llm-secret`, key `Authorization`. The backend reads it with `policies.auth.secretRef`. A provider with a `host` gets `port: 443` and `tls.sni` of that host.

**Tracing.** `AgentgatewayPolicy` `tracing` on `agentgateway-proxy`: gRPC to the Service `otel-opentelemetry-collector` in `observability`, port 4317, `randomSampling: "true"`. The cross-namespace reference is allowed by the `ReferenceGrant` `tracing-from-agentgateway` in `observability`.

**Admin UI.** `AgentgatewayParameters` `agentgateway-proxy` sets `rawConfig.config.adminAddr: "0.0.0.0:15000"`; Service `agentgateway-admin`; a NetworkPolicy admits any pod on port 80 and only `agentgateway-ui-oauth2-proxy` on 15000; the oauth2-proxy Deployment (image `images.oauth2Proxy`) signs the learner in at Keycloak with the Secret `agentgateway-ui-oauth2-proxy`.

## Rules that bite

1. **The gateway holds the key; nothing else does.** Not Git, not the ModelConfig. To change the key or the provider, run `bootstrap.sh` again with the new variable; it rewrites the Secret and the root Application's `model.provider`.
2. **One default provider, and extra providers beside it.** `llm` and the route `model` (`/v1/...`) serve `model.provider`. Each enabled entry of `model.extra` (set by `bootstrap.sh` when it finds more keys; `LLM_EXTRA_PROVIDERS`, `LLM_MODEL_<PROVIDER>`) renders `templates/extra-providers.yaml`: backend `llm-<provider>` with Secret `llm-secret-<provider>`, HTTPRoute `model-<provider>` for `/<provider>/v1/chat/completions` and `/responses`, and the ModelConfig `<provider>-model-config` in `kagent` with `baseUrl` `…/<provider>/v1`. No URL rewrite is needed: the gateway recognises the API by the end of the path. The default provider is skipped even when it is listed. Failover between providers (Day 3, the capstone) is not built. The Claude Harness is separate: with `claude.enabled` (set from `harnesses.claude.enabled`) `templates/claude.yaml` adds the backend `claude` (type `anthropic`, Secret `claude-secret`, `policies.ai.routes` mapping `/v1/messages` to `Messages` and `/v1/messages/count_tokens` to `AnthropicTokenCount`) and the HTTPRoute `claude` for `/v1/messages`. Without the `routes` map every path is treated as chat completions. See `kagent-platform`.
3. **`host` and `pathPrefix` have no default in the component** (`components/agentgateway/values.yaml`): a default would leak into providers that use their own endpoint. Set them per provider in `apps/values.yaml` only.
4. **Ollama Cloud and OpenRouter are `type: openai` with another host.** They speak the OpenAI API; do not invent a provider type.
5. **A route for a new UI goes in `components/ingress/values.yaml` (`routes`)**, not in a new Gateway. The HTTPRoute is created in the Service's own namespace, so that namespace must exist and the `ingress` Application needs no ReferenceGrant.
6. **`*.localhost` is for the browser only**. Pods call Services. oauth2-proxy therefore runs with `--skip-oidc-discovery` and names the public login URL and the Service token and key URLs separately.
7. **The admin UI has no login of its own and listens on localhost by default.** Opening it to the pod network is safe only with the NetworkPolicy beside it; keep both in the same file. The UI is read-only in this mode.
8. **The Gateway API version is written in two places:** `components/gateway-api/kustomization.yaml` and `gatewayApi.version` in the lock file. kustomize cannot read the lock file; change both together.
9. **A cross-namespace `backendRef` needs a ReferenceGrant in the target namespace.** The tracing policy is the one case today.
10. **Two Platform clusters cannot run on one machine:** both need host port 8080, and the port is part of every issuer and redirect URL.

## Known failures

- **Model call returns the provider's own 401:** the route, host and TLS work, the key is wrong or missing. Check `llm-secret` exists; never print it.
- **`AgentgatewayBackend llm` not Accepted**: `model.type` is not a provider type the pinned CRD knows. Read the condition's message: `kubectl describe agentgatewaybackend llm -n agentgateway-system`.
- **`http://<name>.localhost:8080` refuses the connection:** `platform-ingress` is not Programmed, or the kind cluster was created without the port mapping (`kind/kind-config.yaml`), or another process holds 8080.
- **`agentgateway.localhost` login loop:** Secret `agentgateway-ui-oauth2-proxy` missing or the realm client secret changed (`keycloak-sso`).
- **No gateway span in Langfuse:** policy `tracing` not Accepted (ReferenceGrant missing, wrong Service name) or the collector is down (`otel-collector`).

## How to verify

Read-only, from the install test (steps 5, 5b, 5c):

```sh
C="--context kind-platform"
kubectl $C -n argocd get applications.argoproj.io gateway-api-crds agentgateway-crds agentgateway agentgateway-routes ingress
kubectl $C -n agentgateway-system wait --for=condition=Programmed gateway/agentgateway-proxy gateway/platform-ingress --timeout=180s
kubectl $C -n agentgateway-system wait --for=condition=Accepted agentgatewaybackend/llm --timeout=60s
kubectl $C -n agentgateway-system get agentgatewaypolicy tracing -o jsonpath='{.status.ancestors[0].conditions[?(@.type=="Accepted")].status}{"\n"}'
kubectl $C get httproute -A
kubectl $C -n agentgateway-system get secret llm-secret -o jsonpath='{.metadata.name}{"\n"}'     # exists; do not read .data
curl -s -o /dev/null -w '%{http_code}\n' --max-time 10 http://keycloak.localhost:8080/realms/platform/.well-known/openid-configuration
```

Render without a cluster: `helm template t course/platform/components/agentgateway --set oauth2ProxyImage=x` and `helm template t course/platform/components/ingress`. A change is `TESTED` only after `task test` and a dated record in `research/dry-runs/` (`course-lab-testing`).
