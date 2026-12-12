# Platform repo (seed of the course template)

One recorded run from scratch installed everything in the table below, signed the `learner` in to ArgoCD, the kagent UI and the agentgateway UI through Keycloak, and brought a test Agent to Ready: 44 checkpoints passed, none failed, one skipped. Not tested: the Codespace, a GitHub-hosted Platform repo. Two Platform components are not in this repo yet: agentevals and the CI runner.
Ukrainian: [README.uk.md](README.uk.md). Decisions: ADR-0002, ADR-0003, ADR-0004, ADR-0005, ADR-0008, ADR-0009.

This folder is what a learner's **Platform repo** contains. ArgoCD installs the Platform from it (the **Production install**). It becomes the course template repository once every Platform component is in it; until then it lives here.

## What it installs today

| Wave | Application | What it is |
|---|---|---|
| 0 | `namespaces`, `kagent-crds`, `substrate-crds`, `cnpg-operator`, `gateway-api-crds`, `agentgateway-crds`, `keycloak-operator` | namespaces, CRDs, operators |
| 1 | `substrate-bootstrap`, `sso-secrets` | a Job that creates Substrate's 5 CA pools, the JWT pool, `actor-id-ca-certs`, the `ate-api-authentication` ConfigMap and the RustFS credentials; a Job that creates the OIDC client secrets, the cookie secrets and the learner's password. Both only create what is missing |
| 2 | `substrate-podcert`, `postgres` | the pod-certificate controller; three CloudNativePG Clusters (`kagent-pg`, `substrate-pg`, `keycloak-pg`), the upstream setup SQL and the four connection Secrets |
| 3 | `trust-bundle-gate`, `keycloak` | waits until the three pod-certificate trust bundles are live; Keycloak and the realm `platform` (user `learner`, group `platform-admins`, one client per UI) |
| 4 | `substrate-atelet` | the node agent |
| 5 | `substrate` | the Substrate control plane, its gateways and RustFS (bucket `ate-snapshots`) |
| 6 | `kagent`, `agentgateway` | kagent with the WorkerPool `kagent-default`, the three default Harnesses and oauth2-proxy in front of its UI; the gateway controller |
| 7 | `agentgateway-routes`, `ingress` | the Gateway `agentgateway-proxy`, the backend `llm` with its route to the chosen model provider, and the agentgateway UI behind oauth2-proxy; the Gateway `platform-ingress` with one route per UI |

Before ArgoCD, `bootstrap.sh` installs **Gitea** in the cluster and pushes this working tree to it. ArgoCD reads the Platform repo from there, unless you set `PLATFORM_REPO_URL`.

**Not in this repo yet** (so not installed, and not tested): agentevals, the self-hosted CI runner, keycloak-config-cli, and image digests in the lock file (it pins chart versions and chart digests only). The S3 store is the RustFS that the `substrate` chart ships; Langfuse keeps its blobs there (bucket `langfuse`). The dev container for a Codespace is at the root of the learner repository (`.devcontainer/`).

## The way in: `http://<name>.localhost:8080`

kind maps port `8080` of your machine to the Gateway `platform-ingress`. A browser resolves any `*.localhost` name to your own machine, so there is nothing to add to `/etc/hosts` and no port-forward to keep running.

