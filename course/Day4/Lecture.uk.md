# День 4 — Спостережуваність, evals, експлуатація, capstone

> Переклад з [Lecture.md](Lecture.md) (джерело — англійська). Інші записані прогони, що стосуються Дня 4: прогони Дня 1 (2026-12-04, 2026-12-06) і checkpoint install-тесту, описаний нижче (2026-12-07). Позначки доказів: `documented`, `observed` (прочитано в коді або побачено в прогоні, де сказано), `inferred`.

## Оновлення 2026-12-18 — сховище trace у Platform тепер Phoenix; дек і демо йдуть за ним

**Версії, ніч 2026-12-18.** Дев'ять patch-версій увійшли в lock-файл і пройшли на кластері, з якого ведеться вебінар: kagent `v1.0.2`, ArgoCD `v3.6.7`, Gateway API `v1.7.1`, cert-manager `v1.21.4`, Keycloak `26.8.3`, Istio `1.32.2`, Kiali `2.36.1`, chart Phoenix `15.0.1` (Phoenix `23.1.0`) і образ інструментів `1.37.4`; п'ять push по 53–104 с кожен, потім `task health` OK та install-тест PASS 82, FAIL 0, **на наявному кластері, не з нуля**. Дек називає ці версії. Де решта цього файлу каже kagent `v1.0.1`, chart `15.0.0` чи Phoenix `23.0.0`, це версія, на якій твердження прочитано або запущено.

Із 2026-12-12 Platform має одне сховище trace, яке обирає `OBSERVABILITY_PROVIDER`: `phoenix` (типово), `langfuse` або `tempo`. З `phoenix` вона також ставить сім оцінювачів і агента `evals-agent`. Дек (`slides.html`, 80 слайдів, сім записаних демо) і сторінку ведучого (`lecture-ua.html` українською, `lecture.html` англійською) 2026-12-18 переписано під те, що встановлено. **Де вони розходяться з цим розділом, діє цей розділ.** Розділи нижче зберігають власні рядки статусу. 2026-12-28 ADR-0022 зробив Phoenix типовим сховищем trace, і розділи нижче відредаговано: вони кажуть «сховище trace» (типово Phoenix). Langfuse названо там, де текст про вибір `langfuse` або є датованим записом (оновлення 2026-12-07).

**Заняття триває 150 хвилин** (11:00–13:30 за Києвом, 19 грудня): вступ 5, телеметрія 25, evals 30, операції 10, збої та runbook 10, перерва 10 (12:20, єдина), декларативні агенти 20, цикл оптимізації 20, capstone і сертифікат 10, Q&A 10. Десять хвилин прибраної перерви займають п'ять концептуальних слайдів з `ideas/day4-eval-loop-plan.md`: дерево spans як траєкторія (spans одного справжнього ходу `llm-router`), три шари перевірок, evals проти guardrails, звідки береться набір evals і hill climbing з його єдиним правилом. Вони описують практику. Одна година такого підйому пройшла в ніч перед вебінаром на workflow Agent `writer-critics`: 20 синтетичних кейсів, детерміновані оцінювачі з траєкторією зі spans у Phoenix, вісім кандидатів, один прийнято, одне виправлення набору evals; на 78 запусках набору для налаштування до і після всі оцінювачі проходять 71 проти 78, з першого ходу 0,47 проти 0,72, токенів на запуск 6150 проти 3221. Слайд про hill climbing показує цей прогін як хвилини проти частки проходжень із першого ходу, наступний слайд — звіт, а демо 7 (`demos/D7-eval-loop/`) — його запис. Демо 1, 2 і 6 тієї ночі записано заново на оновленому кластері (kagent `1.0.2`, Phoenix `23.1.0`); демо 3, 4 і 5 працюють офлайн, і зміна версій їх не зачепила. Програма, усі результати і те, чого прогін не показує: `course/harness/workflow-agent/evals/RESULTS.md`. Agent на кластері не змінено.

**Додано 2026-12-20, після заняття** (19 грудня цього не показували). Дві речі, кожна має один слайд; у колоді тепер 82 слайди. **Rubrics:** eval має дозволяти записати очікування простою англійською. На Platform rubric — це одне речення, наприклад: "The response bases the diagnosis on the pod's logs or startup command, not only on the CrashLoopBackOff status." Ще один LLM-суддя, `rubric`, оцінює кожне таке речення разом із системним prompt агента, розмовою з результатами tools і відповіддю та відповідає `yes`, `no` або `not_applicable`. Rubric додають записом у `phoenixEvaluators.rubrics` у Git або кажуть речення агентові `evals-agent`. `observed` 2026-12-20 на наявному кластері, не через ArgoCD і не з нуля: три ходи `k8s-agent` отримали `yes`, `not_applicable` і `no`, а тестовий набір із десяти випадків збігся 10 з 10. Це онлайн-частина: rubric звітує і нічого не блокує; правило «блокуй детермінованими оцінками, оцінки суддів лише показуй» лишається. **ATIF:** «дерево spans — це траєкторія» правдиве для того, що запускає курс. Trace — це жива телеметрія; Agent Trajectory Interchange Format (ATIF v2.0, проєкт Harbor разом із Google, Apache-2.0, оголошено 2026-12-18) — це довговічний запис усього запуску для оцінювання, відтворення і навчання, поруч з OpenTelemetry, а не замість нього. Platform не встановлює і не пише ATIF, а перетворення її spans на ATIF v2 не існує. Сторінки доповідача (`lecture.html`, `lecture-ua.html`) не змінювали.

Що змінилось, блок за блоком:

| Блок | Тепер | Докази |
|---|---|---|
| 1. Телеметрія | **Як встановлено Phoenix:** перемикач, далі три ArgoCD Applications (`phoenix` у хвилі 2: chart `15.0.0`, один pod, SQLite на томі 5 Gi, без входу; `otel-collector` у хвилі 7; `agents` у хвилі 8 з PostSync Jobs `phoenix-llm-provider` і `phoenix-evaluators`) і дві команди перевірки. Один OTel Collector (`0.166.0`) шле в Phoenix (`23.0.0`), проєкт `kagent`. Два ключі Helm для kagent і `AgentgatewayPolicy` `tracing` для gateway читаємо з файлів Platform. Два Harnesses (`claude`, `pi-go`) не шлють власних spans; span gateway — єдиний запис про їхні виклики моделі, і політика кладе на нього prompt і відповідь. | Демо 1, запис 2026-12-14 ([demos/D1-linked-trace](demos/D1-linked-trace/README.uk.md)): один trace містить spans агента і spans gateway. |
| 2. Evals | Два види. **Онлайн:** Phoenix запускає чотири оцінювачі-код і трьох LLM-суддів на нових spans і пише мітку на кожен; судді викликають модель через agentgateway з virtual key `phoenix`, sampling 0.1. Git володіє кодом, prompts, фільтрами й mapping; Phoenix — тим, чи оцінювач увімкнено, і sampling rate. **Офлайн:** agentevals оцінює записаний trace проти еталонного набору і повертає код виходу. | Демо 2, запис 2026-12-18 ([demos/D2-phoenix-evaluators](demos/D2-phoenix-evaluators/README.uk.md)): п'ять оцінок коду і два вердикти суддів із поясненнями на одному ході `k8s-agent`. Демо 3 — офлайн-gate з L4.2, запис 2026-12-13. Gate у CI, runner у кластері та нічний `ScheduledRun` — це план: не збудовано, не запускали. |
| 3. Операції | Зміна версії — це зміна `platform-lock.json`, яку синхронізує ArgoCD; відкат — це Git. | На працюючому кластері: Istio Add-on `1.30.9` на `1.32.1`, назад і знову вгору, близько хвилини кожен крок (2026-12-14); kagent `1.0.1` на `1.0.2` — Healthy через 131 с і назад за 221 с (2026-12-13); сховище trace Phoenix, Langfuse і знову Phoenix без ручних кроків (2026-12-12). Ротація CA-пулів — план, виведений (inferred) із bootstrap Job; її не запускали. |
| 4. Збої | Спершу читаємо сигнал. Перша умова агента зі статусом False називає причину; деякі причини лежать в іншому місці (лог worker pod, span gateway, ArgoCD). | Три drills 2026-12-18 на Platform: Agent із відсутнім ModelConfig і Agent із відсутнім Harness дали `ResolvedRefs=False`, `ReferenceResolutionFailed`, з іменем об'єкта; Agent на Harness `workflow` із ребром на відсутній вузол лишився `Ready=False`, `ActorTemplatePending`, а повідомлення валідатора (`agents[0].edges[0].to: unknown node "nowhere"`) було в лозі worker pod. Drills із L4.3 у написаному вигляді не запускали; її маршрут ін'єкції збоїв написано для standalone-конфігурації gateway. |
| 5. Декларативні агенти | Platform запускає два агенти з YAML-документа, `llm-router` і `writer-critics`: Harness `workflow` — це образ курсу типу `byo` за digest, а документ їде як system prompt агента. | Обидва відповідають на кожен `task health`. Образ зібрано з ADK Go `v2.9.1`. `workflowFrom` лишається preview у гілці. |
| 6. Цикл оптимізації | Один цикл, два об'єкти: prompt судді (з `evals-agent` на Phoenix) та instruction агента (програма на Go з L4.6). | Суддя `answers_question` за три раунди 2026-12-13 пройшов від 71 «no» зі 119 міток до 7 із 48 і до 0 із 45 — проти міток рецензента, не людських. Запуск L4.6 — той самий, що 2026-12-07, зі сховищем trace `langfuse`. |

