# L3.3 — Keycloak: налаштування чинного realm, перевірка JWT, авторизація кожного інструмента за claim

> Переклад з `README.md` (джерело: англійська). **НЕ ПЕРЕВІРЕНО (UNTESTED), переписано 2026-11-27** відповідно до ADR-0001, ADR-0004 і ADR-0008 — kagent `v1.0.1` / agentgateway `v1.8.1` / Keycloak `26.8.2`. Наступна лаба на тому самому gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.uk.md) (workload identity поруч із цією human identity).

## Тут нічого не встановлюється
Keycloak працює з Day 1: Keycloak Operator, встановлений через ArgoCD (ADR-0004), його PostgreSQL — на CloudNativePG (ADR-0005). Day 3 лише **налаштовує** його. `keycloak/install.sh` (простий Deployment, realm із ConfigMap, написаний для чернетки 2026-11-15) **замінений встановленням Keycloak через operator на Platform** (ADR-0004). Він лишається в теці як довідка; не запускайте його на Platform.

Те саме з SSO для UI kagent: на Platform воно ввімкнене з Day 1 (ADR-0001). Частина 3 нижче — про читання конфігурації, а не про ввімкнення.

## Мета
Ролі стають дозволами на інструменти: gateway перевіряє JWT Keycloak і виконує CEL-правила (`mcpAuthorization`) над `mcp.tool.name` та claims. І ви змінюєте ці ролі так, як у production: через Git, а не через Admin UI. Час: 75 хв. Потрібні L3.1 (k8s Gateway) і L3.2.

## Як керується realm (ADR-0004, `documented`)
| Етап | Механізм | Чому |
|---|---|---|
| Перше створення | `KeycloakRealmImport` (Keycloak Operator) | Він лише **створює** realm: «does not update or delete those» (keycloak.org, цитата з ADR-0004) |
| Кожна наступна зміна (ролі, клієнти, mappers) | keycloak-config-cli як ArgoCD sync hook із Platform repo | Ролі й клієнти йдуть за Git; інакше авторизація кожного інструмента нижче розходиться з Git |
| Кожен Client app | власний публічний OIDC-клієнт (PKCE, без secret) у **тому самому** realm, що й UI kagent | Той самий вхід; кожен застосунок тримає свій токен і його можна відкликати окремо. Лише згадка; L3.5 показує використання токена |

`[UNVERIFIED]`: сумісність keycloak-config-cli з Keycloak 26.8; чи імпортується `keycloak/realm-course.json` (написаний для старої інсталяції) без змін; імена namespace, Service і Secret Keycloak у вашому Platform repo. Читайте їх зі свого repo; цей README їх не вгадує.

## Частина 1 — gateway перевіряє токени, ролі стають дозволами на інструменти
1. Знайдіть issuer. `iss` у токені має точно дорівнювати `issuer` gateway (збій №1 — розбіжність issuer). Візьміть URL realm з ресурсу Keycloak у вашому Platform repo і підставте цей рядок у `gateway/mcp-authz.k8s.yaml`. Стара лаба фіксувала `http://keycloak.keycloak.svc.cluster.local:8080/realms/course` через `KC_HOSTNAME`; чи таке саме ім'я на Platform — `[UNVERIFIED]`. З вашого shell до нього дістаються port-forward або forwarded port Codespaces (ADR-0003); запис в `/etc/hosts` допомагає лише якщо issuer — це внутрішньокластерне ім'я.
2. Отримайте токен для `alice` і `bob`. `./get-token.sh` читає Secret `keycloak-lab` зі **старого** скрипта встановлення; на Platform ці паролі лежать там, де їх поклав Platform repo, тож спершу адаптуйте функцію `sec()` у скрипті. Скрипти поза цією зміною; див. follow-ups у `../../SLIDE-TODO-2026-11-27.md`. Огляд токена: `... | cut -d. -f2 | base64 -d 2>/dev/null | jq '{iss,aud,realm_access}'`. Очікується `aud` з `mcp-gateway` і `realm_access.roles` з `mcp-admin` для `alice`.
3. Політика gateway (Kubernetes): `kubectl apply -f gateway/mcp-authz.k8s.yaml` після створення Secret із токеном сервера (див. коментар у файлі). Standalone: `gateway/mcp-authz.standalone.yaml`.
4. `kubectl -n agentgateway-system port-forward deployment/agentgateway-proxy 8088:80`, далі `./test.sh`.

Очікується (дизайн; формат відмови — `[UNVERIFIED]`): без токена `401`; `bob` бачить `echo`, `get-sum`; `purge-cache` для `bob` відхиляється; `alice` бачить усі три й може очищати.

5. Перенаправте kagent: створіть Secret з токеном `agent-svc`, застосуйте `gateway/remotemcpserver-via-gateway.yaml`; спрямуйте AgentTemplate `tools-demo` на `course-tools-gw`. Агент автентифікується як service client з роллю `mcp-user`. Пам'ятайте про строк токена (3600 с у старому файлі realm).

