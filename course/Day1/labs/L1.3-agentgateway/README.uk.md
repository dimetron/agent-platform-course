# L1.3 — agentgateway перед OpenAI (gateway Platform)

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: UNTESTED (НЕ ПЕРЕВІРЕНО), оновлено 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль змінилась.** У Production install agentgateway `v1.8.1` — компонент Platform, який ArgoCD ставить із вашого Platform repo (ADR-0002). Тому **Частина B** тепер означає «перевірити те, що встановив ArgoCD». Імперативний `kubernetes/install.sh` на диску — спосіб 2026-11-15 поставити його вручну; для Production install він замінений і лишається лише для запасного кластера Simple install (`inferred`). **Частина A (standalone)** без змін і працює на будь-якій машині з Docker; це побічна вправа. Джерела chart і бінарника лишаються `[UNVERIFIED]`. Правило egress для наступних лаб: жодного `EgressPolicy` з `*`, а `169.254.169.254/32` заблоковано (ADR-0013).

> **Оновлення 2026-12-07.** У gateway Platform уже є один `AgentgatewayBackend` з ім'ям `llm` для провайдера моделі, обраного під час bootstrap (Ollama Cloud, OpenAI, Anthropic, Google AI Studio або OpenRouter; [README Platform](../../../platform/README.uk.md)), і Secret `llm-secret`. У цій лабі замінено: усі місця, де OpenAI названо єдиним провайдером, імена backend і Secret у Частині B (у Platform є `llm` і `llm-secret`, а не `openai-secret`; запасний `kubernetes/install.sh` досі створює `openai-secret`). Читайте «OpenAI» як «провайдер, якого ви обрали». Частина A (standalone) без змін. Решту тексту не переписували.

## Мета
Одне місце, що тримає ключ провайдера й приймає весь model-трафік. Два способи запустити одну ідею: **standalone** (один бінарник і конфіг) та **режим Kubernetes** (Gateway API + `AgentgatewayBackend`).

## Частина A — standalone (потрібен лише ключ)
1. `export OPENAI_API_KEY=...`
2. Отримайте бінарник `v1.7.0`. Обидва шляхи [UNVERIFIED]: (a) asset релізу v1.7.0 на GitHub для вашої ОС/архітектури, (b) образ `cr.agentgateway.dev/agentgateway:v1.7.0` (хост реєстру observed; тег і entrypoint — ні). Вкажіть бінарник у `AGW_BIN`.
3. Прочитайте [standalone/config.yaml](standalone/config.yaml): `llm.port: 4000`, один запис моделі з `provider: openAI` і `apiKey: $OPENAI_API_KEY`.
4. Запуск: `standalone/run-gateway.sh` (написання прапорця [UNVERIFIED]; див. `--help`).
5. У другому терміналі: `standalone/test.sh`. Клієнт **не** надсилає ключ.

Очікуваний вивід (inferred): одне коротке привітання від моделі. Варіант із контейнером (не перевірено): `docker run --rm -p 4000:4000 -e OPENAI_API_KEY -v "$PWD/standalone:/cfg" cr.agentgateway.dev/agentgateway:v1.7.0 -f /cfg/config.yaml`.

## Частина B — режим Kubernetes (gateway Platform; потрібна L1.1)
0. Production install: gateway, Gateway, `AgentgatewayBackend` і `HTTPRoute` приходять із вашого Platform repo. Перевірте їх кроком 2 нижче; звідки береться Secret із ключем провайдера (values-файл чи external secret, ніколи не командний рядок) — `[UNVERIFIED]`. Крок 1 застосовується лише на запасному кластері Simple install, крок 3 — на обох.
1. Лише запасний кластер: `kubernetes/install.sh`: Gateway API CRD, Helm-чарти `agentgateway-crds` і `agentgateway` версії `v1.7.0`, Secret `openai-secret`, потім [kubernetes/gateway.yaml](kubernetes/gateway.yaml) (Gateway + `AgentgatewayBackend` + `HTTPRoute`).
2. `kubectl get gateway,httproute,agentgatewaybackend -n agentgateway-system`
3. `kubernetes/test.sh` (port-forward + curl).

## Checkpoint
`curl` без API-ключа повертає chat completion через gateway (A або B). Покажіть рядок запиту і перший рядок відповіді.

## Усунення проблем
| Симптом | Рішення |
|---|---|
| 401 / "incorrect API key" | Ключ не експортовано в shell gateway (A) або ключ Secret не називається `Authorization` (B) |
| 404 | Шлях має бути `/v1/chat/completions`; маршрут B збігається лише з `/v1/chat/completions` і `/v1/responses` |
| Backend відхилено: невідомий `secretRef` | Фікстура v1.7.0 використовує `policies.auth.key`; див. примітку [UNVERIFIED] у `gateway.yaml` і `kubectl explain agentgatewaybackend.spec.policies.auth` |
| Loopback / link-local відхилено | Breaking change v1.7.0 для dynamic backends; використовуйте DNS-ім'я, не 127.0.0.1 |
| Service `agentgateway-proxy` не знайдено | Ім'я Service припущено рівним імені Gateway; `kubectl get svc -n agentgateway-system` |
| Standalone gateway недоступний з актора в kind | Очікувано: він слухає на вашому хості. Для L1.4 використовуйте частину B |

## Докази
| Пункт | Статус |
|---|---|
| `llm.port`, `llm.models[]`, `provider: openAI`, `params.apiKey: $OPENAI_API_KEY` | observed (`examples/llm-basic/config.yaml` @ v1.7.0) |
| Чарти `agentgateway-crds` / `agentgateway`, види CRD | observed (`controller/install/helm`) |
| `oci://cr.agentgateway.dev/charts/...` версії `v1.7.0` | [UNVERIFIED] |
| Форма `AgentgatewayBackend` + `HTTPRoute` | observed (e2e `aibackend/setup.yaml` @ v1.7.0), поле auth [UNVERIFIED] |
| Версія Gateway API CRD 1.6.0 | [UNVERIFIED] для v1.7.0 |
| Отримання standalone-бінарника і прапорці | [UNVERIFIED] |
| Будь-який запит надіслано | не запускалось: UNTESTED |