| Address | What | Login |
|---|---|---|
| `http://argocd.localhost:8080` | ArgoCD | **Log in via Keycloak** (ArgoCD's Dex asks Keycloak); `platform-admins` is ArgoCD admin |
| `http://kagent.localhost:8080` | kagent UI | Keycloak, through oauth2-proxy |
| `http://agentgateway.localhost:8080` | agentgateway admin UI | Keycloak, through oauth2-proxy |
| `http://langfuse.localhost:8080` | Langfuse: traces of every model and tool call | the button **Keycloak** on the login page (Langfuse asks Keycloak itself); the email `learner@platform.localhost` with the same password also works |
| `http://keycloak.localhost:8080` | Keycloak | the admin console uses the Secret `keycloak/keycloak-initial-admin` |
| `http://gitea.localhost:8080` | Gitea, the Platform repo | user `platform`, Secret `gitea/gitea-admin`; not on SSO |

One user for the four SSO logins: `learner`. The password is made in the cluster:

```bash
kubectl --context kind-platform get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d
```

Two things to know:

- **Pods cannot use the `.localhost` address.** Inside the cluster Keycloak is `http://keycloak-service.keycloak.svc:8080`. Tokens always carry the public issuer `http://keycloak.localhost:8080/realms/platform`; oauth2-proxy and Dex are configured with both addresses.
- **The kagent controller itself still accepts unauthenticated calls** (`config.server.auth.mode: insecure`). SSO protects the UI path only. Switching the controller to `trusted-proxy` and closing the direct path with a NetworkPolicy is a Day 3 step; it was not run, because the kagent CLI at `v1.0.1` has no way to send a token.

## Optional: install with a terminal UI

([record]). Not tested: typing a key into the form, a failing install, ctrl+c during an install, Linux, WSL, a Codespace.**

`bootstrap/bootstrap-tui.sh` is the same install with a screen in front of it. It asks for the cluster name, the default provider, a key (if none was found), the model, a model for every other provider whose key was found, and the number of workers, then runs `bootstrap.sh` with those choices, shows its output step by step, and lists the ArgoCD Applications until every one is Synced and Healthy.

```bash
./bootstrap/bootstrap-tui.sh            # or: task tui
./bootstrap/bootstrap-tui.sh --watch    # only watch a cluster that is already installing
```

- It needs Go (already a prerequisite) and a terminal. The first start downloads its modules and compiles it.
- It reads the same variables as `bootstrap.sh`: your shell first, then `.env` or `ENV_FILE`. It shows whether a key was found, never its value.
- It has no install logic of its own. In a script, a pipe or CI keep using `bootstrap.sh`; nothing about it changed.
- The Tailscale Add-on and the Claude Harness are not in the form: they turn on when their keys are found, as with `bootstrap.sh`.

## Optional: the Tailscale Add-on

(records: [2026-12-10], [2026-12-11]). Not tested: a second device, WSL, Linux, a Codespace. No Day needs it.

The Platform is reached on localhost only. The Tailscale Add-on gives a Service an address in your own tailnet, so your phone or a second machine can call your agents. It is off unless you turn it on.

1. In the Tailscale admin console: add `"tag:k8s-operator": []` and `"tag:k8s": ["tag:k8s-operator"]` to `tagOwners` in the policy file, turn on MagicDNS and HTTPS certificates, and make an OAuth client with the scopes **Devices Core** and **Auth Keys** (both write) and the tag `tag:k8s-operator`.
2. Put the client in `.env` (see `.env.example`) or in your shell:

   ```bash
   TS_OAUTH_CLIENT_ID=kAbCdEf12CNTRL
   TS_OAUTH_CLIENT_SECRET=tskey-client-kAbCdEf12CNTRL-AbCdEfGhIjKlMnOpQrStUvWxYz123456
   ```

3. Run `task up` (or `./bootstrap/bootstrap.sh`) again. It writes the Secret `tailscale/operator-oauth` and adds two Applications: `tailscale-operator` (wave 1) and `tailscale` (wave 8).
4. `task tailnet` prints the addresses, for example `https://agent-platform-course-kagent.<your-tailnet>.ts.net`.

What is exposed is the list `tailscale.expose` in `apps/values.yaml`. The default is one Service: the kagent controller API. Two things to know:

- **That API has no login.** Everyone your tailnet policy lets reach the device `agent-platform-course-kagent` can call your agents. Keep the tailnet your own, or narrow the policy.
- **The browser UIs are not exposed.** Their sign-in is bound to `http://<name>.localhost:8080`, so they stay on your own machine.

To turn the Add-on off, remove the two variables and run `task up` again; then delete the devices in the Tailscale admin console.

## Optional: more workers

The WorkerPool `kagent-default` has one worker. One worker runs one actor at a time, so one Session is awake at once and the others wait or stay suspended. Set `WORKERS` in `.env` or in your shell and run `task up` again:

```bash
WORKERS=3 task up
```

Measured on 2026-12-10 (macOS arm64, one run): an idle worker used 12 to 13 Mi, a worker with a running actor 72 Mi. The worker pods have no memory limit, so what an agent uses while it runs comes on top.

## Optional: the Claude Harness

([record]). Not tested: the Agent in the kagent UI, `CLAUDE_MODEL`, WSL, Linux, a Codespace. No Day needs it.**

The kagent chart installs the Harness `claude-default`, but an Agent on it does not start with the Platform's default model: the Claude Harness accepts only an Anthropic model (`Claude does not support ModelConfig provider "OpenAI"`). Give the Platform an Anthropic key and it adds what the Harness needs, whatever provider the other agents use:

```bash
ANTHROPIC_API_KEY=sk-ant-... task up     # or put the key in .env
```

| What is added | Where | Why |
|---|---|---|
| Secret `claude-secret` | `agentgateway-system`, written by `bootstrap.sh` | the only copy of the key |
| `AgentgatewayModel` `claude` | `agentgateway-system` | every model name that starts with `claude-` goes to Anthropic; the gateway serves `/v1/messages` for it |
| ModelConfig `claude-model-config` | `kagent` | provider `Anthropic`, base URL of the gateway, model `claude-haiku-5-5` (`CLAUDE_MODEL` changes it) |
| key `claude` of the Secret `agentgateway-virtual-keys` | `kagent` | the virtual key the Claude runtime shows the gateway (see "Virtual keys" below) |
| Agent `claude` | `kagent` | an agent on `claude-default` to chat with |

Try it: `task chat AGENT=claude TASK="Hi"`, or open the Agent `claude` in the kagent UI. For your own Agent on this Harness, set `harnessRef.name: claude-default` and `modelConfig.name: claude-model-config`.

## AgentBuilder: an agent that creates agents

([record]). Not tested: the kagent UI, a request it must refuse.

The Platform installs one Agent of its own, `agent-builder`. Tell it what agent you need; it draws the agent as a Mermaid diagram, writes the kagent objects, applies them, reports the conditions, and can read the new agent's traces in Langfuse.

```bash
task chat AGENT=agent-builder TASK="Create an agent named ns-reporter that can only list Kubernetes resources. Use the default model."
task chat AGENT=ns-reporter TASK="How many namespaces are there?"
task chat AGENT=agent-builder TASK="Find the last run of ns-reporter in Langfuse: which tool did it call, and what is the trace id?"
task chat AGENT=agent-builder TASK="Show me the traces of the kagent Session <id> in Langfuse, one line per turn."
```

| What it has | Why |
|---|---|
| a system prompt with a short kagent reference | the shapes of Agent, ModelConfig, RemoteMCPServer, AgentTemplate and EgressPolicy as this Platform uses them, and its rules |
| `kagent-tools`: read tools, `k8s_apply_manifest`, `k8s_patch_resource` | to look at the cluster and create the objects; no delete tool |
| `kagent-api-tools` | Sessions and checkpoints |
| `langfuse`: thirteen read tools | Langfuse's own MCP server (`/api/public/mcp`), through agentgateway like the others: the traces of a Session turn by turn, metrics, scores |
| `workflow-validator`: validate, dry run, reference | to build a workflow agent: it checks the document and runs each route offline before it applies anything, then sends a test turn |
| `argocd`: read Applications, sync one | to apply a commit at once and report the sync; as the Argo CD account `agents`, which may only read and sync |
| `gitea`: read a file or folder, write a file | with the Gitea in the cluster: to save an agent's file in the Platform repo |

It can change your cluster: the kagent tool server runs as cluster-admin, and the prompt (namespace `kagent`, kagent kinds only, never delete, never a secret in a manifest) is guidance to a model, not a permission. Turn it off with `agents.agentBuilder.enabled: false` in `apps/values.yaml`.

### Langfuse calls the same models

([record]): the connection is created and the gateway answers with its key. Not tested: a call from the Langfuse playground or an evaluator.

Langfuse has an LLM connection named `agentgateway` (Project settings, LLM connections): the Langfuse playground and LLM-as-a-judge evaluators call the Platform's models through the gateway, with Langfuse's own virtual key. It is made as code: a ConfigMap with the request and a Job that sends it to Langfuse's API after each sync (`components/agents/templates/langfuse-llm-connection.yaml`). The models are the default model and each extra provider's model. Turn it off with `agents.langfuseLlmConnection.enabled: false`.

### Your own agents through GitOps

([record]). Not tested: a Platform repo on GitHub.

Put one YAML file per agent in `components/agents/custom/` and push: ArgoCD applies every `*.yaml` file there, and removing a file removes the agent. `k8s-agent.yaml` is the example to copy; the [README in that folder](components/agents/custom/README.md) has the rules.

```bash
cp components/agents/custom/k8s-agent.yaml components/agents/custom/my-agent.yaml   # change metadata.name and the rest
task push                                                                           # or git push
task chat AGENT=my-agent TASK="Hi"
```

With the Gitea in the cluster, `agent-builder` can do the same for you: ask it to "save it in Git", and it commits the file to that folder through the Gitea MCP server (`gitea`, behind agentgateway like the other tool servers), syncs the Application `agents` through the Argo CD MCP server and tells you when the agent is Ready. `push-to-gitea.sh` copies such files into your working tree before it pushes, so your next push does not remove them.

### Demo Workflows

([record]). Not tested: WSL, Linux, a Codespace.

Two agents that are declarative graph workflows (`adk.declarative/v0.2`), with no Go code: `llm-router` (classify a message, then one of three answers) and `writer-critics` (a writer and three critics, until the draft is approved). Each is a file in `components/agents/workflows/`; add a file there for your own workflow. They run on the course's `workflow-agent` image ([course/harness/workflow-agent](../harness/workflow-agent/README.md)), a `byo` Harness named `workflow`.

```bash
task chat AGENT=llm-router TASK="What is a Kubernetes namespace?"
task chat AGENT=writer-critics TASK="Write two sentences about why agents need sandboxes."
```

Ask `agent-builder` for your own: "Create a workflow agent named ticket-triage: classify a support message as bug, billing or other, then route to one of three handlers." It validates the document with the workflow validator (the same image in its `mcp` mode, behind agentgateway) before it applies it.

Turn them off with `agents.demoWorkflow.enabled: false` in `apps/values.yaml`.

## Optional: the pi-go Harness

([record]): the Agent `pi-go` reached Ready and answered a turn. Not tested: the Agent using its MCP tools, WSL, Linux, a Codespace. No Day needs it.

[pi-go](https://github.com/dimetron/pi-go) is a coding agent with its own runtime. With `HARNESS_PI_GO=true` the Platform adds it as a fourth Harness (a `byo` image), and an Agent to chat with:

```bash
HARNESS_PI_GO=true task up     # or put it in .env; PI_GO_MODEL=<model> gives it another model than the default
task chat AGENT=pi-go TASK="Hi"
```

| What is added | Why |
|---|---|
| Harness `pi-go` | the pi-go image, by digest, on the worker pool `kagent-default` |
| AgentTemplate `pi-go` | its prompt, the default ModelConfig and the tool servers behind agentgateway |
| Agent `pi-go` | an agent from that template to chat with |
| EgressPolicies `pi-go-model-egress`, `pi-go-tools-egress`, `pi-go-devtools-egress`, `github-egress` | what the agent's sandbox may reach: its model and tools, developer-tool downloads, GitHub |

## Optional: GitHub MCP for agents

([record]): 49 tools discovered; the Agent `claude` and an Agent on `kagent-default` each called one. Not tested: an Agent on the pi-go Harness using it, a tool that writes, WSL, Linux, a Codespace.

With a GitHub token the Platform puts GitHub's hosted MCP server (`https://api.githubcopilot.com/mcp/`) behind agentgateway and gives it to its own agents:

```bash
GITHUB_TOKEN=github_pat_... task up     # or put the token in .env
```

| What is added | Where | Why |
|---|---|---|
| Secret `github-mcp-token` | `agentgateway-system`, written by `bootstrap.sh` | the only copy of the token; the gateway adds it to the call |
| `AgentgatewayBackend` `mcp-github` and `HTTPRoute` `mcp-github` | `agentgateway-system` | the route `/mcp/github` on the gateway's MCP listener |
| RemoteMCPServer `github` | `kagent` | the MCP server an Agent names under `tools`; it points at the gateway |
| tool `github` on the Agent `claude` and the AgentTemplate `pi-go` | `kagent` | the Platform's own agents get it without more work |

Use a fine-grained token with only the repositories and permissions the agents should have: every agent that lists the tool acts with this token.

For your own Agent, name the tool:

```yaml
spec:
  template:
    inline:
      tools:
        - mcp:
            server: { kind: RemoteMCPServer, name: github }
```

## agentgateway: every model and every MCP server

([record]): a call without a key is refused, an Agent on each Harness answered, and tool calls went through the gateway. Not tested: an upgrade of an existing cluster, WSL, Linux, a Codespace. The Day 1 and Day 3 labs still describe the gateway objects before this change.

One Gateway, `agentgateway-proxy`, stands between the agents and everything they call. It has two listeners:

| Listener | Address inside the cluster | What it serves |
|---|---|---|
| `llm` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1` | the models: `/v1/chat/completions`, `/v1/responses`, `/v1/messages`, `/v1/models` |
| `mcp` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local:8080/mcp/<name>` | the MCP servers: `kagent-tools`, `kagent-api`, `langfuse`, `argocd`, `workflow-validator`, `gitea` with the Gitea in the cluster, and `github` when it is on |

**Models.** Each model is an `AgentgatewayModel` object, and the gateway picks the provider by the model name in the request. The model `default` (annotation `platform/provider`) matches every name no other model claims and goes to the provider chosen at bootstrap. kagent always speaks the OpenAI chat API to the gateway. The gateway adds the provider key and forwards the call; for Anthropic and Gemini it also translates the request. The models are listed in the gateway UI (`http://agentgateway.localhost:8080/ui/`, Models).

**MCP servers.** An Agent names a RemoteMCPServer under `tools`: `kagent-tools` (Kubernetes, Helm, Argo and more), `kagent-api-tools`, `langfuse`, `argocd` (read Applications and sync them), `gitea`, `github`. Each one points at the gateway, which forwards to the real server. The kagent chart also creates `kagent-tool-server` and `kagent-api` with direct addresses; the Platform's own agents do not use them.

### Virtual keys

The gateway refuses every call without a key that it issued itself (HTTP 401). These virtual keys open the gateway only. The provider keys stay in the `llm-secret` Secrets and never leave the gateway's namespace.

| Secret | Namespace | What it holds |
|---|---|---|
| `virtual-keys` | `agentgateway-system` | what the gateway accepts: one entry per client (`default`, one per provider, `claude`, `mcp`) |
| `agentgateway-virtual-keys` | `kagent` | the clients' copies: `<client>` is the key, `<client>-bearer` is `Bearer <key>` |

Both are made inside the cluster by the `sso-secrets` Job and are never in Git. A ModelConfig names its key (`apiKeySecret: agentgateway-virtual-keys`, `apiKeySecretKey: default`), a RemoteMCPServer names `mcp-bearer` under `headersFrom`. kagent adds the key to the request outside the sandbox, so an agent's code never sees it. To call the gateway yourself:

```bash
KEY="$(kubectl get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 8081:80 &
curl -s http://127.0.0.1:8081/v1/models -H "Authorization: Bearer $KEY" | jq -r '.data[].id'
```

The two listeners have different ports on purpose: kagent gives an agent one credential per address (host and port), and the model key and the MCP key are different keys.

| Provider | `LLM_PROVIDER` | Key variable | Default model | Host |
|---|---|---|---|---|
| Ollama Cloud | `ollama` | `OLLAMA_API_KEY` | `gpt-oss:120b` | `ollama.com` |
| OpenAI | `openai` | `OPENAI_API_KEY` | `gpt-5.4-mini` | OpenAI's own |
| Anthropic | `anthropic` | `ANTHROPIC_API_KEY` | `claude-haiku-5-5` | Anthropic's own |
| Google AI Studio | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | Google's own |
| OpenRouter | `openrouter` | `OPENROUTER_API_KEY` | `openai/gpt-oss-120b` | `openrouter.ai`, path prefix `/api/v1` |

The table is `model.providers` in `apps/values.yaml`. Ollama Cloud has no free tier (the cheapest plan is $20 a month); the other four bill per use.

**Which provider is used.** `LLM_PROVIDER` picks one. Without it, `bootstrap.sh` takes the first key it finds, in the order of the table above: first in your shell, then in the env file (`ENV_FILE=/path/to/.env`, default `.env` in this folder; see `.env.example`; Git ignores it and `push-to-gitea.sh` leaves it out). `LLM_MODEL` overrides the default model. The key goes to the Secret `llm-secret` (key `Authorization`) in `agentgateway-system` and is never in Git. Without any key the Platform installs, but no agent can reach a model.

```bash
LLM_PROVIDER=gemini ./bootstrap/bootstrap.sh        # or: LLM_PROVIDER=gemini task up
LLM_PROVIDER=openai LLM_MODEL=gpt-5.4 ./bootstrap/bootstrap.sh
```

Another model of the same provider: set `LLM_MODEL` and run the bootstrap again (or change `model.name`, then `task push`). Another provider: run the bootstrap again with its key and `LLM_PROVIDER`.

Observed 2026-12-06 (Ollama Cloud): with the key, a test Agent answered with the codeword through the gateway (checkpoint `6-chat`); without a key the same request gets Ollama Cloud's `401 Unauthorized`. Tool calling and streaming were not tested.

Observed 2026-12-07 on the running kind cluster `platform` (macOS arm64), one short chat per provider through the gateway:

| Provider | Result |
|---|---|
| Ollama Cloud | HTTP 200, answered |
| Google AI Studio | HTTP 200, answered |
| OpenRouter | HTTP 200, answered |
| OpenAI | the route reached OpenAI; the test account had no credits (HTTP 429 `insufficient_quota`): an answer was **not** observed |
| Anthropic | the route reached Anthropic; the test key was invalid (HTTP 401 `invalid x-api-key`): an answer was **not** observed |

The default model IDs of OpenAI, Google and OpenRouter were seen in each provider's model list on 2026-12-07; `claude-haiku-5-5` was not checked. The full install test was not re-run after this change; its last run (50 PASS) used Ollama Cloud.

### More than one provider

([record]). Not tested: OpenAI, Gemini and OpenRouter as an extra provider, three or more providers at once.

Give `bootstrap.sh` more than one key and it keeps them all. The first key found (or `LLM_PROVIDER`) is the default provider, exactly as before. Every other provider with a key gets:

| Object | Name | Namespace |
|---|---|---|
| Secret with its key | `llm-secret-<provider>` | `agentgateway-system` |
| two `AgentgatewayModel` objects | `<provider>` (its default model, by name) and `<provider>-any` (any other of its models, asked for as `<provider>/<model>`) | `agentgateway-system` |
| ModelConfig with its own virtual key | `<provider>-model-config` | `kagent` |

An Agent chooses a provider with `modelConfig.name`, for example `gemini-model-config`. `LLM_EXTRA_PROVIDERS` narrows the list (`gemini,openai`, or `none`); `LLM_MODEL_<PROVIDER>` sets an extra provider's model. In the terminal UI the same choices are rows of the form.

## Layout

| Path | Content |
|---|---|
| `platform-lock.json` | the one lock file: kind, ArgoCD, Keycloak, chart versions and digests, helper images, `kubectl-ate` and kagent CLI checksums, the host port |
| `kind/` | the cluster config (Kubernetes 1.37, no feature gates, host port 8080) and the 1.35 fallback |
| `bootstrap/bootstrap.sh` | the only imperative steps: cluster, proxy ARP, ArgoCD and its SSO settings, Gitea, the provider key Secret, the root Application |
| `bootstrap/push-to-gitea.sh` | pushes the working tree to Gitea again after you change a file |
| `bootstrap/install-kubectl-ate.sh` | installs the pinned `kubectl-ate` on your machine, with a checksum |
| `bootstrap/install-kagent-cli.sh` | installs the pinned kagent CLI (checksum from the lock file) |
| `bootstrap/kagent-cli.sh` | runs one kagent CLI command through a port-forward to the kagent controller |
| `Taskfile.yml` | short names for the above: `task up`, `task status`, `task urls`, `task push`, `task test`; the kagent CLI (`task agents`, `task chat`, `task sessions`) and the pinned tool installs (`task install`). The repository root has a Taskfile that runs these from there |
| `apps/` | the app-of-apps: one ArgoCD `Application` per component, ordered by sync wave; versions come from the lock file |
| `components/` | what the Applications point at when it is not an upstream chart |

## Use it

```bash
# from this folder; tools: ../Day1/PREREQUISITES.md
export OPENAI_API_KEY=...            # or OLLAMA_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY; optional: without a key the Platform installs, but no agent can reach a model
# LLM_PROVIDER=gemini                # pick the provider when more than one key is set
./bootstrap/bootstrap.sh             # or: task up
kubectl --context kind-platform get applications -n argocd -w     # or: task watch
```

Change something and let ArgoCD apply it: edit a file, then `./bootstrap/push-to-gitea.sh` (or `task push`).

With your own Platform repo on GitHub: `PLATFORM_REPO_URL=https://github.com/<you>/<repo>.git ./bootstrap/bootstrap.sh`. Gitea is then not installed. A private repo needs a repository credential in ArgoCD first; that path was not run.

The whole install is checked by [`../Day1/labs/e2e/test-day1-install.sh`](../Day1/labs/e2e/test-day1-install.sh).

## Rules

- The provider key reaches the cluster from your shell (`llm-secret` in `agentgateway-system`). It is never in Git.
- Database passwords, OIDC client secrets, cookie secrets and the learner's password are made inside the cluster by Jobs. They are never in Git.
- Never delete the CA pool Secrets to "fix" a sync: every identity they signed stops working. Rotation is a Day 4 topic.
- The realm is created once. `KeycloakRealmImport` does not update an existing realm, so a later change to `components/keycloak/templates/realm.yaml` has no effect on a running Platform.
- Everything is plain http on `127.0.0.1`. Do not expose port 8080 to a network: the cookies are not marked Secure and there is no TLS.
- A version changes only in `platform-lock.json`, and only with a dated proposal (course pin rule).

## Sources reused

- Bootstrap steps: `solo-io/substrate-book-src` `scripts/setup-kind.sh` (Apache-2.0), rewritten as a Job.
- `components/postgres/files/kagent-setup.sql`: kagent `v1.0.1` `go/core/pkg/postgressetup/setup.sql` (Apache-2.0), unmodified.
- `components/postgres/files/substrate-setup.sql`: `kagent-dev/substrate` `v1.0.1` `pkg/postgressetup/setup.sql` (Apache-2.0), unmodified (unchanged since `v1.0.0`).
- Keycloak Operator: `keycloak/keycloak-k8s-resources` at `26.8.2`, used as a kustomize remote base.
- oauth2-proxy in front of the kagent UI: the subchart that the kagent chart `1.0.1` ships; settings follow kagent's `docs/architecture/oidc-proxy-authentication.md`.