Домашнє завдання 4 — два drills зі збоями на власній Platform учасника і таблиця runbook у `homework/hw4/` (повний текст: [HOMEWORK.uk.md](../HOMEWORK.uk.md)). У лабі L4.3 тепер вісім drills, сім із файлом у `labs/L4.3-fault-injection/drills/`; усі вісім запускались на Platform 2026-12-18 (відсутній ModelConfig, відсутній Harness, відсутній Secret із ключем, неправильний ключ, що дає 401 на span gateway, зламаний документ workflow, digest образу, якого не існує, ArgoCD Application з ревізією, якої немає, і worker pod, вбитий під час ходу: Actor перейшов у `ACTOR_STATE_CRASHED`, новий worker був Running через 25 с, а Session довелось видалити з `--force`). Демо 6, записане того ж дня ([demos/D6-ask-what-is-broken](demos/D6-ask-what-is-broken/README.uk.md)), питає `k8s-agent`, чому перший із них не Ready. Воно стоїть замість запису Kagent Admin Agent, який називає програма: `admin-mcp` не існує, а запису Client apps у цьому репозиторії немає.

Лабу L4.1 2026-12-18 переписано під Phoenix (кроки 1 і 3–7 запускались як демо D1 і D2; крок 8 — ні); L4.2–L4.4 і завдання capstone тепер кажуть «ваше сховище trace» і позначають runner у кластері як план.

