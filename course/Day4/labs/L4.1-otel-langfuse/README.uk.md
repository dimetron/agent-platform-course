# L4.1 — Читання collector і Langfuse, що працюють; один зв'язаний trace

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за ADR-0001, 0006, 0011, 0016.** Нічого з цього не запускали. Час: близько 1,5 год.

**Мета.** Нічого не встановлюється (ADR-0001). Self-hosted Langfuse і один спільний OTel Collector працюють з Дня 1. Знайдіть у вашому Langfuse один trace зі spans понад одного сервісу, назвіть hop, що не зв'язався, перевірте, чи звітується token usage, і вимкніть та ввімкніть захоплення вмісту повідомлень.

> **Застарілі файли.** `01-prereqs.sh`, `02-secrets.sh`, `03-install-langfuse.sh` і `04-install-collector.sh` встановлюють Langfuse і collector вручну. На Platform це хибно: обидва належать ArgoCD (ADR-0002, ADR-0011). Не запускайте їх. `kagent-telemetry-values.yaml`, `collector-langfuse-overlay.yaml`, `agentgateway-tracing.config.yaml` і `collector-content-on.yaml` — **довідка** про те, що має містити ваш Platform repo; порівнюйте, не застосовуйте. `verify.sh` лише читає і може допомогти (`[UNVERIFIED]` щодо namespaces та імен Platform).

## Що вже працює

```
client / Client app ─A2A/HTTP─▶ agentgateway ─▶ kagent controller ─▶ agent runtime (Actor) ─MCP─▶ tool
        └──────────────── OTLP ────────────────┴──────────────────────────┘
                                  ▼
                один спільний OTel Collector (фільтрує TaskStore spans)
                       ├── OTLP/HTTP + Basic auth ─▶ Langfuse (self-hosted)
                       └── ─────────────────────────▶ agentevals
```

Які namespace та імена Service використовує Platform repo — `[UNVERIFIED]`, доки не існує template-репозиторій. Знайдіть їх в ArgoCD.

## Передумови

- Platform синхронізована й здорова в ArgoCD; агент із MCP tool (День 3), або погодьтеся на коротший trace.
- Ваш Langfuse доступний на localhost через port-forward або Codespaces port forwarding (ADR-0003). Логін — від Platform, не від Langfuse Cloud.

## Кроки

1. **Подивіться, що запускає ArgoCD.** В UI ArgoCD або `argocd app list` знайдіть Applications для Langfuse, collector, agentevals і kagent. Очікується: `Synced` і `Healthy` `[UNVERIFIED]`. Запишіть namespaces.
2. **Прочитайте підключення в Git.** У вашому Platform repo знайдіть values телеметрії kagent (`config.telemetry`, `config.runtimeDefaults.telemetry`), конфіг collector (два exporters, фільтр TaskStore) і конфіг tracing gateway. Порівняйте з довідковими файлами тут.
3. **Створіть один trace.** `kagent agent invoke` для агента, що викликає tool, або запит через gateway. Зачекайте близько 10 с. Якщо trace немає, спершу перевірте `desiredRevision == latestSuccessfulRevision`.
4. **Прочитайте його в Langfuse.** Відкрийте Tracing і шукайте `gen_ai.conversation.id`. Очікуйте `invoke_agent <name>`, `chat <model>`, `execute_tool <tool>` і `kagent.runtime`.
5. **Назвіть незв'язаний hop.** Чи має span gateway той самий `trace_id`? Чи має його MCP hop? Запишіть, який ні. Це знахідка, а не помилка вашої лаби.
6. **Перевірте token usage (ADR-0016).** Відкрийте observation `chat`. Langfuse v4.77 і новіший не виводить usage, тож шукайте usage, переданий harness або gateway. Відсутні usage і вартість — знахідка; виправлення робиться в джерелі звіту, не в Langfuse.
7. **Захоплення вмісту повідомлень (ADR-0011).** Воно типово увімкнене в Learner environments: ви бачите prompts і відповіді на spans. Знайдіть задокументований перемикач «вимкнено» в Platform repo (ключ `[UNVERIFIED]`), змініть його **через pull request**, дайте ArgoCD синхронізувати, дочекайтеся ревізій агентів, створіть trace і переконайтеся, що вмісту немає. Вирішіть, яке налаштування лишити. Вимикайте завжди, коли працюєте з чутливими даними.
8. **Необов'язково.** Запустіть `./verify.sh` для read-only перевірки кожного hop, попередньо прочитавши його.

## Контрольна точка

Один trace у вашому Langfuse зі spans щонайменше двох сервісів, названий незв'язаний hop, так/ні щодо usage і capture увімк./вимк. до та після.

## Сигнали збоїв

| Симптом | Імовірна причина | Перевірка |
|---|---|---|
| Нічого в Langfuse | values телеметрії не застосовано або ревізію не перебудовано | sync ArgoCD; `desiredRevision` проти `latestSuccessfulRevision` |
| Нічого від gateway | немає tracing у gateway, семплування вимкнене | конфіг gateway, `randomSampling` |
| Collector показує spans, Langfuse порожній | хибна автентифікація або gRPC до Langfuse | помилки exporter `otlphttp/langfuse` |
| Дані приходять із запізненням у хвилини | немає `x-langfuse-ingestion-version: 4` | заголовки collector |
| Дубльовані spans моделі або подвоєні токени | прибрано processors дедуплікації | список processors |
| Gateway і агент — два traces | `traceparent` не передається | знахідка |
| Вартість нуль, usage немає | Langfuse більше не виводить usage | звітування harness або gateway |

## Таблиця доказів (`UNTESTED`, доки немає датованого запуску)

| Твердження | Позначка до запуску | Ваш результат |
|---|---|---|
| Collector досягає Langfuse через OTLP/HTTP | `documented` (документація Langfuse) | |
| З'являються spans runtime (`invoke_agent`, `chat`, `execute_tool`) | `documented` (telemetry.md) | |
| Spans gateway і kagent мають один `trace_id` | `[UNVERIFIED]` | |
| Token usage передає harness або gateway | `[UNVERIFIED]` | |
| Content capture типово увімкнений і вимикається | `documented` (ADR-0011); ключ вимкнення `[UNVERIFIED]` | |

## Прибирання

Відкотіть налаштування capture через Git, якщо змінювали його для лаби. Нічого не видаляйте: Platform продовжує працювати.

## Джерела

ADR-0001, 0002, 0006, 0011, 0016. kagent `v1.0.1` `docs/architecture/telemetry.md`. agentgateway `v1.7.0` `schema/config.md`. Переглянуто 2026-11-27, Europe/Prague. <!-- pin:evidence -->
