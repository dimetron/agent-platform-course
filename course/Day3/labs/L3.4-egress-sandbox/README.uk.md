# L3.4 — EgressPolicy, SandboxTemplate і CLI sandbox

> Переклад з `README.md` (джерело: англійська). Працює на Platform з Day 1; нічого не встановлює. Наступна лаба на тому самому egress gateway: [L3.6 credential brokering](../L3.6-credential-brokering/README.uk.md).

**Що запускали 2026-12-13** (кластер, встановлений з нуля). Спершу дефект: `SandboxTemplate` `py-tools` лишався не Ready, "sandbox workload and guest images must be pinned by sha256 digest", бо chart kagent лишає `config.sandboxes.guestImage` порожнім. Platform тепер його задає (`images.sandboxGuest` у lock-файлі); з ним шаблон став Ready приблизно за хвилину. Далі, через CLI kagent: sandbox із `20-sandboxtemplate.yaml` не дістав `https://pypi.org` (проба завершилась з кодом 1); після `10-egresspolicy-pypi.yaml` і `21-sandboxtemplate-with-egress.yaml` новий sandbox надрукував `pypi status 200`; завантаження файла записало 22 байти. Жоден `EgressPolicy` не мав `*`. `kagent sandbox create` друкує таблицю, перша колонка якої — ID. Не запускали: `sandbox-session.sh` як скрипт (він питає ID), політику з credential `11`, шаблони Go і Java, дві проби known gaps.

**Запис:** [recording.gif](recording.gif) (заблоковано, потім дозволено через `EgressPolicy`), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape) 2026-12-13, на кластері, встановленому з нуля. Щоб записати знову: `vhs recording.tape` у цій теці.

## Мета
Точка розширення 2 з 3: `SandboxTemplate` (середовище на Substrate) і мережеве правило для нього — `EgressPolicy`. За замовчуванням заборонено все: standalone sandbox не має egress. Час: 45 хв.

## Правила egress на Platform і навіщо вони
У Platform repo діють два правила, а ця лаба вчить, чому вони такі:
1. **Жоден `EgressPolicy` не може дозволяти `*`.** Перелічуйте явні hostname, як `10-egresspolicy-pypi.yaml`.
2. **NetworkPolicy блокує `169.254.169.254/32`** (адреса cloud metadata) з кожного namespace агентів.

**Чому.** У kagent fork `kagent-dev/substrate v1.0.0` немає egress hardening, яке додав upstream `agent-substrate/substrate v1.0.1`. Upstream v1.0.1 змушує egress gateway відмовлятися з'єднуватися з loopback, link-local, unspecified і cloud-metadata адресами **після** DNS-резолвінгу (#3881). До цього виправлення actor із правилом `*` міг дістатися metadata-сервера чи admin-порту Envoy через gateway: за hostname, заголовком Host або SNI, що резолвиться в таку адресу. Наш pin використовує fork, тож Platform закриває прогалину сама, а не чекає. Не кажіть, що «kagent v1.0.1 містить Substrate v1.0.1»: це не так (fork `v1.1.0-alpha1` теж його не має). <!-- pin:evidence -->

Подавайте це як upstream-факт плюс прогалину форка, а не як те, що виправив курс. Дві межі, які треба сказати вголос:
- `ateworker` уже відкидає link-local пакети, що виходять із *sandbox*. Прогалина стосується адрес, які *gateway* сам резолвить і до яких сам підключається. Чи NetworkPolicy у namespace агента охоплює це з'єднання від gateway.
- Чи CNI Platform на kind взагалі виконує NetworkPolicy.

Форма правила (справжній маніфест веде Platform repo). У NetworkPolicy немає «deny», тож блок — це allow-all-except:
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

Шаблон для Python — один із трьох. Кожен поєднує образ, зафіксований за digest, і рівно ті origin, які потрібні менеджеру пакетів цієї мови.

| Мова | Файли | Образ | Origin в EgressPolicy |
|---|---|---|---|
| Python | `10-egresspolicy-pypi.yaml`, `21-sandboxtemplate-with-egress.yaml` | `python:3.13-slim` | `https://pypi.org`, `https://files.pythonhosted.org` |
| Go | `22-sandboxtemplate-go.yaml` | `golang:1.27.5` | `https://proxy.golang.org`, `https://sum.golang.org` (типові `GOPROXY` і `GOSUMDB`) |
| Java | `23-sandboxtemplate-java.yaml` | `eclipse-temurin:25-jdk` | `https://repo.maven.apache.org` (Maven Central) |

