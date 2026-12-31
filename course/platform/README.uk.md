# Platform repo (основа шаблону курсу)

> Переклад з `README.md` (англійською). Команди, шляхи та назви ресурсів ідентичні.

Один записаний прогін з нуля встановив усе з таблиці нижче, увів `learner` в ArgoCD, UI kagent і UI agentgateway через Keycloak і довів тестовий Agent до Ready: 44 checkpoints пройдено, жоден не впав, один пропущено. Не перевірено: Codespace, Platform repo на GitHub. Двох компонентів Platform у цьому репозиторії ще немає: agentevals і CI runner.
English: [README.md](README.md). Рішення: ADR-0002, ADR-0003, ADR-0004, ADR-0005, ADR-0008, ADR-0009.

Як це виглядає після встановлення: [screens/README.uk.md](screens/README.uk.md). Чому встановлення влаштоване саме так (скрипт, кореневий Application, waves, `task`): [WHY.uk.md](WHY.uk.md).

Ця тека — вміст **Platform repo** слухача. ArgoCD встановлює з неї Platform (**Production install**). Вона стане шаблонним репозиторієм курсу, коли в ній будуть усі компоненти Platform; доти вона живе тут.

## Що вона встановлює сьогодні

| Wave | Application | Що це |
|---|---|---|
| 0 | `namespaces`, `kagent-crds`, `substrate-crds`, `cnpg-operator`, `gateway-api-crds`, `agentgateway-crds`, `keycloak-operator` | namespaces, CRD, оператори |
| 1 | `substrate-bootstrap`, `sso-secrets` | Job, що створює 5 CA pools Substrate, JWT pool, `actor-id-ca-certs`, ConfigMap `ate-api-authentication` і облікові дані RustFS; Job, що створює OIDC client secrets, cookie secrets і пароль learner. Обидва створюють лише те, чого ще немає |
| 2 | `substrate-podcert`, `postgres` | pod-certificate controller; три CloudNativePG Cluster (`kagent-pg`, `substrate-pg`, `keycloak-pg`), upstream setup SQL і чотири Secrets із рядками підключення |
| 3 | `trust-bundle-gate` | чекає, доки три trust bundles pod-certificate стануть live |
| 4 | `substrate-atelet` | агент на вузлі |
| 5 | `substrate`, `keycloak` | control plane Substrate, його gateways і RustFS (bucket `ate-snapshots`); Keycloak і realm `platform` (користувач `learner`, група `platform-admins`, один client на кожен UI). Keycloak потребує лише waves 1 і 2; він тут, щоб waves Substrate на нього не чекали |
| 6 | `kagent`, `agentgateway`, `agent-memory` | kagent із WorkerPool `kagent-default`, трьома типовими Harness і oauth2-proxy перед його UI; контролер gateway; agent memory (kbnook, MCP-сервер із notebooks markdown-нотаток, що лежать у bucket `agent-memory` у RustFS) |
| 7 | `agentgateway-routes`, `ingress` | Gateway `agentgateway-proxy`, backend `llm` з маршрутом до обраного провайдера моделі та UI agentgateway за oauth2-proxy; Gateway `platform-ingress` з одним маршрутом на кожен UI |

Перед ArgoCD `bootstrap.sh` встановлює в кластері **Gitea** і надсилає туди цю робочу теку. ArgoCD читає Platform repo звідти, якщо ви не задали `PLATFORM_REPO_URL`.

**Ще немає в цьому репозиторії**: agentevals, self-hosted CI runner і digests образів у lock-файлі (він фіксує лише версії та digests чартів). S3 store — це RustFS із чарту `substrate`; Langfuse зберігає там свої blobs (bucket `langfuse`). Dev container для Codespace лежить у корені репозиторію для студентів (`.devcontainer/`).

## Вхід: `http://<name>.localhost:8080`

kind відображає порт `8080` вашої машини на Gateway `platform-ingress`. Браузер резолвить будь-яке ім'я `*.localhost` на вашу власну машину, тож нічого додавати в `/etc/hosts` і тримати запущений port-forward не потрібно. Якщо порт `8080` зайнятий іншою програмою, задайте `HOST_PORT` (у shell або в `.env`, наприклад `HOST_PORT=8081`) до встановлення: тоді кожна адреса на цій сторінці використовує цей порт. Порт фіксується під час створення кластера.

| Адреса | Що | Вхід |
|---|---|---|
| `http://argocd.localhost:8080` | ArgoCD | **Log in via Keycloak** (Dex в ArgoCD питає Keycloak); `platform-admins` — адміністратори ArgoCD |
| `http://kagent.localhost:8080` | UI kagent | Keycloak, через oauth2-proxy |
| `http://agentgateway.localhost:8080` | адмін-UI agentgateway | Keycloak, через oauth2-proxy |
| `http://kagent-api.localhost:8080` | API контролера kagent, для kagent CLI: `kagent agent list --api-url http://kagent-api.localhost:8080` (для `kagent agent invoke` додайте `--gateway-url` з тією самою адресою) | немає: досяжний так само, як port-forward до контролера, лише з вашої машини |
| `http://phoenix.localhost:8080` | Phoenix: traces кожного виклику моделі та tool (типове сховище traces) | немає |
| `http://langfuse.localhost:8080` | Langfuse, лише з `OBSERVABILITY_PROVIDER=langfuse` | кнопка **Keycloak** на сторінці входу (Langfuse сам звертається до Keycloak); email `learner@platform.localhost` із тим самим паролем теж працює |
| `http://tempo.localhost:8080/api/search` | API запитів Tempo, лише з `OBSERVABILITY_PROVIDER=tempo` (без UI) | немає |
| `http://keycloak.localhost:8080` | Keycloak | адмін-консоль використовує Secret `keycloak/keycloak-initial-admin` (показати: `task password-keycloak`; усі логіни: `task passwords`) |
| `http://gitea.localhost:8080` | Gitea, Platform repo | користувач `platform`, Secret `gitea/gitea-admin`; не на SSO |

Один користувач для чотирьох входів через SSO: `learner`. Пароль створюється в кластері:

```bash
kubectl --context kind-platform get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d
```

Дві речі, які варто знати:

- **Pods не можуть користуватися адресою `.localhost`.** Усередині кластера Keycloak — це `http://keycloak-service.keycloak.svc:8080`. Токени завжди містять публічного видавця `http://keycloak.localhost:8080/realms/platform`; oauth2-proxy і Dex налаштовано з обома адресами.
- **Сам контролер kagent досі приймає неавтентифіковані виклики** (`config.server.auth.mode: insecure`). SSO захищає лише шлях через UI. Перемикання контролера на `trusted-proxy` і закриття прямого шляху через NetworkPolicy — крок Дня 3; його не запускали, бо kagent CLI `v1.0.1` не вміє надсилати токен.

## Необов'язково: встановлення з термінальним UI

Не перевірено: введення ключа у форму, невдале встановлення, ctrl+c під час встановлення, Linux, WSL, Codespace.

`bootstrap/bootstrap-tui.sh` виконує те саме встановлення, але з екраном перед ним. Він питає ім'я кластера, провайдера за замовчуванням, ключ (якщо жодного не знайдено), модель, модель для кожного іншого провайдера зі знайденим ключем і кількість workers, потім запускає `bootstrap.sh` із цим вибором, показує його вивід крок за кроком і перелічує ArgoCD Applications, доки кожен не стане Synced і Healthy.

