# L4.3 — внесення збоїв і runbook налагодження

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за ADR-0002, 0009, 0013.** kagent v1.0.1 / agentgateway v1.8.1 (ADR-0008). Час: близько 2 год. Руйнівно лише для вашої власної Platform: ви ламаєте Platform, яку збережете, тому відновлюйте після кожної вправи, через Git, де зміна в Platform repo (self-heal ArgoCD може скасувати ручну правку; це саме по собі знахідка).

**Мета.** Зламати платформу шістьма (або більше) контрольованими способами, знайти кожен збій у **задокументованому сигналі** (а не навмання) і записати результат у таблицю runbook.

## Передумови
L4.1 виконано (трейси є, захоплення вмісту повідомлень увімкнене, ADR-0011), gateway з Дня 1/3 доступний як `agentgateway.agentgateway-system.svc:3000` (змініть `baseUrl` у [`chaos-agents.yaml`](chaos-agents.yaml)), `kagent-controller` прокинуто на `:8083` для CLI, `jq`, `envsubst`.

## Вправи (по черзі; між вправами повертайтеся до здорового стану). Вправи 7–9 — нові drills рівня Platform: скриптів для них ще немає

| # | Що вносимо | Як |
|---|---|---|
| 1 | 503, 401, 429, затримка на gateway | завантажте [`gateway-faults.config.yaml`](gateway-faults.config.yaml) у gateway, `kubectl apply -f chaos-agents.yaml`, далі `./03-inject.sh chaos-503` (потім `chaos-401`, `chaos-429`, `chaos-delay`) |
| 2 | Немає ключа моделі | `./03-inject.sh missing-key` — Secret не існує |
| 3 | Хибний ключ провайдера | задайте хибний `OPENAI_API_KEY` в оточенні gateway, перезапустіть gateway, `./03-inject.sh default-model-config` |
| 4 | Egress заборонено | `envsubst < sandbox-egress.yaml \| kubectl apply -f -`, дочекайтеся шаблону, `kagent sandbox create egress-drill --request-id r1`, `kagent sandbox exec <ID> -- curl -sI https://example.org` (прапори — за довідкою `kagent sandbox`, `[UNVERIFIED]`). Потім додайте рядок `egressPolicyRefs`, застосуйте знову, повторіть |
| 5 | Хибний digest образу | змініть образ Harness або SandboxTemplate на неіснуючий digest |
| 6 | Убити worker | `./04-worker-kill.sh`, видаліть pod worker-а з вашим actor під час відкритої сесії |
| 7 | Невдалий sync ArgoCD | у тимчасовій гілці вашого Platform repo зламайте одне значення (версія chart, якої не існує); дивіться, як Application стає `OutOfSync` або `Degraded`, і прочитайте помилку sync `[UNVERIFIED]`; відкотіть гілку |
| 8 | Job gate застряг у черзі | зупиніть runner pod або вкажіть хибну мітку; job workflow чекає (L4.2) |
| 9 | Egress wildcard і metadata (ADR-0013) | спробуйте додати `EgressPolicy` з `*` і прочитайте, що це зупиняє (механізм відхилення, admission check чи перевірка в CI, — `[UNVERIFIED]`); з namespace агента спробуйте `169.254.169.254` і очікуйте блокування NetworkPolicy `[UNVERIFIED]` |

Для кожної вправи запишіть: **перший** побачений сигнал, команду, що його показала, виправлення та час виявлення.

## Runbook налагодження (таблиця, яку ви завершуєте)

Рядки з позначкою `documented` — з документації/коду kagent `v1.0.1` чи документації Substrate `v1.0.0`; решта — гіпотези, які ви підтверджуєте. Типи умов `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied` — `observed` у `go/api/v1alpha3/agent_types.go`.