Також запускали 2026-12-18: частину A лаби L4.2 (офлайн-gate, `exit: 0`, потім `exit: 1`) і кроки лише для читання 1, 4 і 5 лаби L4.4 (сім Secrets пулів, п'ять CA pools на кластері курсу закінчуються 2027-12-15; чотири CNPG Clusters і жодного налаштованого backup). Файли upstream, на які посилається L4.3, перечитано на пінах.

Не запускали: частини B і C лаби L4.2 (runner), зміну версії та відкат із L4.4 у написаному вигляді, решту старіших drills L4.3 (маршрут збоїв gateway, заборонений egress, wildcard egress, gate job у черзі); встановлення з нуля для демо (усі запускались на наявному кластері); День на `langfuse` чи `tempo`.

## Оновлення 2026-12-07 — Langfuse встановлено, а День отримав два блоки

**Що Platform робить тепер** (`course/platform/` та install-тест Дня 1, `course/Day1/labs/e2e/test-day1-install.sh`):

- ArgoCD встановлює **Langfuse** (чарт `2.3.2`, застосунок `4.88.0`, тобто Langfuse v4) і **один OTel Collector** (чарт `0.184.3`) на Дні 1. Langfuse відповідає на `http://langfuse.localhost:8080`; учасник входить як `learner@platform.localhost`. Collector має один експортер traces, у Langfuse, плюс `debug`: **експортера в agentevals немає**.
- `observed` 2026-12-07 (checkpoint install-тесту `6-trace`, повідомлено власником курсу; датованого файлу dry-run для нього ще немає): після одного чату через agentgateway Langfuse містив **span gateway** для виклику моделі. **Spans runtime агента в тому першому прогоні не бачили** (0 spans з назвою `invoke_agent`, checkpoint `6-trace-agent`, який не перевіряється як умова); пізніший install-тест побачив 2, а прогін workflow-harness 2026-12-07 дав у Langfuse spans runtime агента (`invoke_agent`, `invoke_workflow`, `invoke_node`, `generate_content`) для своїх трьох ходів чату; причина першої прогалини невідома.
- **agentevals і CI runner досі не збудовано.** Gate і нічний eval з блоку 2 лишаються дизайном, а L4.2 досі нема на чому запускати.
- `observed` 2026-12-07: Langfuse v4 більше не віддає старий API читання `GET /api/public/traces`; екземпляр відповів «events_only mode». OpenAPI-специфікація v4 містить для `/api/public/traces` лише DELETE і називає `GET /api/public/v2/observations` шляхом читання в реальному часі (це специфікація cloud, а не екземпляра `4.88.0`). Крок лаби, що читає traces назад через REST, має використовувати observations v2 або UI.

**Що ADR-0020 змінює в Дні:** два нові блоки в кінці (5, декларативні агенти з CEL; 6, цикл оптимізації з Langfuse); їхні хвилини взято з блоків 1–4 (з 35 до 25, з 35 до 25, з 20 до 15, з 30 до 20); демо Kagent Admin Agent і демо Client apps залишають живий День і стають записами, що замінює цей рядок ADR-0019. Де блок скоротився, вирізаний матеріал перенесено у список «Читати, не показуємо наживо» в тому ж розділі: жодного факту не видалено. Усе в блоці 5; блок 6 — програма на Go, що запускалась один раз 2026-12-07, а її половина GitOps.

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 4

> Частково замінено 2026-12-07 (див. вище): OTel Collector і Langfuse тепер встановлені; agentevals і CI runner — ні. Пункти нижче збережено як були.

- **«На День 4 нічого не встановлюється» поки що неправда.** У Platform repo ([`course/platform/`](../platform/README.uk.md)) **немає OTel Collector, Langfuse, agentevals і CI runner**. L4.1 і L4.2 нема чого читати і нема на чому ставити gate, доки їх не додано до Platform repo.
- **Lock-файл існує:** `course/platform/platform-lock.json` містить версії та digests чартів, які встановлює ArgoCD. Тренування оновлення (L4.4) — це зміна цього файлу і sync. Жодного підняття версії не запускали. Digests образів у ньому ще немає.
- **Ротація CA має конкретну форму.** Прогін створив сім Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` у `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` в `ate-system`. Job у застосунку `substrate-bootstrap` створює лише те, чого немає, тож ротація була б такою: видалити шість CA Secrets, виконати sync цього Application, перезапустити робочі навантаження Substrate і kagent (не запускали).
- **Substrate уже намагається експортувати телеметрію.** Без Collector `ate-api-server` пише в лог "failed to upload metrics … 127.0.0.1:4317: connection refused". Чарти `substrate` і `substrate-atelet` мають значення `otel.endpoint` для Collector; його встановлення не запускали.
- **Шаблон для перевірок:** `course/Day1/labs/e2e/test-day1-install.sh` пише один рядок ledger на checkpoint і завершується з ненульовим кодом у разі помилки. Лаба з внесенням збоїв (L4.3) та eval gate можуть повторити цю форму.

## Що змінилося 2026-11-27

День 4 **нічого не встановлює**. Сховище trace (типово Phoenix), agentevals і спільний OTel Collector — компоненти Platform, які День 1 уже встановив через ArgoCD з вашого Platform repo. День 4 заглиблюється в цей Layer: ви читаєте його, налаштовуєте зміною в Git, ставите на ньому gate і експлуатуєте його. Старе формулювання «звичайний Helm — це production-шлях» прибрано: Production install — це той, що у вас уже працює. Де лаба нижче каже «змініть Platform repo», це pull request, який синхронізує ArgoCD.

## Стек

| Компонент | Pin | Докази |
|---|---|---|
| kagent | `v1.0.1` | `documented` |
| Форк Substrate `kagent-dev/substrate` | `v1.0.1` | `documented` |
| agentgateway | `v1.8.1` | `documented` |
| kind / образ вузла | `v0.33.0` / `kindest/node:v1.37.0` | `documented`; запасний варіант kind `v0.31.0` + node `v1.35.0`; kagent `v1.0.1` + fork `v1.0.1` на 1.37 спостережено один раз на оновленому кластері (2026-12-07), з нуля |
| Phoenix (або Langfuse), agentevals, OTel Collector, CI runner, CNPG, S3-сховище | версія з **lock-файлу** вашого Platform repo | `documented` |

Конкретні версії з lock-файлу підуть у `PROPOSAL-2026-11-27-ga-pin.md`, якого ще не існує. `AGENTS.md` досі показує pin alpha14, доки цей proposal його не виправить (конфлікт, див. звіт). `platform.sh`, `versions.env`, template-репозиторій, checker-скрипти і CI ще не існують; лаби згадують їх лише як заплановані.

## Результати

Після Дня 4 ви вмієте:
1. Прочитати один trace зі спільного collector, що вже працює, у сховищі trace, що вже працює (Phoenix), знаючи, який hop зв'язався, а який ні (2026-12-07 span gateway бачили, а spans runtime агента — ні), і сказати, де захоплення вмісту повідомлень увімкнене та як його вимкнути.
2. Написати eval set і запустити agentevals як regression gate у GitHub Actions workflow на self-hosted runner у вашому кластері та як нічний eval у `ScheduledRun`; пояснити, як scores потрапляють у сховище trace і чому judge ходить через agentgateway.
3. Експлуатувати Platform: patch bump у lock-файлі як pull request, який синхронізує ArgoCD, ротація CA pool до спливу річного терміну, порядок відновлення.
4. Ін'єктувати збій, знайти його в документованому сигналі й заповнити рядок runbook: симптом, сигнал, команда, виправлення.
5. Прочитати декларативного агента: YAML-документ `adk.declarative/v0.2` з CEL для маршрутизації й guards; сказати, що відхиляє валідатор і де це працює на kagent `v1.0.1`.
6. Накреслити цикл оптимізації (у L4.6 на Langfuse: dataset, judge, версії prompt, правило прийняття, pull request) і назвати, що лишається вручну.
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
| 20 | **6. Цикл оптимізації (L4.6 працює на Langfuse): dataset, scorer, версії prompt, правило прийняття, patch; демо 5: відтворення записаного запуску** (новий) | 49–55 | L4.6 |
| 15 | Примітка про записи, список лаб, застереження; постановка capstone, always-on типові значення, підсумок (було 20) | 56–65 | CAPSTONE |
| 10 | Q&A | 65 | — |

Разом 180 хв. ADR-0020 додає блоки 5 і 6 в ті самі три години. Демо Kagent Admin Agent (10 хв) і демо Client apps (5 хв) **залишають живий День**: їхній текст збережено під «Записано, не показуємо наживо» наприкінці цього файлу, і один слайд про це каже. У скорочених блоках демо стали коротшими (демо 1: 8 хв, демо 2: 7, демо 2b: 3, демо 3: 7); матеріал, вирізаний із живих хвилин, лежить під «Читати, не показуємо наживо» в кожному розділі. *Збірка* Admin Agent (написання `admin-mcp`) — це Add-on, а не лаба Дня 4. Номери слайдів — за декою станом на 2026-12-07.

Що різати, якщо не вкладаємося: слайд online monitor, деталі content capture, демо 5 (лише слайди), офлайн-тест демо 4 (показати лише документ), необов'язковий relay двох провайдерів, потім абзац про A2A. День 4 — перший кандидат на скорочення (`COURSE_INFO_V2.md`): постановку capstone можна замінити документом.

## 1. Спостережуваність: один шлях сигналу, що вже працює (25 хв)

kagent експортує traces з контролера і з кожного runtime агента, коли телеметрію ввімкнено. Два Helm-ключі: `config.telemetry` (контролер) і `config.runtimeDefaults.telemetry` (керовані runtime), кожен із `traces`, `metrics`, `logs`, `endpoint`, `protocol` і `timeout`; відсутній сигнал вимкнений.

```mermaid
flowchart LR
    CL[client або Client app] -->|A2A over HTTP, traceparent| GW[agentgateway]
    GW -->|A2A over HTTP| CTRL[kagent controller]
    CTRL -->|dispatch| RT[agent runtime в Actor]
    RT -->|MCP over HTTP| MCP[MCP server]
    GW -. OTLP .-> COL[один спільний OTel Collector]
    CTRL -. OTLP .-> COL
    RT -. OTLP .-> COL
    COL -->|OTLP HTTP| TS[Phoenix, типове сховище trace]
    COL -->|ті самі spans, TaskStore spans відфільтровано| EV[agentevals]
```

Що пояснити:
- **Один collector, два призначення.** Один спільний collector шле кожен trace і в сховище trace, і в agentevals та відфільтровує TaskStore spans. Типове сховище — Phoenix, проєкт `kagent`; з `OBSERVABILITY_PROVIDER=langfuse` той самий collector шле в Langfuse, який приймає лише OTLP over HTTP, із Basic auth і заголовком `x-langfuse-ingestion-version: 4`. Усі traces йдуть у сховище всередині вашого середовища; хмарний сервіс trace не використовується, тож traces gateway, A2A, Actor Substrate, MCP і Client apps лежать в одному екземплярі.
- **Propagation.** Типові налаштування runtime містять `OTEL_PROPAGATORS=tracecontext`; `clientSampling` у gateway типово true.
- **GenAI semantic conventions.** Spans `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` з `gen_ai.*`, плюс `kagent.*` і `a2a.*`; `kagent.runtime` — `adk-go` або `byo`. Сесію шукайте за `gen_ai.conversation.id`; runtime на Substrate не задають `service.session.id`.
- **Захоплення вмісту повідомлень у Learner environments увімкнене типово**: prompts, відповіді й аргументи tools з'являються на spans, обмежені `maxCaptureBytes` (16 KiB типово, 64 KiB максимум). Причина: дані ваші, вони лишаються на localhost, а agentevals і сховище trace майже марні без них. У Platform repo є задокументований перемикач «вимкнено» для щоденної роботи з чутливими даними; його точний ключ. Go ADK досі пише `gcp.vertex.agent.tool_call_args` незалежно від налаштування (google/adk-go#1634); еталонний collector kagent відкидає його як страховку. Capture лишається рішенням про захист даних.
- **Token usage більше не виводиться.** Harness або agentgateway мають самі передавати `gen_ai.usage.*` на spans; чи робить це kagent `v1.0.1` та agentgateway `v1.8.1` для кожного провайдера.

### Демо 1 — один зв'язаний trace (8 хв)

| | |
|---|---|
| Команда | `kagent agent invoke --session "$SID" --task "What is 17 plus 25?"`, потім відкрити trace вашої Session у Phoenix (проєкт `kagent`) і знайти його за `gen_ai.conversation.id` |
| Очікується | — |
| Таймбокс | 8 хв разом із затримкою першого trace (~10 с) |
| Запасний варіант | Збережений скріншот trace; або лог exporter `debug` у collector |

### Читати, не показуємо наживо

Вирізано з живих хвилин; факти лишаються тут для самостійного читання.

- **Семплування.** Тримайте SDK-семплування parent-based AlwaysOn і семплуйте в collector.
- **Ревізії.** Налаштування телеметрії компілюються в ревізію агента: перед тестом дочекайтеся `desiredRevision == latestSuccessfulRevision`.
- **Відновлені ходи.** Хід, призупинений для підтвердження, відновлюється як новий сегмент з OTel link `kagent.invocation.relationship=resume_origin`; споживачі мають очікувати кілька сегментів на задачу.

## 2. Evals як regression gate на runner у кластері (25 хв)

agentevals оцінює **записану телеметрію**, тож перевірка не коштує токенів агента і повторювана. Вхід: trace і eval set у форматі ADK. Вихід: scores за метриками і код виходу (`1`, якщо будь-яка метрика не пройшла або дала помилку). Цей код виходу і є gate.

```mermaid
flowchart LR
    PUSH[push або pull request у Platform repo] --> GH[GitHub Actions workflow]
    GH -->|job бере| RUN[self-hosted runner pod у вашому кластері]
    RUN -->|agentevals run| AE[agentevals]
    GS[(golden eval set у Git)] --> RUN
    AE -->|читає traces| COL[(дані спільного collector)]
    AE -->|score через REST| TS[сховище trace]
    AE -->|виклики judge| GW[agentgateway] --> M[провайдер моделі]
    AE -->|exit 0 або 1| GH
```

Що пояснити:
- **Де працює gate.** GitHub Actions workflow у вашому Platform repo, на **self-hosted runner усередині вашого кластера**. GitHub-hosted runners не дістануться до Platform, що лише на localhost, відкривати сховище trace в інтернет відхилено, а локальний `make eval` не був би CI gate, який обіцяє лістинг. Runner (Actions Runner Controller або один runner pod) — частина Platform; його вага в Codespace.
- **Реєстрація потребує GitHub token, який ви створюєте вручну**. Це секрет: він іде в Kubernetes Secret, ніколи в Git.
- **Scores ідуть у сховище trace через REST.** З Langfuse: `POST /api/public/scores` з одним ключем service-account у Platform: той самий виклик, що pi-bot уже робить для chat feedback. З Phoenix score — це span annotation, `POST /v1/span_annotations`, без ключа, поки вхід вимкнено. MCP-інструмент `batchCreateScores` відхилено, бо із завданням справляється простий HTTP-виклик. Чи приймає нова організація Langfuse scores лише через legacy ingestion, треба перевірити на версії Langfuse з lock-файлу.
- **Judge ходить через agentgateway.** LLM judge викликає моделі як будь-який інший агент: вартість, ключі, маршрутизація й traces лишаються під керуванням. Judge в обхід gateway порушив би правило Дня 3 «увесь трафік до моделей керований». Чи можна спрямувати judge agentevals на base URL gateway.
- **Детерміновані проти judge.** `tool_trajectory_avg_score` і `response_match_score` не потребують моделі; judge-метрики потребують і шумні. Ставте gate на детермінованих; judge-scores лише звітуйте.
- ADK Go не має пакета evaluation у версії, яку лінкує kagent; gate курсу — agentevals на OTel traces.
- **Два тригери, один eval set.** Gate за push відповідає на «чи зламала ця зміна агента?». Нічний eval — на «чи щось попливло, поки ніхто не пушив?» (поведінка моделі, бекенд tool, квота). Gate блокує pull request; нічний eval лише звітує scores.
- **Нічний eval — це `ScheduledRun`**. `ScheduledRunService` — **API kagent, а не CRD**: 5-польовий cron, дозволено `CRON_TZ`, часовий пояс за замовчуванням **UTC** (`Local` відхиляється), `execution_timeout` за замовчуванням 15 хв разом із чергою, ручний `TriggerScheduledRun`, і **кожне виконання створює нову Session** (див. `research/proposals/PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Запуск надсилає eval-prompt агентові; spans ідуть через спільний collector у сховище trace та agentevals, як будь-який інший хід. Як agentevals підхоплює й оцінює scheduled trace і чи є в Helm chart або Platform repo місце для оголошення розкладу. Пропозиція evals від 2026-10-29 називала ScheduledRun «відкритим, коли вийде»; читання коду 2026-11-22 показує його у `v1.0.1`.

### Демо 2 — gate перемикається (7 хв)

| | |
|---|---|
| Команда | офлайн-демо (agentevals `samples/`), pass, потім fail; далі запуск workflow на runner у кластері для репозиторію інструктора |
| Очікується | — |
| Таймбокс | 7 хв |
| Запасний варіант | Вивід `run` з README agentevals і YAML шаблону workflow |

### Демо 2b — нічний eval (3 хв)

| | |
|---|---|
| Команда | показати визначення `ScheduledRun` для eval-prompt (cron в UTC, локальний час у коментарі), потім запустити один раз ручним тригером (`TriggerScheduledRun`); відкрити нову Session і її trace у сховищі trace. Точний виклик клієнта (CLI, UI чи API); на час cron не чекаємо |
| Очікується | — |
| Таймбокс | 3 хв. Розклад показуємо, але не чекаємо |
| Запасний варіант | Знімок Session і trace запуску за розкладом; визначення розкладу на слайді |

Пишіть розклад із видимим часовим поясом. Приклад конвенції коментаря (лише рядок cron, а не команда): `0 2 * * *   # 02:00 UTC = 03:00 Прага взимку, 04:00 влітку`.

### Читати, не показуємо наживо

Вирізано з живих хвилин; факти лишаються тут для самостійного читання.

- **Перейменування атрибута agentevals** (breaking з v0.13.0): OTel-атрибут `agentevals.eval.set.id`; старий `agentevals.eval_set_id` не читається; поле у файлі eval set лишається `eval_set_id`.
- **Призупинені й відновлені ходи рахуються як один**, якщо відновлений span `invoke_agent` посилається на початковий span, має те саме `gen_ai.agent.name` і не має власних вхідних повідомлень. Чи є ціль link у kagent тим span, якого чекає agentevals,.
- **Пастки.** Traces понад 10 000 spans втрачають span агента (collector фільтрує TaskStore spans); golden eval set має походити з перевіреного реального trace; аргументи tools мають бути в trace, тому content capture важливий.
- **UI agentevals доступний лише через port-forward**: `kubectl port-forward` до Service agentevals. Немає власного образу `kagent-ui` і немає ingress для нього. Учасники відкривають його на localhost, як і всі інші UI Platform.
- **Online monitor — один слайд, а не демо**. Він оцінював би живий трафік замість записаного trace, але не має release tags, тож ми не можемо його запінити й стверджувати, що він працює у версії з lock-файлу.

## 3. Експлуатація того, що вже працює (15 хв)

Старий слайд «production-шлях» замінено. Production install у вас уже є; День 4 вчить його підтримувати.

- **Демо оновлення — справжній patch bump через pull request**. Змініть lock-файл Platform repo: **patch**-реліз одного компонента (не minor і не major) з його новим checksum або digest; відкрийте pull request, прочитайте diff і release notes upstream, змерджте та **дивіться, як ArgoCD синхронізує**. Ротація CA pool (наступні пункти) — друга половина того самого демо. Це форма «змінюй Git, дивись sync» з ADR-0002. ArgoCD забезпечує digest образів через kustomize `images:`, бо не може запускати Helm post-renderer. Рухайте частини разом: kagent і CRD Substrate, control plane та workers; образи контролера й runtime разом; snapshots старіших образів runtime створюються заново.
- **Відкат — це Git.** Відкотіть pull request; ArgoCD синхронізує назад. Чи можна так відкотити зміну схеми БД; спершу зробіть backup кластерів CNPG.
- **Ротація CA pool.** CA pools Substrate, створені PreSync hook Job, спливають через рік. Ротація перестворює 6 із 7 secrets. Ротуйте до спливу, а не після: після спливу ламаються шляхи mTLS та ідентичності Actor. Процедура ротації, правильний момент у sync waves і вплив на працюючі Actors; версію з hook Job ще ніхто не запускав.
- **Порядок відновлення на папері.** Lock-файл на старому коміті → кластери CNPG з backup → Substrate → kagent → secrets → дочекатися `desiredRevision == latestSuccessfulRevision`. Platform у тому вигляді, як її встановлює курс, **не налаштовує backup** для своїх кластерів CloudNativePG (немає `Backup`, немає `ScheduledBackup`, немає object store для WAL): цей порядок лишається планом, доки ви його не додасте. До того видалений кластер втрачає все, що kagent, Keycloak, Agent Substrate і gateway тримають у своїх базах даних.

### Читати, не показуємо наживо

Вирізано з живих хвилин; факти лишаються тут для самостійного читання.

- **Реліз GA, API alpha.** Усі CRD kagent — `api.kagent.dev/v1alpha3` у `v1.0.1`: поля ще можуть змінитися. Перше питання при оновленні: «що змінилося в `go/api/v1alpha3`».
- **Стежте за типовими значеннями.** `kagent install` (Simple install, тепер лише запасний варіант) створює `default-model-config` і типові Harness; голий Helm chart — ні.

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

- Умови `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`, `EgressPoliciesApplied`; `desiredRevision` і `latestSuccessfulRevision`; `warnings`.
- **Збої ревізії та golden snapshot.** `Ready=False`, reason `RuntimePreparationFailed` (лише безпечний код помилки, повтор з backoff 1–30 с); `ActorTemplateRetrying`, можливо `could not pull image <ref>`; помилки компіляції та конфлікти шаблону зупиняють, доки не зміниться вхід.
- **Egress заборонено.** Actors типово без egress; відхилений запит отримує HTTP 403. Виправлення: destination в `EgressPolicy`, на який посилається `egressPolicyRefs`; імена DNS, не IP. **Platform забороняє wildcard `*` і блокує `169.254.169.254/32` з кожного namespace агентів**: виправлення з `*` у цій Platform хибне, а невдалий виклик cloud metadata — типова поведінка за задумом.
- **Gateway 401/429/5xx.** Ін'єктуйте через `directResponse`, кероване заголовком, і `delay` на маршруті; справжній 429 дає `localRateLimit` або провайдер.

### Демо 3 — 503, яке видно (7 хв)

| | |
|---|---|
| Команда | fault-маршрут gateway (`x-chaos`), застосований зміною в Platform repo або тимчасовим overlay |
| Очікується | — |
| Таймбокс | 7 хв разом із drill `missing-key` (2 хв), що показує умову замість trace |
| Запасний варіант | Скріншоти невдалого trace і виводу `kubectl describe agent` |

### Читати, не показуємо наживо

Вирізано з живих хвилин; факти лишаються тут для самостійного читання.

- **Actor і сесії.** Suspend відбувається автоматично в кінці ходу, не за таймером простою; `sessions.idleTtl` (7 днів) видаляє покинуті сесії. Аварійний runtime показує `FAILED` / `REVERT` / `RuntimeCrashed`; `RevertSession` відновлює останній довговічний snapshot; повторюйте мутації з **тим самим request ID**; `ABORTED` може тривати до 2 хвилин.
- **Не реалізовано у v1.0.1:** окремі agent bindings, політично забезпечена делегація між Session, спільне використання checkpoints, координація кількох реплік gateway (`docs/architecture/README.md`).

## 5. Декларативні агенти: workflow як YAML-документ із CEL (25 хв)

> Джерело істини: гілка `feat/adk-declarative-workflows` репозиторію `dimetron/kagent` на коміті `5e0ffea3` (Apache-2.0), прочитана в коді 2026-12-07. Upstream pull request kagent #3673 застарів (stale), а #3676 (ядро бібліотеки) закрито 2026-12-06; нічого з цього немає в жодному релізі kagent, зокрема в `v1.0.1` (стан pull requests читали 2026-12-07, він міг змінитися). **У самого ADK Go немає ні публічного декларативного loader, ні пакета evaluation**: цей блок — на боці kagent, а блок 6 — на боці Langfuse. Цитований код нижче позначений джерелом; YAML — лише з гілки.

Що пояснити:
- **Форма документа.** Один YAML-файл: `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, список `agents`, перший запис — корінь. Кожен агент має `agent_class`: `Workflow` (nodes і edges), `LlmAgent`, `SequentialAgent`, `ParallelAgent` або `LoopAgent`. `Workflow` містить `nodes`, кожен із `type` (`llm`, `cel`, `tool`, `agent`, `function`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl`), та `edges` у формі `{from, to, route?}`, де `START` — вхід, а `DEFAULT` — маршрут, який береться, коли жоден інший не збігся. Бібліотека компілює документ у нативні агенти ADK 2.x і не додає свого рушія: маршрутизація, fan-out і join, повтори, пауза й відновлення — це поведінка пакета ADK `workflow`. Документ не несе коду; імена функцій, tools і моделей підключає образ, що його запускає.
- **CEL склеює виклики моделі.** Вузол `cel` обчислює за допомогою Common Expression Language замість коду Go:

