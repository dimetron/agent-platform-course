# L4.3 — внесення збоїв і runbook налагодження

> Переклад з [README.md](README.md) (джерело — англійська). kagent v1.0.1 / agentgateway v1.8.1. Час: близько 2 год. Руйнівно лише для вашої власної Platform: ви ламаєте Platform, яку збережете, тому відновлюйте після кожної вправи, через Git, де зміна в Platform repo (self-heal ArgoCD може скасувати ручну правку; це саме по собі знахідка).

**Мета.** Зламати платформу шістьма (або більше) контрольованими способами, знайти кожен збій у **задокументованому сигналі** (а не навмання) і записати результат у таблицю runbook.

## Вісім drills, які працюють на Platform сьогодні (домашнє завдання 4 бере два з них)

**Запускали 2026-12-18** на Platform (Local deploy, macOS arm64, наявний кластер з Istio Add-on, сховище trace Phoenix), кожен зі свого файлу в [`drills/`](drills/). Кожен об'єкт має ім'я `zz-drill-*`; усі живуть у namespace `kagent`, крім Application з drill 7 в `argocd`. Жоден не змінює компонент Platform; drill 8 видаляє один worker pod, який його Deployment замінює.

| # | Файл | Що ламається | Перший сигнал і команда, яка його показала |
|---|---|---|---|
| 1 | `1-missing-modelconfig.yaml` | Agent називає ModelConfig, якого немає | `ResolvedRefs=False`, `ReferenceResolutionFailed: resolve ModelConfig "kagent/no-such-model-config": not found` · `kubectl -n kagent describe agent zz-drill-model` |
| 2 | `2-missing-harness.yaml` | Agent називає Harness, якого немає | `ResolvedRefs=False`, `resolve Harness "kagent/no-such-harness": not found` · та сама команда |
| 3 | `3-missing-key.yaml` | ModelConfig називає Secret, якого немає | на Agent `ResolvedRefs=False`, `secret zz-drill-no-such-secret not found`; на ModelConfig `ResolvedRefs=False`, reason `APIKeySecretNotFound` · `kubectl -n kagent describe modelconfig zz-drill-nokey` |
| 4 | `4-wrong-key.yaml` | ключ, якого gateway не знає | Agent **Ready**; хід падає з `OpenAI API error: 401 Unauthorized`; у trace span gateway `POST /v1/chat/completions` має `error.type=APIKeyAuth`, `http.response.status_code=401`, а `generate_content` закінчується з finish reason `error` |
| 5 | `5-bad-document.yaml` | документ workflow з ребром на вузол, якого немає | Agent лишається `Ready=False`, `ActorTemplatePending: rebuilding after golden failure`; причина є лише в лозі worker: `agents[0].edges[0].to: unknown node "nowhere"` |
| 6 | `6-bad-image-digest.yaml` | Harness, digest образу якого не існує | `Ready=False`, `ActorTemplateRetrying: golden build failed (GoldenActorCrashed): could not pull image …@sha256:0000…, retry 2 at …` · `kubectl -n kagent describe agent zz-drill-digest` |
| 7 | `7-failed-sync.yaml` | ArgoCD Application, який просить ревізію Git, якої немає | статус sync `Unknown`, умова `ComparisonError: … unable to resolve 'v0.0.0-no-such-tag' to a commit SHA: revision not found` · `kubectl -n argocd describe application zz-drill-sync` |
| 8 | без файлу: вбити worker під час ходу | видалено worker pod, на якому працює Actor | клієнт отримує `server closed the stream without sending trailers`; `kubectl ate get actors -a kagent` показує `ACTOR_STATE_CRASHED`; новий worker pod у стані Running через 25 с; наступний хід у цій Session падає з `resource conflict` |

Як запустити один, з `course/platform`:

```bash
kubectl apply -f ../Day4/labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
kubectl -n kagent get agent zz-drill-model -o jsonpath='{range .status.conditions[*]}{.type}={.status}  {.reason}: {.message}{"\n"}{end}'
kubectl delete -f ../Day4/labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
```

Для drill 4 надішліть один хід і прочитайте його trace:

```bash
SID=$(task -s session-new AGENT=zz-drill-wrongkey); task -s chat SESSION=$SID TASK="Say hello"
../Day4/demos/D1-linked-trace/trace.sh $SID        # або Phoenix, проєкт kagent, вкладка Sessions
```

Для drill 5 зачекайте близько хвилини, потім прочитайте лог workers:

```bash
kubectl -n kagent logs deploy/kagent-default --all-pods --all-containers --since=10m | grep zz-drill-document | grep 'unknown node'
```

