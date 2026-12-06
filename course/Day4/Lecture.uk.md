# День 4 — Спостережуваність, evals, експлуатація, capstone

> Переклад з [Lecture.md](Lecture.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за прийнятими ADR (`docs/adr/`).** Нічого з цього не запускали на кластері. Позначки доказів: `documented`, `observed` (прочитано в коді), `inferred`, `[UNVERIFIED]`.

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 4

Production install Дня 1 один раз виконано на цільовому pin (Local deploy, macOS arm64): [DRY-RUN-GA-2026-12-04](../../research/dry-runs/DRY-RUN-GA-2026-12-04.uk.md). **Жодну лабу Дня 4 не запускали; усі лаби тут лишаються UNTESTED.** Що додає прогін:

- **«На День 4 нічого не встановлюється» поки що неправда.** У Platform repo ([`course/platform/`](../platform/README.uk.md)) **немає OTel Collector, Langfuse, agentevals і CI runner**. L4.1 і L4.2 нема чого читати і нема на чому ставити gate, доки їх не додано до Platform repo (ADR-0006, 0011, 0015).
- **Lock-файл існує:** `course/platform/platform-lock.json` містить версії та digests чартів, які встановлює ArgoCD. Тренування оновлення (L4.4) — це зміна цього файлу і sync. Жодного підняття версії не запускали. Digests образів у ньому ще немає.
- **Ротація CA має конкретну форму.** Прогін створив сім Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` у `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` в `ate-system`. Job у застосунку `substrate-bootstrap` створює лише те, чого немає, тож ротація була б такою: видалити шість CA Secrets, виконати sync цього Application, перезапустити робочі навантаження Substrate і kagent (`inferred`; не запускали).
- **Substrate уже намагається експортувати телеметрію.** Без Collector `ate-api-server` пише в лог "failed to upload metrics … 127.0.0.1:4317: connection refused" (`observed`). Чарти `substrate` і `substrate-atelet` мають значення `otel.endpoint` для Collector; його встановлення не запускали.
- **Шаблон для перевірок:** `course/Day1/labs/e2e/test-day1-install.sh` пише один рядок ledger на checkpoint і завершується з ненульовим кодом у разі помилки. Лаба з внесенням збоїв (L4.3) та eval gate можуть повторити цю форму.

## Що змінилося 2026-11-27

День 4 **нічого не встановлює** (ADR-0001). Langfuse, agentevals і спільний OTel Collector — компоненти Platform, які День 1 уже встановив через ArgoCD з вашого Platform repo (ADR-0002, ADR-0006, ADR-0011). День 4 заглиблюється в цей Layer: ви читаєте його, налаштовуєте зміною в Git, ставите на ньому gate і експлуатуєте його. Старе формулювання «звичайний Helm — це production-шлях» прибрано (ADR-0002): Production install — це той, що у вас уже працює. Де лаба нижче каже «змініть Platform repo», це pull request, який синхронізує ArgoCD.

## Стек (ADR-0008 з поправками)

| Компонент | Pin | Докази |
|---|---|---|
| kagent | `v1.0.1` | `documented` (ADR-0008) |
| Форк Substrate `kagent-dev/substrate` | `v1.0.0` | `documented` (ADR-0008) |
| agentgateway | `v1.7.0` | `documented` (ADR-0008) |
| kind / образ вузла | `v0.33.0` / `kindest/node:v1.37.0` | `documented` (поправка ADR-0008); запасний варіант kind `v0.31.0` + node `v1.35.0`; kagent `v1.0.1` + форк `v1.0.0` на 1.37 — `[UNVERIFIED]` |
| Langfuse, agentevals, OTel Collector, CI runner, CNPG, S3-сховище | версія з **lock-файлу** вашого Platform repo | `documented` (ADR-0008: один lock-файл пінить усе) |

Конкретні версії з lock-файлу підуть у `PROPOSAL-2026-11-27-ga-pin.md`, якого ще не існує. Чернетка 2026-11-15 називає agentevals `v0.13.0` і Langfuse app `v4.80.0`; вважайте їх `[UNVERIFIED]` щодо lock-файлу. `AGENTS.md` досі показує pin alpha14, доки цей proposal його не виправить (конфлікт, див. звіт). `platform.sh`, `versions.env`, template-репозиторій, checker-скрипти і CI ще не існують; лаби згадують їх лише як заплановані.

## Результати

Після Дня 4 ви вмієте:
1. Прочитати один trace зі спільного collector, що вже працює, у Langfuse, що вже працює, знаючи, який hop зв'язався, а який ні, і сказати, де захоплення вмісту повідомлень увімкнене та як його вимкнути.
2. Написати eval set і запустити agentevals як regression gate у GitHub Actions workflow на self-hosted runner у вашому кластері та як нічний eval у `ScheduledRun`; пояснити, як scores потрапляють у Langfuse і чому judge ходить через agentgateway.
3. Експлуатувати Platform: patch bump у lock-файлі як pull request, який синхронізує ArgoCD, ротація CA pool до спливу річного терміну, порядок відновлення.
4. Ін'єктувати збій, знайти його в документованому сигналі й заповнити рядок runbook: симптом, сигнал, команда, виправлення.
5. Окреслити й подати capstone: ваша власна always-on команда агентів на вашій Platform.

## Хронометраж (близько 3 год наживо)

| Хв | Блок | Слайди | Лаба |
|---|---|---|---|
| 5 | Повторення і результати | 1–3 | — |
| 35 | 1. Шлях телеметрії на Platform, що працює; **демо 1** | 4–11 | L4.1 |
| 10 | Перерва | — | — |
| 35 | 2. Evals: gate за push на runner у кластері, нічний eval як `ScheduledRun`, scores і judge; **демо 2** і **демо 2b** | 12–20 | L4.2 |
| 20 | 3. Експлуатація: patch bump у lock-файлі (sync ArgoCD), ротація CA, відновлення | 21–24 | L4.4 |
| 30 | 4. Ін'єкція збоїв і runbook налагодження; **демо 3** | 25–30 | L4.3 |
| 10 | **Демо Add-on:** Kagent Admin Agent (`admin-mcp`, схвалення запису) | 31–32 | demo (інструктор) |
| 5 | Демо 4: hosted-платформа з Client apps (коротко) | 33 | demo (інструктор) |
| 20 | Постановка capstone, always-on типові значення, рубрика, підсумок | 34–37 | CAPSTONE |
| 10 | Q&A | 37 | — |

Разом 180 хв. Щоб вмістити два нові демо (нічний eval 5 хв, Admin Agent 10 хв), повторення скорочено з 10 до 5 хв, демо 3 з 15 до 10 хв, демо hosted-платформи з 10 до 5 хв. **У цій зміні нічого не перенесено в bonus pack.** *Збірка* Admin Agent (написання `admin-mcp`) — Add-on, а не лаба Дня 4. Номери слайдів тимчасові, доки не перебудовано `slides.html` (див. `SLIDE-TODO-2026-11-27.md`).

Що різати, якщо не вкладаємося: слайд online monitor, деталі content capture, демо 4 (показати запис), необов'язковий relay двох провайдерів, потім абзац про A2A. День 4 — перший кандидат на скорочення (`COURSE_INFO_V2.md`): постановку capstone можна замінити документом.

## 1. Спостережуваність: один шлях сигналу, що вже працює

kagent експортує traces з контролера і з кожного runtime агента, коли телеметрію ввімкнено. Два Helm-ключі: `config.telemetry` (контролер) і `config.runtimeDefaults.telemetry` (керовані runtime), кожен із `traces`, `metrics`, `logs`, `endpoint`, `protocol` і `timeout`; відсутній сигнал вимкнений (`documented`, kagent `docs/architecture/telemetry.md`). На Platform курсу ці ключі, collector і Langfuse задає Platform repo з Дня 1 (ADR-0011); це підключення Дня 1 — `[UNVERIFIED]` до dry run Production install.

```mermaid
flowchart LR
    CL[client або Client app] -->|A2A over HTTP, traceparent| GW[agentgateway]
    GW -->|A2A over HTTP| CTRL[kagent controller]
    CTRL -->|dispatch| RT[agent runtime в Actor]
    RT -->|MCP over HTTP| MCP[MCP server]
    GW -. OTLP .-> COL[один спільний OTel Collector]
    CTRL -. OTLP .-> COL
    RT -. OTLP .-> COL
    COL -->|OTLP HTTP + Basic auth| LF[self-hosted Langfuse]
    COL -->|ті самі spans, TaskStore spans відфільтровано| EV[agentevals]
```

Що пояснити:
- **Один collector, два призначення.** Один спільний collector шле кожен trace і в Langfuse, і в agentevals та відфільтровує TaskStore spans (`documented`, ADR-0011). Langfuse приймає лише OTLP over HTTP, із Basic auth і заголовком `x-langfuse-ingestion-version: 4` (`documented`). Усі traces йдуть у Langfuse всередині вашого середовища; Langfuse Cloud не використовується (ADR-0006), тож traces gateway, A2A, Actor Substrate, MCP і Client apps, а також chat-feedback scores pi-bot, лежать в одному екземплярі.
- **Семплування.** Тримайте SDK-семплування parent-based AlwaysOn і семплуйте в collector (`documented`).
- **Propagation.** Типові налаштування runtime містять `OTEL_PROPAGATORS=tracecontext`; `clientSampling` у gateway типово true (`documented`, agentgateway `schema/config.md`). Чи мають усі hop один `trace_id` — **`[UNVERIFIED]`**: це знахідка лаби.
- **GenAI semantic conventions.** Spans `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` з `gen_ai.*`, плюс `kagent.*` і `a2a.*`; `kagent.runtime` — `adk-go` або `byo` (`documented`). Сесію шукайте за `gen_ai.conversation.id`; runtime на Substrate не задають `service.session.id`.
- **Захоплення вмісту повідомлень у Learner environments увімкнене типово** (ADR-0011): prompts, відповіді й аргументи tools з'являються на spans, обмежені `maxCaptureBytes` (16 KiB типово, 64 KiB максимум) (`documented`). Причина: дані ваші, вони лишаються на localhost, а agentevals і Langfuse майже марні без них. У Platform repo є задокументований перемикач «вимкнено» для щоденної роботи з чутливими даними; його точний ключ — `[UNVERIFIED]`, доки не існує template-репозиторій. Go ADK досі пише `gcp.vertex.agent.tool_call_args` незалежно від налаштування (google/adk-go#1634); еталонний collector kagent відкидає його як страховку. Capture лишається рішенням про захист даних.
- **Token usage більше не виводиться.** Langfuse v4.77 і новіші не виводять token usage (ADR-0016). Harness або agentgateway мають самі передавати `gen_ai.usage.*` на spans; чи робить це kagent `v1.0.1` та agentgateway `v1.7.0` для кожного провайдера — `[UNVERIFIED]`, крок лаби це перевіряє.
- **Ревізії.** Налаштування телеметрії компілюються в ревізію агента: перед тестом дочекайтеся `desiredRevision == latestSuccessfulRevision`.
- **Відновлені ходи.** Хід, призупинений для підтвердження, відновлюється як новий сегмент з OTel link `kagent.invocation.relationship=resume_origin`; споживачі мають очікувати кілька сегментів на задачу (`documented`).

### Демо 1 — один зв'язаний trace (10 хв)

| | |
|---|---|
| Команда | `kagent agent invoke --session "$SID" --task "What is 17 plus 25?"`, потім відкрити свій Langfuse → Tracing, шукати `gen_ai.conversation.id` |
| Очікується | Trace з `invoke_agent`, `chat`, `execute_tool`; span gateway у тому ж trace, якщо propagation працює `[UNVERIFIED]`; usage на observation `chat` `[UNVERIFIED]` |
| Таймбокс | 10 хв разом із затримкою першого trace (~10 с) |
| Запасний варіант | Збережений скріншот trace; або лог exporter `debug` у collector |

## 2. Evals як regression gate на runner у кластері

agentevals оцінює **записану телеметрію**, тож перевірка не коштує токенів агента і повторювана. Вхід: trace і eval set у форматі ADK. Вихід: scores за метриками і код виходу (`1`, якщо будь-яка метрика не пройшла або дала помилку) (`observed`, agentevals `cli.py`). Цей код виходу і є gate.

```mermaid
flowchart LR
    PUSH[push або pull request у Platform repo] --> GH[GitHub Actions workflow]
    GH -->|job бере| RUN[self-hosted runner pod у вашому кластері]
    RUN -->|agentevals run| AE[agentevals]
    GS[(golden eval set у Git)] --> RUN
    AE -->|читає traces| COL[(дані спільного collector)]
    AE -->|POST /api/public/scores| LF[Langfuse]
    AE -->|виклики judge| GW[agentgateway] --> M[провайдер моделі]
    AE -->|exit 0 або 1| GH
```

Що пояснити:
- **Де працює gate (ADR-0015).** GitHub Actions workflow у вашому Platform repo, на **self-hosted runner усередині вашого кластера**. GitHub-hosted runners не дістануться до Platform, що лише на localhost (ADR-0003), відкривати Langfuse в інтернет відхилено, а локальний `make eval` не був би CI gate, який обіцяє лістинг. Runner (Actions Runner Controller або один runner pod) — частина Platform; його вага в Codespace — `[UNVERIFIED]`.
- **Реєстрація потребує GitHub token, який ви створюєте вручну** (ADR-0015). Це секрет: він іде в Kubernetes Secret, ніколи в Git. Точний тип токена і scopes — `[UNVERIFIED]` до першого dry run.
- **Scores ідуть у Langfuse через REST (ADR-0016).** `POST /api/public/scores` з одним ключем service-account у Platform: той самий виклик, що pi-bot уже робить для chat feedback. MCP-інструмент `batchCreateScores` відхилено, бо із завданням справляється простий HTTP-виклик. Чи приймає нова організація Langfuse scores лише через legacy ingestion, треба перевірити на версії Langfuse з lock-файлу (`[UNVERIFIED]`). Як саме змусити agentevals викликати цей endpoint, не вирішено; лаба може використати невеликий крок `curl` після запуску, позначений `[UNVERIFIED]`.
- **Judge ходить через agentgateway (ADR-0016).** LLM judge викликає моделі як будь-який інший агент: вартість, ключі, маршрутизація й traces лишаються під керуванням. Judge в обхід gateway порушив би правило Дня 3 «увесь трафік до моделей керований». Чи можна спрямувати judge agentevals на base URL gateway — `[UNVERIFIED]`.
- **Детерміновані проти judge.** `tool_trajectory_avg_score` і `response_match_score` не потребують моделі; judge-метрики потребують і шумні. Ставте gate на детермінованих; judge-scores лише звітуйте.
- **Перейменування атрибута agentevals** (breaking з v0.13.0): OTel-атрибут `agentevals.eval.set.id`; старий `agentevals.eval_set_id` не читається; поле у файлі eval set лишається `eval_set_id` (`documented`).
- **Призупинені й відновлені ходи рахуються як один**, якщо відновлений span `invoke_agent` посилається на початковий span, має те саме `gen_ai.agent.name` і не має власних вхідних повідомлень. Чи є ціль link у kagent тим span, якого чекає agentevals, — `[UNVERIFIED]`.
- **Пастки.** Traces понад 10 000 spans втрачають span агента (collector фільтрує TaskStore spans); golden eval set має походити з перевіреного реального trace; аргументи tools мають бути в trace, тому content capture важливий.
- ADK Go не має пакета evaluation у версії, яку лінкує kagent; gate курсу — agentevals на OTel traces.
- **UI agentevals доступний лише через port-forward** (ADR-0019): `kubectl port-forward` до Service agentevals (ім'я Service і порт — `[UNVERIFIED]`). Немає власного образу `kagent-ui` і немає ingress для нього. Учасники відкривають його на localhost, як і всі інші UI Platform (ADR-0003).
- **Online monitor — один слайд, а не демо** (ADR-0019). Він оцінював би живий трафік замість записаного trace, але не має release tags, тож ми не можемо його запінити й стверджувати, що він працює у версії з lock-файлу. Покажіть як «куди це рухається далі» з міткою `[UNVERIFIED]`.
- **Два тригери, один eval set.** Gate за push відповідає на «чи зламала ця зміна агента?». Нічний eval — на «чи щось попливло, поки ніхто не пушив?» (поведінка моделі, бекенд tool, квота). Gate блокує pull request; нічний eval лише звітує scores (`inferred`).
- **Нічний eval — це `ScheduledRun`** (ADR-0019). `ScheduledRunService` — **API kagent, а не CRD**: 5-польовий cron, дозволено `CRON_TZ`, часовий пояс за замовчуванням **UTC** (`Local` відхиляється), `execution_timeout` за замовчуванням 15 хв разом із чергою, ручний `TriggerScheduledRun`, і **кожне виконання створює нову Session** (`observed`, прочитано в коді на `v1.0.1`: `proto/kagent/api/v1/scheduled_runs.proto`, `go/api/scheduledrun/schedule.go`; див. `research/proposals/PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Запуск надсилає eval-prompt агентові; spans ідуть через спільний collector у Langfuse та agentevals, як будь-який інший хід. Як agentevals підхоплює й оцінює scheduled trace і чи є в Helm chart або Platform repo місце для оголошення розкладу — `[UNVERIFIED]`. Пропозиція evals від 2026-10-29 називала ScheduledRun «відкритим, коли вийде»; читання коду 2026-11-22 показує його у `v1.0.1`.

### Демо 2 — gate перемикається (10 хв)

| | |
|---|---|
| Команда | офлайн-демо (agentevals `samples/`), pass, потім fail; далі запуск workflow на runner у кластері для репозиторію інструктора |
| Очікується | спершу `exit: 0`; потім, з перейменованим tool, `exit: 1` і score нижче 1; job workflow виконується на runner pod `[UNVERIFIED]` |
| Таймбокс | 10 хв |
| Запасний варіант | Вивід `run` з README agentevals і YAML шаблону workflow |

### Демо 2b — нічний eval (5 хв)

| | |
|---|---|
| Команда | показати визначення `ScheduledRun` для eval-prompt (cron в UTC, локальний час у коментарі), потім запустити один раз ручним тригером (`TriggerScheduledRun`); відкрити нову Session і її trace в Langfuse. Точний виклик клієнта (CLI, UI чи API) — `[UNVERIFIED]`; на час cron не чекаємо |
| Очікується | нова Session на кожен запуск; trace у Langfuse; scores для нього з'являються після кроку eval `[UNVERIFIED]` |
| Таймбокс | 5 хв. Розклад показуємо, але не чекаємо |
| Запасний варіант | Знімок Session і trace запуску за розкладом; визначення розкладу на слайді |

Пишіть розклад із видимим часовим поясом. Приклад конвенції коментаря (лише рядок cron, а не команда): `0 2 * * *   # 02:00 UTC = 03:00 Прага взимку, 04:00 влітку`.

## 3. Експлуатація того, що вже працює

Старий слайд «production-шлях» замінено (ADR-0002). Production install у вас уже є; День 4 вчить його підтримувати.

- **Реліз GA, API alpha.** Усі CRD kagent — `api.kagent.dev/v1alpha3` у `v1.0.1`: поля ще можуть змінитися (`observed`). Перше питання при оновленні: «що змінилося в `go/api/v1alpha3`».
- **Демо оновлення — справжній patch bump через pull request** (ADR-0019). Змініть lock-файл Platform repo: **patch**-реліз одного компонента (не minor і не major) з його новим checksum або digest; відкрийте pull request, прочитайте diff і release notes upstream, змерджте та **дивіться, як ArgoCD синхронізує**. Ротація CA pool (наступні пункти) — друга половина того самого демо. Це форма «змінюй Git, дивись sync» з ADR-0002. Який компонент і яка версія — свідомо не фіксуємо, тож жодна версія не потрапляє на слайд, і весь drill `UNTESTED`. ArgoCD забезпечує digest образів через kustomize `images:`, бо не може запускати Helm post-renderer (`documented`, ADR-0008). Рухайте частини разом: kagent і CRD Substrate, control plane та workers; образи контролера й runtime разом; snapshots старіших образів runtime створюються заново (`documented`, kagent `helm/README.md`).
- **Відкат — це Git.** Відкотіть pull request; ArgoCD синхронізує назад. Чи можна так відкотити зміну схеми БД — `[UNVERIFIED]`: до релізу Substrate має одну baseline-міграцію без шляху оновлення (`documented`); спершу зробіть backup кластерів CNPG (ADR-0005).
- **Ротація CA pool (ADR-0009).** CA pools Substrate, створені PreSync hook Job, спливають через рік. Ротація перестворює 6 із 7 secrets (5 CA pools і 1 JWT pool, `inferred` зі списку ADR-0009). Ротуйте до спливу, а не після: після спливу ламаються шляхи mTLS та ідентичності Actor. Процедура ротації, правильний момент у sync waves і вплив на працюючі Actors — `[UNVERIFIED]`; версію з hook Job ще ніхто не запускав (ADR-0009).
- **Порядок відновлення на папері.** Lock-файл на старому коміті → кластери CNPG з backup → Substrate → kagent → secrets → дочекатися `desiredRevision == latestSuccessfulRevision`.
- **Стежте за типовими значеннями.** `kagent install` (Simple install, тепер лише запасний варіант) створює `default-model-config` і типові Harness; голий Helm chart — ні (`observed`).

## 4. Ін'єкція збоїв і налагодження

Правило: **прочитайте документований сигнал, перш ніж вгадувати.** Дерево рішень нижче — порядок запитань.

```mermaid
flowchart TD
    S[Симптом: агент падає або не відповідає] --> Q1{Agent Ready?}
    Q1 -->|ні| C[Прочитати status.conditions і reason]
    C --> R1[ResolvedRefs / APIKeySecretNotFound: виправити Secret]
    C --> R2[WorkerPoolNotFound / RevisionInvalid: виправити pool або class]
    C --> R3[RuntimePreparationFailed: Substrate або БД, контролер повторює]
    C --> R4[ActorTemplateRetrying: golden snapshot, image pull]
    Q1 -->|так| Q2{Чи є trace?}
    Q2 -->|ні| T[Ключі телеметрії / ревізію не перебудовано]
    Q2 -->|так| Q3{Помилка на span chat?}
    Q3 -->|401, 429, 5xx| G[Лог gateway і провайдер: ключ, ліміт, fault-конфіг]
    Q3 -->|tool або HTTP 403| E[Egress policy: додати destination в EgressPolicy]
    Q3 -->|немає, сесія FAILED| X[RuntimeCrashed: RevertSession або нова Session]
```

- **Статус агента.** Умови `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied`; `desiredRevision` і `latestSuccessfulRevision`; `warnings` (`observed`).
- **Збої ревізії та golden snapshot.** `Ready=False`, reason `RuntimePreparationFailed` (лише безпечний код помилки, повтор з backoff 1–30 с); `ActorTemplateRetrying`, можливо `could not pull image <ref>`; помилки компіляції та конфлікти шаблону зупиняють, доки не зміниться вхід (`documented`).
- **Egress заборонено.** Actors типово без egress; відхилений запит отримує HTTP 403 (`documented`). Виправлення: destination в `EgressPolicy`, на який посилається `egressPolicyRefs`; імена DNS, не IP. **Platform забороняє wildcard `*` і блокує `169.254.169.254/32` з кожного namespace агентів** (ADR-0013): виправлення з `*` у цій Platform хибне, а невдалий виклик cloud metadata — типова поведінка за задумом.
- **Gateway 401/429/5xx.** Ін'єктуйте через `directResponse`, кероване заголовком, і `delay` на маршруті; справжній 429 дає `localRateLimit` або провайдер (`observed`, agentgateway `examples/fault-injection`).
- **Actor і сесії.** Suspend відбувається автоматично в кінці ходу, не за таймером простою; `sessions.idleTtl` (7 днів) видаляє покинуті сесії. Аварійний runtime показує `FAILED` / `REVERT` / `RuntimeCrashed`; `RevertSession` відновлює останній довговічний snapshot; повторюйте мутації з **тим самим request ID**; `ABORTED` може тривати до 2 хвилин (`documented`, `docs/lifecycle-retries.md`).
- **Drills рівня Platform.** Додайте невдалий sync ArgoCD (хибний запис у lock-файлі), відсутній токен runner (job gate лишається в черзі) і, після теми ротації CA, прострочений або відсутній secret CA `[UNVERIFIED]`.
- **Не реалізовано у v1.0.1:** окремі agent bindings, політично забезпечена делегація між Session, спільне використання checkpoints, координація кількох реплік gateway (`docs/architecture/README.md`).

### Демо 3 — 503, яке видно (10 хв)

| | |
|---|---|
| Команда | fault-маршрут gateway (`x-chaos`), застосований зміною в Platform repo або тимчасовим overlay |
| Очікується | invoke падає після затримки; умови лишаються Ready; trace у Langfuse показує помилку на span `chat`; поведінка повторів `[UNVERIFIED]` |
| Таймбокс | 10 хв разом із drill `missing-key` (2 хв), що показує умову замість trace |
| Запасний варіант | Скріншоти невдалого trace і виводу `kubectl describe agent` |

## 5. Демо Add-on — Kagent Admin Agent (10 хв)

Kagent Admin Agent — це **Add-on** з коротким демо Дня 4 (ADR-0019). Це агент у кластері, що відповідає на «що зламано?» і може пропонувати зміни інших агентів, а кожен запис схвалює людина. Це розділ про налагодження збоїв з погляду оператора, який питає агента замість того, щоб самому запускати `kubectl`.

Дизайн із `research/proposals/PROPOSAL-kagent-admin-agent.md` (чернетка, читана на alpha13 і перенесена крізь зміни pin, **не перечитана на `v1.0.1`**):
- Невеликий власний MCP-сервер **`admin-mcp`**, зареєстрований як `RemoteMCPServer`, що обгортає API kagent: tools для читання (`list_agents`, `get_agent`, `list_sessions`, `system_health` поверх `GetSubstrateSummary` і стану workers) і tools для запису (`create_agent`, `update_agent`), які потребують схвалення. Tools видалення відсутні. `[UNVERIFIED]` для `v1.0.1`: назви й шляхи сервісів gRPC і чи не змінився список tools.
- **Схвалення запису** використовує `requireApproval` на MCP tools агента. Його бачили в `AgentTemplate` на alpha14 (`documented`); поведінка на `v1.0.1` — `[UNVERIFIED]`. Запасний варіант із пропозиції: tool, що повертає лише план і diff для людини.
- Обмежений RBAC: окремий ServiceAccount із правами запису в одному namespace, без `delete`, без `secrets`, лише читання в решті (`inferred`, дизайн ніде не застосовано).
- **`admin-mcp` у цьому репозиторії не існує.** Демо `UNTESTED` і залежить від того, що хтось його збудує; до того показуйте дизайн і знімок екрана. Не подавайте як те, що запускають учасники.

| | |
|---|---|
| Команда | запитати Admin Agent «що зламано?» (він викликає `system_health`), потім попросити створити малого агента й показати запит на схвалення перед записом; відкрити trace в Langfuse |
| Очікується | зведення стану; план і diff; запит на схвалення, що не схвалюється автоматично `[UNVERIFIED]` |
| Таймбокс | 10 хв |
| Запасний варіант | Збережений знімок і таблиця tools із пропозиції |

Лаба збірки (близько 1,5 год у пропозиції) лишається Add-on. Її немає в переліку лаб Дня 4 і в рубриці capstone.

## 6. Фінальне демо — hosted-платформа з Client apps (5 хв)

Інструктор показує hosted Platform і Client apps проти неї, коротко (5 хв): pi-bot на десктопі й kagent-mobile на телефоні (ADR-0007). Це ті самі агенти, traces і scores, які ви збудували, але з-поза кластера; у capstone цей шлях — Tailscale Add-on (ADR-0003), від якого не залежить жоден День. Обидва застосунки поки приватні й будуть опубліковані як open source та перепінені на GA-стек курсу; до того в репозиторії лежать placeholder-теки `apps/pi-bot/` і `apps/kagent-mobile/`, а демо `UNTESTED` на pin курсу. Обидва застосунки мають перейти з `KAGENT_TOKEN` на Keycloak OIDC (ADR-0004). Показати: чат у застосунку, trace в Langfuse, chat feedback score на цьому trace. Запасний варіант: запис екрана. Старий relay двох провайдерів через A2A лишається необов'язковим розширенням (`labs/demo-a2a-providers`).

## 7. Capstone і підсумок

Постановка й рубрика: `labs/CAPSTONE.md` (100 балів, прохідний 70, близько 8 год, самостійно після Дня 4, необов'язково). Це ваша власна always-on команда агентів на вашій Platform (ADR-0018): агенти з рутинами (`ScheduledRun`), конектори як `RemoteMCPServer` за `EgressPolicy`, Client apps через Tailscale Add-on і eval gate. **Always-on типові значення** (ADR-0019) і пояснення «ботів» (ADR-0018), яке цей блок винен учаснику: сон автоматичний (межа ходу запускає snapshot `VOLUMES`), пробудження зовнішнє (повідомлення A2A, push або `ScheduledRun`), а пам'ять живе поза процесом (`observed`, `PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Два типові значення лишаються як є: **очищення неактивних сесій kagent за 7 днів** лишається ввімкненим (воно видаляє неактивні Sessions після `idle_ttl`, за замовчуванням 7 днів, перевірка щохвилини; бот, що веде один довгий чат, втрачає стан runtime після тижня тиші, тож тримайте стан у durable volumes або зовнішньому сховищі), а розклади `ScheduledRun` пишуться в **UTC з локальним часом у коментарі**. Див. `labs/CAPSTONE.md`. Альтернативна тема для SRE: самовідновлюваний «Autonomous k8s engineer» Левана, лише цитується (немає ліцензії, нічого не копіюється: ADR-0017). Дедлайн — 25 грудня 2026, той самий, що й для домашніх завдань; домашні перевіряє ментор; для сертифіката потрібне лише ДЗ 1, capstone необов'язковий.

## Контрольна точка (кінець Дня 4)

- [ ] Один trace у Langfuse зі spans щонайменше двох сервісів і нотатка про незв'язаний hop.
- [ ] Eval gate, що валить workflow на runner у кластері після регресії і проходить на golden trace; score видно в Langfuse.
- [ ] Runbook із шістьма drills, кожен: симптом → сигнал → команда → виправлення.
- [ ] Pull request із patch bump у lock-файлі та результатом sync ArgoCD і письмовий план ротації CA.

## Застереження

- Кожна лаба **НЕ ПЕРЕВІРЕНА**. Production install, template-репозиторій, runner у кластері та lock-файл не запускали (ADR-0009, ADR-0015).
- `[UNVERIFIED]`: назва ключа Helm для idle TTL (поле в коді — `idle_ttl`; у цьому файлі `sessions.idleTtl`, перевірте); ім'я Service і порт agentevals для port-forward; як agentevals оцінює trace `ScheduledRun`; `admin-mcp` і `requireApproval` на `v1.0.1`; online monitor (немає release tags); версії компонентів у lock-файлі; вузол kind 1.37 з kagent `v1.0.1` і форком `v1.0.0`; вага runner у Codespace; тип GitHub token; зв'язність trace на кожному hop; звітування token usage; як agentevals пише scores; judge через gateway; процедура ротації CA; link відновлення kagent проти очікуваного span agentevals; точні умови сертифіката FWDays.
- Upstream-приклад agentevals для Kubernetes писали під kagent `v1.0.0-alpha12`; сумісність із `v1.0.1` не перевірена.

## Джерела

- ADR 0001, 0002, 0003, 0006, 0007, 0008, 0009, 0011, 0013, 0015, 0016, 0017, 0018, 0019 (`docs/adr/`).
- `research/proposals/PROPOSAL-2026-11-22-crosscutting.md`, розділ 3 (ScheduledRun, idle TTL); `research/proposals/PROPOSAL-kagent-admin-agent.md`; `modules/evals-module/PROPOSAL-2026-10-29.md`.
- kagent `v1.0.1`: `docs/architecture/telemetry.md`, `configuration-and-compilation.md`, `egress-policies.md`, `docs/lifecycle-retries.md`, `helm/README.md`.
- agentgateway `v1.7.0`: `schema/config.md`, `examples/fault-injection`.
- agentevals: `README.md`, `docs/eval-set-format.md`, `src/agentevals/cli.py` (читання 2026-11-15 було на `v0.13.0`).
- Курс: `review/ADR-PROPOSAL-RECONCILIATION-2026-11-27.md`, `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`, `research/notes/LEVAN-DEMO-REPO-DEEP-DIVE-2026-11-27.md`.