| Поле | Що робить |
|---|---|
| `vars` | іменовані проміжні значення, обчислюються по порядку, читаються як `vars.<name>` |
| `routes` | впорядковані правила `{route, when}`; перший істинний `when` **перемагає**; якщо жодне не збіглося, береться ребро `DEFAULT` |
| `route` | один вираз, що повертає ім'я маршруту або список (виключає `routes`) |
| `output` | замінює вихід вузла (інакше вхід проходить далі) |
| `state_delta` | записує значення кожного ключа в стан сесії |
| `retry.when` | у вузла з `retry`: предикат над `error` (`message`, `timeout`, `canceled`); помилка обчислення означає «не повторювати» |

  Вирази бачать `input`, `vars`, `state`, `session`, `user` і `invocation`; вони компілюються під час валідації документа й виконуються з обмеженням вартості 1 000 000. Допоміжні функції `json`, `toJson`, `default` і `with` названі за функціями CEL в agentgateway, тож один вираз читається однаково в обох.
- **llm-router: Go поруч із YAML.** Приклад із гілки (`go/adk/examples/workflow/llm-router/`) — порт зразка ADK Go `examples/workflow/routing/llm`: START, далі `classify` (вузол `llm`, що відповідає одним словом), далі `route` (вузол `cel`), далі по одному вузлу `llm` на гілку. Оригінал на Go потребує власного function node, щоб перетворити мітку на `Event.Routes`; YAML робить те саме вузлом `cel`. Бік Go — із `google/adk-go` `v2.9.0`, `examples/workflow/routing/llm/main.go`, Apache-2.0, Copyright 2026 Google LLC:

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
- **Callbacks — це правила CEL.** Вузол `llm` (або `LlmAgent`) приймає `callbacks` у чотирьох точках: `before_model`, `after_model`, `before_tool`, `after_tool`. Кожна — впорядкований список правил; правило діє, коли його CEL `when` істинне, і або `action: accept` (виконати без змін, більше не перевіряти), або `action: reject` з обов'язковим `message`, або називає зареєстрований Go `Hook` через `function`. Відхилений виклик моделі отримує відповідь-повідомлення; відхилений виклик tool повертає моделі `{"error": message}`. Правила бачать `request` (before_model), `response` (after_model) або `tool` (`name`, `args`, а після виклику `result`, `error`). З dimetron/kagent@5e0ffea3, Apache-2.0, `go/adk/pkg/declarative/mcp_test.go` (тестова фікстура, не файл Platform):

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
- **Що відхиляє валідатор.** `declarative.Validate` — чиста функція без реєстру; вона повідомляє про кожну проблему з шляхом до поля, наприклад `agents[0].nodes[2].function`. Дві з її перевірок: **кінцевий вузол `tool`** («terminal tool node emits structured output that A2A clients do not display; end the branch with a function node»: ADK приймає такий граф, але жоден клієнт не покаже результат) і **два вузли, що працюють паралельно й пишуть той самий `output_key`** («both write the state key ...; give each its own output_key»: гілки ізолюють історію, а не стан). Ще два антипатерни, безумовний цикл і взаємовиключні маршрути, що сходяться у вузлі не-`join`, відхиляє пізніше рушій ADK під час `Build`, з однаковим результатом у Go і в YAML. Невідомі поля будь-де в документі — помилки декодування.
- **Імена моделей перетворюються на ModelConfig шаблону.** `model: reviewer` — це мітка, а не провайдер. Універсальний runtime workflow-agent зіставляє кожне ім'я моделі з документа з `ModelConfig` об'єкта `AgentTemplate`, створеною один раз і спільною для всіх вузлів; без `ModelConfig` ім'я береться як назва моделі OpenAI; `stub` — офлайн-модель для тестів. Тож документ не містить ні ключа, ні провайдера, а на цій Platform `ModelConfig` — та, що веде до agentgateway.
- **Де це працює: власний універсальний образ workflow-agent `byo` курсу на stock kagent `v1.0.1`.** Курс збирає його в `course/harness/workflow-agent/` (там є README): він вендорить пакет `declarative` з гілки та runtime, похідний від `go/adk/examples/declarative` гілки, під Apache-2.0, і не потребує змін CRD чи controller. Образ запускає Harness `byo` (контракт Дня 2); документ запечено під час збірки (типово, і це шлях Дня 4: digest образу ідентифікує документ) або він приходить зі значення env чи ConfigMap через instruction Agent. `model: reviewer` зіставляється з `ModelConfig` Agent. Компроміси проти гілки: хибний документ падає на старті pod, а не під час reconcile; `instruction_from` приймає лише `env`; немає міток авторів вузлів у чаті. Спостерігалось: образ зібрано (linux/arm64, 23,6 MB) і надіслано; Harness `byo` і Agent прийняті, Agent досяг `Ready=True` (golden snapshot збудовано); Session запустила Actor; три ходи чату (`question`, `exclamation`, `statement`) повернули мітку класифікатора, а потім відповідь відповідного вузла гілки, через agentgateway до `gpt-oss:120b`; Langfuse містив spans gateway (76 до 82) і spans runtime агента (`invoke_agent classify` та `react_exclamation`, `invoke_workflow llm_router`, `invoke_node route`, `generate_content gpt-oss:120b`); Actor показав `ACTOR_STATE_SUSPENDED` приблизно через 35 с після останньої відповіді, і наступне повідомлення в тій самій сесії дістало відповідь (1,9 с); документ з `examples/anti/` змусив pod впасти на старті з `function "classify" is not registered` (повідомлення про топологію `non-JoinNode fan-in` є лише в офлайн-тестах, бо anti-документи використовують вузли `function`, а цей образ не реєструє жодного). **Образ `byo` на ADK Go v2.9.0 працював зі stock controller kagent v1.0.1 в цьому одному прогоні** (одна машина, одна сесія; не вимірювання). **Не запускалось:** образ поза kagent (entrypoint спершу бере bootstrap bundle kagent, тож `WORKFLOW_STUB_MODEL=true` не перевірити через `docker run`), `hitl` через UI kagent, кластер з нуля, Linux чи amd64, канал ConfigMap, kagent `main` на момент прогону. **Висновок про registry:** у Platform власного registry немає; прогін використав lab registry у namespace `lab-registry`. Substrate atelet завантажує образ сам (усередині свого pod, а не через containerd вузла), говорить звичайним http лише з `localhost` і адресами RFC 1918, а `localhost` там це pod atelet; тож ім'я образу це ClusterIP Service registry, а не `localhost:5001` і не ім'я `*.svc.cluster.local` (README harness, розділ 6). Шлях через controller, `AgentTemplate.spec.workflowFrom` (ключ ConfigMap; валідується під час reconcile; до 64 KiB; лише кореневий шаблон Harness `byo`), **не існує в CRD `v1.0.1`**: він лишається preview, лише в гілці. Керований harness `kagent` граф запускати не може.
- **Скажіть статус уголос.** Формат — гілка, зафіксована комітом, а не реліз; її upstream pull requests застарілі або закриті; harness курсу `ЧАСТКОВО ПЕРЕВІРЕНИЙ` на Platform (один прогін, одна машина, 2026-12-07; HITL, кластер з нуля і Linux не запускались). Формат може так і не потрапити в upstream. Що переноситься в будь-якому разі: граф як дані, CEL для склейки, guards як правила.

