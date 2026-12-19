# L4.2 — Eval gate: GitHub Actions на runner у кластері

> Переклад з [README.md](README.md) (джерело — англійська). Частина A запускалась 2026-12-13 (запис у цій теці) і ще раз із порожньої теки 2026-12-18 (macOS arm64, Python 3.15, CLI `0.13.0`): `exit: 0`, потім `exit: 1`. Частини B і C не запускали: їм потрібен runner, якого в Platform немає. Чернетка, переглянута 2026-11-27 за ADR-0011, 0015, 0016.

> **Оновлення 2026-12-18.** Типове сховище trace у Platform — Phoenix, а runner у кластері ще не входить до Platform: кроки 3, 4, 7 і 12–14 — це план. Сьогодні працює офлайн-gate (`./04-offline-demo.sh`, запис у цій теці) і, для оцінок на живих відповідях, оцінювачі Phoenix ([демо D2](../../demos/D2-phoenix-evaluators/README.uk.md)). Де крок називає сховище trace, Phoenix приймає оцінку як анотацію span (`POST /v1/span_annotations`, без ключа, поки вхід вимкнено; documented, тут не запускали), Langfuse — через `POST /api/public/scores`.

**Мета.** Оцінити записаний запуск агента за golden eval set через agentevals, зробити так, щоб код виходу валив **GitHub Actions workflow у вашому Platform repo** після регресії, на **self-hosted runner усередині вашого кластера**, і побачити scores у вашому сховищі trace. Будь-який LLM judge викликає моделі через agentgateway.

> **Workflow — шаблон.** `agentevals-gate.yml.template` писали для GitHub-hosted runners і файлів trace, закомічених у repo. Його треба адаптувати до `runs-on: <мітка вашого runner>` і до traces, що вже є в Platform. Template-репозиторію, який би його постачав, ще не існує. `01-setup-cli.sh` створює локальний venv лише для частини A; сам agentevals уже є компонентом Platform, тож для частини B ви його не встановлюєте.

**Запис:** [recording.gif](recording.gif) запуску `04-offline-demo.sh` 2026-12-13 (офлайн; exit 0, потім exit 1), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape).

## Як працює gate

agentevals читає **записану OTel-телеметрію**, а не повторний запуск, тож не коштує токенів агента і повторюваний. Eval set — JSON-файл ADK `EvalSet`. Поле файлу eval set — `eval_set_id`; OTel resource attribute — `agentevals.eval.set.id` (перейменовано у v0.13.0; старий `agentevals.eval_set_id` не читається). Код виходу `1`, якщо метрика не пройшла або дала помилку.

Де що працює: push у ваш Platform repo запускає workflow; GitHub віддає job на **runner pod у вашому кластері**, який бачить Platform у власній мережі. GitHub-hosted runners не дістануться до Platform на localhost, а відкривати сховище trace в інтернет відхилено.

Scores: результати agentevals пишуться у сховище trace: у Phoenix як анотації span, у Langfuse через `POST /api/public/scores` з одним ключем service-account у Platform. Як вивід agentevals перетворюється на ці виклики; якщо він не робить цього сам, додайте до workflow невеликий крок, що постить scores ключем із Kubernetes Secret.

Judge: judge-метрика викликає модель **через agentgateway**, як кожен виклик моделі. Спрямування judge agentevals на gateway. Детерміновані метрики не потребують моделі й саме їх варто ставити в gate.

Призупинений і відновлений хід рахується як один, лише якщо відновлений span `invoke_agent` посилається на початковий span, має те саме ім'я агента і не має власного входу; чи є ціль link у kagent тим span, якого чекає agentevals,.

## Передумови

- L4.1 виконано: traces існують, **захоплення вмісту повідомлень увімкнене**, бо eval set порівнює аргументи tools і відповіді. Якщо ви його вимкнули, увімкніть для цієї лаби.
- Обліковий запис GitHub з адмін-правами на ваш Platform repo, автентифікований `gh`.
- Python >= 3.11 для частини A.

## Кроки

### Частина A: офлайн, 20 хв (без кластера)
1. `./01-setup-cli.sh` — локальний venv із CLI agentevals версії з вашого lock-файлу. Очікується: надрукована версія і довідка `run`.
2. Клонуйте agentevals на відповідному тегу й задайте `AGENTEVALS_SRC`; `./04-offline-demo.sh` — перший запуск `[PASS] tool_trajectory_avg_score 1` і `exit: 0`, другий з перейменованим tool — `[FAIL] … 0`, очікуваний і фактичний tool та `exit: 1` (запускали 2026-12-18). Якщо `pip` у кроці 1 не дочекається PyPI, той самий пакет ставить `uv pip install --python .venv-evals/bin/python agentevals-cli==0.13.0`.