Для drill 8 почніть довгий хід, знайдіть worker, на якому працює його Actor, і видаліть цей pod. Беріть власну Session і не видаляйте worker, на якому працює чужий Actor:

```bash
SID=$(task -s session-new AGENT=k8s-agent)
task -s chat SESSION=$SID TASK="Describe every namespace of this cluster one by one, then summarise." &
kubectl ate get actors -a kagent | grep session-$SID          # колонка WORKER POD
kubectl -n kagent delete pod <цей worker pod>
```

Що ми побачили після цього: revert Actor (`kubectl ate revert actor session-$SID -a kagent`) повернув його в `ACTOR_STATE_SUSPENDED`, але Session і далі відмовляла в ході з `resource conflict`, а звичайне видалення було відхилено («work is active or pending»). Спрацював такий вихід: `./bootstrap/kagent-cli.sh agent session delete $SID --force`, потім нова Session, яка відповіла одразу. CLI kagent на `v1.0.1` не має команди для revert Session.

**Домашнє завдання 4.** Запустіть два з восьми (або два власні), по одному. Для кожного напишіть один рядок runbook: симптом, сигнал і команда, яка його показала, причина, виправлення. Покладіть таблицю в `homework/hw4/`. Наприкінці видаліть об'єкти drills: `kubectl delete -f drills/`.

## Передумови для старіших вправ нижче
L4.1 виконано, gateway з Дня 1/3 доступний як `agentgateway.agentgateway-system.svc:3000` (змініть `baseUrl` у [`chaos-agents.yaml`](chaos-agents.yaml)), `kagent-controller` прокинуто на `:8083` для CLI, `jq`, `envsubst`.

## Ще вправи, які на Platform не запускали (по черзі; між вправами повертайтеся до здорового стану). Вправи 7–9 — нові drills рівня Platform: скриптів для них ще немає

| # | Що вносимо | Як |
|---|---|---|
| 1 | 503, 401, 429, затримка на gateway | завантажте [`gateway-faults.config.yaml`](gateway-faults.config.yaml) у gateway, `kubectl apply -f chaos-agents.yaml`, далі `./03-inject.sh chaos-503` (потім `chaos-401`, `chaos-429`, `chaos-delay`) |
| 2 | Немає ключа моделі | `./03-inject.sh missing-key` — Secret не існує |
| 3 | Хибний ключ провайдера | задайте хибний `OPENAI_API_KEY` в оточенні gateway, перезапустіть gateway, `./03-inject.sh default-model-config` |
| 4 | Egress заборонено | `envsubst < sandbox-egress.yaml \ | kubectl apply -f -`, дочекайтеся шаблону, `kagent sandbox create egress-drill --request-id r1`, `kagent sandbox exec <ID> -- curl -sI https://example.org`. Потім додайте рядок `egressPolicyRefs`, застосуйте знову, повторіть |
| 5 | Хибний digest образу | змініть образ Harness або SandboxTemplate на неіснуючий digest |
| 6 | Убити worker | `./04-worker-kill.sh`, видаліть pod worker-а з вашим actor під час відкритої сесії |
| 7 | Невдалий sync ArgoCD | — |
| 8 | Job gate застряг у черзі | зупиніть runner pod або вкажіть хибну мітку; job workflow чекає (L4.2) |
| 9 | Egress wildcard і metadata | — |

Для кожної вправи запишіть: **перший** побачений сигнал, команду, що його показала, виправлення та час виявлення.

## Runbook налагодження (таблиця, яку ви завершуєте)

Рядки з позначкою `documented` — з документації/коду kagent `v1.0.1` чи документації Substrate `v1.0.1`; решта — гіпотези, які ви підтверджуєте. Типи умов `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied` — `observed` у `go/api/v1alpha3/agent_types.go`.

