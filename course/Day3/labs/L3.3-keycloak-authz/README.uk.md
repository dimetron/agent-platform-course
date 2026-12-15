# L3.3 — Keycloak: налаштування чинного realm, перевірка JWT, авторизація кожного інструмента за claim

> Переклад з `README.md` (джерело: англійська). Наступна лаба на тому самому gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.uk.md) (workload identity поруч із цією human identity). **Частини 1 (з кроком 5) і 2 запускали 2026-12-13: на наявному кластері, а частину 1 ще раз на кластері, встановленому з нуля. З частини 3 вхід `alice` в UI kagent запускали на другому кластері, встановленому з нуля (контролер там у режимі `insecure`); крок із NetworkPolicy — ні.**

**Крок із NetworkPolicy запускали пізніше 2026-12-13** (наявний кластер, Add-on Istio ввімкнено): з `kagent/networkpolicy-ui-controller.yaml` (переписано з мітками подів Platform) pod у namespace `default` більше не міг з'єднатися з контролером kagent (`HTTP 200` до, немає з'єднання після) чи з UI; `task health` лишився OK, усі 11 Agents відповіли, а маршрут A2A через gateway і далі відповідав `200`. З увімкненими політиками виклик зсередини пода oauth2-proxy до UI відповів `200`. Не перевірено: сесію браузера з входом через oauth2-proxy з увімкненою політикою. Політики потім видалено: Platform і далі не встановлює жодної.

**Запис:** [recording.gif](recording.gif) (частини 1 і 2: правила per-tool, потім роль, видана через Git командою `task users`), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape) 2026-12-13, на кластері, встановленому з нуля. Щоб записати знову: `vhs recording.tape` у цій теці.

## Тут нічого не встановлюється
Keycloak працює з Day 1: Keycloak Operator, встановлений через ArgoCD, його PostgreSQL — на CloudNativePG. Day 3 лише **налаштовує** його. `keycloak/install.sh` (простий Deployment, realm із ConfigMap, написаний для чернетки 2026-11-15) **замінений встановленням Keycloak через operator на Platform**. Він лишається в теці як довідка; не запускайте його на Platform.

Те саме з SSO для UI kagent: на Platform воно ввімкнене з Day 1. Частина 3 нижче — про читання конфігурації, а не про ввімкнення.

## Мета
Ролі стають дозволами на інструменти: gateway перевіряє JWT Keycloak і виконує CEL-правила (`mcpAuthorization`) над `mcp.tool.name` та claims. І ви змінюєте ці ролі так, як у production: через Git, а не через Admin UI. Час: 75 хв. Потрібні L3.1 (k8s Gateway) і L3.2.

## Як керується realm
| Етап | Механізм | Чому |
|---|---|---|
| Перше створення | `KeycloakRealmImport` (Keycloak Operator) | Він лише **створює** realm: «does not update or delete those» |
| Подальші зміни ролей realm і користувачів | список `realmConfig` у `course/platform/components/keycloak/values.yaml`; Job `keycloak-realm-config` (keycloak-config-cli `6.6.0`) застосовує його після кожного sync ArgoCD Application `keycloak` | Ролі йдуть за Git; інакше авторизація per-tool нижче розходиться з Git. **Клієнти й mappers ще не покриті**: вони й далі походять лише з імпорту realm |
| Кожен Client app | власний публічний OIDC-клієнт (PKCE, без secret) у **тому самому** realm, що й UI kagent | Той самий вхід; кожен застосунок тримає свій токен і його можна відкликати окремо. Лише згадка; L3.5 показує використання токена |

`observed` 2026-12-13 на наявному кластері: realm — `platform`, Service Keycloak — `keycloak-service.keycloak.svc:8080`, публічний issuer — `http://keycloak.localhost:8080/realms/platform`, є ролі `mcp-user` і `mcp-admin` та користувачі `alice` (обидві ролі) і `bob` (`mcp-user`), їхній пароль — `task password-users` (Secret `keycloak/platform-realm-secrets`, ключ `REALM_USERS_PASSWORD`). У Platform ще немає: audience mapper `mcp-gateway`, сервісного клієнта `agent-svc`. `keycloak/realm-course.json` (написаний для старого встановлення, realm `course`) не використовується.