Приватний proxy або mirror замінює ці origin. Чи потрібні збірці інші хости.

## Checkpoints «known gaps»
Дві перевірки, що показують реальні межі fork поруч із правилами ADR-0013. Команд не наведено, бо жодну не запускали; запишіть команду, яку ви використали, у таблицю доказів. Назви пулу й gateway у вашій інсталяції.

**Перевірка 1: egress loopback.**
- Підготовка: тимчасовий actor із правилом egress, що дозволяє одне тестове hostname, яке резолвиться в `127.0.0.1` (публічне wildcard-DNS ім'я). Правило `*` ніде поза цією перевіркою не використовуйте і видаліть actor після. На kind немає cloud metadata сервера, тож змістовна ціль — loopback.
- Upstream: Substrate `v1.0.1` відмовляє loopback, link-local і metadata-адресам після DNS-резолву (#3881; cherry-pick у release-1.0 як #3969). Очікується: HTTP 403 з тілом `egress gateway does not connect to loopback, link-local or metadata addresses`.
- Fork `v1.0.0`: #3881 і #3969 у ньому **немає** (`resolved_address_filter` немає ні на тезі, ні в fork `main` від 2026-11-23; жоден PR форка його не переносить, див. `github/kagent.dev/substrate/`). Очікувано на fork: gateway не відмовляє (це прогалина).
- Як читати результат: якщо fork відмовляє, ADR-0013 — **додатковий захист**, а не виправлення прогалини, і речення лекції «у fork немає фільтра» треба виправити. Якщо не відмовляє, ADR-0013 закриває прогалину.
- **Запускали знову 2026-12-27 на fork `v1.0.1`** (`SandboxTemplate` з `EgressPolicy` для `http://localtest.me` і `http://169.254.169.254.nip.io`; сервер-замінник на вузлі за адресою `169.254.169.254:80`). Із sandbox: `http://localtest.me/` → `HTTP 405 invalid gRPC request method "GET"`, тобто gateway досі **не** відмовляє хосту, який резолвиться в loopback (`503 backend not allowed`, про який повідомляли для цієї перевірки, не з'явився). `http://169.254.169.254.nip.io/` і сама адреса → `No route to host`: sandbox не має маршруту до link-local діапазону, до сервера-замінника запит не дійшов. Хост поза політикою → `Name or service not known`. Звичайний pod у namespace `kagent` до сервера-замінника дійшов (`METADATA-REACHED`), доки не застосували NetworkPolicy `no-cloud-metadata`; після неї виклик завершився timeout. Отже, NetworkPolicy з ADR-0013 важлива для звичайних pod, а відсутній фільтр важливий для loopback.

**Перевірка 2: resume timeout (upstream #3361).Запускали 2026-12-14 на Platform, з pool з одного worker** (тимчасові `WorkerPool` і `SandboxTemplate`; один worker бере 12 Actors по 1 CPU). З 12 працюючими sandbox 13-й `sandbox create` менш ніж за секунду завершився з `rpc error: code = Unavailable desc = Sandbox operation failed`. Призупинений sandbox, місце якого зайняли, так само не відновився; він лишився в `RUNTIME_STATE_SUSPENDED` з операцією `RUNTIME_OPERATION_RESUME` і приміткою "Runtime operation is pending; retry the lifecycle request". Після звільнення місця він сам не відновився за 60 с; другий `sandbox resume` спрацював одразу. Отже, на fork клієнт бачить `Unavailable` і має повторити запит. Чого тут немає: resume, який почався і перевищив свій бюджет часу (випадок #3361), і HTTP-статус, який отримує A2A-клієнт, — цього не бачили.
- Підготовка: перевантажте пул worker (пропозиція вказує на backlog #72, `demos/parking`) і зафіксуйте статус, який отримує клієнт, коли resume перевищує бюджет.
- Upstream `v1.0.1`: `503 actor <ref> is still resuming, retry`. Fork `v1.0.0`: очікується порожній 504 або gRPC `Unavailable`.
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
