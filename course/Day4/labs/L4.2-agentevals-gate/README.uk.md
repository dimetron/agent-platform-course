# L4.2 — Eval gate: GitHub Actions на runner у кластері

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за ADR-0011, 0015, 0016.** Нічого з цього не запускали. Час: близько 2 год. agentevals — версія з вашого lock-файлу; чернетка 2026-11-15 читала `v0.13.0` (`documented`), `[UNVERIFIED]` щодо lock-файлу.

**Мета.** Оцінити записаний запуск агента за golden eval set через agentevals, зробити так, щоб код виходу валив **GitHub Actions workflow у вашому Platform repo** після регресії, на **self-hosted runner усередині вашого кластера** (ADR-0015), і побачити scores у вашому Langfuse (ADR-0016). Будь-який LLM judge викликає моделі через agentgateway.

> **Workflow — шаблон.** `agentevals-gate.yml.template` писали для GitHub-hosted runners і файлів trace, закомічених у repo. Його треба адаптувати до `runs-on: <мітка вашого runner>` і до traces, що вже є в Platform (адаптація — `[UNVERIFIED]`). Template-репозиторію, який би його постачав, ще не існує. `01-setup-cli.sh` створює локальний venv лише для частини A; сам agentevals уже є компонентом Platform (ADR-0011), тож для частини B ви його не встановлюєте.

## Як працює gate

agentevals читає **записану OTel-телеметрію**, а не повторний запуск, тож не коштує токенів агента і повторюваний (`documented`, README agentevals). Eval set — JSON-файл ADK `EvalSet`. Поле файлу eval set — `eval_set_id`; OTel resource attribute — `agentevals.eval.set.id` (перейменовано у v0.13.0; старий `agentevals.eval_set_id` не читається). Код виходу `1`, якщо метрика не пройшла або дала помилку (`observed`, `cli.py`).

Де що працює: push у ваш Platform repo запускає workflow; GitHub віддає job на **runner pod у вашому кластері**, який бачить Platform у власній мережі. GitHub-hosted runners не дістануться до Platform на localhost, а відкривати Langfuse в інтернет відхилено (ADR-0015).

Scores: результати agentevals пишуться в Langfuse через `POST /api/public/scores` з одним ключем service-account у Platform (ADR-0016). Як вивід agentevals перетворюється на ці виклики — `[UNVERIFIED]`; якщо він не робить цього сам, додайте до workflow невеликий крок, що постить scores ключем із Kubernetes Secret.

Judge: judge-метрика викликає модель **через agentgateway**, як кожен виклик моделі (ADR-0016). Спрямування judge agentevals на gateway — `[UNVERIFIED]`. Детерміновані метрики не потребують моделі й саме їх варто ставити в gate.

Призупинений і відновлений хід рахується як один, лише якщо відновлений span `invoke_agent` посилається на початковий span, має те саме ім'я агента і не має власного входу (`documented`); чи є ціль link у kagent тим span, якого чекає agentevals, — `[UNVERIFIED]`.

## Передумови

- L4.1 виконано: traces існують, **захоплення вмісту повідомлень увімкнене** (ADR-0011), бо eval set порівнює аргументи tools і відповіді. Якщо ви його вимкнули, увімкніть для цієї лаби.
- Обліковий запис GitHub з адмін-правами на ваш Platform repo, автентифікований `gh`.
- Python >= 3.11 для частини A.

## Кроки

### Частина A: офлайн, 20 хв (без кластера)
1. `./01-setup-cli.sh` — локальний venv із CLI agentevals версії з вашого lock-файлу (скрипт пінить `0.13.0`, `[UNVERIFIED]` щодо lock-файлу). Очікується: надрукована версія і довідка `run`.
2. Клонуйте agentevals на відповідному тегу й задайте `AGENTEVALS_SRC`; `./04-offline-demo.sh` — перший запуск `exit: 0`, другий з перейменованим tool `exit: 1` (`[UNVERIFIED]`, доки не запущено).

