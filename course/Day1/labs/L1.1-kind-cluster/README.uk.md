# L1.1 — Кластер, ArgoCD і Production install

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: ЧАСТКОВО ПЕРЕВІРЕНО 2026-12-06 (Local deploy, macOS arm64); Codespace — UNTESTED.** Pins: kagent `v1.0.1` / fork `v1.0.1` / agentgateway `v1.8.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md). Записаний прогін: [DRY-RUN-GA-2026-12-06](../../../../research/dry-runs/DRY-RUN-GA-2026-12-06.uk.md). Перш ніж почати: [PREREQUISITES](../../PREREQUISITES.uk.md).

> **Що довів записаний прогін:** частини A–D нижче, разом із трьома входами через SSO. **Чого не довів:** виклик моделі (його зроблено окремо, на запущеному кластері), частину E як checkpoint, Langfuse, agentevals і CI runner. cert-manager, OTel Collector, Langfuse, agentevals і runner **ще не входять до Platform repo**, тож ця лаба не може їх встановити.
>
> `create-cluster.sh` і `kind-config.yaml` у цій теці — версії від 2026-11-15 (вузол `v1.35.0`, без ArgoCD). Їх замінює [`course/platform/`](../../../platform/README.uk.md); не використовуйте їх для цієї лаби.

## Мета
Кластер kind у вашому Learner environment і ArgoCD, який встановлює Platform із Platform repo в порядку sync waves. Наприкінці кожен `Application` має стан `Synced` і `Healthy`, ви можете назвати, що зробила кожна wave, і ви ввійшли в ArgoCD, UI kagent і UI agentgateway одним входом у Keycloak.

## Частина A — кластер і ArgoCD (одна команда)

```bash
cd course/platform
export OPENAI_API_KEY=...        # or OLLAMA_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY: one is enough; only in your shell or in .env (see .env.example); never a file in Git
./bootstrap/bootstrap.sh         # the same as: task up
```

Скрипт виконує єдині імперативні кроки Platform (`observed`, 77 с у записаному прогоні):

1. `kind create cluster --name platform` на `kindest/node:v1.37.0` з [`kind/kind-config.yaml`](../../../platform/kind/kind-config.yaml). **Feature gates немає**: Kubernetes 1.37 надає `ClusterTrustBundle` і `PodCertificateRequest` у `certificates.k8s.io/v1`. Конфігурація відображає порт `8080` вашої машини (лише `127.0.0.1`) у кластер.
2. `docker exec <node> sysctl -w net.ipv4.conf.all.proxy_arp=1` на кожному вузлі. Це потрібно для трафіку між pod у gVisor, а kind цього не вмикає.
3. ArgoCD `v3.6.4` із трьома змінами: перевірка здоров'я для `Application` (щоб sync wave чекала на Applications попередньої wave), перевірки здоров'я для об'єктів Keycloak Operator і налаштування SSO (Dex питає Keycloak; група `platform-admins` — адміністратори ArgoCD).
4. **Gitea** у namespace `gitea` і надсилання до неї вашої робочої теки. ArgoCD читає Platform repo з цієї Gitea.
5. Secret `llm-secret` у `agentgateway-system` з ключа одного провайдера (його обирає `LLM_PROVIDER`; інакше перший знайдений ключ у порядку Ollama Cloud, OpenAI, Anthropic, Gemini, OpenRouter; див. [README Platform](../../../platform/README.uk.md)). Без ключа Platform однаково встановиться, але жоден агент не дістанеться до моделі.
6. Кореневий `Application` з назвою `platform`, що вказує на `apps/` у Platform repo.

З власним репозиторієм замість Gitea: `PLATFORM_REPO_URL=https://github.com/<you>/<repo>.git ./bootstrap/bootstrap.sh` (`[UNVERIFIED]`: не запускали).

kind перемикає ваш поточний `kubectl` context на `kind-platform`. Кожна команда нижче називає context явно.

## Частина B — спостерігаємо за waves

```bash
kubectl --context kind-platform get applications -n argocd -w      # or: task watch
```

| Wave | Application | Що побачити |
|---|---|---|
| 0 | `namespaces`, `kagent-crds`, `substrate-crds`, `cnpg-operator`, `gateway-api-crds`, `agentgateway-crds`, `keycloak-operator` | namespaces, CRD, оператори |
| 1 | `substrate-bootstrap`, `sso-secrets` | два Jobs, що створюють те, чого ніколи не має бути в Git: CA pools і JWT pool Substrate; OIDC client secrets і пароль learner. Обидва створюють лише те, чого немає |
| 2 | `substrate-podcert`, `postgres` | pod-certificate controller; CNPG Clusters `kagent-pg`, `substrate-pg` і `keycloak-pg`, setup SQL, чотири Secrets із рядками підключення |
| 3 | `trust-bundle-gate`, `keycloak` | Job, що чекає на три live ClusterTrustBundles; Keycloak і realm `platform` |
| 4 | `substrate-atelet` | DaemonSet `atelet` |
| 5 | `substrate` | `ate-api-server`, `ate-controller`, `ate-idp-server`, `atenet-router`, `atenet-egress`, RustFS і bucket `ate-snapshots` |
| 6 | `kagent`, `agentgateway` | контролер і UI kagent, oauth2-proxy перед UI, WorkerPool `kagent-default`, три Harness; контролер gateway |
| 7 | `agentgateway-routes`, `ingress` | Gateway `agentgateway-proxy`, backend `llm` і маршрут до обраного провайдера моделі, UI agentgateway за oauth2-proxy; Gateway `platform-ingress` з одним маршрутом на кожен UI |