### Частина B: gate на вашій Platform, 90 хв
3. **Створіть токен runner вручну.** Створіть registration token для вашого Platform repo в GitHub (repo Settings, Actions, Runners; або GitHub API через `gh`). Тип токена і scopes. Зберігайте його **лише** в Kubernetes Secret, як описує Platform repo; ніколи не комітьте, не вставляйте в pull request.
4. **Увімкніть runner у Git.** Runner (Actions Runner Controller або один runner pod) — компонент Platform. Увімкніть його у values-файлі вашого Platform repo через pull request; ArgoCD синхронізує. Очікується: runner з'являється як `Idle` у GitHub (Settings, Actions, Runners). Якщо лишається offline, див. Сигнали збоїв.
5. **Golden run.** Застосуйте [`ops-agent.yaml`](ops-agent.yaml) (змініть ім'я MCP server і tool; атрибут `agentevals.eval.set.id=ops-agent-golden` лишається). Перевірте виклики tools і відповіді, потім відредагуйте `eval-set.json`.
6. **Оцініть golden проти самого себе:** `./03-run-eval.sh traces/golden.jsonl`: очікується `exit code: 0`.
7. **Підключіть workflow.** Скопіюйте `agentevals-gate.yml.template` у `.github/workflows/agentevals-gate.yml` у вашому Platform repo разом з `evals/eval-set.json` і `evals/traces/*.jsonl`; задайте `runs-on` на мітку вашого runner. Запуште через pull request. Очікується: job виконується **на runner pod** (`kubectl get pods` у namespace runner показує його зайнятим) і проходить.
8. **Регресія.** Змініть `systemPrompt` агента або приберіть tool; дочекайтеся ревізії; зніміть `candidate.jsonl`; закомітьте в pull request. Очікується: score нижче 1.0, exit `1`, workflow падає, а pull request блокується, якщо задано обов'язкову перевірку.
9. **Scores у сховищі trace.** Відкрийте trace у вашому сховищі і знайдіть score, який запостив запуск. Якщо його немає, перевірте URL; з Langfuse також ключ service-account і чи організація приймає scores лише через legacy ingestion.
10. **Відкрийте UI agentevals через port-forward.** UI доступний лише через `kubectl port-forward` до Service agentevals; немає власного образу `kagent-ui` і немає ingress. Ім'я Service і порт. Очікується: UI на localhost.
11. **Judge (необов'язково).** Якщо додаєте judge-метрику, підтвердьте в request log gateway і у сховищі trace, що виклик моделі judge пройшов через agentgateway, а не напряму до провайдера. Звітуйте про неї, не ставте gate на ній.

### Частина C: нічний eval як `ScheduledRun`, 20 хв (демо 2b інструктора, для учасника необов'язково)
12. **Прочитайте правила розкладу.** `ScheduledRunService` — API kagent, а не CRD: 5-польовий cron, дозволено `CRON_TZ`, за замовчуванням UTC, `Local` відхиляється, `execution_timeout` за замовчуванням 15 хв, ручний тригер і нова Session на кожне виконання (`PROPOSAL-2026-11-22-crosscutting.md`, розділ 3). Як його створити (CLI, UI, виклик API чи маніфест у Platform repo).0.1` і запишіть, що використали. Команду не вгадуйте.
13. **Заплануйте eval-prompt.** Створіть `ScheduledRun`, що надсилає той самий prompt, що й golden run, до `ops-agent`, в **UTC**, з локальним часом у коментарі, наприклад `0 2 * * *   # 02:00 UTC = 03:00 Прага взимку`. Запустіть один раз ручним тригером замість очікування.
14. **Подивіться результат.** Очікується: нова Session, trace у сховищі trace і score для нього. Нічний eval звітує, а не блокує pull request. Порівняйте з gate за push із кроку 7.
15. **Online monitor (лише читання).** Один слайд у лекції; не крок лаби, бо не має release tags.

## Контрольна точка

1. Частина A показує exit `0`, потім exit `1`.
2. Workflow виконався на runner у вашому кластері, впав на регресованому trace і пройшов на golden.
3. Score для запуску видно у сховищі trace.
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
| Немає score у сховищі trace | — |
| Немає виклику judge в логу gateway | judge іде напряму до провайдера: у цій Platform заборонено |

## Таблиця доказів

| Твердження | Позначка до запуску | Ваш результат |
|---|---|---|
| Код виходу 1 на невдалій метриці | `observed` (cli.py) |  |
| Job виконується на self-hosted runner у кластері | — |  |
| `POST /api/public/scores` приймає scores запуску | — |  |
| Виклик моделі judge іде через agentgateway | — |  |
| Відновлений HITL-хід оцінено як один | — |  |
| `ScheduledRun` створює нову Session на запуск, UTC за замовчуванням | `observed` (код, `v1.0.1`) |  |
| agentevals оцінює trace запуску за розкладом | — |  |
| UI agentevals доступний через port-forward | — |  |

## Прибирання

`rm -rf .venv-evals traces result.json`; видаліть `ops-agent`. Runner лишіть (це компонент Platform); workflow приберіть pull request, якщо він не потрібен. Відкличте registration token у GitHub, якщо створювали його лише для лаби.

## Джерела

ADR-0011, 0015, 0016, 0003, 0019. README agentevals, `docs/eval-set-format.md`, `src/agentevals/cli.py`. kagent `v1.0.1` `telemetry.md`. Переглянуто 2026-11-27, Europe/Prague.
