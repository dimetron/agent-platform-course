# L3.2 — Go MCP-сервер, підключений без форку

> Переклад з `README.md` (джерело: англійська). **НЕ ПЕРЕВІРЕНО (UNTESTED), оновлено 2026-11-27** — kagent `v1.0.1` / agentgateway `v1.8.1` (pin: ADR-0008, прийнято 2026-11-27). Працює на Platform з Day 1 (ADR-0001); нічого не встановлює.

## Мета
Точка розширення 1 з 3: `RemoteMCPServer` (інструменти). Збудувати Streamable HTTP MCP-сервер на Go, випустити образ **за digest**, зареєструвати з `headersFrom`, щоб платформа підставляла `Authorization` (агент його не бачить), і показати агенту лише два з трьох інструментів. Час: 60 хв.

## Частина 1 — локально (без кластера) — виконано 2026-11-15
```bash
./test.sh
```
Очікується (observed локально): HTTP `401` без токена; `tools/list` повертає `echo`, `get-sum`, `purge-cache`; `get-sum` 2+3 дає `{"sum":5}`. `main.go`: `github.com/modelcontextprotocol/go-sdk v1.8.0`, `mcp.NewStreamableHTTPHandler` (stateless) на `/mcp`, перевірка bearer зі сталим часом порівняння, токен з `MCP_AUTH_TOKEN`.

## Частина 2 — образ за digest
```bash
REGISTRY=ghcr.io/<you> ./build-push.sh
```
`Dockerfile` фіксує builder за digest (`golang:1.27.3@sha256:e519...`) і видає образ `scratch` під UID 65532. Substrate вимагає digest для Harness і SandboxTemplate; те саме правило застосовуємо до власного Deployment.

## Частина 3 — кластер
```bash
./k8s/00-secrets.sh
kubectl apply -f k8s/.rendered/10-deployment.yaml
kubectl apply -f k8s/20-remotemcpserver.yaml -f k8s/30-agent.yaml
kubectl -n kagent get remotemcpserver course-tools -o jsonpath='{.status.discoveredTools[*].name}{"\n"}'
CLUSTER=1 ./test.sh
```
Очікується: виявлено `echo get-sum purge-cache`; Agent `tools-demo` Ready. Попросіть агента "додай 2 і 3" (`kagent agent session create --agent tools-demo -n kagent`, `kagent agent invoke --session ID --task "..."`). Попросіть очистити кеш: інструмента в нього немає (allowlist), хоча сервер його пропонує.

## Checkpoint
- [ ] Ви пояснюєте три шари: сервер перевіряє токен; kagent показує `tools: [echo, get-sum]`; gateway (L3.3) авторизує кожен виклик.
- [ ] `kubectl get remotemcpserver course-tools -o yaml` не містить токена; він живе лише в Secret `course-tools-auth`.
- [ ] Посилання на образ у Deployment містить `@sha256:`.

## Докази
| Твердження | Позначка |
|---|---|
| Сервер збирається, віддає `/mcp`, відхиляє запит без токена, видає й викликає інструменти | `observed` (локальний запуск 2026-11-15, Go 1.27.4) |
| Поля `RemoteMCPServer`; `headersFrom` + ін'єкція egress-gateway Substrate | `observed` у типах v1.0.1 і `credential-injection.md`; не запускалось |
| Allowlist `tools[].mcp.tools` (порожній = усі) | `observed` |
| Discovery контролера надсилає заголовок із Secret; http:// у кластері приймається | `[UNVERIFIED]` |
| Дозвіл credential-provider на namespace задається у values Substrate на Platform (ADR-0009), а не `kagent install` (Simple install — лише запасний варіант Day 1, ADR-0002) | `[UNVERIFIED]` для точного значення на Platform |