### Демо 4 — документ, router і відхилений граф (7 хв)

| | |
|---|---|
| Команда | відкрити `course/harness/workflow-agent/examples/llm-router.yaml` поруч із router на Go вище; потім у `course/harness/workflow-agent/` виконати `go test ./...` (офлайн, скриптована модель-stub; потрібен checkout kagent `v1.0.1` як `_kagent`); потім показати, як відхиляється документ з `examples/anti/`, або додати в копію кінцевий вузол `tool` і показати повідомлення валідатора зі шляхом до поля. На Platform повідомлення лежить у логу worker pod, і для `examples/anti/` це `function "classify" is not registered` (observed 2026-12-07), а не повідомлення про топологію. Необов'язкова жива частина (observed один раз): застосувати Harness і Agent та надіслати одне повідомлення |
| Очікується | офлайн-тести проходять; відхилений документ або помилка валідації називає правило (для кінцевого вузла `tool`: завершіть гілку function node) |
| Таймбокс | 7 хв. Тесту потрібен checkout kagent `v1.0.1`, а не Platform; необов'язковій живій частині потрібен registry, з якого atelet може завантажувати (ім'я з ClusterIP) |
| Запасний варіант | рядки результату `go test` у README harness (прогін на ноутбуці 2026-12-07, не на Platform) і знімок повідомлення валідації |

