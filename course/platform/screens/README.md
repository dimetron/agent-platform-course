# The Platform on screen

> Українською: [README.uk.md](README.uk.md)

What the Platform looks like once it is installed: the UIs behind `http://<name>.localhost:8080` and the pods in a terminal. The screenshots are from one cluster on 2026-12-19, with the trace store Phoenix and the Istio Add-on on; yours will show other counts. Sign in as `learner` (`task urls password` prints the password).

## kagent: the dashboard

`http://kagent.localhost:8080`. Agents, model configurations, MCP servers and their tools, and the latest chat Sessions.

![kagent: the dashboard](kagent-main.png)

## kagent: the Agents

`http://kagent.localhost:8080/agents`. Every Agent of the Platform with its Harness and its status. `llm-router` and `triage-router` run on the `workflow` Harness, `pi-go` on its own.

![kagent: the Agents](kagent-agents.png)

## kagent: the MCP servers

`http://kagent.localhost:8080/mcp`. The RemoteMCPServers an Agent can name under `tools`, with the number of tools each one exposes.

![kagent: the MCP servers](kagent-mcp.png)

## kagent: Agent Substrate

`http://kagent.localhost:8080/substrate`. The worker pool, the actor templates with their golden snapshots, and how many workers are busy.

![kagent: Agent Substrate](substrate.png)

## agentgateway: the models

`http://agentgateway.localhost:8080/ui/llm/models`. The model routes of the gateway: one for each provider, and a default route.

![agentgateway: the models](agentgateway-models.png)

## agentgateway: the request log

`http://agentgateway.localhost:8080/ui/llm/logs`. Every model call that went through the gateway: model, prompt, duration, tokens and cost.

![agentgateway: the request log](agentgateway-logs.png)

## Phoenix: the traces

`http://phoenix.localhost:8080`, project `kagent`. The spans of the project `kagent`, with the counts, the cost and the mean score of each evaluator on the right.

![Phoenix: the traces](phoenix-traces.png)

## Phoenix: the evaluators

`http://phoenix.localhost:8080/evaluators`. The seven default evaluators of the Platform (four code evaluators and three LLM judges) and their queue.

![Phoenix: the evaluators](phoenix.png)

## Gitea: the Platform repo

`http://gitea.localhost:8080/platform/platform`. The Git repository inside the cluster that ArgoCD installs the Platform from. `task push` puts your working tree here.

![Gitea: the Platform repo](gitea.png)

## Kiali: the mesh (Istio Add-on)

`http://kiali.localhost:8080`. The traffic graph of the namespace `kagent`. Only with the optional Istio Add-on (`ISTIO=true`).

![Kiali: the mesh (Istio Add-on)](istio-kiali.png)

## k9s: the pods

`k9s --context kind-platform`. The pods of the Platform in a terminal. k9s is not part of the Platform; any Kubernetes client shows the same.

![k9s: the pods](k9s-pods.png)