### Частина B: gate на вашій Platform, 90 хв
3. **Створіть токен runner вручну.** Створіть registration token для вашого Platform repo в GitHub (repo Settings, Actions, Runners; або GitHub API через `gh`). Тип токена і scopes — `[UNVERIFIED]`. Зберігайте його **лише** в Kubernetes Secret, як описує Platform repo (ім'я Secret — `[UNVERIFIED]`); ніколи не комітьте, не вставляйте в pull request.
4. **Увімкніть runner у Git.** Runner (Actions Runner Controller або один runner pod) — компонент Platform (ADR-0015). Увімкніть його у values-файлі вашого Platform repo через pull request; ArgoCD синхронізує. Очікується: runner з'являється як `Idle` у GitHub (Settings, Actions, Runners). Якщо лишається offline, див. Сигнали збоїв.
5. **Golden run.** Застосуйте [`ops-agent.yaml`](ops-agent.yaml) (змініть ім'я MCP server і tool; атрибут `agentevals.eval.set.id=ops-agent-golden` лишається). Зніміть trace через [`02-capture-trace.sh`](02-capture-trace.sh) (спершу прочитайте: `[UNVERIFIED]` щодо file-гілки спільного collector; [`collector-evals-overlay.yaml`](collector-evals-overlay.yaml) — довідка про старий overlay на лабу, а не те, що треба застосовувати). Перевірте виклики tools і відповіді, потім відредагуйте `eval-set.json`.
6. **Оцініть golden проти самого себе:** `./03-run-eval.sh traces/golden.jsonl`: очікується `exit code: 0`.
7. **Підключіть workflow.** Скопіюйте `agentevals-gate.yml.template` у `.github/workflows/agentevals-gate.yml` у вашому Platform repo разом з `evals/eval-set.json` і `evals/traces/*.jsonl`; задайте `runs-on` на мітку вашого runner. Запуште через pull request. Очікується: job виконується **на runner pod** (`kubectl get pods` у namespace runner показує його зайнятим) і проходить.
8. **Регресія.** Змініть `systemPrompt` агента або приберіть tool; дочекайтеся ревізії; зніміть `candidate.jsonl`; закомітьте в pull request. Очікується: score нижче 1.0, exit `1`, workflow падає, а pull request блокується, якщо задано обов'язкову перевірку.
9. **Scores у Langfuse.** Відкрийте trace у вашому Langfuse і знайдіть score, який запостив запуск. Очікується `[UNVERIFIED]`. Якщо його немає, перевірте ключ service-account і чи організація приймає scores лише через legacy ingestion (`[UNVERIFIED]`, ADR-0016).
10. **Відкрийте UI agentevals через port-forward.** UI доступний лише через `kubectl port-forward` до Service agentevals (ADR-0019); немає власного образу `kagent-ui` і немає ingress. Ім'я Service і порт — `[UNVERIFIED]`: прочитайте їх через `kubectl get svc` у namespace, який використовує Platform repo. Очікується: UI на localhost.
11. **Judge (необов'язково).** Якщо додаєте judge-метрику, підтвердьте в access log gateway і в Langfuse, що виклик моделі judge пройшов через agentgateway, а не напряму до провайдера. Звітуйте про неї, не ставте gate на ній.

### Частина C: нічний eval як `ScheduledRun`, 20 хв (демо 2b інструктора, для учасника необов'язково)
12. **Прочитайте правила розкладу.** `ScheduledRunService` — API kagent, а не CRD: 5-польовий cron, дозволено `CRON_TZ`, за замовчуванням UTC, `Local` відхиляється, `execution_timeout` за замовчуванням 15 хв, ручний тригер і нова Session на кожне виконання (`observed`, код `v1.0.1`; `PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Як його створити (CLI, UI, виклик API чи маніфест у Platform repo) — `[UNVERIFIED]`: знайдіть у документації `v1.0.1` і запишіть, що використали. Команду не вгадуйте.
13. **Заплануйте eval-prompt.** Створіть `ScheduledRun`, що надсилає той самий prompt, що й golden run, до `ops-agent`, в **UTC**, з локальним часом у коментарі, наприклад `0 2 * * *   # 02:00 UTC = 03:00 Прага взимку`. Запустіть один раз ручним тригером замість очікування.
14. **Подивіться результат.** Очікується: нова Session, trace у Langfuse і score для нього (`[UNVERIFIED]`: як agentevals підхоплює цей trace). Нічний eval звітує, а не блокує pull request. Порівняйте з gate за push із кроку 7.
15. **Online monitor (лише читання).** Один слайд у лекції; не крок лаби, бо не має release tags (ADR-0019).

## Контрольна точка

1. Частина A показує exit `0`, потім exit `1`.
2. Workflow виконався на runner у вашому кластері, впав на регресованому trace і пройшов на golden.
3. Score для запуску видно в Langfuse.
4. По одному реченню: чому `tool_trajectory_avg_score` детермінований, а judge-метрика ні.
5. (Частина C) `ScheduledRun`, запущений один раз, зі створеною ним Session, записаний в UTC із коментарем про локальний час.

## Сигнали збоїв

| Симптом | Імовірна причина |
|---|---|
| Runner offline, job у черзі | токен хибний або прострочений, Secret не змонтовано, або pod не дістається github.com; Codespace, що зупинився в простої, зупиняє й runner |
| Job ніхто не бере | мітка `runs-on` відрізняється від мітки runner |
| Score 0 на правильному запуску | ім'я або аргументи tool в eval set відрізняються від trace; порівняйте; для налагодження спробуйте `--trajectory-match-type ANY_ORDER` |
| «No traces/turns found» | немає GenAI spans або content capture вимкнено |
| Trace обрізано | понад 10 000 spans: у collector немає фільтра TaskStore |
| Старий атрибут ігнорується | ви задали `agentevals.eval_set_id`; використайте `agentevals.eval.set.id` |
| Немає score в Langfuse | хибний ключ service-account, хибний URL або організація лише з legacy ingestion `[UNVERIFIED]` |
| Немає виклику judge в логу gateway | judge іде напряму до провайдера: у цій Platform заборонено |

## Таблиця доказів

| Твердження | Позначка до запуску | Ваш результат |
|---|---|---|
| Код виходу 1 на невдалій метриці | `observed` (cli.py) | |
| Job виконується на self-hosted runner у кластері | `documented` (ADR-0015); вага `[UNVERIFIED]` | |
| `POST /api/public/scores` приймає scores запуску | `documented` (ADR-0016); налаштування організації `[UNVERIFIED]` | |
| Виклик моделі judge іде через agentgateway | `documented` (ADR-0016); підключення `[UNVERIFIED]` | |
| Відновлений HITL-хід оцінено як один | `[UNVERIFIED]` | |
| `ScheduledRun` створює нову Session на запуск, UTC за замовчуванням | `observed` (код, `v1.0.1`) | |
| agentevals оцінює trace запуску за розкладом | `[UNVERIFIED]` | |
| UI agentevals доступний через port-forward | `documented` (ADR-0019); ім'я Service `[UNVERIFIED]` | |

## Прибирання

`rm -rf .venv-evals traces result.json`; видаліть `ops-agent`. Runner лишіть (це компонент Platform); workflow приберіть pull request, якщо він не потрібен. Відкличте registration token у GitHub, якщо створювали його лише для лаби.

## Джерела

ADR-0011, 0015, 0016, 0003, 0019. README agentevals, `docs/eval-set-format.md`, `src/agentevals/cli.py`. kagent `v1.0.1` `telemetry.md`. Переглянуто 2026-11-27, Europe/Prague.
