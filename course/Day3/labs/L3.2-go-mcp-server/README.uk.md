# L3.2 — Go MCP-сервер, підключений без форку

> Переклад з `README.md` (джерело: англійська). Працює на Platform з Day 1; нічого не встановлює.

**Що запускали 2026-12-13** (кластер, встановлений з нуля): образ зібрано з цього `Dockerfile` і завантажено у вузол kind (`kind load docker-image`, без push і без digest: `build-push.sh` не запускали); `k8s/00-secrets.sh`; Deployment і Service; `k8s/20-remotemcpserver.yaml` повідомив "Discovered 3 MCP tools"; Agent `tools-demo` з `k8s/30-agent.yaml` став Ready і відповів 5 на «додай 2 і 3» через `get-sum`. Не запускали: `test.sh` у кластері, push до registry.

**Запис:** [recording.gif](recording.gif) (сервер, його реєстрація і один хід Agent), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape) 2026-12-13, на кластері, встановленому з нуля. Щоб записати знову: `vhs recording.tape` у цій теці.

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
`Dockerfile` фіксує builder за digest (`golang:1.27.5@sha256:6db9523e...`) і видає образ `scratch` під UID 65532. Substrate вимагає digest для Harness і SandboxTemplate; те саме правило застосовуємо до власного Deployment.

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
