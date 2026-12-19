# Platform на екрані

> Переклад з [README.md](README.md) (джерело — англійська).

Як виглядає Platform після встановлення: UI за адресами `http://<name>.localhost:8080` і pods у терміналі. Знімки зроблено на одному кластері 2026-12-19, зі сховищем trace Phoenix і ввімкненим Istio Add-on; у вас числа будуть інші. Увійдіть як `learner` (`task urls password` друкує пароль).

## kagent: дашборд

`http://kagent.localhost:8080`. Агенти, конфігурації моделей, MCP-сервери з їхніми tools і останні Sessions.

![kagent: дашборд](kagent-main.png)

## kagent: агенти

`http://kagent.localhost:8080/agents`. Усі агенти Platform, їхні Harness і статус. `llm-router` і `triage-router` працюють на Harness `workflow`, `pi-go` — на власному.

![kagent: агенти](kagent-agents.png)

## kagent: MCP-сервери

`http://kagent.localhost:8080/mcp`. RemoteMCPServers, які агент може назвати в `tools`, і кількість tools у кожному.

![kagent: MCP-сервери](kagent-mcp.png)

## kagent: Agent Substrate

`http://kagent.localhost:8080/substrate`. Worker pool, actor templates з їхніми golden snapshots і кількість зайнятих workers.

![kagent: Agent Substrate](substrate.png)

## agentgateway: моделі

`http://agentgateway.localhost:8080/ui/llm/models`. Маршрути моделей у gateway: по одному на провайдера і типовий маршрут.

![agentgateway: моделі](agentgateway-models.png)

## agentgateway: журнал запитів

`http://agentgateway.localhost:8080/ui/llm/logs`. Кожен виклик моделі, що пройшов через gateway: модель, prompt, тривалість, токени й вартість.

![agentgateway: журнал запитів](agentgateway-logs.png)

## Phoenix: traces

`http://phoenix.localhost:8080`, project `kagent`. Spans проєкту `kagent`; праворуч — кількість, вартість і середня оцінка кожного оцінювача.

![Phoenix: traces](phoenix-traces.png)

## Phoenix: оцінювачі

`http://phoenix.localhost:8080/evaluators`. Сім типових оцінювачів Platform (чотири code evaluators і три LLM-судді) та їхня черга.

![Phoenix: оцінювачі](phoenix.png)

## ArgoCD: Applications

`http://argocd.localhost:8080/applications`. Кожен компонент Platform — це один ArgoCD Application: звідки він береться (chart у закріпленій версії або тека Platform repo), його стан health і чи збігається він із Git.

![ArgoCD: Applications](argocd.png)

## Gitea: Platform repo

`http://gitea.localhost:8080/platform/platform`. Git-репозиторій у кластері, з якого ArgoCD встановлює Platform. `task push` кладе сюди ваше робоче дерево.

![Gitea: Platform repo](gitea.png)

## Kiali: mesh (Istio Add-on)

`http://kiali.localhost:8080`. Граф трафіку namespace `kagent`. Лише з необов’язковим Istio Add-on (`ISTIO=true`).

![Kiali: mesh (Istio Add-on)](istio-kiali.png)

## pi-bot: чат з Agent

pi-bot — це Client app на десктопі: він звертається до Platform ззовні кластера і не є її частиною. Тут Agent `agent-builder` звітує про створений ним workflow Agent: файл, який він зберіг у Platform repo, flow у вигляді діаграми, conditions цього Agent і тестовий turn. Праворуч — Harness, модель, tools цього Agent і sandbox чату.

![pi-bot: чат з Agent](pi-bot.png)

## k9s: pods

`k9s --context kind-platform`. Pods Platform у терміналі. k9s не входить до Platform; те саме покаже будь-який клієнт Kubernetes.

![k9s: pods](k9s-pods.png)
