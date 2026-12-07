# L3.4 — EgressPolicy, SandboxTemplate і CLI sandbox

> Переклад з `README.md` (джерело: англійська). **НЕ ПЕРЕВІРЕНО (UNTESTED), оновлено 2026-11-27** — kagent `v1.0.1` (pin: ADR-0008, прийнято 2026-11-27); fork `v1.0.1`. Працює на Platform з Day 1; нічого не встановлює (ADR-0001). Наступна лаба на тому самому egress gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.uk.md).

## Мета
Точка розширення 2 з 3: `SandboxTemplate` (середовище на Substrate) і мережеве правило для нього — `EgressPolicy`. За замовчуванням заборонено все: standalone sandbox не має egress. Час: 45 хв.

## Правила egress на Platform (ADR-0013) і навіщо вони
У Platform repo діють два правила, а ця лаба вчить, чому вони такі:
1. **Жоден `EgressPolicy` не може дозволяти `*`.** Перелічуйте явні hostname, як `10-egresspolicy-pypi.yaml`.
2. **NetworkPolicy блокує `169.254.169.254/32`** (адреса cloud metadata) з кожного namespace агентів.

**Чому.** У kagent fork `kagent-dev/substrate v1.0.0` немає egress hardening, яке додав upstream `agent-substrate/substrate v1.0.1` (`documented`, нічні дослідження 2026-11-20/21; `observed`: 0 входжень `resolved_address_filter` в `atenet-egress.yaml` форка проти 2 в upstream v1.0.1). Upstream v1.0.1 змушує egress gateway відмовлятися з'єднуватися з loopback, link-local, unspecified і cloud-metadata адресами **після** DNS-резолвінгу (#3881). До цього виправлення actor із правилом `*` міг дістатися metadata-сервера чи admin-порту Envoy через gateway: за hostname, заголовком Host або SNI, що резолвиться в таку адресу. Наш pin використовує fork, тож Platform закриває прогалину сама, а не чекає. Прогалина `inferred` з відсутнього фільтра; на кластері її **не відтворено** `[UNVERIFIED]`. Не кажіть, що «kagent v1.0.1 містить Substrate v1.0.1»: це не так (fork `v1.1.0-alpha1` теж його не має). <!-- pin:evidence -->

Подавайте це як upstream-факт плюс прогалину форка, а не як те, що виправив курс. Дві межі, які треба сказати вголос:
- `ateworker` уже відкидає link-local пакети, що виходять із *sandbox* (`documented`, `network-egress.md`). Прогалина стосується адрес, які *gateway* сам резолвить і до яких сам підключається. Чи NetworkPolicy у namespace агента охоплює це з'єднання від gateway — `[UNVERIFIED]`: gateway працює в `ate-system`, а не в namespace агента.
- Чи CNI Platform на kind взагалі виконує NetworkPolicy — `[UNVERIFIED]`.

Форма правила (**ескіз** `inferred`, цією лабою не застосовується; справжній маніфест веде Platform repo). У NetworkPolicy немає «deny», тож блок — це allow-all-except:
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: block-cloud-metadata}
spec:
  podSelector: {}
  policyTypes: [Egress]
  egress:
  - to:
    - ipBlock: {cidr: 0.0.0.0/0, except: [169.254.169.254/32]}
```
Обережно: політика, що вибирає pod і має `Egress`, відрізає все, чого немає в списку. Запис `0.0.0.0/0` лишає решту призначень відкритими; DNS і виклики Substrate мають і далі працювати. Спершу перевірте в окремому namespace.

**Доповнення до checkpoint.** Відкрийте Platform repo і знайдіть (а) пошук, що не повертає жодного `EgressPolicy` із `*`, і (б) NetworkPolicy для `169.254.169.254/32` у namespace агента; запишіть, що саме знайти не вдалося.

## Шаблони під конкретну мову (додано 2026-11-27)

Шаблон для Python — один із трьох. Кожен поєднує образ, зафіксований за digest, і рівно ті origin, які потрібні менеджеру пакетів цієї мови. **НЕ ПЕРЕВІРЕНО (UNTESTED)**; digest-и отримано через `crane digest` 2026-11-27 (теги рухаються: перед використанням отримайте digest знову).

| Мова | Файли | Образ | Origin в EgressPolicy |
|---|---|---|---|
| Python | `10-egresspolicy-pypi.yaml`, `21-sandboxtemplate-with-egress.yaml` | `python:3.13-slim` | `https://pypi.org`, `https://files.pythonhosted.org` |
| Go | `22-sandboxtemplate-go.yaml` | `golang:1.27.3` | `https://proxy.golang.org`, `https://sum.golang.org` (типові `GOPROXY` і `GOSUMDB`) |
| Java | `23-sandboxtemplate-java.yaml` | `eclipse-temurin:25-jdk` | `https://repo.maven.apache.org` (Maven Central) |

Приватний proxy або mirror замінює ці origin. Чи потрібні збірці інші хости — `[UNVERIFIED]`: додавайте origin лише тоді, коли завантаження не вдається, і ніколи не додавайте origin із `*` (ADR-0013).

## Checkpoints «known gaps» (ADR-0019)
Дві перевірки, що показують реальні межі fork поруч із правилами ADR-0013. **UNTESTED**: жодну не запускали; очікувані результати взято з `modules/ax-kagent-substrate-integration/PROPOSAL-2026-11-20.md`, вони `inferred` або `[UNVERIFIED]`. Команд не наведено, бо жодну не запускали; запишіть команду, яку ви використали, у таблицю доказів. Назви пулу й gateway у вашій інсталяції — `[UNVERIFIED]`.