На Platform не запускалося: записано лише офлайн-прогін автора harness на ноутбуці (2026-12-07).

## 6. Цикл оптимізації (20 хв; L4.6 працює на Langfuse)

> **Яке сховище trace.** Типове сховище Platform — Phoenix. Програма на Go з L4.6 викликає API Langfuse, тож їй потрібен `OBSERVABILITY_PROVIDER=langfuse`; на типовій Platform можна лише відтворити записаний запуск. Порт на Phoenix — це пропозиція, а не зроблена робота (`research/proposals/PROPOSAL-2026-12-28-l46-on-phoenix.md`). Текст цього блоку через це про Langfuse.

>. Половина GitOps (pull request, sync ArgoCD, eval gate, завантаження агентом нової instruction). Цикл — це програма на Go, лише зі стандартною бібліотекою, у лабі `labs/L4.6-langfuse-optimisation-loop/` з офлайн-тестами (виклики моделі через agentgateway v1.8.1 до Ollama Cloud `gpt-oss:120b`; Langfuse 4.88.0). Факти про API Langfuse, які не виконувалися, прочитано 2026-12-07 зі сторінок, перелічених у «Джерелах»; факт із OpenAPI-специфікації — це специфікація cloud (версія «4»), а не екземпляр `4.88.0` з lock-файлу.