## Частина 1 — gateway перевіряє токени, ролі стають дозволами на інструменти
1. Issuer. `iss` у токені має точно дорівнювати `issuer` gateway (збій №1 — розбіжність issuer). У Platform це `http://keycloak.localhost:8080/realms/platform`, також для токена, який pod просить через Service; ключі gateway має брати з адреси Service (`http://keycloak-service.keycloak.svc:8080/realms/platform/protocol/openid-connect/certs`), бо `*.localhost` у pod-і показує на сам pod. Впишіть обидва в `gateway/mcp-authz.k8s.yaml`, де досі названо старий realm `course`.
2. Отримайте токен для `alice` і `bob` через публічний клієнт `platform-cli`: `curl -s -d grant_type=password -d client_id=platform-cli -d username=bob --data-urlencode "password=$(task -d ../../../platform password-users)" http://keycloak.localhost:8080/realms/platform/protocol/openid-connect/token | jq -r .access_token`. Розгляньте його: `... | cut -d. -f2 | base64 -d 2>/dev/null | jq '{iss,aud,realm_access}'`. `realm_access.roles` там є; `aud` ще не має `mcp-gateway`, тож або не задавайте `audiences` у політиці gateway, або додайте mapper руками й запишіть, що його немає в Git. `./get-token.sh` досі читає Secret `keycloak-lab` зі **старого** скрипта встановлення і на Platform не працює.
3. Застосуйте об’єкти gateway: створіть Secret, названий у коментарі на початку `gateway/mcp-authz.k8s.yaml`, потім `kubectl apply -f gateway/mcp-authz.k8s.yaml`. Вони живуть у `agentgateway-system`, бо listener `mcp` gateway `agentgateway-proxy` приймає маршрути лише зі свого namespace; маршрут — `/mcp/course-tools`. Перевірка: `kubectl -n agentgateway-system get agentgatewaypolicy course-tools-authn-authz -o jsonpath='{.status.ancestors[0].conditions[*].message}'` каже "Policy accepted" і "Attached to all targets". Standalone-варіант: `gateway/mcp-authz.standalone.yaml` (не запускали).
4. `./test.sh` (він сам відкриває port-forward до listener `mcp`, надсилає virtual key gateway `mcp` як `x-api-key` і токен Keycloak як `Authorization: Bearer`).

Observed 2026-12-13: без virtual key → `401`; з virtual key, але без токена Keycloak → `401 authentication failed`; `bob` бачить `echo`, `get-sum`; виклик `purge-cache` від `bob` отримує JSON-RPC помилку `{"code":-32602,"message":"unknown resource"}` (HTTP 400): для нього інструмента не існує; `alice` бачить усі три, і `purge-cache` відповідає `{"purged":"reports"}`.

5. Переключіть kagent: створіть Secret `gateway-mcp-auth` із токена користувача (команда — у коментарі на початку `gateway/remotemcpserver-via-gateway.yaml`), застосуйте цей файл і створіть Agent, чий tool server — `course-tools-gw`. `observed` 2026-12-13 з токеном `bob`: RemoteMCPServer повідомив "Discovered 2 MCP tools", Agent на ньому відповів 42 на `get-sum` 20+22 і не мав `purge-cache`. Токен живе 300 с; після цього gateway відповідає 401. У realm ще немає сервісного клієнта (`agent-svc`), тож токена, який переживе демонстрацію, немає.

