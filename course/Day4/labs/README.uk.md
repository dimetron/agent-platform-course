# Лаби Дня 4 — спостережуваність, evals, експлуатація, capstone

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за прийнятими ADR (`docs/adr/`).** Pins (ADR-0008 з поправками): kagent `v1.0.1`, форк Substrate `v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` з вузлом `v1.37.0`; кожен інший компонент — версія з lock-файлу вашого Platform repo. Жодна лаба не має записаного запуску.

**День 4 нічого не встановлює (ADR-0001).** Langfuse (self-hosted, отримує кожен trace, без Langfuse Cloud: ADR-0006), agentevals і один спільний OTel Collector (ADR-0011) працюють з Дня 1, встановлені ArgoCD з вашого Platform repo (ADR-0002). Ці лаби читають їх, налаштовують через pull request, ставлять на них gate і експлуатують.

`platform.sh`, `versions.env`, template-репозиторій, checker-скрипти і CI runner **ще не існують**. Файли в теках лаб від 2026-11-15 (`01-prereqs.sh`, `03-install-langfuse.sh`, `04-install-collector.sh`, `02-secrets.sh`, кроки `kagent install`, `04-uninstall.sh`) писали під старий задум «встановити на Дні 4». Вони **застарілі: не запускайте їх**. Вони лишаються в теці як довідка про те, що має виражати Platform repo, доки лаби не перепишуть (відкритий пункт у `SLIDE-TODO-2026-11-27.md`).

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 4

Production install Дня 1 один раз виконано на цільовому pin (Local deploy, macOS arm64): [DRY-RUN-GA-2026-12-04](../../../research/dry-runs/DRY-RUN-GA-2026-12-04.uk.md). **Жодну лабу Дня 4 не запускали; усі лаби тут лишаються UNTESTED.** Що додає прогін:

