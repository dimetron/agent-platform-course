# L3.5 — A2A-клієнт через gateway з власним токеном

> Переклад з `README.md` (джерело: англійська). **НЕ ПЕРЕВІРЕНО (UNTESTED), оновлено 2026-11-27** — kagent `v1.0.1` / agentgateway `v1.8.1` (pin: ADR-0008, прийнято 2026-11-27). Працює на Platform з Day 1 (ADR-0001); нічого не встановлює.

## Мета
Клієнти (веб-UI, CLI, мобільний застосунок) звертаються до агентів через A2A і gateway з **власним** токеном. Вони не використовують облікові дані control plane і не мають доступу до Actor чи порту агента. Час: 45 хв.

## Що віддає kagent (observed, `docs/architecture/a2a-transports.md`)
- `GET /agents/{namespace}/{name}/.well-known/agent-card.json`; `POST /agents/{namespace}/{name}` (JSON-RPC, зокрема streaming) на порту контролера `8083`.
- Методи: `SendMessage`, `SendStreamingMessage`, `GetTask`, `ListTasks`, `CancelTask`, `SubscribeToTask`, `GetExtendedAgentCard`. Для "сирих" викликів потрібен заголовок `A2A-Version: 1.0`; Go SDK додає його сам.
- `contextId` — це id Session; без нього створюється розмова. `KAGENT_SEND_NOT_ACCEPTED` повторюйте лише з тим самим повідомленням.

## Кроки
1. Маршрут: Kubernetes `kubectl apply -f gateway/a2a-route.k8s.yaml` або standalone `gateway/a2a-route.standalone.yaml` з `kubectl -n kagent port-forward svc/kagent-controller 8083:8083` (назва сервісу припущена).
2. `export TOKEN=$(../L3.3-keycloak-authz/get-token.sh alice)`; `GW=http://localhost:3001 AGENT=kagent/tools-demo ./curl-a2a.sh`. Очікується: JSON картки; Task зі `state` і відповіддю; `401` без токена.
3. Go-клієнт: `cd client && A2A_URL=$GW/agents/kagent/tools-demo A2A_TOKEN=$TOKEN go run .` — друкує `task=... state=...` і текст. З `A2A_CONTEXT_ID=<contextId>` продовжує Session.
4. Негативні тести: токен для іншої audience; прострочений токен; прямий запит на `:8083` ззовні — кожен має впасти або бути неможливим.

## Client apps (лише згадка)
Кожен Client app (pi-bot, kagent-mobile; ADR-0004, ADR-0007) отримує **власний** публічний PKCE-клієнт (без secret) у тому самому realm Keycloak, що й UI kagent: той самий вхід, але кожен застосунок тримає свій токен і його можна відкликати окремо. Ця лаба використовує токен `alice` з L3.3; клієнти застосунків створює конфігурація realm у Git (див. L3.3), не ця лаба. `documented` (ADR-0004); не запускалося.

## Checkpoint
- [ ] Запит клієнта несе лише токен клієнта.
- [ ] Ви можете пояснити, чому контролер не можна відкривати напряму (`insecure` довіряє `X-User-Id`; `trusted-proxy` довіряє неперевіреним JWT claims).
- [ ] CLI: у `kagent` є `--gateway-url` і `--user-id`, але в коді `v1.0.1` немає прапора bearer-токена, тож для клієнта з токеном використовуйте SDK або HTTP.

## Докази
| Твердження | Позначка |
|---|---|
| Шляхи, методи, заголовок, семантика `contextId` | `observed` у docs і коді a2a-go v2.7.0 |
| Go-клієнт збирається (`go vet`, `go build`) | `observed` локально 2026-11-15; проти gateway не запускався |
| Форма JSON у `curl-a2a.sh` | `observed` (маршалінг типів SDK локально); поведінка endpoint — `[UNVERIFIED]` |
| Маршрути gateway для A2A kagent, streaming, передача токена, `publicUrl` картки | `[UNVERIFIED]` |
| Назва сервісу `kagent-controller` | `inferred` |
