# Демо — два агенти, два провайдери, одна платформа (A2A)

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27.** kagent v1.0.1 / agentgateway v1.7.0 (ADR-0008). **Необов'язкове розширення.** Фінальне демо Дня 4 тепер — hosted-платформа з Client apps (ADR-0007; див. `Lecture.md`, розділ 5); цей relay двох провайдерів лишається як додаток зі списку скорочень, ~10 хв. Обидва провайдери доступні через agentgateway (День 3); агенти працюють на вашій Platform, а їхні traces йдуть у ваш self-hosted Langfuse (ADR-0006).

**Що воно показує.** Одне встановлення kagent запускає агента на OpenAI і агента на Anthropic. Кожен адресується як A2A-endpoint (`/agents/{namespace}/{name}`, `documented`), а в Langfuse два трейси відрізняються за `gen_ai.provider.name`.

**Чого воно не показує.** Делегування агент-до-агента. «Dedicated agent tools» (Agent викликає інший Agent через A2A у власній Session) відкладено в kagent v1.0.1 (`docs/architecture/a2a-subagents.md`); поля `agentRef` немає в API, що віддається. У Go і Python ADK є remote A2A tool, але як налаштувати його з `Agent` — `[UNVERIFIED]`. Policy-enforced cross-Session delegation у списку нереалізованого. Тому демо передає результат через shell.

## Запуск
1. Створіть два Secrets зі змінних оточення (команди — у заголовку [`agents.yaml`](agents.yaml)); `kubectl apply -f agents.yaml`; дочекайтеся `DESIRED == LATEST` в обох агентів.
2. Прокиньте `kagent-controller` на `:8083`; запустіть `./relay.sh`.
3. У Langfuse відкрийте обидва трейси: порівняйте `gen_ai.provider.name`, кількість токенів, тривалість.

## Очікуємо
Дві відповіді (підсумок drafter-а, `PASS`/`FAIL` reviewer-а з причиною) і два трейси. Запасний варіант: покажіть заздалегідь збережений скріншот трейсу і запустіть лише одного агента.

## Прибирання
`kubectl delete -f agents.yaml`; видаліть два Secrets.