**Перевірка 1: egress loopback.**
- Підготовка: тимчасовий actor із правилом egress, що дозволяє одне тестове hostname, яке резолвиться в `127.0.0.1` (публічне wildcard-DNS ім'я; оберіть і запишіть, `[UNVERIFIED]`). Правило `*` ніде поза цією перевіркою не використовуйте (ADR-0013 забороняє його в Platform repo) і видаліть actor після. На kind немає cloud metadata сервера, тож змістовна ціль — loopback.
- Upstream: Substrate `v1.0.1` відмовляє loopback, link-local і metadata-адресам після DNS-резолву (#3881; cherry-pick у release-1.0 як #3969). Очікується: HTTP 403 з тілом `egress gateway does not connect to loopback, link-local or metadata addresses` (`documented` у пропозиції).
- Fork `v1.0.0`: #3881 і #3969 у ньому **немає** (`observed` 2026-11-27: тег fork `563df06` від 2026-11-06 старший за merge #3881 від 2026-11-18; `resolved_address_filter` немає ні на тезі, ні в fork `main` від 2026-11-23; жоден PR форка його не переносить, див. `github/kagent.dev/substrate/`). Очікувано на fork: gateway не відмовляє (`inferred`; це прогалина).
- Як читати результат: якщо fork відмовляє, ADR-0013 — **додатковий захист**, а не виправлення прогалини, і речення лекції «у fork немає фільтра» треба виправити. Якщо не відмовляє, ADR-0013 закриває прогалину.

**Перевірка 2: resume timeout (upstream #3361).**
- Підготовка: перевантажте пул worker (пропозиція вказує на backlog #72, `demos/parking`) і зафіксуйте статус, який отримує клієнт, коли resume перевищує бюджет.
- Upstream `v1.0.1`: `503 actor <ref> is still resuming, retry`. Fork `v1.0.0`: очікується порожній 504 або gRPC `Unavailable` (`[UNVERIFIED]`).
- Чому це тут: клієнт може повторити запит на 503 з повідомленням, але не знає, що означає порожній 504; A2A-клієнт курсу (L3.5) і демо Suspend та resume (L1.5, L3.6) залежать від цієї поведінки.

**Checkpoint.** Запишіть для кожної перевірки: статус і тіло, які ви отримали, версію fork, яку ви запускали (версія чарту і тег образу `ateworker-gvisor`), і чи збіглося з очікуваним.

## Кроки
1. `kubectl apply -f 20-sandboxtemplate.yaml`; чекайте `Ready` (`kubectl -n kagent get sandboxtemplate py-tools -o yaml`). Підготовка golden snapshot може тривати хвилини; збої повторюються з backoff і дають `ActorTemplateRetrying`.
2. `./sandbox-session.sh`: створює sandbox, перевіряє `https://pypi.org` (очікується **заблоковано**), застосовує `10-egresspolicy-pypi.yaml` + `21-sandboxtemplate-with-egress.yaml`, створює другий sandbox, повторює перевірку (очікується `pypi status 200`), завантажує й читає файл у `/data/workspace`, видаляє обидва.
3. `kubectl -n kagent get sandboxtemplate py-tools -o jsonpath='{.status.conditions[?(@.type=="EgressPoliciesApplied")]}'` — очікується `True / Applied`. Зламайте: вкажіть неіснуючу політику й побачите `EgressPolicyNotFound`.
4. Для Agent: `30-agent-with-egress.yaml` (egress обирається на Agent, не на template).
5. Необов'язково: `11-egresspolicy-credential.yaml` — ін'єкція заголовка з placeholder.

## Checkpoint
- [ ] Ви бачили, як та сама перевірка падає, а потім проходить, і можете назвати змінений об'єкт (політика + посилання в template).
- [ ] Ви називаєте три межі: без IP, без шляхів, wildcard = рівно одна мітка; посилання лише додають доступ.
- [ ] Ви знаєте, що namespace — межа спільного використання політик та їхніх credentials.
- [ ] Ви називаєте обидва правила ADR-0013 і причину одним реченням (у форку немає post-resolution address filter з upstream v1.0.1).
- [ ] Ви записали результат перевірки egress loopback і перевірки resume timeout або позначили їх як не запущені.

## Докази
| Твердження | Позначка |
|---|---|
| Поля й семантика EgressPolicy / SandboxTemplate | `observed` у `egress-policies.md`, `sandboxes.md`, типах v1alpha3 |
| Команди й прапори CLI | `observed` у `go/core/cli/internal/commands/sandbox` |
| Upstream #3881 (cherry-pick у release-1.0 як #3969) відмовляє loopback, link-local і metadata-адресам | `documented` (дослідницька пропозиція 2026-11-20 і бриф 2026-11-27); #3969 тут не перечитано |
| Fork `v1.0.0` містить #3881/#3969 | Ні: `observed` 2026-11-27 (тег старший за merge; фільтра немає ні на тезі, ні в fork `main` від 2026-11-23) |
| Resume timeout: 503 в upstream `v1.0.1`, порожній 504 або `Unavailable` у fork | upstream `documented`; fork `[UNVERIFIED]` |
| У форку `v1.0.0` немає post-resolution address filter з upstream `v1.0.1` | `observed` (grep `atenet-egress.yaml`, дослідження 2026-11-20/21); поведінка на кластері `[UNVERIFIED]` |
| NetworkPolicy у namespace агента зупиняє власне з'єднання gateway до `169.254.169.254` | `[UNVERIFIED]` |
| Пул `kagent-default` і snapshot location = типові значення чарту | `inferred`, `[UNVERIFIED]` |
| `config.sandboxes.guestImage` задається у values чарту kagent на Platform (Platform ставиться через чарт, а не `kagent install`, ADR-0002/0005) | `[UNVERIFIED]` |
| Python `urllib` довіряє MITM CA через `SSL_CERT_FILE` | `[UNVERIFIED]` |