Ідея: декларативний агент із блоку 5 — текстовий файл, тож «покращити агента» може означати «запропонувати кращу `instruction`, виміряти її й передати людині patch». Langfuse тримає те, що зберігає й порівнює; програма — клей.

Кроки одного запуску:

1. **Seed.** Instruction вузла `classify` з `llm-router.yaml` стає prompt Langfuse `llm-router/classify` з label `production`, якщо його ще немає.
2. **Dataset і детермінований scorer.** `dataset.jsonl` містить 10 розмічених повідомлень (3 запитання, 3 вигуки, 4 твердження; скопійовано з гілки) і стає dataset Langfuse `llm-router-classify` (`expected` зіставлено з `expectedOutput`). Елементи ділять детерміновано: у кожному label їх впорядковують за `sha256(input)`, перший відкладають, тож **7 — для налаштування (tuning), 3 — held-out**. Score — **точний збіг** нормалізованої відповіді з `expected`. Judge LLM з `evaluator.json` **не використовувався** (не запускалося). Кожен запуск пишеться в Langfuse як dataset run: один OTLP trace на елемент, один dataset run item, один score `exact_match` на елемент і один score `exact_match_rate` на запуск.
3. **Пропозиція.** Модель бачить поточну instruction і лише ті **tuning**-елементи, де вона помилилась, і повертає одну переписану instruction. Held-out елементи їй ніколи не показують.
4. **Рішення за правилом прийняття.** Лишайте кандидата, **лише якщо** score на tuning строго зріс (рівність — reject), жоден held-out елемент, що був правильним, не став хибним, і score на held-out не впав. Правило 2 — політика CI Langfuse «No approved passing case may regress», застосована до held-out частини. Правило — це код (`Decide`), покритий unit-тестами.
5. **При прийнятті** версія prompt отримує label `candidate`, **ніколи `production`: промотує людина.** Unified diff `instruction:` вузла `classify` пишеться в `out/`. Нічого не комітиться, pull request не відкривається.
6. **Звіт:** scores по раундах, рішення й чому, використані виклики моделі, посилання Langfuse, HTTP-статус кожного endpoint.

**Два запуски, 2026-12-07** (повний вивід у `out/run-2026-12-07.txt`):

| Старт з | Раунд | Tuning | Held-out | Рішення | Виклики моделі |
|---|---|---|---|---|---|
| виробнича instruction з `llm-router.yaml` | baseline | 7/7 | 3/3 | нема що виправляти; цикл зупиняється, patch немає | 10 |
| навмисно слабка демонстраційна baseline, «Classify the message.» | baseline | 0/7 | 0/3 |  | 10 |
|  | раунд 1 | 7/7 | 2/3 | ACCEPT: tuning 0 до 7, held-out 0 до 2, без регресії held-out | 21 із 80 дозволених |

Виробнича instruction уже мала 10/10, тож чесний результат — «нема що виправляти». Слабка baseline — демонстрація, а не instruction Platform; її prompt зберігається як `llm-router/classify-demo`, тож справжній prompt не чіпають. Прийнятий кандидат (версія 3, label `candidate`) усе ж помилився на «Tell me a story» (`question`): це одна з двох спірних міток у dataset. **Один запуск — приклад, а не вимірювання:** ідентичний попередній запуск дійшов до 10/10, бо `gpt-oss:120b` за temperature 0 через gateway не детермінований.

**Що досі вручну або не запускалося.** Вручну, завжди: добір dataset і його міток `expected`, вибір scorer, бюджету (жорсткий ліміт 80 викликів моделі, в коді; цей запуск використав 21) і правила, промоція `candidate`, відкриття, перегляд і merge pull request. **Не запускалося:** pull request, sync ArgoCD (на kagent `v1.0.1` merge також означає новий образ `byo` і digest), eval gate (не збудований: agentevals і CI runner), завантаження агентом нової instruction і чи він відповідає краще, judge LLM, відкриття сторінок dataset, run і prompt в UI Langfuse. Агент ніколи не читає prompts Langfuse: `instruction_from` приймає ConfigMap, Secret або змінну середовища; виробничим джерелом лишається YAML у Git.

**Які endpoints Langfuse відповіли на цьому екземплярі**:

- Працюють, HTTP 200 (201 для нової версії prompt): `POST /api/public/v2/datasets`, `POST /api/public/dataset-items`, `POST /api/public/v2/prompts`, `GET /api/public/v2/prompts/{name}?label=production` (404 до першого seed), `PATCH /api/public/v2/prompts/{name}/versions/{v}` (labels), `POST /api/public/otel/v1/traces` (заголовок `x-langfuse-ingestion-version: 4`), `POST /api/public/dataset-run-items` (повертає `datasetRunId`, тож REST-виклик на цьому екземплярі створює experiment run), `POST /api/public/scores`, `GET /api/public/v2/observations`.
- Відповіли **404 «not available in events_only mode»**: `GET /api/public/datasets/{name}/runs/{run}`, `GET /api/public/dataset-run-items`, `GET /api/public/v2/scores`. **Runs і scores можна записати, але не прочитати назад через REST**, тож програма тримає власні scores, а run читають в UI.

Запобіжники, усі три обов'язкові:
- **Відкладена частина dataset (held-out).** Оптимізуйте на одних елементах, приймайте на елементах, яких оптимізатор не бачив. 10 елементів — розмір для демонстрації: 7 і 3 нічого статистично не доводять. Справжньому циклу потрібно значно більше розмічених елементів.
- **Ліміт бюджету в викликах моделі**, в коді (кожна спроба рахується, повтори теж), плюс rate limit на маршруті оптимізатора в gateway.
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

