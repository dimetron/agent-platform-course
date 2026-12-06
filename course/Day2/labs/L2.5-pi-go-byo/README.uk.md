# L2.5 Bonus: pi-go v0.4.0 as a `byo` harness (sketch)

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Статус: НЕ ПЕРЕВІРЕНО (UNTESTED), чернетка 2026-11-15, ескіз, `[UNVERIFIED]`** — kagent v1.0.1 / agentgateway v1.7.0 (стек ADR-0008, accepted 2026-11-27; оновлено 2026-11-27). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Нічого тут не збиралось, не пушилось і не застосовувалось. Це карта для додаткової вправи, а не лаба з оцінкою.

## Goal

Запустити готового агента, якого ви не писали (pi-go, Go coding agent на ADK Go), за контрактом `byo` з L2.3 і заповнити gap checklist: чим сторонній агент відрізняється від контракту?

## Why it is `[UNVERIFIED]`

- pi-go `v0.4.0` як `byo` Harness на kagent v1.0.1 у facts note значиться в розділі "Not checked here".
- Увесь матеріал pi-go у репозиторії (`modules/custom-harness-pi-go/`) писався проти kagent alpha13–rc1. Від alpha17 виклики runtime → controller несуть Substrate Actor JWT; image pi-go, що досі шле старий identity header, імовірно падатиме на викликах TaskStore. Чи v0.4.0 це виправляє — не перевірено. Патч репозиторію: `modules/custom-harness-pi-go/pi-go-taskstore-actor-jwt.patch`.
- pi-go ходить до моделі через власний provider-код; він може використовувати agentgateway (`internal/provider/agentgateway.go`), але може обходити його за замовчуванням. Це важливо для governance (День 3).

## Sketch

1. Прочитайте release notes pi-go `v0.4.0` (https://github.com/dimetron/pi-go/releases/tag/v0.4.0). Знайдіть: команду A2A, auth TaskStore, публікацію image.
2. Зберіть або заберіть image; push у `localhost:5001`; прочитайте digest (як L2.3 крок 3).
3. Відредагуйте `harness-pi-go.yaml`: digest, command. Застосуйте; чекайте Ready Agent.
4. Чат; замініть Actor; подивіться, чи переживає розмова. Власний session store pi-go — `events.jsonl` у `PI_SESSIONS_DIR`; спрямуйте його на `/data/sessions`.
5. Аудит секретів: у `/data` немає токенів.
6. Заповніть checklist.

## Gap checklist (заповніть; кожен рядок починається з `[UNVERIFIED]`)

| Contract item | Pass / fail / unknown | Note |
|---|---|---|
| Digest-pinned image + явна command | | |
| Bootstrap bundle спожито (`/config`) чи проігноровано | | |
| Виклики TaskStore успішні під actor JWT | | |
| `/readyz` на 8081 лише коли A2A слухає | | |
| Стан переживає suspend (на `/data`) | | |
| Трафік моделі йде через agentgateway | | |
| Telemetry звітує `kagent.runtime=byo` | | |
| Egress працює для хоста моделі | | |

## Evidence table

| Claim | Label | Source |
|---|---|---|
| pi-go v0.4.0 — найновіший stable тег | `documented` | PROPOSAL-2026-11-13-crosscutting |
| Контракт `byo` (image, command, bootstrap, TaskStore) | `observed` | docs kagent v1.0.1 |
| pi-go працює під kagent v1.0.1 | `[UNVERIFIED]` | — |
