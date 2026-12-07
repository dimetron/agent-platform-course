# День 4 — Спостережуваність, evals, експлуатація, capstone

> Переклад з [Lecture.md](Lecture.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за прийнятими ADR (`docs/adr/`); перехронометрована й розширена 2026-12-07 (ADR-0020).** Жодна лаба чи демо Дня 4 не має записаного прогону, **крім L4.6, половина якої з циклом ЧАСТКОВО ПЕРЕВІРЕНА (запускалась один раз з хоста 2026-12-07; половина GitOps UNTESTED)**. Інші записані прогони, що стосуються Дня 4: прогони Дня 1 (2026-12-04, 2026-12-06) і checkpoint install-тесту, описаний нижче (2026-12-07). Позначки доказів: `documented`, `observed` (прочитано в коді або побачено в прогоні, де сказано), `inferred`, `[UNVERIFIED]`.

## Оновлення 2026-12-07 — Langfuse встановлено, а День отримав два блоки

**Що Platform робить тепер** (`course/platform/` та install-тест Дня 1, `course/Day1/labs/e2e/test-day1-install.sh`):

- ArgoCD встановлює **Langfuse** (чарт `2.3.2`, застосунок `4.88.0`, тобто Langfuse v4) і **один OTel Collector** (чарт `0.184.3`) на Дні 1 (`documented`: `platform-lock.json`, `apps/templates/wave1-7-observability.yaml`). Langfuse відповідає на `http://langfuse.localhost:8080`; учасник входить як `learner@platform.localhost` (`documented`, той самий шаблон). Collector має один експортер traces, у Langfuse, плюс `debug`: **експортера в agentevals немає** (`documented`).
- `observed` 2026-12-07 (checkpoint install-тесту `6-trace`, повідомлено власником курсу; датованого файлу dry-run для нього ще немає): після одного чату через agentgateway Langfuse містив **span gateway** для виклику моделі. **Spans runtime агента не бачили** (0 spans з назвою `invoke_agent`, checkpoint `6-trace-agent`, який не перевіряється як умова); причина невідома. Тому «один trace, зв'язаний через кожен hop» лишається `[UNVERIFIED]` і тепер має першу відому прогалину.
- **agentevals і CI runner досі не збудовано.** Gate і нічний eval з блоку 2 лишаються дизайном, а L4.2 досі нема на чому запускати.
- `observed` 2026-12-07: Langfuse v4 більше не віддає старий API читання `GET /api/public/traces`; екземпляр відповів «events_only mode». OpenAPI-специфікація v4 містить для `/api/public/traces` лише DELETE і називає `GET /api/public/v2/observations` шляхом читання в реальному часі (`documented`, https://cloud.langfuse.com/generated/api/openapi.yml, прочитано 2026-12-07; це специфікація cloud, а не екземпляра `4.88.0`). Крок лаби, що читає traces назад через REST, має використовувати observations v2 або UI. Чи `POST /api/public/scores` поводиться так само на `4.88.0` — `[UNVERIFIED]` (специфікація його містить).

**Що ADR-0020 змінює в Дні:** два нові блоки в кінці (5, декларативні агенти з CEL; 6, цикл оптимізації з Langfuse); їхні хвилини взято з блоків 1–4 (з 35 до 25, з 35 до 25, з 20 до 15, з 30 до 20); демо Kagent Admin Agent і демо Client apps залишають живий День і стають записами, що замінює цей рядок ADR-0019. Де блок скоротився, вирізаний матеріал перенесено у список «Читати, не показуємо наживо» в тому ж розділі: жодного факту не видалено. Усе в блоці 5 — `UNTESTED`; блок 6 — програма на Go, що запускалась один раз 2026-12-07 (лише половина з циклом, ЧАСТКОВО ПЕРЕВІРЕНО), а її половина GitOps — `UNTESTED`.

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 4

> Частково замінено 2026-12-07 (див. вище): OTel Collector і Langfuse тепер встановлені; agentevals і CI runner — ні. Пункти нижче збережено як були.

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
| Форк Substrate `kagent-dev/substrate` | `v1.0.1` | `documented` (поправка ADR-0008 2026-12-07) |
| agentgateway | `v1.8.1` | `documented` (поправка ADR-0008 2026-12-07) |
| kind / образ вузла | `v0.33.0` / `kindest/node:v1.37.0` | `documented` (поправка ADR-0008); запасний варіант kind `v0.31.0` + node `v1.35.0`; kagent `v1.0.1` + fork `v1.0.1` на 1.37 спостережено один раз на оновленому кластері (2026-12-07), з нуля — `[UNVERIFIED]` |
| Langfuse, agentevals, OTel Collector, CI runner, CNPG, S3-сховище | версія з **lock-файлу** вашого Platform repo | `documented` (ADR-0008: один lock-файл пінить усе) |

Конкретні версії з lock-файлу підуть у `PROPOSAL-2026-11-27-ga-pin.md`, якого ще не існує. Чернетка 2026-11-15 називає agentevals `v0.13.0` і Langfuse app `v4.80.0`; вважайте їх `[UNVERIFIED]` щодо lock-файлу. `AGENTS.md` досі показує pin alpha14, доки цей proposal його не виправить (конфлікт, див. звіт). `platform.sh`, `versions.env`, template-репозиторій, checker-скрипти і CI ще не існують; лаби згадують їх лише як заплановані.

## Результати

Після Дня 4 ви вмієте:
1. Прочитати один trace зі спільного collector, що вже працює, у Langfuse, що вже працює, знаючи, який hop зв'язався, а який ні (2026-12-07 span gateway бачили, а spans runtime агента — ні), і сказати, де захоплення вмісту повідомлень увімкнене та як його вимкнути.
2. Написати eval set і запустити agentevals як regression gate у GitHub Actions workflow на self-hosted runner у вашому кластері та як нічний eval у `ScheduledRun`; пояснити, як scores потрапляють у Langfuse і чому judge ходить через agentgateway.
3. Експлуатувати Platform: patch bump у lock-файлі як pull request, який синхронізує ArgoCD, ротація CA pool до спливу річного терміну, порядок відновлення.
4. Ін'єктувати збій, знайти його в документованому сигналі й заповнити рядок runbook: симптом, сигнал, команда, виправлення.
5. Прочитати декларативного агента: YAML-документ `adk.declarative/v0.2` з CEL для маршрутизації й guards; сказати, що відхиляє валідатор і де це працює на kagent `v1.0.1`.
6. Накреслити цикл оптимізації на Langfuse (dataset, judge, версії prompt, правило прийняття, pull request) і назвати, що лишається вручну.
7. Окреслити й подати capstone: ваша власна always-on команда агентів на вашій Platform, яка може бути workflow ADK `byo`.

## Хронометраж (близько 3 год наживо)

| Хв | Блок | Слайди | Лаба |
|---|---|---|---|
| 5 | Повторення і результати | 1–5 | — |
| 25 | 1. Шлях телеметрії на Platform, що працює; **демо 1** (було 35) | 6–14 | L4.1 |
| 10 | Перерва | — | — |
| 25 | 2. Evals: gate на runner у кластері, нічний eval, scores і judge; **демо 2** і **демо 2b** (було 35) | 15–28 | L4.2 |
| 15 | 3. Експлуатація: patch bump у lock-файлі, ротація CA, відновлення (було 20) | 29–33 | L4.4 |
| 20 | 4. Ін'єкція збоїв і runbook налагодження; **демо 3** (було 30) | 34–40 | L4.3 |
| 10 | Перерва | — | — |
| 25 | **5. Декларативні агенти: workflow як YAML-документ із CEL; демо 4** (новий) | 41–48 | L4.5 |
| 20 | **6. Цикл оптимізації з Langfuse: dataset, scorer, версії prompt, правило прийняття, patch; демо 5: відтворення записаного запуску** (новий) | 49–55 | L4.6 |
| 15 | Примітка про записи, список лаб, застереження; постановка capstone, always-on типові значення, підсумок (було 20) | 56–65 | CAPSTONE |
| 10 | Q&A | 65 | — |

Разом 180 хв. ADR-0020 додає блоки 5 і 6 в ті самі три години. Демо Kagent Admin Agent (10 хв) і демо Client apps (5 хв) **залишають живий День**: їхній текст збережено під «Записано, не показуємо наживо» наприкінці цього файлу, і один слайд про це каже (ADR-0020 замінює цей рядок ADR-0019). У скорочених блоках демо стали коротшими (демо 1: 8 хв, демо 2: 7, демо 2b: 3, демо 3: 7); матеріал, вирізаний із живих хвилин, лежить під «Читати, не показуємо наживо» в кожному розділі. *Збірка* Admin Agent (написання `admin-mcp`) — це Add-on, а не лаба Дня 4. Номери слайдів — за декою станом на 2026-12-07.

Що різати, якщо не вкладаємося: слайд online monitor, деталі content capture, демо 5 (лише слайди), офлайн-тест демо 4 (показати лише документ), необов'язковий relay двох провайдерів, потім абзац про A2A. День 4 — перший кандидат на скорочення (`COURSE_INFO_V2.md`): постановку capstone можна замінити документом.

## 1. Спостережуваність: один шлях сигналу, що вже працює (25 хв)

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
- **Propagation.** Типові налаштування runtime містять `OTEL_PROPAGATORS=tracecontext`; `clientSampling` у gateway типово true (`documented`, agentgateway `schema/config.md`). Чи мають усі hop один `trace_id` — **`[UNVERIFIED]`**: це знахідка лаби.
- **GenAI semantic conventions.** Spans `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` з `gen_ai.*`, плюс `kagent.*` і `a2a.*`; `kagent.runtime` — `adk-go` або `byo` (`documented`). Сесію шукайте за `gen_ai.conversation.id`; runtime на Substrate не задають `service.session.id`.
- **Захоплення вмісту повідомлень у Learner environments увімкнене типово** (ADR-0011): prompts, відповіді й аргументи tools з'являються на spans, обмежені `maxCaptureBytes` (16 KiB типово, 64 KiB максимум) (`documented`). Причина: дані ваші, вони лишаються на localhost, а agentevals і Langfuse майже марні без них. У Platform repo є задокументований перемикач «вимкнено» для щоденної роботи з чутливими даними; його точний ключ — `[UNVERIFIED]`, доки не існує template-репозиторій. Go ADK досі пише `gcp.vertex.agent.tool_call_args` незалежно від налаштування (google/adk-go#1634); еталонний collector kagent відкидає його як страховку. Capture лишається рішенням про захист даних.
- **Token usage більше не виводиться.** Langfuse v4.77 і новіші не виводять token usage (ADR-0016). Harness або agentgateway мають самі передавати `gen_ai.usage.*` на spans; чи робить це kagent `v1.0.1` та agentgateway `v1.8.1` для кожного провайдера — `[UNVERIFIED]`, крок лаби це перевіряє.

### Демо 1 — один зв'язаний trace (8 хв)

| | |
|---|---|
| Команда | `kagent agent invoke --session "$SID" --task "What is 17 plus 25?"`, потім відкрити свій Langfuse → Tracing, шукати `gen_ai.conversation.id` |
| Очікується | Trace з `invoke_agent`, `chat`, `execute_tool`; span gateway у тому ж trace, якщо propagation працює `[UNVERIFIED]`; usage на observation `chat` `[UNVERIFIED]` |
| Таймбокс | 8 хв разом із затримкою першого trace (~10 с) |
| Запасний варіант | Збережений скріншот trace; або лог exporter `debug` у collector |

### Читати, не показуємо наживо

Вирізано з живих хвилин (ADR-0020); факти лишаються тут для самостійного читання.

- **Семплування.** Тримайте SDK-семплування parent-based AlwaysOn і семплуйте в collector (`documented`).
- **Ревізії.** Налаштування телеметрії компілюються в ревізію агента: перед тестом дочекайтеся `desiredRevision == latestSuccessfulRevision`.
- **Відновлені ходи.** Хід, призупинений для підтвердження, відновлюється як новий сегмент з OTel link `kagent.invocation.relationship=resume_origin`; споживачі мають очікувати кілька сегментів на задачу (`documented`).

## 2. Evals як regression gate на runner у кластері (25 хв)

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
- ADK Go не має пакета evaluation у версії, яку лінкує kagent; gate курсу — agentevals на OTel traces.
- **Два тригери, один eval set.** Gate за push відповідає на «чи зламала ця зміна агента?». Нічний eval — на «чи щось попливло, поки ніхто не пушив?» (поведінка моделі, бекенд tool, квота). Gate блокує pull request; нічний eval лише звітує scores (`inferred`).
- **Нічний eval — це `ScheduledRun`** (ADR-0019). `ScheduledRunService` — **API kagent, а не CRD**: 5-польовий cron, дозволено `CRON_TZ`, часовий пояс за замовчуванням **UTC** (`Local` відхиляється), `execution_timeout` за замовчуванням 15 хв разом із чергою, ручний `TriggerScheduledRun`, і **кожне виконання створює нову Session** (`observed`, прочитано в коді на `v1.0.1`: `proto/kagent/api/v1/scheduled_runs.proto`, `go/api/scheduledrun/schedule.go`; див. `research/proposals/PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Запуск надсилає eval-prompt агентові; spans ідуть через спільний collector у Langfuse та agentevals, як будь-який інший хід. Як agentevals підхоплює й оцінює scheduled trace і чи є в Helm chart або Platform repo місце для оголошення розкладу — `[UNVERIFIED]`. Пропозиція evals від 2026-10-29 називала ScheduledRun «відкритим, коли вийде»; читання коду 2026-11-22 показує його у `v1.0.1`.

### Демо 2 — gate перемикається (7 хв)

| | |
|---|---|
| Команда | офлайн-демо (agentevals `samples/`), pass, потім fail; далі запуск workflow на runner у кластері для репозиторію інструктора |
| Очікується | спершу `exit: 0`; потім, з перейменованим tool, `exit: 1` і score нижче 1; job workflow виконується на runner pod `[UNVERIFIED]` |
| Таймбокс | 7 хв |
| Запасний варіант | Вивід `run` з README agentevals і YAML шаблону workflow |

### Демо 2b — нічний eval (3 хв)

| | |
|---|---|
| Команда | показати визначення `ScheduledRun` для eval-prompt (cron в UTC, локальний час у коментарі), потім запустити один раз ручним тригером (`TriggerScheduledRun`); відкрити нову Session і її trace в Langfuse. Точний виклик клієнта (CLI, UI чи API) — `[UNVERIFIED]`; на час cron не чекаємо |
| Очікується | нова Session на кожен запуск; trace у Langfuse; scores для нього з'являються після кроку eval `[UNVERIFIED]` |
| Таймбокс | 3 хв. Розклад показуємо, але не чекаємо |
| Запасний варіант | Знімок Session і trace запуску за розкладом; визначення розкладу на слайді |

Пишіть розклад із видимим часовим поясом. Приклад конвенції коментаря (лише рядок cron, а не команда): `0 2 * * *   # 02:00 UTC = 03:00 Прага взимку, 04:00 влітку`.

### Читати, не показуємо наживо

Вирізано з живих хвилин (ADR-0020); факти лишаються тут для самостійного читання.

- **Перейменування атрибута agentevals** (breaking з v0.13.0): OTel-атрибут `agentevals.eval.set.id`; старий `agentevals.eval_set_id` не читається; поле у файлі eval set лишається `eval_set_id` (`documented`).
- **Призупинені й відновлені ходи рахуються як один**, якщо відновлений span `invoke_agent` посилається на початковий span, має те саме `gen_ai.agent.name` і не має власних вхідних повідомлень. Чи є ціль link у kagent тим span, якого чекає agentevals, — `[UNVERIFIED]`.
- **Пастки.** Traces понад 10 000 spans втрачають span агента (collector фільтрує TaskStore spans); golden eval set має походити з перевіреного реального trace; аргументи tools мають бути в trace, тому content capture важливий.
- **UI agentevals доступний лише через port-forward** (ADR-0019): `kubectl port-forward` до Service agentevals (ім'я Service і порт — `[UNVERIFIED]`). Немає власного образу `kagent-ui` і немає ingress для нього. Учасники відкривають його на localhost, як і всі інші UI Platform (ADR-0003).
- **Online monitor — один слайд, а не демо** (ADR-0019). Він оцінював би живий трафік замість записаного trace, але не має release tags, тож ми не можемо його запінити й стверджувати, що він працює у версії з lock-файлу. Покажіть як «куди це рухається далі» з міткою `[UNVERIFIED]`.

## 3. Експлуатація того, що вже працює (15 хв)

Старий слайд «production-шлях» замінено (ADR-0002). Production install у вас уже є; День 4 вчить його підтримувати.

- **Демо оновлення — справжній patch bump через pull request** (ADR-0019). Змініть lock-файл Platform repo: **patch**-реліз одного компонента (не minor і не major) з його новим checksum або digest; відкрийте pull request, прочитайте diff і release notes upstream, змерджте та **дивіться, як ArgoCD синхронізує**. Ротація CA pool (наступні пункти) — друга половина того самого демо. Це форма «змінюй Git, дивись sync» з ADR-0002. Який компонент і яка версія — свідомо не фіксуємо, тож жодна версія не потрапляє на слайд, і весь drill `UNTESTED`. ArgoCD забезпечує digest образів через kustomize `images:`, бо не може запускати Helm post-renderer (`documented`, ADR-0008). Рухайте частини разом: kagent і CRD Substrate, control plane та workers; образи контролера й runtime разом; snapshots старіших образів runtime створюються заново (`documented`, kagent `helm/README.md`).
- **Відкат — це Git.** Відкотіть pull request; ArgoCD синхронізує назад. Чи можна так відкотити зміну схеми БД — `[UNVERIFIED]`: до релізу Substrate має одну baseline-міграцію без шляху оновлення (`documented`); спершу зробіть backup кластерів CNPG (ADR-0005).
- **Ротація CA pool (ADR-0009).** CA pools Substrate, створені PreSync hook Job, спливають через рік. Ротація перестворює 6 із 7 secrets (5 CA pools і 1 JWT pool, `inferred` зі списку ADR-0009). Ротуйте до спливу, а не після: після спливу ламаються шляхи mTLS та ідентичності Actor. Процедура ротації, правильний момент у sync waves і вплив на працюючі Actors — `[UNVERIFIED]`; версію з hook Job ще ніхто не запускав (ADR-0009).
- **Порядок відновлення на папері.** Lock-файл на старому коміті → кластери CNPG з backup → Substrate → kagent → secrets → дочекатися `desiredRevision == latestSuccessfulRevision`.

### Читати, не показуємо наживо

Вирізано з живих хвилин (ADR-0020); факти лишаються тут для самостійного читання.

- **Реліз GA, API alpha.** Усі CRD kagent — `api.kagent.dev/v1alpha3` у `v1.0.1`: поля ще можуть змінитися (`observed`). Перше питання при оновленні: «що змінилося в `go/api/v1alpha3`».
- **Стежте за типовими значеннями.** `kagent install` (Simple install, тепер лише запасний варіант) створює `default-model-config` і типові Harness; голий Helm chart — ні (`observed`).

## 4. Ін'єкція збоїв і налагодження (20 хв)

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

### Демо 3 — 503, яке видно (7 хв)

| | |
|---|---|
| Команда | fault-маршрут gateway (`x-chaos`), застосований зміною в Platform repo або тимчасовим overlay |
| Очікується | invoke падає після затримки; умови лишаються Ready; trace у Langfuse показує помилку на span `chat`; поведінка повторів `[UNVERIFIED]` |
| Таймбокс | 7 хв разом із drill `missing-key` (2 хв), що показує умову замість trace |
| Запасний варіант | Скріншоти невдалого trace і виводу `kubectl describe agent` |

### Читати, не показуємо наживо

Вирізано з живих хвилин (ADR-0020); факти лишаються тут для самостійного читання.

- **Actor і сесії.** Suspend відбувається автоматично в кінці ходу, не за таймером простою; `sessions.idleTtl` (7 днів) видаляє покинуті сесії. Аварійний runtime показує `FAILED` / `REVERT` / `RuntimeCrashed`; `RevertSession` відновлює останній довговічний snapshot; повторюйте мутації з **тим самим request ID**; `ABORTED` може тривати до 2 хвилин (`documented`, `docs/lifecycle-retries.md`).
- **Drills рівня Platform.** Додайте невдалий sync ArgoCD (хибний запис у lock-файлі), відсутній токен runner (job gate лишається в черзі) і, після теми ротації CA, прострочений або відсутній secret CA `[UNVERIFIED]`.
- **Не реалізовано у v1.0.1:** окремі agent bindings, політично забезпечена делегація між Session, спільне використання checkpoints, координація кількох реплік gateway (`docs/architecture/README.md`).

## 5. Декларативні агенти: workflow як YAML-документ із CEL (25 хв)

> **Статус: НЕ ПЕРЕВІРЕНО, це гілка, а не реліз.** Джерело істини: гілка `feat/adk-declarative-workflows` репозиторію `dimetron/kagent` на коміті `5e0ffea3` (Apache-2.0), прочитана в коді 2026-12-07 (`observed`). Upstream pull request kagent #3673 застарів (stale), а #3676 (ядро бібліотеки) закрито 2026-12-06; нічого з цього немає в жодному релізі kagent, зокрема в `v1.0.1` (`documented`: `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`, розділ 2.2; стан pull requests читали 2026-12-07, він міг змінитися). **У самого ADK Go немає ні публічного декларативного loader, ні пакета evaluation** (та сама нотатка, ADR-0020): цей блок — на боці kagent, а блок 6 — на боці Langfuse. Цитований код нижче позначений джерелом; YAML — лише з гілки.

Що пояснити:
- **Форма документа.** Один YAML-файл: `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, список `agents`, перший запис — корінь. Кожен агент має `agent_class`: `Workflow` (nodes і edges), `LlmAgent`, `SequentialAgent`, `ParallelAgent` або `LoopAgent`. `Workflow` містить `nodes`, кожен із `type` (`llm`, `cel`, `tool`, `agent`, `function`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl`), та `edges` у формі `{from, to, route?}`, де `START` — вхід, а `DEFAULT` — маршрут, який береться, коли жоден інший не збігся. Бібліотека компілює документ у нативні агенти ADK 2.x і не додає свого рушія: маршрутизація, fan-out і join, повтори, пауза й відновлення — це поведінка пакета ADK `workflow` (`documented`, `docs/architecture/workflow-agents.md` у гілці). Документ не несе коду; імена функцій, tools і моделей підключає образ, що його запускає.
- **CEL склеює виклики моделі.** Вузол `cel` обчислює за допомогою Common Expression Language замість коду Go:

| Поле | Що робить |
|---|---|
| `vars` | іменовані проміжні значення, обчислюються по порядку, читаються як `vars.<name>` |
| `routes` | впорядковані правила `{route, when}`; перший істинний `when` **перемагає**; якщо жодне не збіглося, береться ребро `DEFAULT` |
| `route` | один вираз, що повертає ім'я маршруту або список (виключає `routes`) |
| `output` | замінює вихід вузла (інакше вхід проходить далі) |
| `state_delta` | записує значення кожного ключа в стан сесії |
| `retry.when` | у вузла з `retry`: предикат над `error` (`message`, `timeout`, `canceled`); помилка обчислення означає «не повторювати» |

  Вирази бачать `input`, `vars`, `state`, `session`, `user` і `invocation`; вони компілюються під час валідації документа й виконуються з обмеженням вартості 1 000 000. Допоміжні функції `json`, `toJson`, `default` і `with` названі за функціями CEL в agentgateway, тож один вираз читається однаково в обох (`documented`, той самий файл).
- **llm-router: Go поруч із YAML.** Приклад із гілки (`go/adk/examples/workflow/llm-router/`) — порт зразка ADK Go `examples/workflow/routing/llm`: START, далі `classify` (вузол `llm`, що відповідає одним словом), далі `route` (вузол `cel`), далі по одному вузлу `llm` на гілку. Оригінал на Go потребує власного function node, щоб перетворити мітку на `Event.Routes`; YAML робить те саме вузлом `cel`. Бік Go (прочитано в кеші модулів, `observed`) — із `google/adk-go` `v2.9.0`, `examples/workflow/routing/llm/main.go`, Apache-2.0, Copyright 2026 Google LLC:

```go
func routeByClassification(ctx agent.Context, input any, emit func(*session.Event) error) (any, error) {
	category := strings.TrimRight(strings.ToLower(strings.TrimSpace(fmt.Sprint(input))), ".")
	if category != "question" && category != "exclamation" && category != "statement" {
		category = "statement"
	}
	ev := session.NewEvent(ctx, ctx.InvocationID())
	ev.Routes = []string{category}
	// ... emit(ev)
```

  Бік YAML (з dimetron/kagent@5e0ffea3, Apache-2.0, `agent-system.yaml`; повний файл — `course/harness/workflow-agent/examples/llm-router.yaml`):

```yaml
      - id: route
        type: cel
        vars:
          - name: label
            expr: input.trim().lowerAscii()
        routes:
          - route: QUESTION
            when: vars.label.startsWith('question')
          - route: EXCLAMATION
            when: vars.label.startsWith('exclamation')
        output: user.content
        state_delta:
          label: vars.label
    edges:
      - { from: START, to: classify }
      - { from: classify, to: route }
      - { from: route, to: answer_question, route: QUESTION }
      - { from: route, to: react_exclamation, route: EXCLAMATION }
      - { from: route, to: comment_statement, route: DEFAULT }
```

  Читайте це трьома кроками: `vars` нормалізує мітку; `routes` — таблиця «перший збіг перемагає», а відповідь, що не збіглася ні з чим (модель проігнорувала «одне слово»), іде на `DEFAULT`, той самий запасний варіант, який зразок на Go зашиває в код; `output: user.content` пересилає початкове повідомлення користувача, бо `single_turn` вузол `llm` бачить лише свій вхід. Обробники на Go лише повторюють текст; у YAML кожна гілка — власний вузол `llm` із власною `instruction`.
- **Callbacks — це правила CEL.** Вузол `llm` (або `LlmAgent`) приймає `callbacks` у чотирьох точках: `before_model`, `after_model`, `before_tool`, `after_tool`. Кожна — впорядкований список правил; правило діє, коли його CEL `when` істинне, і або `action: accept` (виконати без змін, більше не перевіряти), або `action: reject` з обов'язковим `message`, або називає зареєстрований Go `Hook` через `function`. Відхилений виклик моделі отримує відповідь-повідомлення; відхилений виклик tool повертає моделі `{"error": message}`. Правила бачать `request` (before_model), `response` (after_model) або `tool` (`name`, `args`, а після виклику `result`, `error`) (`documented`). З dimetron/kagent@5e0ffea3, Apache-2.0, `go/adk/pkg/declarative/mcp_test.go` (тестова фікстура, не файл Platform):

```yaml
callbacks:
  before_model:
    - when: request.text.matches(r'(?i)password')
      action: reject
      message: I cannot help with credentials.
  before_tool:
    - when: tool.name == 'delete_customer'
      action: reject
      message: deleting customers is not allowed
```

  Це декларативна форма guard callback із Дня 3.
- **Що відхиляє валідатор.** `declarative.Validate` — чиста функція без реєстру; вона повідомляє про кожну проблему з шляхом до поля, наприклад `agents[0].nodes[2].function`. Дві з її перевірок (`documented`; тексти повідомлень прочитано в `validate.go` на `5e0ffea3`, `observed`): **кінцевий вузол `tool`** («terminal tool node emits structured output that A2A clients do not display; end the branch with a function node»: ADK приймає такий граф, але жоден клієнт не покаже результат) і **два вузли, що працюють паралельно й пишуть той самий `output_key`** («both write the state key ...; give each its own output_key»: гілки ізолюють історію, а не стан). Ще два антипатерни, безумовний цикл і взаємовиключні маршрути, що сходяться у вузлі не-`join`, відхиляє пізніше рушій ADK під час `Build`, з однаковим результатом у Go і в YAML (`documented`, `docs/architecture/workflow-patterns.md` у гілці, «Rejected graphs»). Невідомі поля будь-де в документі — помилки декодування.
- **Імена моделей перетворюються на ModelConfig шаблону.** `model: reviewer` — це мітка, а не провайдер. Універсальний runtime workflow-agent зіставляє кожне ім'я моделі з документа з `ModelConfig` об'єкта `AgentTemplate`, створеною один раз і спільною для всіх вузлів; без `ModelConfig` ім'я береться як назва моделі OpenAI; `stub` — офлайн-модель для тестів (`documented`, `go/adk/examples/declarative/main.go` у гілці). Тож документ не містить ні ключа, ні провайдера, а на цій Platform `ModelConfig` — та, що веде до agentgateway (`inferred` з Дня 3).
- **Де це працює: власний універсальний образ workflow-agent `byo` курсу на stock kagent `v1.0.1`.** Курс збирає його в `course/harness/workflow-agent/` (там є README): він вендорить пакет `declarative` з гілки та runtime, похідний від `go/adk/examples/declarative` гілки, під Apache-2.0, і не потребує змін CRD чи controller. Образ запускає Harness `byo` (контракт Дня 2); документ запечено під час збірки (типово, і це шлях Дня 4: digest образу ідентифікує документ) або він приходить зі значення env чи ConfigMap через instruction Agent. `model: reviewer` зіставляється з `ModelConfig` Agent. Компроміси проти гілки (`documented`, README harness): хибний документ падає на старті pod, а не під час reconcile; `instruction_from` приймає лише `env`; немає міток авторів вузлів у чаті. Статус: автор повідомляє, що `go build`, `go vet` і `go test` пройшли офлайн на ноутбуці 2026-12-07 (`observed locally`); збірку образу, розгортання, чат і `hitl` **не запускали**, а теку 2026-12-07 ще писали. Шлях через controller, `AgentTemplate.spec.workflowFrom` (ключ ConfigMap; валідується під час reconcile; до 64 KiB; лише кореневий шаблон Harness `byo`), **не існує в CRD `v1.0.1`**: він лишається preview, лише в гілці (`documented`/`observed`: diff гілки). Керований harness `kagent` граф запускати не може.
- **Скажіть статус уголос.** Формат — гілка, зафіксована комітом, а не реліз; її upstream pull requests застарілі або закриті; harness курсу `UNTESTED` на Platform; збірки образу й запуску в кластері не записано. Формат може так і не потрапити в upstream. Що переноситься в будь-якому разі: граф як дані, CEL для склейки, guards як правила.

### Демо 4 — документ, router і відхилений граф (7 хв)

| | |
|---|---|
| Команда | відкрити `course/harness/workflow-agent/examples/llm-router.yaml` поруч із router на Go вище; потім у `course/harness/workflow-agent/` виконати `go test ./...` (офлайн, скриптована модель-stub; потрібен checkout kagent `v1.0.1` як `_kagent`); потім показати, як відхиляється документ з `examples/anti/`, або додати в копію кінцевий вузол `tool` і показати повідомлення валідатора зі шляхом до поля. Чи потрапляє повідомлення в лог так, як цитовано, — `[UNVERIFIED]` |
| Очікується | офлайн-тести проходять; відхилений документ або помилка валідації називає правило (для кінцевого вузла `tool`: завершіть гілку function node) |
| Таймбокс | 7 хв. Тесту потрібен checkout kagent `v1.0.1`, а не Platform |
| Запасний варіант | рядки результату `go test` у README harness (прогін на ноутбуці 2026-12-07, не на Platform) і знімок повідомлення валідації |

На Platform не запускалося: записано лише офлайн-прогін автора harness на ноутбуці (2026-12-07).

## 6. Цикл оптимізації з Langfuse (20 хв)

> **Статус: половина з циклом ЧАСТКОВО ПЕРЕВІРЕНА: він запускався один раз 2026-12-07 з хоста проти живої Platform** (ADR-0020). Половина GitOps (pull request, sync ArgoCD, eval gate, завантаження агентом нової instruction) — `UNTESTED`. Цикл — це програма на Go, лише зі стандартною бібліотекою, у лабі `labs/L4.6-langfuse-optimisation-loop/` з офлайн-тестами (`observed` 2026-12-07: kind `platform`, macOS arm64; виклики моделі через agentgateway v1.8.1 до Ollama Cloud `gpt-oss:120b`; Langfuse 4.88.0). Факти про API Langfuse, які не виконувалися, прочитано 2026-12-07 зі сторінок, перелічених у «Джерелах»; факт із OpenAPI-специфікації — це специфікація cloud (версія «4»), а не екземпляр `4.88.0` з lock-файлу.

Ідея: декларативний агент із блоку 5 — текстовий файл, тож «покращити агента» може означати «запропонувати кращу `instruction`, виміряти її й передати людині patch». Langfuse тримає те, що зберігає й порівнює; програма — клей.

Кроки одного запуску (усе `observed` 2026-12-07, якщо не позначено інакше):

1. **Seed.** Instruction вузла `classify` з `llm-router.yaml` стає prompt Langfuse `llm-router/classify` з label `production`, якщо його ще немає.
2. **Dataset і детермінований scorer.** `dataset.jsonl` містить 10 розмічених повідомлень (3 запитання, 3 вигуки, 4 твердження; скопійовано з гілки) і стає dataset Langfuse `llm-router-classify` (`expected` зіставлено з `expectedOutput`). Елементи ділять детерміновано: у кожному label їх впорядковують за `sha256(input)`, перший відкладають, тож **7 — для налаштування (tuning), 3 — held-out**. Score — **точний збіг** нормалізованої відповіді з `expected`. Judge LLM з `evaluator.json` **не використовувався** (не запускалося). Кожен запуск пишеться в Langfuse як dataset run: один OTLP trace на елемент, один dataset run item, один score `exact_match` на елемент і один score `exact_match_rate` на запуск.
3. **Пропозиція.** Модель бачить поточну instruction і лише ті **tuning**-елементи, де вона помилилась, і повертає одну переписану instruction. Held-out елементи їй ніколи не показують.
4. **Рішення за правилом прийняття.** Лишайте кандидата, **лише якщо** score на tuning строго зріс (рівність — reject), жоден held-out елемент, що був правильним, не став хибним, і score на held-out не впав. Правило 2 — політика CI Langfuse «No approved passing case may regress» (`documented`), застосована до held-out частини. Правило — це код (`Decide`), покритий unit-тестами.
5. **При прийнятті** версія prompt отримує label `candidate`, **ніколи `production`: промотує людина.** Unified diff `instruction:` вузла `classify` пишеться в `out/`. Нічого не комітиться, pull request не відкривається.
6. **Звіт:** scores по раундах, рішення й чому, використані виклики моделі, посилання Langfuse, HTTP-статус кожного endpoint.

**Два запуски, 2026-12-07** (повний вивід у `out/run-2026-12-07.txt`):

| Старт з | Раунд | Tuning | Held-out | Рішення | Виклики моделі |
|---|---|---|---|---|---|
| виробнича instruction з `llm-router.yaml` | baseline | 7/7 | 3/3 | нема що виправляти; цикл зупиняється, patch немає | 10 |
| навмисно слабка демонстраційна baseline, «Classify the message.» | baseline | 0/7 | 0/3 | | 10 |
| | раунд 1 | 7/7 | 2/3 | ACCEPT: tuning 0 до 7, held-out 0 до 2, без регресії held-out | 21 із 80 дозволених |

Виробнича instruction уже мала 10/10, тож чесний результат — «нема що виправляти». Слабка baseline — демонстрація, а не instruction Platform; її prompt зберігається як `llm-router/classify-demo`, тож справжній prompt не чіпають. Прийнятий кандидат (версія 3, label `candidate`) усе ж помилився на «Tell me a story» (`question`): це одна з двох спірних міток у dataset. **Один запуск — приклад, а не вимірювання:** ідентичний попередній запуск дійшов до 10/10, бо `gpt-oss:120b` за temperature 0 через gateway не детермінований.

**Що досі вручну або не запускалося.** Вручну, завжди: добір dataset і його міток `expected`, вибір scorer, бюджету (жорсткий ліміт 80 викликів моделі, в коді; цей запуск використав 21) і правила, промоція `candidate`, відкриття, перегляд і merge pull request. **Не запускалося:** pull request, sync ArgoCD (на kagent `v1.0.1` merge також означає новий образ `byo` і digest), eval gate (не збудований: agentevals і CI runner), завантаження агентом нової instruction і чи він відповідає краще, judge LLM, відкриття сторінок dataset, run і prompt в UI Langfuse. Агент ніколи не читає prompts Langfuse: `instruction_from` приймає ConfigMap, Secret або змінну середовища (`documented`, `spec.go` у гілці); виробничим джерелом лишається YAML у Git.

**Які endpoints Langfuse відповіли на цьому екземплярі** (`observed`, 4.88.0):

- Працюють, HTTP 200 (201 для нової версії prompt): `POST /api/public/v2/datasets`, `POST /api/public/dataset-items`, `POST /api/public/v2/prompts`, `GET /api/public/v2/prompts/{name}?label=production` (404 до першого seed), `PATCH /api/public/v2/prompts/{name}/versions/{v}` (labels), `POST /api/public/otel/v1/traces` (заголовок `x-langfuse-ingestion-version: 4`), `POST /api/public/dataset-run-items` (повертає `datasetRunId`, тож REST-виклик на цьому екземплярі створює experiment run), `POST /api/public/scores`, `GET /api/public/v2/observations`.
- Відповіли **404 «not available in events_only mode»**: `GET /api/public/datasets/{name}/runs/{run}`, `GET /api/public/dataset-run-items`, `GET /api/public/v2/scores`. **Runs і scores можна записати, але не прочитати назад через REST**, тож програма тримає власні scores, а run читають в UI.
- Не виконувалися: `POST /api/public/v2/evaluators` (judge) і SDK `dataset.run_experiment` `[UNVERIFIED]`.

Запобіжники, усі три обов'язкові:
- **Відкладена частина dataset (held-out).** Оптимізуйте на одних елементах, приймайте на елементах, яких оптимізатор не бачив. 10 елементів — розмір для демонстрації: 7 і 3 нічого статистично не доводять. Справжньому циклу потрібно значно більше розмічених елементів (`inferred`).
- **Ліміт бюджету в викликах моделі**, в коді (кожна спроба рахується, повтори теж), плюс rate limit на маршруті оптимізатора в gateway (`localRateLimit`, `observed`, agentgateway `examples`).
- **Промотує й зливає людина.** Цикл лише ставить `candidate`; він ніколи не рухає `production` і ніколи не зливає.

**Що тут означає «auto».** Автоматично: запуск dataset, оцінювання, пропозиція, порівняння, збереження версії, запис patch. Вручну: усе з абзацу вище.

### Демо 5 — відтворити записаний запуск (6 хв)

| | |
|---|---|
| Команда | показати записаний запуск і його patch; кластер не потрібен: `cat labs/L4.6-langfuse-optimisation-loop/out/run-2026-12-07.txt` і `cat labs/L4.6-langfuse-optimisation-loop/out/llm-router.demo.patch`. Необов'язковий живий повтор із каталогу лаби, з port-forward і ключами з README лаби: `go run . -baseline-file baseline-weak.txt -patch-name llm-router.demo.patch`. Живий запуск коштує близько 20–30 викликів моделі (21 у записаному запуску, ліміт 80) і може дати інший score |
| Очікується | офлайн-тести проходять (`go vet ./... && go test ./...`); записаний запуск показує 0/7 і 0/3, що за один раунд стають 7/7 і 2/3, ACCEPT, label `candidate`, patch, що змінює лише `instruction:` вузла `classify`. Живий запуск може відрізнятися: скажіть про це |
| Таймбокс | 6 хв |
| Запасний варіант | лише записаний файл і patch (відтворення і є демо); таблиця доказів у README лаби |

Позначено **observed для записаного запуску; живий повтор не записаний.** Сторінки запуску в UI Langfuse не відкривали (не запускалося).

## 7. Capstone і підсумок

Постановка й рубрика: `labs/CAPSTONE.md` (100 балів, прохідний 70, близько 8 год, самостійно після Дня 4, необов'язково). Це ваша власна always-on команда агентів на вашій Platform (ADR-0018): агенти з рутинами (`ScheduledRun`), конектори як `RemoteMCPServer` за `EgressPolicy`, Client apps через Tailscale Add-on і eval gate. **Always-on типові значення** (ADR-0019) і пояснення «ботів» (ADR-0018), яке цей блок винен учаснику: сон автоматичний (межа ходу запускає snapshot `VOLUMES`), пробудження зовнішнє (повідомлення A2A, push або `ScheduledRun`), а пам'ять живе поза процесом (`observed`, `PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Два типові значення лишаються як є: **очищення неактивних сесій kagent за 7 днів** лишається ввімкненим (воно видаляє неактивні Sessions після `idle_ttl`, за замовчуванням 7 днів, перевірка щохвилини; бот, що веде один довгий чат, втрачає стан runtime після тижня тиші, тож тримайте стан у durable volumes або зовнішньому сховищі), а розклади `ScheduledRun` пишуться в **UTC з локальним часом у коментарі**. Див. `labs/CAPSTONE.md`. Альтернативна тема для SRE: самовідновлюваний «Autonomous k8s engineer» Левана, лише цитується (немає ліцензії, нічого не копіюється: ADR-0017). Дедлайн — 25 грудня 2026, той самий, що й для домашніх завдань; домашні перевіряє ментор; для сертифіката потрібне лише ДЗ 1, capstone необов'язковий. **Always-on агент може бути workflow ADK `byo`** (ADR-0020), написаним на Go (День 2, День 3) або як декларативний документ (блок 5, L4.5). Рубрика не змінюється: агент рахується в «Agents with routines», а workflow, що ним є, має показати свій граф у Git, запуск і свій trace у Langfuse. Декларативний документ на kagent `v1.0.1` означає образ `byo` із запеченим документом; `workflowFrom` — preview у гілці, тож capstone не повинен від нього залежати (`documented`, ADR-0020). Усе це `UNTESTED`.

## Записано, не показуємо наживо

ADR-0020 знімає два демо з живого Дня: Kagent Admin Agent (було 10 хв) і hosted-платформу з Client apps (було 5 хв). Він замінює цей рядок ADR-0019 («Kagent Admin Agent — це Add-on із демо Дня 4»); решта ADR-0019 лишається. Обидва — записи, які публікує інструктор, і один слайд у деку про це каже. Їхній текст нижче без змін, крім заголовків.

### Kagent Admin Agent (було демо Add-on на 10 хв)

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

### Hosted-платформа з Client apps (було демо на 5 хв)

Інструктор показує hosted Platform і Client apps проти неї, коротко (5 хв): pi-bot на десктопі й kagent-mobile на телефоні (ADR-0007). Це ті самі агенти, traces і scores, які ви збудували, але з-поза кластера; у capstone цей шлях — Tailscale Add-on (ADR-0003), від якого не залежить жоден День. Обидва застосунки поки приватні й будуть опубліковані як open source та перепінені на GA-стек курсу; до того в репозиторії лежать placeholder-теки `apps/pi-bot/` і `apps/kagent-mobile/`, а демо `UNTESTED` на pin курсу. Обидва застосунки мають перейти з `KAGENT_TOKEN` на Keycloak OIDC (ADR-0004). Показати: чат у застосунку, trace в Langfuse, chat feedback score на цьому trace. Запасний варіант: запис екрана. Старий relay двох провайдерів через A2A лишається необов'язковим розширенням (`labs/demo-a2a-providers`).

## Контрольна точка (кінець Дня 4)

- [ ] Один trace у Langfuse зі spans щонайменше двох сервісів і нотатка про незв'язаний hop.
- [ ] Eval gate, що валить workflow на runner у кластері після регресії і проходить на golden trace; score видно в Langfuse.
- [ ] Runbook із шістьма drills, кожен: симптом → сигнал → команда → виправлення.
- [ ] Pull request із patch bump у lock-файлі та результатом sync ArgoCD і письмовий план ротації CA.
- [ ] Необов'язково, L4.5 і L4.6 (домашнє, `UNTESTED`): декларативний документ, провалідований або запечений в образ `byo`, із записаним рядком статусу (гілка, не реліз), і дизайн циклу оптимізації з правилом прийняття та трьома запобіжниками.

## Застереження

- Кожна лаба **НЕ ПЕРЕВІРЕНА**, крім половини L4.6 з циклом, яка **ЧАСТКОВО ПЕРЕВІРЕНА**: запускалась один раз 2026-12-07 з хоста (половина GitOps UNTESTED). Production install, template-репозиторій, runner у кластері та lock-файл не запускали (ADR-0009, ADR-0015).
- `[UNVERIFIED]`: назва ключа Helm для idle TTL (поле в коді — `idle_ttl`; у цьому файлі `sessions.idleTtl`, перевірте); ім'я Service і порт agentevals для port-forward; як agentevals оцінює trace `ScheduledRun`; `admin-mcp` і `requireApproval` на `v1.0.1`; online monitor (немає release tags); версії компонентів у lock-файлі; вузол kind 1.37 з kagent `v1.0.1` і форком `v1.0.0`; вага runner у Codespace; тип GitHub token; зв'язність trace на кожному hop; звітування token usage; як agentevals пише scores; judge через gateway; процедура ротації CA; link відновлення kagent проти очікуваного span agentevals; точні умови сертифіката FWDays.
- `[UNVERIFIED]`, блоки 5 і 6: harness курсу (`course/harness/workflow-agent/`) як зібраний образ, розгорнутий Agent, чат і `hitl` через UI kagent; registry на `localhost:5001` на Platform; `workflowFrom` на будь-якому кластері; spans runtime агента в Langfuse (2026-12-07 бачили 0); чи може LLM connection Langfuse вказувати на agentgateway; `modelConfig` judge в `evaluator.json`; створення evaluator через `POST /api/public/v2/evaluators`; запуск експерименту проти тимчасового кандидатного Agent через A2A; pull request, sync ArgoCD, eval gate і завантаження агентом нової instruction (усе не запускалося: половина GitOps циклу оптимізації); сторінки запуску L4.6 в UI Langfuse (не відкривали). `observed` один раз, не вимірювання: цикл L4.6 2026-12-07 (модель не детермінована за temperature 0 через gateway); чи гілка взагалі потрапить в upstream (PR #3673 stale, #3676 закрито).
- Upstream-приклад agentevals для Kubernetes писали під kagent `v1.0.0-alpha12`; сумісність із `v1.0.1` не перевірена.

## Джерела

- ADR 0001, 0002, 0003, 0006, 0007, 0008, 0009, 0011, 0013, 0015, 0016, 0017, 0018, 0019 (`docs/adr/`).
- `research/proposals/PROPOSAL-2026-11-22-crosscutting.md`, розділ 3 (ScheduledRun, idle TTL); `research/proposals/PROPOSAL-kagent-admin-agent.md`; `modules/evals-module/PROPOSAL-2026-10-29.md`.
- kagent `v1.0.1`: `docs/architecture/telemetry.md`, `configuration-and-compilation.md`, `egress-policies.md`, `docs/lifecycle-retries.md`, `helm/README.md`.
- agentgateway `v1.7.0`: `schema/config.md`, `examples/fault-injection`. <!-- pin:evidence -->
- agentevals: `README.md`, `docs/eval-set-format.md`, `src/agentevals/cli.py` (читання 2026-11-15 було на `v0.13.0`).
- Курс: `review/ADR-PROPOSAL-RECONCILIATION-2026-11-27.md`, `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`, `research/notes/LEVAN-DEMO-REPO-DEEP-DIVE-2026-11-27.md`.
- ADR-0020 (`docs/adr/`); `research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md` (розділи 2.2, 3.3).
- Блок 5, гілка `feat/adk-declarative-workflows` репозиторію `dimetron/kagent` на `5e0ffea3` (Apache-2.0), прочитана 2026-12-07: `docs/architecture/workflow-agents.md`, `workflow-patterns.md`, `go/adk/pkg/declarative/` (`spec.go`, `validate.go`, `cel_node.go`, `hooks.go`, `prompts.go`, `mcp.go`, `mcp_test.go`), `go/adk/examples/declarative/main.go`, `go/adk/examples/workflow/llm-router/`. Бік Go для router: `google/adk-go` `v2.9.0`, `examples/workflow/routing/llm/main.go` (Apache-2.0, Copyright 2026 Google LLC), прочитано в локальному кеші модулів Go.
- Блок 6, документація Langfuse, усе прочитано 2026-12-07: https://langfuse.com/docs/prompt-management/get-started.md, https://langfuse.com/docs/prompt-management/features/prompt-version-control.md, https://langfuse.com/docs/evaluation/experiments/datasets.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-ui.md, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, https://langfuse.com/docs/evaluation/experiments/data-model.md, https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge.md та OpenAPI-специфікація https://cloud.langfuse.com/generated/api/openapi.yml. Сторінка `https://langfuse.com/docs/evaluation/experiments/overview.md` відповіла 404, тому факти про експерименти взято зі сторінок вище.