Постановка й рубрика: `labs/CAPSTONE.md` (100 балів, прохідний 70, близько 8 год, самостійно після Дня 4, необов'язково). Це ваша власна always-on команда агентів на вашій Platform: агенти з рутинами (`ScheduledRun`), конектори як `RemoteMCPServer` за `EgressPolicy`, Client apps через Tailscale Add-on і eval gate. **Always-on типові значення** і пояснення «ботів», яке цей блок винен учаснику: сон автоматичний (межа ходу запускає snapshot `VOLUMES`), пробудження зовнішнє (повідомлення A2A, push або `ScheduledRun`), а пам'ять живе поза процесом. Два типові значення лишаються як є: **очищення неактивних сесій kagent за 7 днів** лишається ввімкненим (воно видаляє неактивні Sessions після `idle_ttl`, за замовчуванням 7 днів, перевірка щохвилини; бот, що веде один довгий чат, втрачає стан runtime після тижня тиші, тож тримайте стан у durable volumes або зовнішньому сховищі), а розклади `ScheduledRun` пишуться в **UTC з локальним часом у коментарі**. Див. `labs/CAPSTONE.md`. Альтернативна тема для SRE: самовідновлюваний «Autonomous k8s engineer» Левана, лише цитується. Дедлайн — 25 грудня 2026, той самий, що й для домашніх завдань; домашні перевіряє ментор; для сертифіката потрібне лише ДЗ 1, capstone необов'язковий. **Always-on агент може бути workflow ADK `byo`**, написаним на Go (День 2, День 3) або як декларативний документ (блок 5, L4.5). Рубрика не змінюється: агент рахується в «Agents with routines», а workflow, що ним є, має показати свій граф у Git, запуск і свій trace у сховищі trace. Декларативний документ на kagent `v1.0.1` означає образ `byo` із запеченим документом; `workflowFrom` — preview у гілці, тож capstone не повинен від нього залежати.

## Записано, не показуємо наживо

ADR-0020 знімає два демо з живого Дня: Kagent Admin Agent (було 10 хв) і hosted-платформу з Client apps (було 5 хв). Він замінює цей рядок ADR-0019 («Kagent Admin Agent — це Add-on із демо Дня 4»); решта ADR-0019 лишається. Обидва — записи, які публікує інструктор, і один слайд у деку про це каже. Їхній текст нижче без змін, крім заголовків.

### Kagent Admin Agent (було демо Add-on на 10 хв)

Kagent Admin Agent — це **Add-on** з коротким демо Дня 4. Це агент у кластері, що відповідає на «що зламано?» і може пропонувати зміни інших агентів, а кожен запис схвалює людина. Це розділ про налагодження збоїв з погляду оператора, який питає агента замість того, щоб самому запускати `kubectl`.

Дизайн із `research/proposals/PROPOSAL-kagent-admin-agent.md` (чернетка, читана на alpha13 і перенесена крізь зміни pin, **не перечитана на `v1.0.1`**):
- Невеликий власний MCP-сервер **`admin-mcp`**, зареєстрований як `RemoteMCPServer`, що обгортає API kagent: tools для читання (`list_agents`, `get_agent`, `list_sessions`, `system_health` поверх `GetSubstrateSummary` і стану workers) і tools для запису (`create_agent`, `update_agent`), які потребують схвалення. Tools видалення відсутні.
- **Схвалення запису** використовує `requireApproval` на MCP tools агента. Його бачили в `AgentTemplate` на alpha14; поведінка на `v1.0.1`. Запасний варіант із пропозиції: tool, що повертає лише план і diff для людини.
- Обмежений RBAC: окремий ServiceAccount із правами запису в одному namespace, без `delete`, без `secrets`, лише читання в решті.
- Не подавайте як те, що запускають учасники.

| | |
|---|---|
| Команда | запитати Admin Agent «що зламано?» (він викликає `system_health`), потім попросити створити малого агента й показати запит на схвалення перед записом; відкрити trace у сховищі trace (Phoenix) |
| Очікується | — |
| Таймбокс | 10 хв |
| Запасний варіант | Збережений знімок і таблиця tools із пропозиції |

Лаба збірки (близько 1,5 год у пропозиції) лишається Add-on. Її немає в переліку лаб Дня 4 і в рубриці capstone.

### Hosted-платформа з Client apps (було демо на 5 хв)

Інструктор показує hosted Platform і Client apps проти неї, коротко (5 хв): pi-bot на десктопі й kagent-mobile на телефоні. Це ті самі агенти, traces і scores, які ви збудували, але з-поза кластера; у capstone цей шлях — Tailscale Add-on, від якого не залежить жоден День. Обидва застосунки мають перейти з `KAGENT_TOKEN` на Keycloak OIDC. Показати: чат у застосунку, trace у сховищі trace, chat feedback score на цьому trace (з Langfuse). Запасний варіант: запис екрана. Старий relay двох провайдерів через A2A лишається необов'язковим розширенням (`labs/demo-a2a-providers`).

## Контрольна точка (кінець Дня 4)

- [ ] Один trace зі spans щонайменше двох сервісів і нотатка про незв'язаний hop.
- [ ] Eval gate, що валить workflow на runner у кластері після регресії і проходить на golden trace; score видно у вашому сховищі trace.
- [ ] Runbook із шістьма drills, кожен: симптом → сигнал → команда → виправлення.
- [ ] Pull request із patch bump у lock-файлі та результатом sync ArgoCD і письмовий план ротації CA.
- [ ] Необов'язково, L4.5 і L4.6: декларативний документ, провалідований або запечений в образ `byo`, із записаним рядком статусу (гілка, не реліз), і дизайн циклу оптимізації з правилом прийняття та трьома запобіжниками.

## Застереження

- Кожна лаба **НЕ ПЕРЕВІРЕНА**, крім половини L4.6 з циклом, яка **ЧАСТКОВО ПЕРЕВІРЕНА**: запускалась один раз 2026-12-07 з хоста. Production install, template-репозиторій, runner у кластері та lock-файл не запускали.
- `observed` один раз, не вимірювання: цикл L4.6 2026-12-07 (модель не детермінована за temperature 0 через gateway); чи гілка взагалі потрапить в upstream (PR #3673 stale, #3676 закрито).
- Upstream-приклад agentevals для Kubernetes писали під kagent `v1.0.0-alpha12`; сумісність із `v1.0.1` не перевірена.

## Джерела

- kagent `v1.0.1`: `docs/architecture/telemetry.md`, `configuration-and-compilation.md`, `egress-policies.md`, `docs/lifecycle-retries.md`, `helm/README.md`.
- agentgateway `v1.7.0`: `schema/config.md`, `examples/fault-injection`. <!-- pin:evidence -->
- agentevals: `README.md`, `docs/eval-set-format.md`, `src/agentevals/cli.py` (читання 2026-11-15 було на `v0.13.0`).
- Блок 5, гілка `feat/adk-declarative-workflows` репозиторію `dimetron/kagent` на `5e0ffea3` (Apache-2.0), прочитана 2026-12-07: `docs/architecture/workflow-agents.md`, `workflow-patterns.md`, `go/adk/pkg/declarative/` (`spec.go`, `validate.go`, `cel_node.go`, `hooks.go`, `prompts.go`, `mcp.go`, `mcp_test.go`), `go/adk/examples/declarative/main.go`, `go/adk/examples/workflow/llm-router/`. Бік Go для router: `google/adk-go` `v2.9.0`, `examples/workflow/routing/llm/main.go` (Apache-2.0, Copyright 2026 Google LLC), прочитано в локальному кеші модулів Go.
- Блок 6, документація Langfuse, усе прочитано 2026-12-07: https://langfuse.com/docs/prompt-management/get-started.md, https://langfuse.com/docs/prompt-management/features/prompt-version-control.md, https://langfuse.com/docs/evaluation/experiments/datasets.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk.md, https://langfuse.com/docs/evaluation/experiments/experiments-via-ui.md, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, https://langfuse.com/docs/evaluation/experiments/data-model.md, https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge.md та OpenAPI-специфікація https://cloud.langfuse.com/generated/api/openapi.yml. Сторінка `https://langfuse.com/docs/evaluation/experiments/overview.md` відповіла 404, тому факти про експерименти взято зі сторінок вище.
