# L3.6 — Credential brokering на egress gateway: Secret, потім Actor JWT, потім 401 → 201 → 403

> Переклад з `README.md` (джерело: англійська). Технічні терміни, команди, шляхи й імена CRD лишаються англійською.

**НЕ ПЕРЕВІРЕНО (UNTESTED), нова лаба 2026-11-27 (ADR-0017).** **Адаптер курсу, що запускає це на Substrate Platform, не збудований.** Нічого з наведеного нижче не запускалося на Platform. Результати кроків узяті із записаного запуску книги на її власному кластері (`documented`, а не `observed` нами). Pin: ADR-0008 (kagent `v1.0.1`, fork `v1.0.1`, agentgateway `v1.8.1`).

Стоїть поруч із [L3.3](../L3.3-keycloak-authz/README.uk.md) навмисно: L3.3 — **людська** ідентичність (JWT Keycloak, перевіряє agentgateway курсу); L3.6 — **workload**-ідентичність (Actor JWT, його випускає Substrate і підставляє egress gateway). Час: близько 45 хв `inferred`.

## ID лаби
`L3.6` — наступний вільний ID у схемі Day 3; жодну теку не перенумеровано. L3.4 лишає основи `EgressPolicy`/`SandboxTemplate` і правила ADR-0013. Варіант OpenBao — бонус, запропонований як `L3.7`; він описаний наприкінці цього README, доки його ніхто не збудує.

## Джерело й ліцензія
`solo-io/substrate-book-src` (Apache-2.0), commit `e655c83` (локально прочитано в `github/substrate-book-src`): `docs/credential-brokering-walkthrough.md` і `demo/policies/{1-allow,2-inject,4-assert}.yaml`. Учасники клонують книгу на цьому commit; курс **посилається** на файли за шляхом. Копіюйте файл лише там, де адаптер не впорається, з NOTICE (ADR-0017). `setup-kind.sh` книги **ніколи** не запускається: він збудував би другий імперативний кластер (ADR-0001, ADR-0002). Репозиторії Michael Levan не мають ліцензії: лише цитувати, нічого не копіювати.

## Що ви доводите
Actor публікує файл у внутрішній сервіс, якому потрібен bearer-токен, і **ніколи не тримає токен**. Він надсилає `Authorization: placeholder`. Egress gateway підміняє значення, лише якщо (1) цього просить політика Actor, (2) Atespace має grant на namespace цього Secret, (3) запит містить заголовок. Другий заголовок несе **Actor JWT**, випущений Substrate, який перевіряє сервіс. Політика переходить за Actor через Suspend і resume. (`documented`, вступ до walkthrough.)

| | Людська ідентичність (L3.3) | Workload-ідентичність (L3.6) |
|---|---|---|
| Токен | access token Keycloak (`iss`, `aud`, `realm_access.roles`) | Actor JWT, `sub: actor/<atespace>/<name>` плюс Atespace, ім'я, UID |
| Хто випускає | Keycloak (налаштування через Git, ADR-0004) | IdP Substrate, `https://idp.ate-system.svc` |
| Хто перевіряє | agentgateway курсу (JWKS, CEL на інструмент) | сервіс-адресат (підпис ES256, audience) |
| Де додається | його надсилає викликач | egress gateway підставляє його в заголовок, який Actor надіслав як `placeholder` |

**Чесне формулювання «один gateway».** Обидві ідентичності зустрічаються на одному шляху запиту, побудованому на agentgateway, але у двох екземплярах: L3.3 перевіряє на agentgateway курсу (`agentgateway-system`); ін'єкція credentials і Actor JWT відбувається на власному egress gateway Substrate `atenet-egress` у `ate-system` (той самий поділ, що в розділі 1 лекції). Чи може один екземпляр agentgateway робити обидва — `[UNVERIFIED]`, і ця лаба цього не стверджує.

## Що має зробити адаптер (дизайн, не збудовано)
Специфікація з `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`, розділ 5.2. Доки адаптера немає, ця лаба — вправа «прочитай і порівняй».
1. Спрямувати скрипти книги на Substrate Platform: налаштовуваний kube context замість `kind-<name>`; прибрати перевірки digest за lock-файлом книги або націлити їх на lock-файл Platform; `kubectl-ate`, що відповідає встановленому форку.
2. **Values у Platform repo** (не адаптер): `credentialProvider.namespacePolicies` з `{atespace: book-workbench, allowedNamespaces: [workbench-secrets]}`; `atenetRouter.ingressAllowedSPIFFEIDs`, що містить `spiffe://cluster.local/ns/book-workbench/sa/repo-workbench-webapp`. Імена value підтверджені лише так, як їх використовує книга `[UNVERIFIED]` щодо чарту Platform.
3. Три образи за digest (`BOOK_AGENT_IMAGE`, `BOOK_WEBAPP_IMAGE`, `BOOK_SOURCE_CONTROL_IMAGE`), які збирає й публікує курс; книга не публікує жодного.
4. Cluster-scoped об'єкти (ClusterRole/Binding і Role в `ate-system`) іде в Platform repo, а не в імперативний apply (self-heal ArgoCD).
5. Імена: лишити книжкові (`book-workbench`, `workbench-secrets`), якщо не буде колізій.
Відкритий ризик `[UNVERIFIED]`: книга підключається до PostgreSQL з `verify-full` і клієнтськими сертифікатами pod-certificate; чи підтримує це CNPG (ADR-0005), вирішує, чи Substrate Platform збігається з книжковим.

