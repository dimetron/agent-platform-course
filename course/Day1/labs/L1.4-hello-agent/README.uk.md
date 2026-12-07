# L1.4 — Hello `Agent` через gateway

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: UNTESTED (НЕ ПЕРЕВІРЕНО), оновлено 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль змінилась (незначно).** Ті самі об'єкти, нова доставка і новий останній крок: у Production install маніфест комітиться у ваш Platform repo, а ArgoCD його синхронізує (`inferred` з ADR-0002; шлях усередині template `[UNVERIFIED]`), і ви завершуєте пошуком запиту як **trace у Langfuse** (ADR-0006). `kubectl apply -f hello.yaml` лишається як fallback і як спосіб для кластера Simple install. `hello.yaml` досі посилається на Harness `kagent-default` і Service gateway з дизайну 2026-11-15; звірте обидва з тим, що створює Platform repo (`[UNVERIFIED]`).

> **Оновлення 2026-12-07.** У gateway Platform уже є один `AgentgatewayBackend` з ім'ям `llm` для провайдера моделі, обраного під час bootstrap (Ollama Cloud, OpenAI, Anthropic, Google AI Studio або OpenRouter; [README Platform](../../../platform/README.uk.md)), і Secret `llm-secret`. У цій лабі замінено: будь-який текст, що вважає OpenAI єдиним провайдером або називає інший backend чи Secret, і назву моделі в `hello.yaml` (беріть модель за замовчуванням вашого провайдера або `LLM_MODEL`). Agent, як і раніше, викликає лише gateway. Решту тексту не переписували.

## Мета
Створити `Agent`, що працює як актор Substrate у sandbox gVisor, чиї виклики моделі йдуть через agentgateway, і поспілкуватись з ним з CLI та UI.

## Концепції
- `ModelConfig` `gateway-openai`: `openAI.baseUrl` вказує на in-cluster Service gateway; без `apiKeySecret`.
- `Agent` `hello`: `spec.template.inline` (модель + prompt) і `spec.harnessRef: kagent-default` (runtime + налаштування Substrate). Harness не вбудовується.
- Конвеєр компіляції (observed): Agent → template + harness → revision → ActorTemplate → golden snapshot. `Ready` означає, що golden snapshot існує.

## Кроки
1. Прочитайте [hello.yaml](hello.yaml). Production install: додайте його у свій Platform repo, закомітьте, дайте ArgoCD синхронізувати (шлях `[UNVERIFIED]`). Fallback або Simple install: `kubectl apply -f hello.yaml`
2. Чекайте: `kubectl get agent hello -n kagent -w` до `Ready`.
3. Чат з CLI: `./chat.sh` (session create, потім два `agent invoke`). Запишіть надрукований `SESSION_ID`.
4. Чат з UI: `kagent dashboard`, Agents → hello → новий чат.
5. Доведіть, що трафік пройшов через gateway: `kubectl logs -n agentgateway-system deploy/agentgateway-proxy --tail=20` [UNVERIFIED назва deployment].

6. Відкрийте Langfuse на localhost (port-forward, `[UNVERIFIED]`) і знайдіть trace вашого запиту. Вміст prompt і відповіді за замовчуванням захоплюється в Learner environments (ADR-0011). Які spans випромінюють Actor і gateway на цьому pin і чи показується використання токенів — `[UNVERIFIED]` (ADR-0016).

## Очікуваний вивід (inferred)
```
agent.api.kagent.dev/hello created
NAME    ...  READY
hello   ...  True
SESSION_ID=<uuid>
I'm the Day 1 hello agent... (two sentences)
```

## Checkpoint
Агент відповідає в CLI, рядок у логах gateway (або лічильник запитів) доводить, що виклик пройшов через gateway, **і** trace видно в Langfuse (кластер Simple install: Langfuse немає, trace пропустіть).

## Fallback (gateway не працює)
Змініть `ModelConfig`: приберіть `baseUrl`, додайте `apiKeySecret` із Secret, створеним з `OPENAI_API_KEY` (`kubectl create secret generic openai -n kagent --from-literal=OPENAI_API_KEY="$OPENAI_API_KEY"`; назви полів secret [UNVERIFIED]; порівняйте з `default-model-config`). Або просто вкажіть `modelConfig.name: default-model-config` в Agent.

## Усунення проблем
| Симптом | Рішення |
|---|---|
| Agent ніколи не `Ready` | `kubectl describe agent hello -n kagent`: умови `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`; чи існує `kagent-default`? |
| Виклик моделі по таймауту | Substrate будує per-actor egress allowlist з хоста `baseUrl`; IP не підтримуються. Перевірте DNS-ім'я Service; [UNVERIFIED], що cluster-local імена проходять |
| 404 від gateway | `baseUrl` має закінчуватись на `/v1`; клієнт додає `/chat/completions` |
| `session create` не друкує ID | Запустіть з `--output-format json` і прочитайте `.session.id` (inferred з proto) |

## Докази
| Пункт | Статус |
|---|---|
| `Agent`, `harnessRef`, `ModelConfig.openAI.baseUrl/apiFormat` | observed (docs v1.0.1 + `modelconfig_types.go`) |
| CLI: `agent session create --agent`, `agent invoke --session --task --stream` | observed (`session/lifecycle.go`, `invoke.go`) |
| Sandbox цього WorkerPool — gVisor | [UNVERIFIED] (upstream kind default `KIND_SANDBOX_CLASS=gvisor`) |
| Актор досягає Service gateway | [UNVERIFIED] |
| Шлях OTel Collector до Langfuse, вміст trace | [UNVERIFIED] (ADR-0006, 0011) |
| Запуск | не запускалось: UNTESTED |
