# L4.1 — Читаємо працюючий collector і сховище trace, один зв'язаний trace

> Переклад з [README.md](README.md) (джерело — англійська). Кроки 1 і 3–7 запускались на Platform (Local deploy, macOS arm64, наявний кластер, не з нуля) 2026-12-14 і 2026-12-18 як демо [D1](../../demos/D1-linked-trace/README.uk.md) і [D2](../../demos/D2-phoenix-evaluators/README.uk.md). Крок 8 (вимкнення capture через Git) не запускали. Нічого з цього не запускали з `langfuse` чи `tempo`. Час: близько 1 год.

**Що потрібно цій лабі.** Типова Platform із Phoenix як сховищем trace. `OBSERVABILITY_PROVIDER=langfuse` не потрібен (назва теки лишилась від першої версії).

**Мета.** Сьогодні нічого не встановлюємо. Один OTel Collector і одне сховище trace працюють із Дня 1. Знайдіть один trace зі spans агента і gateway, прочитайте на ньому витрату токенів і вартість, прочитайте оцінки, які поставив Phoenix, і з'ясуйте, де перемикається захоплення вмісту повідомлень.

> **Старі файли в цій теці.** `01-prereqs.sh`, `02-secrets.sh`, `03-install-langfuse.sh`, `04-install-collector.sh` і `verify.sh` писали під ручне встановлення з Langfuse. Не запускайте їх: сховищем trace і collector володіє ArgoCD. YAML-файли поруч — старіша довідка; справжня конфігурація — у файлах Platform із кроку 2.

## Що вже працює

```
Client app / chat ─▶ agentgateway ─▶ kagent controller ─▶ agent runtime (Actor) ─MCP─▶ tool
        └──────────────── OTLP ───────────┴────────────────────────┘
                                  ▼
            один спільний OTel Collector (відкидає spans TaskStore, називає проєкт)
                                  ▼
            сховище trace: Phoenix (типово) · Langfuse · Tempo
                                  ▼
            з Phoenix: сім оцінювачів ставлять оцінку на нові spans
```

Сховище trace обирають один раз, під час встановлення, через `OBSERVABILITY_PROVIDER` (`phoenix`, якщо не задано). Цю лабу написано для `phoenix`. З `langfuse` ті самі spans — на сторінці Tracing у Langfuse, а крок 7 і скрипти з тек демо не застосовні.

## Як там з'явився Phoenix

Ви не ставили його руками. `task up` згенерував ArgoCD Applications, і три з них складають Layer observe:

| Application | Wave | Що приносить |
|---|---|---|
| `phoenix` | 2 | chart Phoenix: один pod, SQLite на томі 5 Gi, без входу |
| `otel-collector` | 7 | один Deployment collector; його exporter залежить від провайдера |
| `agents` | 8 | два Jobs після кожного sync: `phoenix-llm-provider` (провайдер моделей `agentgateway` у Phoenix) і `phoenix-evaluators` (сім оцінювачів) |

Маршрут `http://phoenix.localhost:8080` дає Application `ingress`, а tool server `phoenix` для агентів — `agentgateway-routes`.

## Передумови

- Platform здорова: `task health` у `course/platform`.
- Браузер на `http://phoenix.localhost:8080`.

## Кроки

1. **Подивіться, що запускає ArgoCD.**
   ```bash
   kubectl -n argocd get applications phoenix otel-collector agents
   kubectl -n observability get pods,pvc,jobs
   ```
   Очікується: три Applications `Synced` і `Healthy`; один pod `phoenix`, один pod collector, том `phoenix-data-pvc` і Jobs `phoenix-llm-provider` та `phoenix-evaluators` у стані `Complete`.
2. **Прочитайте підключення в Git.** Три місця в `course/platform`:
   - kagent: `apps/templates/wave6-kagent-gateway.yaml`, ключі `config.telemetry` і `config.runtimeDefaults.telemetry`;
   - gateway: `components/agentgateway/templates/tracing.yaml`, одна `AgentgatewayPolicy` з `frontend.tracing`;
   - collector: `apps/templates/wave1-7-observability.yaml`, processors і exporter `otlphttp/phoenix`.
3. **Зробіть один trace.** З `course/platform`:
   ```bash
   SID=$(task -s session-new AGENT=k8s-agent); echo $SID
   task -s chat SESSION=$SID TASK="What is 17 plus 25?"
   ```
4. **Прочитайте його в Phoenix.** Проєкт `kagent`, вкладка **Sessions**, найновіша. Або з термінала: `../Day4/demos/D1-linked-trace/trace.sh $SID`. Очікувані spans: `invoke_agent k8s_agent`, `generate_content <model>`, `POST /v1/chat/completions` і виклик провайдера.
5. **Перевірте зв'язок.** `POST /v1/chat/completions` від gateway лежить у тому самому trace, що й `invoke_agent`. Якщо ваш агент працює на Harness `claude` чи `pi-go`, чекайте лише span gateway: ці Harnesses власних spans не шлють.
6. **Токени й вартість.** Відкрийте `generate_content`: `gen_ai.usage.input_tokens` і `gen_ai.usage.output_tokens`. Відкрийте span gateway: ті самі числа і `agw.ai.usage.cost.total`. Запишіть вартість вашого одного ходу.
7. **Оцінки.** Відкрийте span відповіді, вкладка **Annotations**. Очікується: `answer_substance` і `session_turn_integrity` від коду. Два LLM-судді оцінюють одну відповідь із десяти, тож їх може не бути. З термінала: `../Day4/demos/D2-phoenix-evaluators/scores.sh $SID`.
8. **Захоплення вмісту повідомлень.** Воно увімкнене: prompt і відповідь лежать на spans. Перемикач — `captureContent` в `apps/templates/wave6-kagent-gateway.yaml`; gateway додає prompt і відповідь на власний span у `tracing.yaml`. Щоб вимкнути, змініть обидва, `task push`, дочекайтесь sync, почніть нову Session і подивіться знову. Вимикайте щоразу, коли працюєте з чутливими даними: Phoenix тут не має входу.

## Контрольна точка

Один trace у вашому сховищі зі spans агента і gateway; кількість токенів і вартість ходу; щонайменше дві оцінки на відповіді; і місце, де перемикається capture.

## Сигнали збою

| Симптом | Імовірна причина | Перевірка |
|---|---|---|
| Жодного trace | collector не дістається сховища, або Session стара | `kubectl -n observability logs deploy/otel-opentelemetry-collector`; почніть нову Session |
| Traces у проєкті `default` | бракує processor `resource/phoenix-project` у collector | pipeline collector із кроку 2 |
| Лише spans gateway | агент працює на `claude` чи `pi-go` | Harness агента |
| Немає оцінок | Job `phoenix-evaluators` впав, або sampling пропустив цю відповідь | `kubectl -n observability logs job/phoenix-evaluators`; `evaluators.sh` у теці D2 |
| Оцінка судді не приходить | виклик моделі судді впав на gateway | request log gateway, virtual key `phoenix` |

## Прибирання

Видаліть Session: `task session-delete SESSION=$SID`. Якщо змінювали capture, поверніть через Git. Нічого не видаляйте з Platform.

## Джерела

Файли Platform із кроку 2. kagent `v1.0.1` `docs/architecture/telemetry.md`. Phoenix `23.0.0` REST API (`/v1/sessions`, `/v1/projects/<name>/spans`, `/v1/projects/<name>/span_annotations`). Переглянуто 2026-12-18, Europe/Prague. <!-- pin:evidence -->