- **«На День 4 нічого не встановлюється» поки що неправда.** У Platform repo ([`course/platform/`](../../platform/README.uk.md)) **немає OTel Collector, Langfuse, agentevals і CI runner**. L4.1 і L4.2 нема чого читати і нема на чому ставити gate, доки їх не додано до Platform repo (ADR-0006, 0011, 0015).
- **Lock-файл існує:** `course/platform/platform-lock.json` містить версії та digests чартів, які встановлює ArgoCD. Тренування оновлення (L4.4) — це зміна цього файлу і sync. Жодного підняття версії не запускали. Digests образів у ньому ще немає.
- **Ротація CA має конкретну форму.** Прогін створив сім Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` у `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` в `ate-system`. Job у застосунку `substrate-bootstrap` створює лише те, чого немає, тож ротація була б такою: видалити шість CA Secrets, виконати sync цього Application, перезапустити робочі навантаження Substrate і kagent (`inferred`; не запускали).
- **Substrate уже намагається експортувати телеметрію.** Без Collector `ate-api-server` пише в лог "failed to upload metrics … 127.0.0.1:4317: connection refused" (`observed`). Чарти `substrate` і `substrate-atelet` мають значення `otel.endpoint` для Collector; його встановлення не запускали.
- **Шаблон для перевірок:** `course/Day1/labs/e2e/test-day1-install.sh` пише один рядок ledger на checkpoint і завершується з ненульовим кодом у разі помилки. Лаба з внесенням збоїв (L4.3) та eval gate можуть повторити цю форму.

## Індекс

| Лаба | Що | Час | Тека |
|---|---|---|---|
| L4.1 | Читання й перевірка collector і Langfuse, що працюють; один зв'язаний trace; content capture увімк./вимк. | ~1,5 год | [L4.1-otel-langfuse](L4.1-otel-langfuse/README.md) |
| L4.2 | Eval gate: GitHub Actions на runner у кластері, scores у Langfuse, judge через gateway | ~2 год | [L4.2-agentevals-gate](L4.2-agentevals-gate/README.md) |
| L4.3 | Ін'єкція збоїв і runbook налагодження | ~2 год | [L4.3-fault-injection](L4.3-fault-injection/README.md) |
| L4.4 | Експлуатація: PR з patch bump у lock-файлі, план ротації CA pool, порядок відновлення | ~1,5 год | [L4.4-upgrade-drill](L4.4-upgrade-drill/README.md) |
| L4.2 частина C | Нічний eval як `ScheduledRun` (демо 2b інструктора; для учасника необов'язково) | ~20 хв | [L4.2-agentevals-gate](L4.2-agentevals-gate/README.md) |
| Демо Add-on | Інструктор: Kagent Admin Agent (`admin-mcp`, схвалення запису). Лаби Дня 4 немає; лаба збірки — Add-on. `admin-mcp` у цьому репозиторії ще немає | ~10 хв | `research/proposals/PROPOSAL-kagent-admin-agent.md` |
| Демо | Інструктор: hosted-платформа з Client apps (коротко); необов'язковий relay двох провайдерів | ~5 хв | [demo-a2a-providers](demo-a2a-providers/README.md) |
| Capstone | Ваша власна always-on команда агентів (необов'язково, самостійно, ~8 год) | ~8 год | [CAPSTONE.md](CAPSTONE.md) |

## Передумови

- Platform Днів 1–3, що працює у вашому Learner environment (Local deploy або Codespace), синхронізована ArgoCD з вашого Platform repo. Обидва Learner environments доступні лише на localhost (ADR-0003).
- Інструменти: `kubectl`, `git`, `jq`, `gh` (для токена runner), CLI `argocd` або UI, CLI `kagent` `v1.0.1`.
- Ваш власний ключ API моделі, що лежить у Secret, який Platform уже використовує. Витрати ваші.
- **Ресурси `[UNVERIFIED]`.** Langfuse — найважчий компонент Platform (ADR-0006). День 4 додає CI runner, чия вага в Codespace — `[UNVERIFIED]` (ADR-0015).

## Хронометраж наживо (180 хв)

Повторення 5, телеметрія 35, перерва 10, evals 35 (gate плюс нічний `ScheduledRun`), експлуатація 20, ін'єкція збоїв 30, демо Admin Agent 10, демо Client apps 5, capstone 20, Q&A 10. Повна таблиця в `../Lecture.md`. У bonus pack нічого не перенесено.

## Порядок

L4.1, потім L4.2 (потрібні traces), потім L4.3 (потрібні traces для читання), потім L4.4. Capstone використовує всі чотири. Порядок більше не відповідає послідовності встановлення, бо нічого не встановлюється.

## Skip-ahead

Невдала лаба не має блокувати наступну. За задумом ADR-0001 Platform працює з Дня 1, тож skip-ahead тепер про лабу, а не про встановлення.

| Якщо не вийшло | Зробіть |
|---|---|
| L4.1 (немає trace у Langfuse) | Читайте лог exporter `debug` у collector; L4.2 і L4.3 можуть використати збережений файл trace. |
| L4.2 runner не реєструється | Зробіть офлайн-частину (agentevals `samples/`) і прочитайте workflow; концепція gate та сама. |
| L4.3 fault-конфіг gateway | Ламайте лише через kagent: `missing-key`, хибний digest образу, drill з egress. |
| L4.4 | Зробіть PR з lock-файлом лише як сухий diff; план ротації CA напишіть на папері. |

## Прибирання

Прибирання кожної лаби — у її README. День 4 лишає Platform працювати: відкочуйте тимчасові зміни через Git, не робіть `helm uninstall` компонентів Platform. Вимкніть захоплення вмісту повідомлень, якщо використовували реальні дані (задокументований перемикач «вимкнено» в Platform repo, ключ `[UNVERIFIED]`).

## Правила доказів

Кожне твердження — `documented`, `observed` (прочитано в коді), `inferred` або `[UNVERIFIED]`. Лише записаний датований запуск змінює `UNTESTED` на `TESTED`. Записуйте свої в таблицях доказів.
