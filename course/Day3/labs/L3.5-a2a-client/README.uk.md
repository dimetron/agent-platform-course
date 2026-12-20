# L3.5 — A2A-клієнт через gateway з власним токеном

> Переклад з `README.md` (джерело: англійська). Працює на Platform з Day 1; нічого не встановлює.

**Що запускали 2026-12-13** (кластер, встановлений з нуля): два curl-виклики з `curl-a2a.sh`, надіслані прямо до контролера kagent (`kubectl -n kagent port-forward svc/kagent-controller 8083`, `GW=http://localhost:8083`), а не через agentgateway: у Platform немає маршруту A2A на gateway. Agent Card за `/agents/kagent/tools-demo/.well-known/agent-card.json` називає інтерфейси JSON-RPC і gRPC; `SendMessage` з тілом цієї лаби повернув task, чиї artifacts містять виклик `get-sum` і `{"sum":5}`. Контролер працює в режимі `insecure`, тож токен не був потрібен і не перевірявся. Не запускали: Go-клієнт, будь-що через gateway, `401` без токена.

**Через gateway, пізніше 2026-12-13** (наявний кластер): `kubectl apply -f gateway/a2a-route.k8s.yaml` (переписано під Platform: об'єкти в `agentgateway-system`, маршрут `/agents/` на listener `mcp`, issuer JWT — realm `platform`). Далі, з `kubectl -n agentgateway-system port-forward svc/agentgateway-proxy 18091:8080`, `GW=http://127.0.0.1:18091`, `VKEY` — virtual key gateway, `TOKEN` — токен Keycloak користувача `bob` (`../L3.3-keycloak-authz/get-token.sh bob`): без ключа відповідь `401`; з ключем без токена — `401 authentication failed`; з обома — Agent Card з адресою gateway в URL інтерфейсів, а `SendMessage` повертає завершений task. Запис лаби показує саме цей шлях. Go-клієнт теж запускали через gateway (2026-12-14), з `A2A_VKEY`: завершений task; з `A2A_STREAM=1` — вісім подій (`Task`, оновлення статусу, чотири оновлення артефактів, `Task`); з неправильним токеном — `401 Unauthorized`. Не запускали: перевірку audience токена. Контролер за маршрутом і далі в режимі `insecure`: токен перевіряє gateway, контролер його не використовує.

**Запис:** [recording.gif](recording.gif) (маршрут застосовано, далі `curl-a2a.sh` через gateway від імені `bob`), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape) 2026-12-14, на наявній Platform. Щоб записати знову: `vhs recording.tape` у цій теці.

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
4. Негативні тести: токен для іншої audience; прострочений токен; прямий запит на `:8083` ззовні — кожен має впасти або бути неможливим. Один виняток навмисний: маршрут Platform `http://kagent-api.localhost:8080` веде прямо на `:8083` без ключа й токена, для kagent CLI на вашій машині. Він прив'язаний до `127.0.0.1`, тож досяжний не далі, ніж port-forward; у production Platform його не було б.

## Client apps (лише згадка)
Кожен Client app (pi-bot, kagent-mobile) отримує **власний** публічний PKCE-клієнт (без secret) у тому самому realm Keycloak, що й UI kagent: той самий вхід, але кожен застосунок тримає свій токен і його можна відкликати окремо. Ця лаба використовує токен `alice` з L3.3; клієнти застосунків створює конфігурація realm у Git (див. L3.3), не ця лаба. `documented`; не запускалося.

## Checkpoint
- [ ] Запит клієнта несе лише токен клієнта.
- [ ] Ви можете пояснити, чому контролер не можна відкривати напряму (`insecure` довіряє `X-User-Id`; `trusted-proxy` довіряє неперевіреним JWT claims).
- [ ] CLI: у `kagent` є `--gateway-url` і `--user-id`, але в коді `v1.0.1` немає прапора bearer-токена, тож для клієнта з токеном використовуйте SDK або HTTP.