```bash
./bootstrap/bootstrap-tui.sh            # або: task tui
./bootstrap/bootstrap-tui.sh --watch    # лише стежити за кластером, який уже встановлюється
```

- Потрібні Go (він уже є серед вимог) і термінал. Перший запуск завантажує модулі та компілює програму.
- Він читає ті самі змінні, що й `bootstrap.sh`: спершу ваш shell, потім `.env` або `ENV_FILE`. Він показує, чи знайдено ключ, але ніколи не показує його значення.
- Власної логіки встановлення він не має. У скрипті, pipe або CI й далі використовуйте `bootstrap.sh`; у ньому нічого не змінилося.
- У блоці «Optional components» форма має три перемикачі: pi-go Harness, Istio Add-on і HTTPS listener (пробіл вмикає або вимикає).
- Tailscale Add-on і Claude Harness у формі немає: вони вмикаються, коли знайдено їхні ключі, як і з `bootstrap.sh`.

## Необов'язково: Tailscale Add-on

(записи: [2026-12-10], [2026-12-11]). Не перевірено: другий пристрій, WSL, Linux, Codespace. Жоден Day його не потребує.

Platform доступна лише на localhost. Tailscale Add-on дає Service адресу у вашому власному tailnet, тож телефон або другий комп'ютер може викликати ваших агентів. Він вимкнений, доки ви його не ввімкнете.

1. В адмін-консолі Tailscale: додайте `"tag:k8s-operator": []` і `"tag:k8s": ["tag:k8s-operator"]` до `tagOwners` у policy file, увімкніть MagicDNS і HTTPS certificates та створіть OAuth client зі scopes **Devices Core** і **Auth Keys** (обидва write) і тегом `tag:k8s-operator`.
2. Запишіть client у `.env` (див. `.env.example`) або у свій shell:

   ```bash
   TS_OAUTH_CLIENT_ID=kAbCdEf12CNTRL
   TS_OAUTH_CLIENT_SECRET=tskey-client-kAbCdEf12CNTRL-AbCdEfGhIjKlMnOpQrStUvWxYz123456
   ```

3. Запустіть `task up` (або `./bootstrap/bootstrap.sh`) ще раз. Він запише Secret `tailscale/operator-oauth` і додасть два Application: `tailscale-operator` (wave 1) і `tailscale` (wave 8).
4. `task tailnet` друкує адреси, наприклад `https://agent-platform-course-kagent.<your-tailnet>.ts.net`.

Що саме відкрито, визначає список `tailscale.expose` в `apps/values.yaml`. Типово це один Service: API контролера kagent. Дві речі, які варто знати:

- **Цей API не має входу.** Кожен, кому policy вашого tailnet дозволяє дістатися до пристрою `agent-platform-course-kagent`, може викликати ваших агентів. Тримайте tailnet лише для себе або звузьте policy.
- **UI для браузера не відкриті.** Їхній вхід прив'язаний до `http://<name>.localhost:8080`, тому вони лишаються на вашому комп'ютері.

Щоб вимкнути Add-on, приберіть обидві змінні й запустіть `task up` ще раз; потім видаліть пристрої в адмін-консолі Tailscale.

## Ролі та користувачі realm із Git

`KeycloakRealmImport` створює realm `platform` один раз і ніколи його не оновлює. Те, що має й далі йти за Git, — це список у `components/keycloak/values.yaml`:

```yaml
realmConfig:
  roles:
    - { name: mcp-user, description: "May call the read-only MCP tools" }
    - { name: mcp-admin, description: "May call every MCP tool" }
  users:
    - { username: alice, firstName: Alice, lastName: Admin, roles: [mcp-user, mcp-admin] }
    - { username: bob, firstName: Bob, lastName: User, roles: [mcp-user] }
```

Після кожного sync Application `keycloak` Job `keycloak-realm-config` (keycloak-config-cli) приводить realm у відповідність до списку. Змініть його, виконайте `task push`, і приблизно за 20 секунд новий токен несе нову роль. `task password-users` друкує один згенерований пароль цих користувачів; у Git його немає. Day 3 (лабораторна L3.3) використовує ці ролі для авторизації per-tool.

Той самий список можна змінювати малою командою на Go, `realmctl` (`course/platform/tools/realmctl`), через `task users`. Вона редагує лише `realmConfig` у цьому файлі; Keycloak змінюється, коли файл потрапляє в Platform repo і ArgoCD виконує sync.

```bash
task users -- list                         # що каже Git
task users -- grant bob mcp-admin          # відредагувати файл
task users -- status                       # Git поруч із Keycloak: bob — DIFFERENT, доки зміну не застосовано
task users -- apply                        # push у Gitea кластера, чекати на Job, показати статус
task users -- add carol --roles mcp-user   # також: revoke, remove, role add, role remove
```

`remove` каже те, чого Job не робить: користувач лишається в Keycloak, і `status` тоді показує його як "STILL IN KEYCLOAK". Із власним Git remote робіть commit і push замість `apply`.

Що йде за Git, а що ні (усе побачено в прогоні):

- Роль або користувач, доданий до списку, створюється. `roles` користувача встановлюються точно за списком.
- Роль, прибрана зі списку, видаляється. **Користувач, прибраний зі списку, лишається в Keycloak і далі може увійти.**
- Зміна, зроблена руками в Keycloak, лишається до наступного sync `keycloak`; ArgoCD її не помічає.
- Токен, виданий до зміни, несе старі ролі, доки не спливе (5 хвилин).
- Клієнти, група `platform-admins` і користувач `learner` походять з імпорту realm, їх не чіпають.

## Необов'язково: HTTPS на вході для браузера

З нуля і з браузера не запускали.

`INGRESS_TLS=true` у `.env` (або в shell), потім `task up`. Gateway `platform-ingress` отримує другий listener на порту 8443, який віддає ті самі маршрути через TLS. cert-manager створює CA цієї Platform і сертифікат з іменем хоста кожного маршруту та поновлює його.

```bash
kubectl port-forward -n agentgateway-system svc/platform-ingress-nodeport 8443:8443 &
kubectl get secret platform-ca -n agentgateway-system -o jsonpath='{.data.ca\.crt}' | base64 -d > platform-ca.crt
curl --cacert platform-ca.crt https://keycloak.localhost:8443/realms/platform/.well-known/openid-configuration
```

- На 8443 не відображено порт хоста, тому потрібен port-forward.
- Вхід у UI лишається прив'язаним до `http://<name>.localhost:8080`. Listener потрібен клієнтам із токеном і щоб побачити, де закінчується TLS.
- Агентові не можна сказати довіряти цьому CA: `RemoteMCPServer.tls` і `ModelConfig.tls` мають лише `disableVerify`.

## Необов'язково: Istio Add-on (ambient mesh, з Kiali)

Один раз запускали і з нуля (install test PASS 83; з mesh Keycloak стартує на кілька хвилин довше). Він необов’язковий і вимкнений за замовчуванням. Жоден день від нього не залежить.

`ISTIO=true` у `.env` (або в shell), потім `task up`; або рядок «Istio Add-on» в інсталяторі TUI. Він встановлює Istio `1.32.1` в ambient mode: `istiod`, node agent `istio-cni` і `ztunnel`, який несе трафік pod-ів у mesh через mutual TLS. Sidecar не додається, жоден pod не перезапускається. Разом близько 330 Mi.