У записаному прогоні всі 20 Applications були `Synced` і `Healthy` через 282 с від старту, на швидкому з'єднанні з 12 CPU і з більшістю образів у кеші. Ваш час буде інший, а перший прогін завантажує кілька гігабайтів; Codespace ніколи не вимірювали.

## Частина C — вхід

Кожен UI доступний на `http://<name>.localhost:8080`. Ваш браузер резолвить `*.localhost` на вашу власну машину; нічого налаштовувати і тримати відкритим port-forward не потрібно.

```bash
kubectl --context kind-platform get secret platform-realm-secrets -n keycloak -o jsonpath='{.data.LEARNER_PASSWORD}' | base64 -d    # or: task password
```

| Відкрийте | Вхід | Що ви маєте побачити |
|---|---|---|
| `http://argocd.localhost:8080` | **Log in via Keycloak**, користувач `learner` | 20 Applications. Ви адміністратор, бо `learner` входить до групи `platform-admins` |
| `http://kagent.localhost:8080` | **Sign in with SSO**; Keycloak більше не питає | UI kagent з вашим іменем |
| `http://agentgateway.localhost:8080` | без запитань: сесію Keycloak використано повторно | адмін-UI gateway, лише для читання: listeners, маршрути, policies |
| `http://gitea.localhost:8080/platform/platform` | для читання вхід не потрібен | Platform repo, який читає ArgoCD |

Це single sign-on: один вхід у Keycloak, три застосунки. ArgoCD питає Keycloak через власний Dex; два інші стоять за oauth2-proxy.

## Частина D — перевірка

```bash
k="kubectl --context kind-platform"
$k get applications -n argocd                     # 20 lines, all Synced / Healthy
$k get secrets -n podcertificate-controller-system   # 3 CA pools
$k get secrets -n ate-system | grep -E 'pool|ca-certs'   # 2 CA pools, the JWT pool, actor-id-ca-certs
$k get clusters.postgresql.cnpg.io -A             # kagent-pg, substrate-pg, keycloak-pg: "Cluster in healthy state"
$k get keycloak,keycloakrealmimport -n keycloak
$k get workerpools,harnesses,modelconfigs -n kagent
$k get gateway,httproute -A
kubectl ate get actors -a kagent --context kind-platform      # the Substrate CLI from the prerequisites
```

Або запустіть усі перевірки разом: `CLUSTER=platform REUSE=1 ../e2e/test-day1-install.sh` (те саме, що `task test`). Тест на власному тимчасовому кластері, [`../e2e/test-day1-install.sh`](../e2e/test-day1-install.sh) без аргументів, потребує вільного порту 8080, тож поруч із вашою Platform він працювати не може.

У цій частині ще з'явиться, коли компонент існуватиме (`[UNVERIFIED]`, не побудовано): CI runner у стані «зареєстровано» (ADR-0015).

## Частина E — змінюємо Git, спостерігаємо sync

Відредагуйте файл у `course/platform/`, наприклад мітку в `components/namespaces/namespaces.yaml`, потім:

```bash
./bootstrap/push-to-gitea.sh        # or: task push
```

ArgoCD помічає новий commit (до трьох хвилин, або натисніть **Refresh** на Application) і застосовує його. Відтепер кожна лаба змінює Platform саме так. Цей цикл використовували, поки будували Platform repo; checkpoint тесту встановлення для нього немає.

## Очікуваний вивід (observed 2026-12-06)
```
NAME                  SYNC STATUS   HEALTH STATUS
agentgateway          Synced        Healthy
...
keycloak              Synced        Healthy
...
platform              Synced        Healthy
...
trust-bundle-gate     Synced        Healthy

NAME                                PROVIDER   MODEL
modelconfig/default-model-config    OpenAI     gpt-oss:120b
```

## Checkpoint
Знімок екрана ArgoCD на `http://argocd.localhost:8080` після входу як `learner`, де кожен `Application` має `Synced` і `Healthy`; або рядки `PASS` з `test-day1-install.sh`.

