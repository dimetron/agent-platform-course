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

## ArgoCD: the Applications

`http://argocd.localhost:8080/applications`. Every component of the Platform is one ArgoCD Application: where it comes from (a chart at its pinned version, or a folder of the Platform repo), its health and whether it matches Git.

![ArgoCD: the Applications](argocd.png)

## Gitea: the Platform repo

`http://gitea.localhost:8080/platform/platform`. The Git repository inside the cluster that ArgoCD installs the Platform from. `task push` puts your working tree here.

![Gitea: the Platform repo](gitea.png)

## Kiali: the mesh (Istio Add-on)

`http://kiali.localhost:8080`. The traffic graph of the namespace `kagent`. Only with the optional Istio Add-on (`ISTIO=true`).

![Kiali: the mesh (Istio Add-on)](istio-kiali.png)

## pi-bot: a chat with an Agent

pi-bot is a Client app on the desktop: it talks to the Platform from outside the cluster and is not part of it. Here the Agent `agent-builder` reports a workflow Agent it made: the file it saved in the Platform repo, the flow as a diagram, the Agent's conditions and a test turn. On the right, the Agent's Harness, model, tools and the chat's sandbox.

![pi-bot: a chat with an Agent](pi-bot.png)

## k9s: the pods

`k9s --context kind-platform`. The pods of the Platform in a terminal. k9s is not part of the Platform; any Kubernetes client shows the same.

![k9s: the pods](k9s-pods.png)