| Симптом | Сигнал | Команда | Виправлення |
|---|---|---|---|
| Агент не стає ready | `status.conditions`, `desiredRevision` ≠ `latestSuccessfulRevision` | `kubectl -n kagent get agent X -o yaml` · `kubectl describe agent X` | прочитайте першу умову з `status: "False"`; її `reason` каже, який вхід хибний |
| `ResolvedRefs=False`, reason `APIKeySecretNotFound` (або `...KeyNotFound`) | збій посилання ModelConfig / Agent (`observed` у translator) | `kubectl -n kagent describe modelconfig M` | створіть Secret і ключ з `apiKeySecret` / `apiKeySecretKey` |
| Reason `WorkerPoolNotFound` або `RevisionInvalid`; ActorTemplate не створюється | умова Agent (`documented`, configuration-and-compilation.md) | `kubectl get workerpools -A` | вкажіть у `harness.spec.substrate.workerPoolRef` наявний pool з підтримуваним sandbox class |
| `Ready=False`, reason `RuntimePreparationFailed` | статус Agent із безпечним кодом помилки; сирий текст backend-а **не** копіюється (`documented`) | логи controller: `kubectl -n kagent logs deploy/kagent-controller` `[UNVERIFIED name]` | усуньте передумову (Substrate, база); controller ретраїть з backoff 1–30 с і знімає збій, коли сервіс відновився |
| `Ready=False`, reason `ActorTemplateRetrying` (golden snapshot не вдався) | умова Agent; повідомлення може містити `could not pull image <ref>` (`documented`) | `kubectl describe agent X`; перевірте digest інструментами реєстру | використайте образ із digest, який можна завантажити; controller видаляє й створює ActorTemplate за розкладом |
| Помилка компіляції або конфлікт immutable-шаблону | підготовка зупиняється, доки вхід не зміниться (`documented`) | `kubectl describe agent X` | змініть проблемний вхід; цикл повторів не допоможе |
| Виклик моделі повертає 401 | `error.type` на span `chat`; access log gateway; collector | трейс у Langfuse → невдала observation; `kubectl -n agentgateway-system logs deploy/agentgateway` `[UNVERIFIED name]` | виправте ключ там, де його вставляють (env gateway або Secret ModelConfig) |
| Виклик моделі повертає 429 | ті самі сигнали; відповідь провайдера або `localRateLimit` | те саме | зачекайте, підніміть ліміт або маршрутизуйте на другого провайдера (День 3, L3.1) |
| Виклик моделі повертає 5xx або висить | ті самі; тривалість у `gen_ai.invoke_agent.duration` | те саме; `time kagent agent invoke ...` | для lifecycle-викликів повторюйте з **тим самим request ID**; виправте або перемкніть провайдера |
| Виклик з actor (tool/HTTP) отримує 403 | HTTP 403 від точки застосування egress (`documented`, network-egress.md); `EgressPoliciesApplied` у Agent/SandboxTemplate | `kubectl get egresspolicy -A`; `kubectl describe agent X` | додайте призначення в `EgressPolicy` (`origin: https://host`) і посилайтеся на нього в `egressPolicyRefs`; використовуйте DNS-імена, не IP. **Ніколи `*`, а `169.254.169.254/32` лишається заблокованою** (ADR-0013) |
| Session `FAILED`, operation `REVERT`, reason `RuntimeCrashed` | поля `GetSession` (`documented`, lifecycle-retries.md) | API / вигляд Session в UI | викликайте `RevertSession`, доки не завершиться (відновлює останній durable snapshot, перериває незавершені ходи), або видаліть Session і почніть нову |
| Lifecycle-виклик повертає `ABORTED` | інша спроба тримає claim, до 2 хв (`documented`) | повторіть пізніше | повторіть **ту саму** мутацію з тим самим request ID і новим дедлайном |
| Повторний `kagent agent session create` створює нову сесію | не збережено `--request-id` (`documented`) | — | завжди передавайте й зберігайте `--request-id` |
| Actor не призупиняється / не прокидається | призупинення відбувається автоматично в кінці ходу (межа task), а не за таймером простою; явного RPC suspend для Session немає; `sessions.idleTtl` (7 днів) видаляє покинуті сесії (`documented`, виправлення координатора 2026-11-15) | сторінки Substrate в UI kagent; `kubectl get pods -A \| grep worker` | переконайтеся, що хід завершено (task settled); перевірте runtime на відкритий task; далі `[UNVERIFIED]` |
| Трейсів немає взагалі | ключі telemetry не застосовано або revision не перебудовано | `verify.sh` з L4.1 | див. таблицю збоїв L4.1 |

## Контрольна точка
Заповнений runbook щонайменше з шести вправ (шість початкових плюс будь-які з 7–9); у кожній: перший сигнал, команда, виправлення, час виявлення. Одну вправу треба діагностувати **лише за трейсом** у Langfuse (тип помилки, тривалість, провайдер).

## Прибирання
Відкотіть тимчасові гілки та values у Git; `kubectl delete -f chaos-agents.yaml`; `kubectl delete -f sandbox-egress.yaml` (із заданою змінною образу); поверніть конфіг gateway і правильний ключ провайдера; видаліть залишкові сесії та sandbox-и.

## Джерела
agentgateway `v1.7.0` `examples/fault-injection/`, `schema/config.md`. kagent `v1.0.1` `docs/architecture/{configuration-and-compilation,egress-policies,sandboxes}.md`, `docs/lifecycle-retries.md`, `go/api/v1alpha3`. Substrate `v1.0.0` `docs/guides/network-egress.md`. Курс: `research/dry-runs/DRY-RUN-ALPHA17-2026-10-22.md` (стиль сигналів збою). ADR-0009, 0013. Переглянуто 2026-11-27, Europe/Prague. <!-- pin:evidence -->
