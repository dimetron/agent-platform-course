# L3.1 — Multi-provider routing and failover in agentgateway

Runs on the Platform from Day 1; installs nothing. Ukrainian: [README.uk.md](README.uk.md).

**What ran on 2026-12-13** (a cluster installed from scratch): part C, with two changes that `k8s/02-failover-backend.yaml` now has. The route is on its own path `/failover`, because on the Platform's listener `llm` the path `/v1/chat/completions` belongs to the models and an HTTPRoute there is never chosen; and no new Gateway is made (`k8s/00-gateway.yaml` is not used). With a wrong key for the first group: three calls answered `401` from OpenAI, the fourth and later answered `200` from Anthropic (`claude-haiku-5-5`) to the same OpenAI-format request. So `401` in `unhealthyCondition` evicts after `consecutiveFailures`, and the gateway translates between provider types. Not run: parts A and B (standalone), part D in the browser, step 7 of part C, `test.sh`.

**Recording:** [recording.gif](recording.gif) (part C, failover on the Platform), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape) on 2026-12-13, on a cluster installed from scratch. To record again: `vhs recording.tape` in this folder.

## Goal
One model endpoint for all agents; the gateway holds the provider keys, maps aliases to models and fails over when a provider is unhealthy. Time: 45 min.

## Part A — aliases (standalone)
1. `export OPENAI_API_KEY=... ANTHROPIC_API_KEY=...` (never in a file).
2. Start the binary: `agentgateway -f gateway-aliases.yaml` (listener `:4000`).
3. `./test.sh` step 1. Expect HTTP 200 and a completion containing `pong` for model `smart`. For Anthropic use model `anthropic/<model id>`; the prefix is stripped by a CEL expression.
4. Re-point `smart` to `provider: anthropic` in the file and restart: clients and kagent need no change. That is the point of an alias.

## Part B — failover (standalone, route form)
1. Stop the gateway; start `agentgateway -f gateway-failover.yaml`.
2. Run `test.sh` step 1: the primary (group 0) answers.
3. Restart with a wrong `OPENAI_API_KEY`. Call three or more times: the primary returns 401 (counted as unhealthy by the `unhealthyExpression`), is evicted for 60 s after 3 consecutive failures, then group 1 answers.

## Part C — failover in Kubernetes mode
1. agentgateway is already running from Day 1; do not install it again. Check it with the commands in [../README.md](../README.md) ("Nothing to install: check what Day 1 left running"). Only the `Gateway` object (`k8s/00-gateway.yaml`, step 3) is new. Provider keys reach the cluster as Secrets; with ArgoCD the Secret itself must not be committed.
2. `export OPENAI_API_KEY ANTHROPIC_API_KEY; ./k8s/01-secrets.sh`.
3. `kubectl apply -f k8s/00-gateway.yaml -f k8s/02-failover-backend.yaml`.
4. `kubectl -n agentgateway-system get agentgatewaybackend,agentgatewaypolicy,httproute` and read the `Accepted` conditions.
5. `kubectl -n agentgateway-system port-forward deployment/agentgateway-proxy 4000:80`, then `./test.sh`.
6. Replace `openai-secret` with a wrong value (command in `test.sh`) and repeat.
7. Point kagent at the gateway: `kubectl apply -f k8s/03-kagent-modelconfig.yaml`; create an Agent that uses `gateway-llm` and send one message.

## Part D — read the calls in the gateway's UI
The Platform's gateway keeps a request log: one record per model call. Two pages of its UI read it. In Kubernetes mode the menu does not link them, so open them by address (the Keycloak session from Day 1 is reused).

1. Open `http://agentgateway.localhost:8080/ui/llm/logs`. Find the calls of Part C: the 401 answers of the broken primary, then the 200 of the fallback. Each row has the status, the model, the provider, the duration and the tokens in and out. Open a row to read the prompt and the answer.
2. Filter by HTTP status to see only the failures. Count them: is it the `consecutiveFailures` of your policy?
3. Open `http://agentgateway.localhost:8080/ui/llm/analytics`. Group by provider, then by model: how many tokens did each one take in the last hour?
4. Find where the log lives: `kubectl -n agentgateway-system get cluster.postgresql.cnpg.io agentgateway-pg`. It is a PostgreSQL database on CloudNativePG, so the log is still there after the gateway's pod is replaced. The gateway gets the connection URI from the Secret `agentgateway-pg-app` as an environment variable; read `AgentgatewayParameters` `agentgateway-proxy` to see how.
5. Say what is missing. The Cost column is filled only for models the gateway has a price for. The log has the prompt and the answer of every call: who may open this page? The trace of the same call is in the trace store (Day 4).

Standalone (Parts A and B) shows the same two pages in the menu, under LLM, when the config file names a database (`config.database.url`).

## Checkpoint
- [ ] In the Logs page you can point at the last failed call of the primary and the first call the fallback answered.
- [ ] Alias `smart` answers through the gateway without a provider key in kagent.
- [ ] With the primary broken, the same request still succeeds; you can say which provider answered and why (eviction after N failures, for D seconds).
- [ ] `kubectl get modelconfig gateway-llm` shows the object accepted.