## Частина 2 — змініть роль через Git і подивіться, як змінюється список інструментів
Це урок ADR-0004 в одному циклі. Не використовуйте для цього Admin UI Keycloak: правка в UI не потрапляє в Git, і наступний sync може її перезаписати `inferred`.
1. У вашому Platform repo знайдіть вхід keycloak-config-cli, що визначає ролі realm і зіставлення користувач-роль. Додайте `bob` роль `mcp-admin`. Commit і push.
2. Дайте ArgoCD виконати sync (UI або команда `argocd app sync` для вашого застосунку Keycloak; ім'я застосунку — у вашому repo). Спрацьовує hook Job config-cli. Прочитайте його лог; збій тут — головний `[UNVERIFIED]` цієї частини.
3. Отримайте **новий** токен `bob` (старий несе старі ролі до закінчення строку) і повторіть `./test.sh`. Очікується: `bob` тепер бачить `purge-cache` і може його викликати.
4. Відкотіть commit, виконайте sync і переконайтеся, що `bob` знову втратив доступ. Одним реченням поясніть, чому ролі більше не лежать у ConfigMap, який редагують вручну.

## Частина 3 — SSO для UI kagent: прочитати, а не вмикати
SSO працює з Day 1 (ADR-0001). Не запускайте `kagent install --dry-run` і не перерендерюйте values: Platform ставиться через ArgoCD і чарт (ADR-0002), старі кроки цієї лаби більше не застосовні. `kagent/values-oidc.yaml`, `kagent/create-oidc-secret.sh` і `kagent/networkpolicy-ui-controller.yaml` лишаються **довідкою** щодо values, які має містити Platform repo.
1. Прочитайте values kagent у вашому Platform repo: `oauth2-proxy.enabled`, `config.server.auth.mode: trusted-proxy`, `userIdClaim`. Порівняйте з `kagent/values-oidc.yaml` (`observed` у docs і values kagent `v1.0.1`).
2. Відкрийте UI через проксі й увійдіть як `alice` (ім'я port-forward і порт — з вашого repo).
3. **Межа довіри:** `trusted-proxy` декодує JWT **без перевірки підпису**. Контролер і UI мають бути доступні лише через проксі. Чарт не ставить NetworkPolicy. Перевірте, що у вашому Platform repo вона є, на CNI, що її виконує; якщо ні — відправна точка `kagent/networkpolicy-ui-controller.yaml` (адаптуйте мітки pod; спершу дозвольте виклики Substrate).

## TLS наскрізь — що реально можливо
- TLS listener gateway: `listeners[].protocol: HTTPS` + `tls.cert/key` (`examples/mcp-tls/config.yaml`, `observed`); у цих файлах не використано.
- kagent → TLS-точка: `RemoteMCPServer.spec.tls` і `ModelConfig.spec.tls` мають лише `disableVerify`; поля власного CA **відкладені й відсутні в CRD** (`credential-injection.md`). Gateway з приватним CA агент не довіряє; trust bundle платформи — це egress CA Substrate. Для лаби: простий `http://` у кластері або публічно довірений сертифікат.
- Production: TLS на Ingress/Gateway з публічним CA. Усередині кластера документація дозволяє `http://` для сервісів «secured by a service mesh»; mesh у курсі немає (ADR-0012, Istio — лише теорія), тож Platform лишає `http://` всередині кластера й спирається на NetworkPolicy.

## Checkpoint
- [ ] Два токени — два різні результати `tools/list`.
- [ ] Ви записали точну відповідь на `bob` + `purge-cache` (головний пункт `[UNVERIFIED]`).
- [ ] Ви змінили роль у Git, виконали sync і побачили зміну списку інструментів для свіжого токена.
- [ ] Ви пояснюєте, чому прострочений токен `agent-svc` зупиняє агента і що змінює `actorJwt` (L3.6 показує `actorJwt` на egress gateway).

## Докази
| Твердження | Позначка |
|---|---|
| Keycloak через operator; realm створюється `KeycloakRealmImport`; подальші зміни через keycloak-config-cli як ArgoCD hook | `documented` (ADR-0004, прийнято 2026-11-27); не запускалось |
| keycloak-config-cli працює з Keycloak 26.8 | `[UNVERIFIED]` |
| Кожен Client app має власний PKCE-клієнт у тому самому realm | `documented` (ADR-0004); не запускалось |
| `mcp.policies.jwtAuth` + `mcpAuthorization.rules[]` CEL, `jwt.sub`, `jwt.nested.key` | `observed`, `examples/mcp-authorization/config.yaml` v1.7.0 |
| `jwt.realm_access.roles.exists(...)` для списку-claim Keycloak | `[UNVERIFIED]` |
| k8s: `backend.mcp.authorization.policy.matchExpressions`, `traffic.jwtAuthentication`, `backend.auth.secretRef` | `observed` у типах і testdata; не запускалось |
| JWKS `backendRef` в іншому namespace | `[UNVERIFIED]` |
| Імпорт realm як написано; підстановка `${ENV}`; hostname v2 | `[UNVERIFIED]` |
| Значення oauth2-proxy, `trusted-proxy`, `userIdClaim` | `observed` у docs/values v1.0.1 |
| Зміна ролі в Git доходить до свіжого токена після sync ArgoCD | `inferred`; перше, що треба записати |
| CLI: прапора bearer-токена немає, лише `--user-id` | `observed` |
