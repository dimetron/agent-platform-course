# L1.6 — Той самий агент на ADK Go

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

Pins: kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль: без змін, необов'язкова.** Це останній пункт Day 1, і жоден пізніший Day від неї не залежить. Їй потрібен лише доступний gateway: gateway вашої Platform через port-forward або standalone gateway з L1.3 Частина A. Код використовує ADK Go `v2.9.1` — версію курсу для власного ADK-коду; kagent v1.0.1 лінкує `v2.6.0` для свого керованого harness.

## Мета
Написати hello-агента кодом на ADK Go (`google.golang.org/adk/v2 v2.9.1`, Go `1.27.5`), спрямованого на gateway. Та сама форма, що в L1.4: модель, prompt, один tool, без ключа провайдера в процесі.

## Навіщо
YAML `Agent` покриває типовий випадок. Коли потрібен код (власні tools, workflow-графи, свій runtime), використовують ADK Go, а на Day 2 запускають його як `byo` Harness. На Go ADK також побудований власний runtime kagent (`kagent.runtime=adk-go`).

## Кроки
1. Прочитайте [main.go](main.go) і [go.mod](go.mod).
2. Завантажте залежності: `go mod tidy` (потрібна мережа; створює `go.sum`).
3. Зробіть gateway досяжним:
   - Standalone (L1.3 A): `export OPENAI_BASE_URL=http://localhost:4000/v1`
   - Kubernetes (L1.3 B): `kubectl -n agentgateway-system port-forward svc/agentgateway-proxy 8090:80 &`, потім `export OPENAI_BASE_URL=http://localhost:8090/v1`
4. Запуск: `go run . console` і спитайте «Tell me about the cluster named kagent».
5. Порівняйте: що YAML `Agent` дав такого, чого немає в цьому коді (Session, snapshot, sandbox)?

## Очікуваний вивід
Інтерактивна консоль; модель викликає `describe_cluster` і відповідає однорядковим підсумком.

## Checkpoint
Консоль відповідає з використанням виводу tool `describe_cluster`, а лог gateway (або факт, що у вас немає ключа) підтверджує запит.

## Усунення проблем
| Симптом | Рішення |
|---|---|
| `set OPENAI_BASE_URL...` | Експортуйте (крок 3) |
| `go: ... requires go >= 1.26.6` | Оновіть Go; `GOTOOLCHAIN` може завантажити потрібну |
| Відсутні записи go.sum | `go mod tidy` |
| 401 | У gateway немає ключа: перевірте L1.3 |