## Усунення проблем
| Симптом | Виправлення |
|---|---|
| `kind create cluster` падає з «port is already allocated» | Щось на вашій машині використовує `127.0.0.1:8080`. Знайдіть це через `lsof -iTCP:8080 -sTCP:LISTEN`, зупиніть і запустіть скрипт ще раз. Другий кластер Platform на тій самій машині неможливий |
| `bootstrap.sh` ніби зависає на «ArgoCD» | Завантаження зупинилось (бачили 2026-12-06). Тепер скрипт здається через дві хвилини; запустіть його ще раз: кожен крок можна повторювати |
| `platform` показує `ComparisonError … failed to list refs` | ArgoCD не може прочитати Platform repo. `kubectl --context kind-platform get pods -n gitea`, далі `./bootstrap/push-to-gitea.sh` |
| `keycloak-operator` перезапускається з «Couldn't start informer» | Бракує CRD оператора. Компонент має використовувати upstream kustomization із закріпленим `?ref` (бачили 2026-12-06 з вибраним вручну списком CRD) |
| «Log in via Keycloak» в ArgoCD одразу після встановлення повертає помилку | Dex стартував раніше, ніж з'явився realm. `kubectl --context kind-platform get job argocd-sso-reload -n keycloak`; коли він завершений, спробуйте ще раз |
| Браузер не відкриває `kagent.localhost` | Використайте Chrome, Edge або Firefox. Перевірте з термінала: `curl -s -o /dev/null -w '%{http_code}\n' http://keycloak.localhost:8080/realms/platform` має надрукувати `200` |
| `substrate` лишається `Progressing`, `ate-api-server` у стані `1/2`, startup probe не проходить | Він не дістається до PostgreSQL. Чарт `substrate` ставить на `ate-system` політику default-deny для ingress; перевірте, що там є NetworkPolicy `substrate-pg` (бачили в прогоні 2026-12-04, поки цієї політики не було) |
| `Application` у waves 1–5 лишається `Progressing` | `kubectl get clustertrustbundles`; `kubectl logs job/substrate-bootstrap -n ate-system`. Якщо Secrets із pools існують, **ніколи** їх не видаляйте: кожен підписаний ними сертифікат перестане працювати |
| Pods у gVisor не бачать один одного | `docker exec platform-control-plane sysctl net.ipv4.conf.all.proxy_arp` має надрукувати `1` |
| Повільно або бракує пам'яті | Записаний прогін використав 4,6 GiB пам'яті вузла. Langfuse до нього ще не входить |
| Sync досі червоний після відведеного часу | Використайте Simple install: [L1.2](../L1.2-kagent-install/README.uk.md) |
| Пізніше не той context | Передавайте `--context kind-platform` або `kubectl config use-context kind-platform` |

## Прибирання
`kind delete cluster --name platform` (або `task down`) видаляє все: бази даних, realm і репозиторій Gitea теж.

## Докази
| Пункт | Статус |
|---|---|
| kind `v0.33.0` + вузол `v1.37.0`, без feature gates, з kagent `v1.0.1` і форком `v1.0.0` | observed у двох прогонах (2026-12-04 і 2026-12-06, macOS arm64); fork `v1.0.1`, pin з 2026-12-07, пройшов на оновленому кластері |
| `proxy_arp=1` на кожному вузлі через `docker exec` | observed у прогоні; наслідок його відсутності не перевіряли |
| ArgoCD app-of-apps, 8 waves, 20 Applications Synced і Healthy | observed у прогоні (2026-12-06) |
| Gitea в кластері як Platform repo; надсилання через `push-to-gitea.sh` | observed у прогоні |
| Bootstrap Jobs для pools (ADR-0009) і для SSO secrets | observed у прогоні |
| kagent, Substrate і Keycloak на CloudNativePG (ADR-0005) | observed у прогоні; `verify-full` із клієнтськими сертифікатами [UNVERIFIED] |
| Keycloak через свій оператор, realm `platform` (ADR-0004) | observed у прогоні; пізніші зміни realm через keycloak-config-cli: не побудовано |
| SSO: ArgoCD через Dex, UI kagent і UI agentgateway через oauth2-proxy | observed у прогоні зі скриптованим браузерним потоком і один раз вручну в Chrome; Firefox, Edge, Safari не запускали |
| `http://<name>.localhost:8080` з хоста | observed на macOS; Linux, WSL2 і Codespace [UNVERIFIED] |
| Тестовий Agent у стані Ready (golden snapshot) і створена Session | observed у прогоні |
| Виклик моделі через gateway до Ollama Cloud | observed один раз (2026-12-06, checkpoint `6-chat` на запущеному кластері); не в прогоні з нуля; tool calling не перевіряли |
| Виклик моделі через gateway до решти чотирьох провайдерів | observed 2026-12-07 на запущеному кластері (один короткий чат на кожного): Google AI Studio і OpenRouter відповіли; OpenAI (немає кредитів, HTTP 429) і Anthropic (недійсний тестовий ключ, HTTP 401) досягнуті, але відповідь не спостерігали; тест встановлення з ними не перезапускали |
| Автентифікація контролера kagent (`trusted-proxy`) | не запускали: контролер досі приймає неавтентифіковані виклики |
| Platform repo на GitHub (`PLATFORM_REPO_URL`) | [UNVERIFIED]: не запускали |
| Запасний варіант: kind `v0.31.0` + вузол `v1.35.0` + gates (`kind/kind-config-1.35.yaml`) | documented (ADR-0008); файл написано, не запускали |
| Langfuse, agentevals, CI runner | не побудовано |
| Codespace | не запускали: UNTESTED |