| Симптом | Сигнал | Команда | Виправлення |
|---|---|---|---|
| Агент не стає ready | `status.conditions`, `desiredRevision` ≠ `latestSuccessfulRevision` | `kubectl -n kagent get agent X -o yaml` · `kubectl describe agent X` | прочитайте першу умову з `status: "False"`; її `reason` каже, який вхід хибний |
| `ResolvedRefs=False`, reason `APIKeySecretNotFound` (або `...KeyNotFound`) | збій посилання ModelConfig / Agent | `kubectl -n kagent describe modelconfig M` | створіть Secret і ключ з `apiKeySecret` / `apiKeySecretKey` |
| Reason `WorkerPoolNotFound` або `RevisionInvalid`; ActorTemplate не створюється | умова Agent | `kubectl get workerpools -A` | вкажіть у `harness.spec.substrate.workerPoolRef` наявний pool з підтримуваним sandbox class |
| `Ready=False`, reason `RuntimePreparationFailed` | статус Agent із безпечним кодом помилки; сирий текст backend-а **не** копіюється | — | усуньте передумову (Substrate, база); controller ретраїть з backoff 1–30 с і знімає збій, коли сервіс відновився |
| `Ready=False`, reason `ActorTemplateRetrying` (golden snapshot не вдався) | умова Agent; повідомлення може містити `could not pull image <ref>` | `kubectl describe agent X`; перевірте digest інструментами реєстру | використайте образ із digest, який можна завантажити; controller видаляє й створює ActorTemplate за розкладом |
| Помилка компіляції або конфлікт immutable-шаблону | підготовка зупиняється, доки вхід не зміниться | `kubectl describe agent X` | змініть проблемний вхід; цикл повторів не допоможе |
| Виклик моделі повертає 401 | `error.type` на span `chat`; access log gateway; collector | — | виправте ключ там, де його вставляють (env gateway або Secret ModelConfig) |
| Виклик моделі повертає 429 | ті самі сигнали; відповідь провайдера або `localRateLimit` | те саме | зачекайте, підніміть ліміт або маршрутизуйте на другого провайдера (День 3, L3.1) |
| Виклик моделі повертає 5xx або висить | ті самі; тривалість у `gen_ai.invoke_agent.duration` | те саме; `time kagent agent invoke ...` | для lifecycle-викликів повторюйте з **тим самим request ID**; виправте або перемкніть провайдера |
| Виклик з actor (tool/HTTP) отримує 403 | HTTP 403 від точки застосування egress; `EgressPoliciesApplied` у Agent/SandboxTemplate | `kubectl get egresspolicy -A`; `kubectl describe agent X` | додайте призначення в `EgressPolicy` (`origin: https://host`) і посилайтеся на нього в `egressPolicyRefs`; використовуйте DNS-імена, не IP. **Ніколи `*`, а `169.254.169.254/32` лишається заблокованою** |
| Session `FAILED`, operation `REVERT`, reason `RuntimeCrashed` | поля `GetSession` | API / вигляд Session в UI | викликайте `RevertSession`, доки не завершиться (відновлює останній durable snapshot, перериває незавершені ходи), або видаліть Session і почніть нову |
| Lifecycle-виклик повертає `ABORTED` | інша спроба тримає claim, до 2 хв | повторіть пізніше | повторіть **ту саму** мутацію з тим самим request ID і новим дедлайном |
| Повторний `kagent agent session create` створює нову сесію | не збережено `--request-id` | — | завжди передавайте й зберігайте `--request-id` |
| Actor не призупиняється / не прокидається | призупинення відбувається автоматично в кінці ходу (межа task), а не за таймером простою; явного RPC suspend для Session немає; `sessions.idleTtl` (7 днів) видаляє покинуті сесії | сторінки Substrate в UI kagent; `kubectl get pods -A \ | grep worker` | — |
| Трейсів немає взагалі | ключі telemetry не застосовано або revision не перебудовано | `verify.sh` з L4.1 | див. таблицю збоїв L4.1 |

## Контрольна точка
Заповнений runbook щонайменше з шести вправ (шість початкових плюс будь-які з 7–9); у кожній: перший сигнал, команда, виправлення, час виявлення. Одну вправу треба діагностувати **лише за трейсом** у вашому сховищі trace (тип помилки, тривалість, провайдер).

## Прибирання
Відкотіть тимчасові гілки та values у Git; `kubectl delete -f chaos-agents.yaml`; `kubectl delete -f sandbox-egress.yaml` (із заданою змінною образу); поверніть конфіг gateway і правильний ключ провайдера; видаліть залишкові сесії та sandbox-и.

## Джерела
agentgateway `v1.8.1` `examples/fault-injection/README.md` (`directResponse.conditional`, `delay.duration`) і `schema/config.md` (`localRateLimit`), перечитано на пін 2026-12-18. kagent `v1.0.1` `docs/architecture/{configuration-and-compilation,egress-policies,sandboxes}.md`, `docs/lifecycle-retries.md`, `go/api/v1alpha3`. Substrate `v1.0.1` `docs/guides/network-egress.md`, перечитано на пін 2026-12-18 (запит, який відхилила політика, отримує HTTP 403; link-local діапазон `169.254.0.0/16` відкидається до точки політики). ADR-0009, 0013. Переглянуто 2026-11-27, Europe/Prague. <!-- pin:evidence -->