## Walkthrough (розділи 0-8 книги; усі результати книжкові, `documented`)
Команди `kubectl ate ... -a book-workbench` і helper `publish` — книжкові; `publish` виконується всередині webapp workbench книги. YAML політики для кожного кроку — відповідний файл у `demo/policies/`.

| Крок | Що робите | Очікується (книга) | Чого вчить |
|---|---|---|---|
| 0-2 | створити Actor, resume, fast-forward до кроку publish | Actor `done`, запишіть UID | UID, який зіставите пізніше |
| 3 | `publish` **без політики** | `status: null`, DNS-помилка `Name or service not known`; 0 рядків у логу `atenet-egress` | відмова до виходу із sandbox |
| 4 | політика лише з правилом hostname (`1-allow.yaml`) | **401**, `Authorization header is not a bearer token`; сервіс побачив слово `placeholder` | дозвіл на призначення і видача credential — окремі рішення |
| 5 | додати `replaceHeaders` з `credentialUri: ate-secret://k8s.io/default/workbench-secrets/git-token/token` (`2-inject.yaml`) | **201**, Actor усе ще бачить `placeholder`; сервіс записує `authenticatedAs: repo-workbench-bot` і fingerprint токена (перші 16 hex SHA-256 Secret) | три погляди на один запит: Actor, сервіс, лог gateway |
| 6 | спрямувати URI на namespace, на який Atespace **не має grant** | **403**, тіло `actor egress policy denied`; причина лише в логу gateway; сервіс нічого нового не отримує | межа provider: рішає grant, а не існування Secret |
| 7 | додати друге джерело заголовка `Actor-Assertion` з `actorJwt{audiences, expirationSeconds: 600}` (`4-assert.yaml`) | **201**, сервіс показує `actor/book-workbench/<name>` з тим самим UID, що на кроці 2; без заголовка нічого не підставляється; не замінений placeholder дає **401** `Actor-Assertion rejected: malformed token` | workload-ідентичність, яку перевіряє адресат |
| 8 | Suspend sync, resume, знову publish; потім другий Actor без політики | **201**, той самий UID; другий Actor отримує DNS-помилку навіть на тому самому Worker | політика належить Actor, а не Worker |

`kubectl ate update egress-policy` потребує збережених `uid` і `version`; книга видаляє й створює політику заново. Нова політика доходить до DNS relay і gateway за кілька секунд: повторіть `publish`, якщо одразу після зміни бачите DNS-помилку.

Форма ключового правила (з `demo/policies/2-inject.yaml`, Apache-2.0, з посиланням на книгу):
```yaml
rules:
- http:
    hostnames:
    - source-control.book-workbench.svc.cluster.local
    effects:
      replaceHeaders:
      - header: Authorization
        prefix: "Bearer "
        credentialUri: ate-secret://k8s.io/default/workbench-secrets/git-token/token
```

## Межі, які треба сказати вголос (`documented` книгою, якщо не позначено інакше)
- **Grant грубий.** `credentialProvider.namespacePolicies` каже, що Atespace X може резолвити Secret у namespace Y і Z: увесь namespace, кожен ключ; суб'єкт — Atespace, а не Actor; жодного TTL, строку дії чи способу відкликання; завантажується під час старту provider.
- **Три рішення обмежують один підставлений запит**, жодне не має строку: хто може писати політику (`ate-api-server`, ролі OpenFGA), який Atespace може резолвити який namespace (grant provider), і чи може provider читати Secret (Kubernetes RBAC).
- **Кеш.** У виміряному запуску книги gateway кешував розв'язаний Secret 300 с на Actor і URI, тож ротація й відкликання доходять до п'яти хвилин; випущений Actor JWT кешується на дві третини його життя. Gateway ключує кеш за **іменем** Atespace і Actor, а не UID: перестворений Actor може успадкувати JWT попередника. Upstream `v1.0.1` додає provider прапор `--secret-cache-ttl` (типово 10 с); у форку його немає (див. L3.4, ADR-0013), тож що робить Platform — `[UNVERIFIED]`.
- **Лише відкритий HTTP.** Перехоплення HTTPS walkthrough книги не охоплює. Порівняйте з L3.3: та сама діра з боку kagent (`RemoteMCPServer.tls` має лише `disableVerify`).
- **Дві поверхні API.** Книга працює із «сирим» Substrate (`kubectl ate ... egress-policy`, правила з `hostnames` і `replaceHeaders`); CRD `EgressPolicy` kagent (L3.4) використовує `destinations[].origin`. Як об'єкти kagent відображаються на політику Substrate — `[UNVERIFIED]`; Atespace книги `book-workbench` також окремий від Atespace kagent.

