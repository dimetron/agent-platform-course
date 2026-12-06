# L1.6 — Той самий агент на ADK Go

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: UNTESTED (НЕ ПЕРЕВІРЕНО), оновлено 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.7.0` / fork `v1.0.0`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль: без змін, необов'язкова.** Це останній пункт Day 1, і жоден пізніший Day від неї не залежить. Їй потрібен лише доступний gateway: gateway вашої Platform через port-forward або standalone gateway з L1.3 Частина A. Pin у lock-файлі — ADK Go `v2.6.0` (її лінкує kagent v1.0.1, `observed`). Код на диску досі націлений на `v2.5.0` і перейде на `v2.6.0`; `go.mod` ще не змінено.

## Мета
Написати hello-агента кодом на ADK Go (`google.golang.org/adk/v2 v2.5.0`), спрямованого на gateway. Та сама форма, що в L1.4: модель, prompt, один tool, без ключа провайдера в процесі.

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

## Очікуваний вивід (inferred)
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

## Докази
| Пункт | Статус |
|---|---|
| `go build` і `go vet` проходять з ADK Go v2.5.0 | observed 2026-11-15, scratch-модуль, Go 1.27.4. Лише компіляція |
| Програма запускається і викликає tool | [UNVERIFIED]: ніколи не запускалась |
| kagent v1.0.1 лінкує ADK Go **v2.6.0**; останній тег `v2.7.1` | observed / `[UNVERIFIED]` для 2.7: вибір курсу відкритий |
| `openaimodel.NewModel` з `ClientConfig{BaseURL, API}` | observed (скомпільовано) |