| Налаштування (`istio` в `apps/values.yaml`) | За замовчуванням | Що робить |
|---|---|---|
| `ambientNamespaces` | `agentgateway-system`, `keycloak`, `observability`, `kagent` | namespace, чиї pod-и входять у mesh |
| `waypointNamespaces` | `keycloak`, `observability` | по одному waypoint proxy: він читає HTTP, тож Kiali показує там запити, коди відповідей і затримку; деінде Kiali показує байти за секунду |
| `kiali.enabled` | `true` | Kiali на `http://kiali.localhost:8080` (без входу, лише читання) |
| `prometheus.enabled` | `true` | малий Prometheus, що тримає метрики mesh, а також CPU і пам'ять вузла, namespace і контейнерів 24 години на volume. Без route: `kubectl -n istio-system port-forward svc/prometheus 9090`. Він потрібен Kiali, тож лишається, доки `kiali.enabled` дорівнює `true`; якщо вимкнути обидва, історія видаляється |

Що треба знати:

- **Два pod-и в mesh говорять через mutual TLS; pod поза mesh і далі заходить відкритим текстом.** Політика лишається `PERMISSIVE`. Щоб побачити, як було: `kubectl -n istio-system logs ds/ztunnel` називає обидві ідентичності (`src.identity`, `dst.identity`) і порт 15008 для з'єднання в mesh.
- **NetworkPolicy на pod-і в mesh має впускати TCP 15008.** Власні політики Platform отримують це правило. Без нього виклик зависає на 10 секунд (побачено з політикою, яку створює Keycloak Operator).
- **Ніколи не ставте waypoint у `agentgateway-system`.** Тоді gateway не можуть знову під'єднатися до свого контролера і далі працюють з останньою конфігурацією (побачено в прогоні).
- **Після перезапуску машини або Docker зачекайте близько семи хвилин.** Pod-и, що стартують раніше за node agent Istio, опиняються поза mesh, тоді як mesh і далі шле трафік до них на порт 15008; контролер kagent тоді не може дістати свою базу. Pod `mesh-repair` (частина Add-on) знаходить такі pod-и й перезапускає їх; у прогоні Platform була здорова через 6,5 хвилини після перезапуску вузла, без жодної команди руками. `task mesh` показує, які pod-и ztunnel справді обслуговує; `task mesh-repair` робить ремонт один раз руками.
- **Вимкнення:** приберіть `ISTIO` (або зніміть позначку в TUI) і виконайте `task up`. Mesh зник приблизно за хвилину; CRD Istio лишаються. Перша Session після ввімкнення чи вимкнення Add-on у прогоні один раз не створилась; наступна спрацювала.
- **`ate-system` не в mesh.** Substrate має власні pod-сертифікати й NetworkPolicy. Тому виклик від Actor через egress gateway Substrate до agentgateway цей Add-on не переводить на mutual TLS.
- Istio `1.32` називає підтримуваними Kubernetes 1.33–1.37; вузол Platform — `v1.37.0`. Charts беруться з Helm-репозиторію Istio `https://blob.istio.io/istio-release/charts` (в OCI-реєстрі Istio немає chart, новішого за `1.30`).

## Необов'язково: Grafana

Не перевірено: встановлення з нуля.

`ISTIO=true` і `GRAFANA=true` у `.env` (або в shell), потім `task up`. Grafana `13.4.1` відкривається на `http://grafana.localhost:8080`, без входу і лише для читання. Вона читає малий Prometheus з Istio Add-on, тож без `ISTIO=true` (або з `istio.kiali.enabled: false`) її не буде встановлено.

| Dashboard | Що показує |
|---|---|
| Platform: cluster status (головна сторінка) | nodes, Applications, перезапуски, наскільки зайняті CPU, пам'ять і томи, і що їх займає |
| Platform: workloads | CPU, пам'ять, томи й нещодавно запущені контейнери вибраних namespaces |
| Platform: models and tools | виклики моделей, tokens, орієнтовна вартість, затримка й виклики MCP tools, з agentgateway |
| Platform: PostgreSQL | з'єднання, транзакції, розмір і резервні копії кожного кластера баз даних |
| Platform: Substrate workers | поди worker та їхні nodes: готові й відсутні workers, actors, використані й зарезервовані CPU та пам'ять, кеші |
| Platform: Substrate actors | як швидко прокидаються агенти, що використовує кожен агент, ще не збережені snapshots |
| Platform: mesh traffic | запити, помилки й затримку для namespaces із waypoint; байти та mutual TLS для всього mesh |