## Необов'язково: ротація токена (розділ 9 книги)
Змініть токен в обох Secret, не чіпаючи Actor, і виконуйте `publish` кожні 15 с. Виміряний запуск книги: перші два publish ще `201`, вікно `401` близько 30 с і знову `201` приблизно через чотири хвилини після ротації. Зв'яжіть з L3.3: токен `agent-svc` Keycloak, що спливає, дає ту саму форму збою.

## Сигнали збоїв (Troubleshooting книги)
DNS-помилка одразу після зміни політики: зачекайте й повторіть. Несподіваний 403: Actor бачить лише `actor egress policy denied`; читайте `error=` у відповідному рядку логу `atenet-egress`. 403 «no credential provider configured»: у конфігу gateway зник `credentialProviders`. 403 з назвою вашого Atespace на namespace, що має grant: provider завантажує grants на старті; перевірте вік його Pod. 503: provider або control plane недоступні (fail closed, можна повторити). «signing key unavailable»: сервіс не може досягти чи довіряти `https://idp.ate-system.svc`.

## Бонус (запропонована L3.7, демо інструктора): варіант OpenBao
Два брокери: `openbao` (provider входить зі своїм ServiceAccount, обмежує шляхи за Atespace, називає Actor у заголовку, який аудитує OpenBao) і `openbao-actor` (входить як Actor із Actor JWT, випущеним Substrate). Лише довідка: `docs/openbao-credential-walkthrough.md`, `demo/policies/openbao*`. Чому це не обов'язкова лаба: у provider немає опублікованого образу (збирається через `ko` із сусіднього checkout `credprovider-openbao` на `64b76a2c`), OpenBao — dev-сервер (in-memory, root token `root`), `setup-openbao.sh` патчить ConfigMap egress gateway через `awk`-міст, який знімає будь-який наступний `helm upgrade`, що конфліктує із self-heal ArgoCD (ADR-0002), а Platform і так важка (ADR-0003). Усе `documented`; не запускалося.

## Checkpoint
- [ ] Ви кажете, який із трьох результатів (401, 201, 403) показує яке рішення: призначення дозволено, credential підставлено, grant відмовив.
- [ ] Ви можете показати, що Actor ніколи не тримав токен: його transcript показує `placeholder`, сервіс показує fingerprint.
- [ ] Ви відрізняєте JWT Keycloak від Actor JWT: хто випускає, хто перевіряє, де додається.
- [ ] Ви пояснюєте, чому Suspend і resume не губить політику.
- [ ] Ви називаєте дві межі grant (увесь namespace, без TTL) і кеш.

## Докази
| Твердження | Позначка |
|---|---|
| Результати кроків (DNS-помилка, 401, 201, 403, claims Actor JWT, політика йде за Actor) | `documented`: walkthrough книги і `verify_identity_and_policy`, commit `e655c83`; **нами не запускалося** |
| Лаби книги працюють без змін на Substrate Platform | Ні: у поставленому вигляді не можуть (`documented`, ADR-0017); специфікація адаптера вище — `inferred` |
| Імена value `credentialProvider.namespacePolicies`, `atenetRouter.ingressAllowedSPIFFEIDs` у чарті Platform | `[UNVERIFIED]` |
| CNPG підтримує книжкове з'єднання `verify-full` + pod-certificate | `[UNVERIFIED]` |
| Кеш gateway 300 с; перестворений Actor може успадкувати JWT | `documented` (README і walkthrough книги); поведінка форка `v1.0.0` `[UNVERIFIED]` |
| Типове значення кешу provider в upstream `v1.0.1` — 10 с; у форку його немає | `documented` (нічне дослідження 2026-11-20) / `observed` як відсутнє у форку |
| Один екземпляр agentgateway може перевіряти JWT Keycloak і підставляти Actor JWT | `[UNVERIFIED]`; лаба показує два екземпляри |
| Варіант OpenBao потребує provider, зібраного `ko`, dev-сервер, патч ConfigMap | `documented` (нотатка deep-dive); не запускалося |
