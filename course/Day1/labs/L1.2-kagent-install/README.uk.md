# L1.2 — Simple install (`kagent install`): запасний варіант

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: UNTESTED (НЕ ПЕРЕВІРЕНО), оновлено 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль змінилась.** Зміст цієї лаби збережено без змін для нової ролі: це **Simple install** (ADR-0002). Він коротко показується в лекції і є **запасним варіантом, коли sync Production install не вдається** ([L1.1](../L1.1-kind-cluster/README.uk.md)). Для щоденного використання він не застосовується. Він замінює лише kagent, Substrate і його базу (вбудований PostgreSQL, `postgres:18-alpine`, «не для production», ADR-0005). ArgoCD і далі синхронізує всі інші Application (Keycloak, CNPG, S3 store, Collector, Langfuse, agentevals, runner) з того самого Platform repo (ADR-0019). **Не** запускайте його, поки ArgoCD ще синхронізує власні Application kagent і Substrate (`inferred`: дві інсталяції Substrate конфліктуватимуть; `[UNVERIFIED]`).
> Домашнє завдання: перебудувати Production install до Day 3. Підключення kagent до Keycloak з тими самими values на обох шляхах — `[UNVERIFIED]`.

## Мета
Встановити kagent і Substrate однією командою (Simple install) і назвати кожну створену частину.

## Що робить `kagent install` (observed)
CRD, передумови Pod Certificate, вбудований PostgreSQL (`postgres:18-alpine`, не для production), `substrate-atelet`, потім `substrate` у `ate-system`, потім kagent у `kagent`. Також створює WorkerPool, Harness-и `kagent-default`, `codex-default`, `claude-default` і ModelConfig `default-model-config` (`gpt-5-mini`, `openAI.apiFormat: responses`). Звичайний `helm install` чарта kagent **не** ставить Substrate і PostgreSQL: їх надає Production install (Substrate bootstrap-ить ArgoCD, ADR-0009; PostgreSQL — CNPG, ADR-0005).

## Кроки
0. Потрібен кластер kind: запасний кластер L1.1 (вузол `v1.35.0` із gates, `observed` у `kind-config.yaml`) або новий. Чи працює `kagent install` на вузлі `v1.37.0` — `[UNVERIFIED]`. `proxy_arp=1` на кожному вузлі застосовується й тут (ADR-0009, `inferred`).
1. `export OPENAI_API_KEY=...` (лише у вашому shell).
2. Необов'язковий перегляд: `kagent install --dry-run --output-dir ./kagent-install-preview` (каталог не має існувати).
3. Встановлення: `./install.sh` (ставить CLI `v1.0.1`, якщо його немає, потім `kagent install --provider OpenAI`).
4. Перевірка: `./verify.sh`.
5. Відкрийте UI: `kagent dashboard` і знайдіть Agents, Models, Sessions.

## Очікуваний вивід (inferred)
```
--- pods ate-system ---   substrate / atelet pods Running
--- pods kagent ---       kagent-controller, kagent-ui, postgres ... Running
--- Harnesses ---         kagent-default  codex-default  claude-default
--- default-model-config ---   gpt-5-mini  responses
```

## Checkpoint
Скріншот або вивід `./verify.sh`: обидва namespace існують, WorkerPool у списку, три Harness-и і `default-model-config` на місці, UI відкривається.

## Усунення проблем
| Симптом | Рішення |
|---|---|
| Інсталяція чекає на pod-и | `kubectl get pods -A`, потім `kubectl describe` для Pending; зазвичай пам'ять або pull образу |
| `kagent: no such flag --provider` | CLI старіший за ціль; перевстановіть `v1.0.1` |
| Зависло посеред інсталяції | `kagent uninstall --delete-worker-pools` або створіть кластер наново |
| Потрібні дані для підтримки | `kagent bug-report` (observed команда) |

## Докази
| Пункт | Статус |
|---|---|
| Послідовність інсталяції та прапорці (`--provider`, `--profile minimal`, `--dry-run`, `--output-dir`, `--skip-database-setup`) | observed (`install.go`, `docs/architecture/installation.md`) |
| Default Harness-и і `default-model-config` | observed (`configuration-and-compilation.md`) |
| `--provider OpenAI` (допустимі значення з `config.proto`); ключ береться зі середовища, назва змінної [UNVERIFIED] (очікується `OPENAI_API_KEY`) | observed / [UNVERIFIED] |
| Інсталяція проходить на kind з 8 ГБ RAM | [UNVERIFIED] |
| Інсталяцію запущено | не запускалось: UNTESTED |