- Dashboard є JSON-файлом у `components/grafana/dashboards/`: додайте або змініть файл і запустіть `task push`. У браузері нічого зберегти не можна.
- Історія така довга, як її тримає Prometheus. Власного тому Grafana не має.
- Щоб вимкнути: приберіть `GRAFANA` і запустіть `task up`.
- CLI Grafana [`gcx`](https://github.com/grafana/gcx) (перевірено: `1.12.0`) читає її без token; запис відхиляється (403). `gcx` може не знайти адресу `*.localhost`, тож прокиньте порт:

```bash
kubectl -n istio-system port-forward svc/grafana 3000:3000 &
export GRAFANA_SERVER=http://localhost:3000 GRAFANA_ORG_ID=1
gcx config check
gcx metrics query -d prometheus 'sum(up)'
```

## Необов'язково: власний кластер (k3s)

Типово `task up` створює кластер kind. Якщо ваш поточний context kubectl - кластер k3s, `task up` знаходить його, пропускає kind і встановлює туди; Docker і kind не потрібні. Для іншого кластера, або якщо ви часто перемикаєте contexts, задайте `KUBE_CONTEXT=<context>` у `.env` або в shell. Щоб отримати kind, хоча поточний context - k3s: `CLUSTER=platform task up`, і той самий `CLUSTER` для решти tasks. На власному кластері усі tasks (`task password`, `task health`, `task push`, `task users`, `task mesh`) використовують його; `task down` відмовляє, бо кластер не належить Platform.

- Кластеру потрібні Pod Certificate APIs (у Kubernetes 1.37 вони є) і `net.ipv4.conf.all.proxy_arp=1` на кожному node. `bootstrap.sh` перевіряє обидва й зупиняється, якщо їх немає.
- На k3s Platform не ставить свій `metrics-server` (у k3s він є).
- Вхід - NodePort `30080`. Якщо порти node недоступні з вашої машини, запустіть `task forward` і тримайте його відкритим: `http://<name>.localhost:30080`.

## Резервні копії баз даних

Кожна база PostgreSQL у Platform (kagent, Substrate, Keycloak, agentgateway; Langfuse, коли він сховище traces) має резервну копію в bucket `postgres-backups` у RustFS: WAL постійно, повна копія щодня о 03:00, зберігається 7 днів. Перевірка: `kubectl get backups -A`. Змінити - в `apps/values.yaml` (`postgresBackup`). Відновлення - засобами CloudNativePG: новий Cluster з `bootstrap.recovery` з цього object store.

## Необов'язково: більше workers

WorkerPool `kagent-default` має один worker. Один worker виконує один actor одночасно, тож активна лише одна Session, а решта чекають або лишаються призупиненими. Задайте `WORKERS` у `.env` або у своєму shell і запустіть `task up` ще раз:

```bash
WORKERS=3 task up
```

Виміряно 2026-12-10 (macOS arm64, один запуск): worker без навантаження займав 12-13 Mi, worker з активним actor 72 Mi. Поди worker не мають ліміту пам'яті, тож пам'ять, яку агент використовує під час роботи, додається зверху.

## Необов'язково: Claude Harness

Не перевірено: Agent у kagent UI, `CLAUDE_MODEL`, WSL, Linux, Codespace. Жоден Day його не потребує.

Chart kagent встановлює Harness `claude-default`, але Agent на ньому не стартує з моделлю Platform за замовчуванням: Claude Harness приймає лише модель Anthropic (`Claude does not support ModelConfig provider "OpenAI"`). Дайте Platform ключ Anthropic, і вона додасть усе, що потрібно цьому Harness, хоч який провайдер використовують інші агенти:

```bash
ANTHROPIC_API_KEY=sk-ant-... task up     # або запишіть ключ у .env
```

| Що додається | Де | Навіщо |
|---|---|---|
| Secret `claude-secret` | `agentgateway-system`, його записує `bootstrap.sh` | єдина копія ключа |
| `AgentgatewayModel` `claude` | `agentgateway-system` | кожна назва моделі, що починається з `claude-`, іде до Anthropic; gateway обслуговує для неї `/v1/messages` |
| ModelConfig `claude-model-config` | `kagent` | провайдер `Anthropic`, base URL gateway, модель `claude-haiku-5-5` (змінюється через `CLAUDE_MODEL`) |
| ключ `claude` у Secret `agentgateway-virtual-keys` | `kagent` | virtual key, який Claude runtime показує gateway (див. «Virtual keys» нижче) |
| Agent `claude` | `kagent` | агент на `claude-default`, з яким можна поговорити |

Спробуйте: `task chat AGENT=claude TASK="Hi"` або відкрийте Agent `claude` у kagent UI. Для власного Agent на цьому Harness задайте `harnessRef.name: claude-default` і `modelConfig.name: claude-model-config`.

## AgentBuilder: агент, що створює агентів

Не перевірено: kagent UI, запит, який він має відхилити.

Platform встановлює один власний Agent, `agent-builder`. Скажіть йому, який агент вам потрібен; він малює агента як Mermaid-діаграму, пише об'єкти kagent, застосовує їх, повідомляє conditions і може читати traces нового агента в Langfuse.

```bash
task chat AGENT=agent-builder TASK="Create an agent named ns-reporter that can only list Kubernetes resources. Use the default model."
task chat AGENT=ns-reporter TASK="How many namespaces are there?"
task chat AGENT=agent-builder TASK="Find the last run of ns-reporter in Langfuse: which tool did it call, and what is the trace id?"
task chat AGENT=agent-builder TASK="Show me the traces of the kagent Session <id> in Langfuse, one line per turn."
```

| Що він має | Навіщо |
|---|---|
| system prompt із короткою довідкою про kagent | форми Agent, ModelConfig, RemoteMCPServer, AgentTemplate і EgressPolicy так, як їх використовує ця Platform, і його правила |
| `kagent-tools`: лише tools для читання | щоб дивитися на кластер. Із Gitea в кластері він не має tool, що пише в кластер: створює і змінює агентів лише через Git (файл у `components/agents/custom/` або `workflows/`), а потім синхронізує Argo CD. Без цієї Gitea він має ще `k8s_apply_manifest` і `k8s_patch_resource` |
| `kagent-api-tools` | Sessions і checkpoints |
| `langfuse`: тринадцять tools для читання | власний MCP-сервер Langfuse (`/api/public/mcp`), через agentgateway, як і решта: traces однієї Session по ходах, метрики, scores |
| `workflow-validator`: validate, dry run, reference | щоб зібрати workflow-агента: перевіряє документ і проганяє кожен маршрут офлайн, перш ніж щось застосувати, а потім надсилає тестовий хід |
| `argocd`: читати Applications, синхронізувати одну | щоб застосувати коміт одразу і повідомити про sync; від імені облікового запису Argo CD `agents`, якому дозволено лише читати і синхронізувати |
| `gitea`: прочитати файл або теку, записати файл | із Gitea в кластері: щоб зберегти файл агента в Platform repo |

Він може змінювати ваш кластер: tool server kagent працює як cluster-admin, а prompt (namespace `kagent`, лише kinds kagent, ніколи не видаляти, жодного секрету в маніфесті) — це вказівка моделі, а не дозвіл. Вимкнути: `agents.agentBuilder.enabled: false` в `apps/values.yaml`.

### Langfuse викликає ті самі моделі

З'єднання створено, і gateway відповідає з його ключем. Не перевірено: виклик із Langfuse playground або evaluator.

У Langfuse є LLM connection з ім'ям `agentgateway` (Project settings, LLM connections): Langfuse playground і LLM-as-a-judge evaluators викликають моделі Platform через gateway, із власним virtual key Langfuse. Воно створюється як код: ConfigMap із запитом і Job, що надсилає його до API Langfuse після кожного sync (`components/agents/templates/langfuse-llm-connection.yaml`). Моделі — модель за замовчуванням і модель кожного додаткового провайдера. Вимкнути: `agents.langfuseLlmConnection.enabled: false`.

### Власні агенти через GitOps

Не перевірено: Platform repo на GitHub.

Покладіть один YAML-файл на агента в `components/agents/custom/` і зробіть push: ArgoCD застосовує кожен файл `*.yaml` звідти, а видалення файлу видаляє агента. `k8s-agent.yaml` — приклад для копіювання; правила є в [README цієї теки](components/agents/custom/README.md).

```bash
cp components/agents/custom/k8s-agent.yaml components/agents/custom/my-agent.yaml   # змініть metadata.name і решту
task push                                                                           # або git push
task chat AGENT=my-agent TASK="Hi"
```

Другий шлях дає кожному агенту власний ArgoCD Application: створіть теку `agents/<name>/` з YAML агента і зробіть push. ApplicationSet `learner-agents` створює для неї Application `agent-<name>`, а видалення теки видаляє обидва. Така тека може містити лише власні kinds kagent і ConfigMap. Кроки та порівняння двох шляхів є в [agents/README.uk.md](agents/README.uk.md).

Із Gitea в кластері `agent-builder` робить це за вас, і це єдиний спосіб, яким він створює агента: він закомітить файл у цю теку через Gitea MCP server (`gitea`, за agentgateway, як і решта tool servers), синхронізує Application `agents` через Argo CD MCP server і повідомить, коли агент буде Ready. `push-to-gitea.sh` копіює такі файли у ваше робоче дерево перед push, тож наступний push їх не видалить.

### Demo Workflows

Не перевірено: WSL, Linux, Codespace.

Два агенти, які є декларативними graph workflows (`adk.declarative/v0.2`), без коду на Go: `llm-router` (класифікує повідомлення, потім одна з трьох відповідей) і `writer-critics` (автор і три критики, доки чернетку не схвалять). Кожен — файл у `components/agents/workflows/`; додайте туди файл для власного workflow. Вони працюють на образі курсу `workflow-agent` ([course/harness/workflow-agent](../harness/workflow-agent/README.uk.md)), `byo` Harness з іменем `workflow`.

```bash
task chat AGENT=llm-router TASK="What is a Kubernetes namespace?"
task chat AGENT=writer-critics TASK="Write two sentences about why agents need sandboxes."
```

Попросіть `agent-builder` про власний: "Create a workflow agent named ticket-triage: classify a support message as bug, billing or other, then route to one of three handlers." Він перевіряє документ через workflow validator (той самий образ у режимі `mcp`, за agentgateway), перш ніж його застосувати.

Вимкнути: `agents.demoWorkflow.enabled: false` в `apps/values.yaml`.

### Перевірка стану

На кластері, встановленому того дня з нуля: 9 Agents, усі відповіли за 13 с; обмеження 4 с відхилило найповільнішого, як і має бути. Не перевірено: WSL, Linux, Codespace.

`task health` однією командою відповідає на питання «чи з Platform зараз усе гаразд?». Вона перевіряє, що кожен ArgoCD Application має стан Synced і Healthy, що жоден pod не завис і що кожен Agent має стан Ready. Потім надсилає ping кожному Agent: по одному короткому ходу (повторити кодове слово; workflow-агент має дати відповідь), усім одночасно. Agent, який не відповів до кінця SLA, вважається несправним.

У терміналі під час роботи видно невеликий dashboard. У pipe або в CI команда друкує звичайні рядки. В обох випадках наприкінці друкується звіт із `health: OK` або `health: FAIL`, а код виходу ненульовий, якщо щось не пройшло.

```bash
task health                          # перевірки, потім ping кожного Agent
task health SLA=60                   # Agent має 60 секунд на відповідь (типово 120)
task health PARALLEL=3               # щонайбільше 3 ping одночасно (типово: всі)
task health AGENTS="hello claude"    # ping лише цих
task health PING=0                   # лише перевірки, без викликів моделі
task health -- --plain               # звичайні рядки і в терміналі
```

Один ping це один виклик моделі на Agent (workflow-агент робить кілька). Sessions, які він відкриває, видаляються наприкінці. Потрібні Go, як для `task up-tui`, і закріплений kagent CLI (`task install-kagent`); команда повідомить, якщо знайдений `kagent` має іншу версію. `task test-agents` нижче перевіряє глибше: агенти ще й мають скористатися своїми tools.

### Перевірка кожного агента

11 агентів, 11 пройшли. Не перевірено: WSL, Linux, Codespace.

`task test` перевіряє, що Platform встановлено. `task test-agents` перевіряє, що агенти працюють: дає кожному Agent у `kagent` один справжній хід (нова Session, одне повідомлення, модель і tools за agentgateway) і порівнює відповідь із тим, що цей агент має вміти.

```bash
task test-agents                              # кожен Agent
task test-agents AGENTS="k8s-agent llm-router"   # лише ці
```

| Agent | Що його питають | Проходить, коли |
|---|---|---|
| звичайний агент (`claude`, `pi-go`, доданий вами) | повторити кодове слово | відповідь містить кодове слово |
| `k8s-agent` | скільки nodes і як називається перша | відповідь називає node, яку знає лише його tool |
| `agent-builder` | які Harnesses існують, нічого не змінюючи | відповідь містить `kagent-default` |
| `monitor-*` | тег останнього релізу його проєкту | відповідь містить номер версії з GitHub |
| workflow-агент (Harness `workflow`) | запитання | workflow дає відповідь |

Він друкує по рядку на агента і завершується з ненульовим кодом, якщо хоч один агент не пройшов. Кожен хід викликає вашого провайдера моделі, тож прогін коштує токенів; агент із tools робить кілька викликів моделі.

## Сховище traces: Phoenix, Langfuse або Tempo

З `phoenix` тест встановлення пройшов (65 перевірок), а `agent-builder` прочитав trace Session через MCP-сервер Phoenix; з `tempo` тест встановлення пройшов у попередньому вигляді, поруч із Langfuse. Не перевірено: встановлення з нуля з будь-яким провайдером, `langfuse` після цієї зміни (повернення до нього на тому самому кластері не вдалося через його старі томи, див. нижче), WSL, Linux, Codespace.

Platform має одне сховище traces. OTel Collector надсилає в нього кожен trace. Ви обираєте його змінною `OBSERVABILITY_PROVIDER`:

```bash
OBSERVABILITY_PROVIDER=langfuse task up     # або запишіть у .env; без неї провайдер — phoenix
```

| Значення | Що ви отримуєте | Де | Вхід | Tool-сервер для агентів | Applications |
|---|---|---|---|---|---|
| `phoenix` (типово) | Arize Phoenix: один pod, SQLite на томі, UI для LLM traces | `http://phoenix.localhost:8080` | немає | `phoenix` (`/mcp/phoenix` на gateway) | `phoenix` |
| `langfuse` | Langfuse з ClickHouse, Valkey, PostgreSQL і bucket; найбільший | `http://langfuse.localhost:8080` | Keycloak | `langfuse` (`/mcp/langfuse`) | `clickhouse-operator`, `langfuse`, Cluster `langfuse-pg` |
| `tempo` | Grafana Tempo: один pod, найменший, без UI | `http://tempo.localhost:8080/api/search`, `/api/traces/<id>` | немає | немає | `tempo` |

Що залежить від провайдера:

- **Маршрут.** Адресу на точці входу має лише обране сховище.
- **Tool-сервер.** Agent називає RemoteMCPServer `phoenix` або `langfuse` у `tools`. `agent-builder` отримує tools лише для читання з обраного сховища і читає ними traces Session. З `tempo` жоден агент не може читати traces.
- **Phoenix тут не має входу**, а його MCP-сервер має tools, що видаляють traces і проєкти. Точка входу слухає лише `127.0.0.1`, а агенти дістаються MCP-сервера лише через gateway з virtual key. Давайте власному агентові перелік назв tools, як у `agent-builder`, а не весь сервер.

**Зміна провайдера на працюючій Platform** запускає нове сховище порожнім; traces не копіюються. ArgoCD видаляє Applications попереднього сховища. **Коли ви йдете з Phoenix, його том видаляється: traces, evaluators, datasets і prompts зникають назавжди**, а повернення до `phoenix` запускає порожній Phoenix. Те саме стосується traces у Tempo. Коли ви йдете з Langfuse, лишаються база `langfuse-pg` і томи ClickHouse та його Keeper. Перш ніж повертатися до `langfuse`, видаліть ці два томи, інакше ClickHouse не стартує ("Not authenticated"):

```bash
kubectl delete pvc -n langfuse clickhouse-storage-volume-langfuse-clickhouse-0-0-0 clickhouse-storage-volume-langfuse-keeper-0-0
```

Знайти trace виклику моделі в Tempo:

```bash
curl -sG http://tempo.localhost:8080/api/search --data-urlencode 'q={ name = "POST /v1/chat/completions" }' | jq '.traces[] | {traceID, rootServiceName, durationMs}'
curl -s http://tempo.localhost:8080/api/traces/<traceID> | jq '[.batches[].scopeSpans[].spans[].name]'
```

### Оцінювання у Phoenix: `evals-agent`

На наявному кластері, не з нуля: агент створив три code evaluators і два LLM judges, і всі п'ять оцінили нові ходи. Не перевірено: evaluator із target SESSION, встановлення з нуля, WSL, Linux, Codespace.

Коли сховищем traces є `phoenix`, Platform також готує все потрібне для оцінювання:

- **Проєкт називається `kagent`.** OTel Collector записує кожен span у проєкт Phoenix `kagent`, названий за namespace, у якому живуть агенти (`observability.phoenix.project` в `apps/values.yaml`). Відкрийте `http://phoenix.localhost:8080/projects`.
- **Phoenix може викликати моделі.** Custom provider з назвою `agentgateway` (Phoenix: Settings, AI Providers) спрямовує playground Phoenix і LLM judges через agentgateway, з власним virtual key Phoenix. Його список моделей це типова модель і модель кожного додаткового провайдера. Він створюється як код, так само як підключення Langfuse: ConfigMap із запитом і Job, який надсилає його до API Phoenix після кожного sync (`components/agents/templates/phoenix-llm-provider.yaml`). Phoenix не зберігає жодного ключа провайдера.
- **`evals-agent` налаштовує оцінювання.** Попросіть його в kagent UI, наприклад: "Add an LLM judge named answers-question: does the reply answer the user's last message, labels yes and no." Він дивиться на справжні spans, пропонує оцінювання, чекає на ваше «так», створює його через tool server Phoenix і повідомляє, що зміг перевірити. Він створює два види: code evaluator (функція Python у sandbox Phoenix) і LLM judge (prompt на моделі провайдера `agentgateway`).
- **Встановлено сім типових evaluators.** Вони оцінюють відповіді кожного агента з першої ж: чотири code evaluators (`answer_substance`: у фінальній відповіді є справжній текст; `session_turn_integrity`: відповідь належить до Session і має повідомлення користувача; `tool_call_failed`: tool відповів помилкою; `model_call_outcome`: виклик моделі через gateway завершився `ok`, `truncated` або `failed`) і два LLM judges зі своїми prompts (`answers_question`: чи відповідає відповідь на останнє повідомлення користувача; `follows_instructions`: чи лишається відповідь у межах system prompt агента). Це файли в Git (`components/agents/files/phoenix-evaluators/`, перелік у `components/agents/values.yaml`, розділ `phoenixEvaluators`), і Job повертає їх після кожної синхронізації (`components/agents/templates/phoenix-evaluators.yaml`), тож вони переживають новий том Phoenix. Judge коштує один виклик моделі на кожну оцінену відповідь, тому judges оцінюють одну відповідь із десяти; змініть частку або вимкніть judge у Phoenix (Evaluators), і це збережеться. Щоб назавжди змінити prompt judge або код evaluator, відредагуйте файл і виконайте `task push`. Агенти `claude` і `pi-go` працюють на Harnesses, які не надсилають власних spans. Для них gateway записує prompt і відповідь кожного виклику моделі у власний span, і третій judge, `harness_answers_question`, оцінює там їхні фінальні відповіді тим самим prompt, що й `answers_question`; `model_call_outcome` теж їх оцінює. Решта evaluators цих двох агентів не бачать.
- **Rubric — це evaluator з одного простого речення.**, на наявному кластері; скрипт Job запускали з ноутбука, а `evals-agent` — як тимчасову копію; не через ArgoCD і не з нуля. Ви пишете, що має робити добра відповідь, наприклад: "The response bases the diagnosis on the pod's logs or startup command, not only on the CrashLoopBackOff status." Ще один judge, `rubric`, читає кожне таке речення разом із системним prompt агента, розмовою (з викликами tools та їхніми результатами) і відповіддю та відповідає `yes`, `no` або `not_applicable` (хід не про те, про що речення; без оцінки). Мітка має ім'я rubric. Додати можна двома шляхами: запис у `phoenixEvaluators.rubrics` у `components/agents/values.yaml` (`name`, `rubric`, `filter`) і `task push` — такий rubric переживає новий том Phoenix; або сказати речення й агента агентові `evals-agent` ("Add an evaluator for k8s-agent from this expectation: ..."), і він приєднає його після вашого «так». Platform встановлює один, `k8s_diagnosis_evidence`, для `k8s-agent`. Називайте агента у фільтрі: rubric коштує один виклик моделі на кожну оцінену відповідь. Rubric не може перевірити те, чого немає в розмові чи відповіді (справжній стан кластера, затримку, вартість).
- **Агенти можуть вести нотатки: agent memory.**, на наявному кластері, застосовано через `kubectl`; не через ArgoCD, не з нуля; два Agents користувалися цим як тимчасові копії (`monitor-kagent`, `claude`). Application `agent-memory` запускає [kbnook](https://github.com/dimetron/kbnook), MCP-сервер, що дає агентам notebooks: markdown-нотатки, які вони пишуть, читають, шукають і пов'язують між собою. Нотатки є об'єктами в bucket `agent-memory` у S3-сховищі Platform (RustFS), тож pod не тримає стану. Agent отримує пам'ять, коли називає RemoteMCPServer `agent-memory` серед своїх tools (`note_search`, `note_read`, `note_write`, `note_edit`, `note_list`); виклик іде через agentgateway, як і кожен інший MCP-виклик. Усі такі Agents ділять notebook `agents`; для власних нотаток Agent створює інший notebook через `notebook_create` і називає його у своїх викликах. Ці tools мають `agent-builder`, monitor-агенти, `claude` і `pi-go`: monitor зберігає свій останній звіт і каже, що змінилося відтоді, `agent-builder` записує агентів, яких створив, а `claude` і `pi-go` запам'ятовують те, про що ви просите. Кожен тримає нотатки під власним іменем як префіксом (`monitor-kagent/last-report`).
- **`evals-agent` може їх покращувати.** Він читає власні skills Phoenix за потреби (пошук типових збоїв, перевірка judge за вашими мітками, порівняння experiments). Запитайте, наприклад: "Can we trust the judge answers_question? Tell me what you need from me."

Що варто знати:

- Оцінювання оцінює **нові** ходи, зазвичай протягом хвилини, і записує оцінку на span фінальної відповіді агента. Її видно у Phoenix на цьому span, у розділі Annotations.
- Judge коштує один виклик моделі на кожну оцінену відповідь. `task health` і `task test-agents` надсилають хід кожному Agent, тож кожен judge оцінює і їх.
- Агент не має жодного tool, що видаляє. Він може вимкнути оцінювання; видалити його можна в UI Phoenix.
- **Session зберігає ту ревізію агента, з якою її почали.** Після зміни Agent (новий tool, новий prompt) почніть новий чат: відкрита Session далі працює зі старими tools.

Вимкнути можна через `agents.phoenixLlmProvider.enabled: false` в `apps/values.yaml` (провайдер і агент ідуть разом).

## Необов'язково: pi-go Harness

Agent `pi-go` став Ready і відповів на хід, з pi-go `v0.4.6`. 2026-12-15 pi-go `v0.4.8` (його image тепер містить amd64 binaries у варіанті `linux/amd64`) зробив те саме на Platform, встановленій з нуля, на arm64; pi-go `v0.5.0` повторив це за 12 с 2026-12-26. Pin — `v0.6.2` від 2026-12-30: його manifest відрізняється від `v0.5.0` лише digest-ом image, і його ще не запускали. Не перевірено: хід Agent `pi-go` на `v0.6.2`, amd64, використання агентом його MCP tools, WSL, Linux, Codespace. Жоден Day цього не потребує.

[pi-go](https://github.com/dimetron/pi-go) — coding agent із власним runtime. З `HARNESS_PI_GO=true` Platform додає його як четвертий Harness (образ `byo`) і Agent для розмови:

```bash
HARNESS_PI_GO=true task up     # або запишіть у .env; PI_GO_MODEL=<model> дає йому іншу модель, ніж за замовчуванням
task chat AGENT=pi-go TASK="Hi"
```

| Що додається | Навіщо |
|---|---|
| Harness `pi-go` | образ pi-go, за digest, на worker pool `kagent-default` |
| AgentTemplate `pi-go` | його prompt, ModelConfig за замовчуванням і tool servers за agentgateway |
| Agent `pi-go` | агент із цього template для розмови |
| EgressPolicies `pi-go-model-egress`, `pi-go-tools-egress`, `pi-go-devtools-egress`, `github-egress` | що може досягати sandbox агента: модель і tools, завантаження developer tools, GitHub |

## Необов'язково: GitHub MCP для агентів

Знайдено 49 tools; Agent `claude` і Agent на `kagent-default` викликали по одному. Не перевірено: Agent на pi-go Harness із цим tool, tool, що пише, WSL, Linux, Codespace.

З токеном GitHub Platform ставить MCP-сервер GitHub (`https://api.githubcopilot.com/mcp/`) за agentgateway і підключає його до власних агентів:

```bash
GITHUB_TOKEN=github_pat_... task up     # або запишіть токен у .env
```

| Що додається | Де | Навіщо |
|---|---|---|
| Secret `github-mcp-token` | `agentgateway-system`, його записує `bootstrap.sh` | єдина копія токена; gateway додає його до виклику |
| `AgentgatewayBackend` `mcp-github` і `HTTPRoute` `mcp-github` | `agentgateway-system` | маршрут `/mcp/github` на MCP-listener gateway |
| RemoteMCPServer `github` | `kagent` | MCP-сервер, який Agent називає в `tools`; він вказує на gateway |
| tool `github` в Agent `claude` і AgentTemplate `pi-go` | `kagent` | власні агенти Platform отримують його без додаткових кроків |
| Agents `monitor-kagent`, `monitor-substrate`, `monitor-adk` | `kagent` | три агенти лише для читання, кожен стежить за одним upstream-проєктом (`kagent-dev/kagent`, `agent-substrate/substrate`, `google/adk-go`): релізи, pull requests, issues, commits. Спробуйте `task chat AGENT=monitor-kagent TASK="What was released since the version this Platform runs?"` |

Використовуйте fine-grained токен лише з тими репозиторіями та правами, які потрібні агентам: кожен агент із цим tool діє від імені цього токена.

Для власного Agent назвіть tool:

```yaml
spec:
  template:
    inline:
      tools:
        - mcp:
            server: { kind: RemoteMCPServer, name: github }
```

## agentgateway: кожна модель і кожен MCP-сервер

Виклик без ключа відхилено, Agent на кожному Harness відповів, виклики tools ішли через gateway. Не перевірено: оновлення вже встановленого кластера, WSL, Linux, Codespace. Лабораторні Day 1 і Day 3 досі описують об'єкти gateway до цієї зміни.

Один Gateway, `agentgateway-proxy`, стоїть між агентами і всім, що вони викликають. У нього два listeners:

| Listener | Адреса всередині кластера | Що обслуговує |
|---|---|---|
| `llm` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1` | моделі: `/v1/chat/completions`, `/v1/responses`, `/v1/messages`, `/v1/models` |
| `mcp` | `http://agentgateway-proxy.agentgateway-system.svc.cluster.local:8080/mcp/<name>` | MCP-сервери: `kagent-tools`, `kagent-api`, `langfuse`, `argocd`, `workflow-validator`, `gitea` із Gitea в кластері і `github`, коли його ввімкнено |

**Моделі.** Кожна модель є об'єктом `AgentgatewayModel`, і gateway обирає провайдера за назвою моделі в запиті. Модель `default` (анотація `platform/provider`) відповідає кожній назві, яку не забрала інша модель, і веде до провайдера, обраного під час bootstrap. kagent завжди говорить із gateway через OpenAI chat API. Gateway додає ключ провайдера і пересилає виклик; для Anthropic і Gemini він ще й перекладає запит. Моделі видно в UI gateway (`http://agentgateway.localhost:8080/ui/`, Models).

**MCP-сервери.** Agent називає RemoteMCPServer у `tools`: `kagent-tools` (Kubernetes, Helm, Argo та інше), `kagent-api-tools`, `langfuse`, `argocd` (читати Applications і синхронізувати їх), `gitea`, `github`. Кожен вказує на gateway, який пересилає виклик справжньому серверу. Chart kagent також створює `kagent-tool-server` і `kagent-api` з прямими адресами; власні агенти Platform ними не користуються.

### Virtual keys

Gateway відхиляє кожен виклик без ключа, який він сам видав (HTTP 401). Ці virtual keys відкривають лише gateway. Ключі провайдерів лишаються в Secrets `llm-secret` і не залишають namespace gateway.

| Secret | Namespace | Що містить |
|---|---|---|
| `virtual-keys` | `agentgateway-system` | що приймає gateway: один запис на клієнта (`default`, по одному на провайдера, `claude`, `mcp`) |
| `agentgateway-virtual-keys` | `kagent` | копії для клієнтів: `<client>` — ключ, `<client>-bearer` — `Bearer <key>` |

Обидва створює всередині кластера Job `sso-secrets`, у Git їх немає. ModelConfig називає свій ключ (`apiKeySecret: agentgateway-virtual-keys`, `apiKeySecretKey: default`), RemoteMCPServer називає `mcp-bearer` у `headersFrom`. kagent додає ключ до запиту поза sandbox, тому код агента його не бачить. Щоб викликати gateway самостійно:

```bash
KEY="$(kubectl get secret agentgateway-virtual-keys -n kagent -o jsonpath='{.data.default}' | base64 -d)"
kubectl port-forward -n agentgateway-system svc/agentgateway-proxy 8081:80 &
curl -s http://127.0.0.1:8081/v1/models -H "Authorization: Bearer $KEY" | jq -r '.data[].id'
```

Два listeners мають різні порти навмисно: kagent дає агентові один credential на адресу (хост і порт), а ключ моделі та ключ MCP — це різні ключі.

| Провайдер | `LLM_PROVIDER` | Змінна ключа | Модель за замовчуванням | Хост |
|---|---|---|---|---|
| Ollama Cloud | `ollama` | `OLLAMA_API_KEY` | `gpt-oss:120b` | `ollama.com` |
| OpenAI | `openai` | `OPENAI_API_KEY` | `gpt-5.4-mini` | власний хост OpenAI |
| Anthropic | `anthropic` | `ANTHROPIC_API_KEY` | `claude-haiku-5-5` | власний хост Anthropic |
| Google AI Studio | `gemini` | `GEMINI_API_KEY` | `gemini-4-hydrogen` | власний хост Google |
| OpenRouter | `openrouter` | `OPENROUTER_API_KEY` | `meta/muse-ember-1.1:free` | `openrouter.ai`, префікс шляху `/api/v1` |

Таблиця — це `model.providers` у `apps/values.yaml`. Ollama Cloud не має безкоштовного тарифу (найдешевший план — $20 на місяць); решта чотири беруть плату за використання.

**Який провайдер використовується.** `LLM_PROVIDER` обирає одного. Без нього `bootstrap.sh` бере перший знайдений ключ у порядку таблиці вище: спершу у вашій оболонці, потім в env-файлі (`ENV_FILE=/path/to/.env`, за замовчуванням `.env` у цій теці; див. `.env.example`; Git його ігнорує, і `push-to-gitea.sh` його не передає). `LLM_MODEL` замінює модель за замовчуванням. Ключ потрапляє в Secret `llm-secret` (ключ `Authorization`) у `agentgateway-system` і ніколи не потрапляє в Git. Без жодного ключа Platform встановиться, але жоден агент не дістанеться до моделі.

```bash
LLM_PROVIDER=gemini ./bootstrap/bootstrap.sh        # or: LLM_PROVIDER=gemini task up
LLM_PROVIDER=openai LLM_MODEL=gpt-5.4 ./bootstrap/bootstrap.sh
```

Інша модель того самого провайдера: задайте `LLM_MODEL` і запустіть bootstrap ще раз (або змініть `model.name`, далі `task push`). Інший провайдер: запустіть bootstrap ще раз з його ключем і `LLM_PROVIDER`.

Observed 2026-12-06 (Ollama Cloud): з ключем тестовий Agent відповів кодовим словом через gateway (checkpoint `6-chat`); без ключа той самий запит отримує `401 Unauthorized` від Ollama Cloud. Tool calling і streaming не перевіряли.

Observed 2026-12-07 на запущеному кластері kind `platform` (macOS arm64), один короткий чат на провайдера через gateway:

| Провайдер | Результат |
|---|---|
| Ollama Cloud | HTTP 200, відповів |
| Google AI Studio | HTTP 200, відповів |
| OpenRouter | HTTP 200, відповів |
| OpenAI | маршрут дійшов до OpenAI; на тестовому акаунті не було кредитів (HTTP 429 `insufficient_quota`): відповідь **не** спостерігали |
| Anthropic | маршрут дійшов до Anthropic; тестовий ключ був недійсний (HTTP 401 `invalid x-api-key`): відповідь **не** спостерігали |

ID моделей за замовчуванням для OpenAI і Google бачили в списку моделей кожного провайдера 2026-12-07, для OpenRouter (`meta/muse-ember-1.1:free`) — 2026-12-13; `claude-haiku-5-5` не звіряли. Повний тест встановлення після цієї зміни не перезапускали; його останній прогін (50 PASS) ішов з Ollama Cloud.

### Більше одного провайдера

Не перевірено: OpenAI, Gemini і OpenRouter як додатковий провайдер, три й більше провайдерів одночасно.

Дайте `bootstrap.sh` більше одного ключа, і він збереже їх усі. Перший знайдений ключ (або `LLM_PROVIDER`) визначає провайдера за замовчуванням, так само як раніше. Кожен інший провайдер із ключем отримує:

| Об'єкт | Ім'я | Namespace |
|---|---|---|
| Secret зі своїм ключем | `llm-secret-<provider>` | `agentgateway-system` |
| два об'єкти `AgentgatewayModel` | `<provider>` (його модель за замовчуванням, за назвою) і `<provider>-any` (будь-яка інша його модель, яку просять як `<provider>/<model>`) | `agentgateway-system` |
| ModelConfig зі своїм virtual key | `<provider>-model-config` | `kagent` |

Agent обирає провайдера через `modelConfig.name`, наприклад `gemini-model-config`. `LLM_EXTRA_PROVIDERS` звужує список (`gemini,openai` або `none`); `LLM_MODEL_<PROVIDER>` задає модель додаткового провайдера. У термінальному UI ті самі вибори є рядками форми.

## Структура

| Шлях | Вміст |
|---|---|
| `platform-lock.json` | єдиний lock-файл: kind, ArgoCD, Keycloak, версії та digests чартів, допоміжні образи, контрольні суми `kubectl-ate` і kagent CLI, порт хоста |
| `kind/` | конфігурація кластера (Kubernetes 1.37, без feature gates, порт хоста 8080) і запасний варіант для 1.35 |
| `bootstrap/bootstrap.sh` | єдині імперативні кроки: кластер, proxy ARP, ArgoCD і його налаштування SSO, Gitea, Secret із ключем провайдера, кореневий Application |
| `bootstrap/argocd/` | ArgoCD у тому вигляді, в якому його запускає Platform, як kustomize overlay: upstream manifest закріпленої версії плюс конфігурація Platform (URL, Dex connector для Keycloak, health checks, RBAC, Dex чекає на Keycloak). `bootstrap.sh` застосовує його за один раз. `ARGOCD_RENDER_ONLY=1 ./bootstrap/bootstrap.sh` друкує його |
| `bootstrap/health.sh` | перевірка стану, яку запускає `task health` |
| `bootstrap/push-to-gitea.sh` | знову надсилає робочу теку в Gitea, коли ви змінили файл |
| `bootstrap/install-kubectl-ate.sh` | встановлює на вашу машину закріплений `kubectl-ate` із перевіркою контрольної суми |
| `bootstrap/install-kagent-cli.sh` | встановлює закріплений kagent CLI (checksum з lock-файлу) |
| `bootstrap/kagent-cli.sh` | виконує одну команду kagent CLI через port-forward до контролера kagent |
| `Taskfile.yml` | короткі назви для перелічених скриптів: `task up`, `task status`, `task urls`, `task push`, `task health`, `task test`; kagent CLI (`task agents`, `task chat`, `task sessions`) і встановлення закріплених інструментів (`task install`). Taskfile у корені репозиторію запускає їх звідти |
| `apps/` | app-of-apps: один ArgoCD `Application` на компонент, упорядковані за sync wave; версії беруться з lock-файлу |
| `components/` | те, на що вказують Applications, коли це не upstream-чарт |

## Як користуватися

```bash
# from this folder; tools: ../Day1/PREREQUISITES.md
export OPENAI_API_KEY=...            # or OLLAMA_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY; optional: without a key the Platform installs, but no agent can reach a model
# LLM_PROVIDER=gemini                # pick the provider when more than one key is set
./bootstrap/bootstrap.sh             # or: task up
kubectl --context kind-platform get applications -n argocd -w     # or: task watch
```

Змінили щось і хочете, щоб ArgoCD це застосував: відредагуйте файл, потім `./bootstrap/push-to-gitea.sh` (або `task push`).

З власним Platform repo на GitHub: `PLATFORM_REPO_URL=https://github.com/<you>/<repo>.git ./bootstrap/bootstrap.sh`. Тоді Gitea не встановлюється. Приватний репозиторій спершу потребує облікових даних репозиторію в ArgoCD; цей шлях не запускали.

Усе встановлення перевіряє [`../Day1/labs/e2e/test-day1-install.sh`](../Day1/labs/e2e/test-day1-install.sh).

## Правила

- Ключ провайдера потрапляє в кластер із вашої оболонки (`llm-secret` у `agentgateway-system`). У Git його немає ніколи.
- Паролі баз даних, OIDC client secrets, cookie secrets і пароль learner створюють усередині кластера Jobs. У Git їх немає ніколи.
- Ніколи не видаляйте Secrets із CA pools, щоб «полагодити» sync: кожна підписана ними ідентичність перестане працювати. Ротація — тема Дня 4.
- Realm створюється один раз. `KeycloakRealmImport` не оновлює наявний realm, тож пізніша зміна `components/keycloak/templates/realm.yaml` не впливає на Platform, що вже працює.
- Усе працює на простому http на `127.0.0.1`. Не відкривайте порт 8080 у мережу: cookies не мають позначки Secure, і TLS немає.
- Версія змінюється лише в `platform-lock.json` і лише з датованою пропозицією (правило pin курсу).

## Використані джерела

- Кроки bootstrap: `solo-io/substrate-book-src` `scripts/setup-kind.sh` (Apache-2.0), переписані як Job.
- `components/postgres/files/kagent-setup.sql`: kagent `v1.0.1` `go/core/pkg/postgressetup/setup.sql` (Apache-2.0), без змін.
- `components/postgres/files/substrate-setup.sql`: `kagent-dev/substrate` `v1.0.1` `pkg/postgressetup/setup.sql` (Apache-2.0), без змін (не змінювався від `v1.0.0`).
- Keycloak Operator: `keycloak/keycloak-k8s-resources` версії `26.8.2`, використаний як віддалена kustomize-база.
- oauth2-proxy перед UI kagent: subchart, який постачає чарт kagent `1.0.1`; налаштування відповідають `docs/architecture/oidc-proxy-authentication.md` у kagent.