## Частина 2 — змініть роль через Git і подивіться, як змінюється список інструментів
Це урок ADR-0004 в одному циклі. Не використовуйте для цього Admin UI Keycloak: правка в UI не потрапляє в Git, і наступний sync може її перезаписати `inferred`.
1. Дайте `bob` роль у Git. Або відредагуйте `realmConfig` у `components/keycloak/values.yaml` вашого Platform repo руками, або дайте команді на Go зробити правку: `task -d ../../../platform users -- grant bob mcp-admin`. Спершу подивіться на різницю: `task -d ../../../platform users -- status` показує `bob` як DIFFERENT (у Git роль є, у Keycloak — ні).
2. Застосуйте: commit і push, або на Local deploy `task -d ../../../platform users -- apply` (він робить push у Gitea кластера, чекає на PostSync Job `keycloak-realm-config` і друкує статус). `observed` 2026-12-13: Job завершувався через 21–24 с після push. Його журнал: `kubectl -n keycloak logs job/keycloak-realm-config`.
3. Отримайте **новий** токен `bob` (старий несе старі ролі, доки не спливе, 300 с) і прочитайте `realm_access.roles`: `mcp-admin` там є. Якщо частина 1 готова, повторіть `./test.sh`: `bob` тепер бачить три інструменти (токен, виданий до зміни, і далі показував два).
4. Відкотіть commit, зробіть push і переконайтеся, що `bob` знову втратив роль. Потім два експерименти із записаного прогону: заберіть роль у `bob` в admin console Keycloak і побачте, що ніщо не повертає її до наступного sync; приберіть користувача зі списку і побачте, що він і далі існує та може увійти. Одним реченням скажіть, що «realm іде за Git» обіцяє, а чого ні.

## Частина 3 — SSO для UI kagent: прочитати, а не вмикати
SSO працює з Day 1. Не запускайте `kagent install --dry-run` і не перерендерюйте values: Platform ставиться через ArgoCD і чарт, старі кроки цієї лаби більше не застосовні. `kagent/values-oidc.yaml`, `kagent/create-oidc-secret.sh` і `kagent/networkpolicy-ui-controller.yaml` лишаються **довідкою** щодо values, які має містити Platform repo.
1. Прочитайте values kagent у вашому Platform repo: `oauth2-proxy.enabled`, `config.server.auth.mode: trusted-proxy`, `userIdClaim`. Порівняйте з `kagent/values-oidc.yaml`.
2. Відкрийте UI через проксі й увійдіть як `alice` (ім'я port-forward і порт — з вашого repo).
3. **Межа довіри:** `trusted-proxy` декодує JWT **без перевірки підпису**. Контролер і UI мають бути доступні лише через проксі. Чарт не ставить NetworkPolicy. Перевірте, що у вашому Platform repo вона є, на CNI, що її виконує; якщо ні — відправна точка `kagent/networkpolicy-ui-controller.yaml` (адаптуйте мітки pod; спершу дозвольте виклики Substrate).

## TLS наскрізь — що реально можливо
- TLS listener gateway: `listeners[].protocol: HTTPS` + `tls.cert/key`; у цих файлах не використано.
- kagent → TLS-точка: `RemoteMCPServer.spec.tls` і `ModelConfig.spec.tls` мають лише `disableVerify`; поля власного CA **відкладені й відсутні в CRD** (`credential-injection.md`). Gateway з приватним CA агент не довіряє; trust bundle платформи — це egress CA Substrate. Для лаби: простий `http://` у кластері або публічно довірений сертифікат.
- Production: TLS на Ingress/Gateway з публічним CA. За замовчуванням Platform лишає `http://` всередині кластера й спирається на NetworkPolicy. З 2026-12-13 є дві опції, обидві вимкнені за замовчуванням: HTTPS listener на `platform-ingress` із сертифікатом від cert-manager (`INGRESS_TLS=true`) і Istio Add-on в ambient mode, який дає mutual TLS між pod-ами `agentgateway-system`, `keycloak`, `observability` і `kagent` (`ISTIO=true`; див. `course/platform/README.uk.md`). `ate-system` у mesh не входить, тож egress gateway Substrate теж.

## Checkpoint
- [ ] Два токени — два різні результати `tools/list`.
- [ ] Ви записали точну відповідь на `bob` + `purge-cache`.
- [ ] Ви змінили роль у Git, виконали sync і побачили зміну списку інструментів для свіжого токена.
- [ ] Ви пояснюєте, чому прострочений токен `agent-svc` зупиняє агента і що змінює `actorJwt` (L3.6 показує `actorJwt` на egress gateway).
