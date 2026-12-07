# L1.5 — Спостерігаємо idle suspend і resume

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: UNTESTED (НЕ ПЕРЕВІРЕНО), оновлено 2026-11-27.** Pins (ADR-0008): kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль: без змін.** Змінилась лише інфраструктура під нею: історія розмови тепер живе в CNPG `Cluster` (ADR-0005), а snapshots ідуть у S3 store Platform, bucket `ate-snapshots` (ADR-0010). Цитована нижче документація kagent описує kagent `v1.0.1`; що вона чинна для Platform, встановленої через ArgoCD із зовнішньою базою, — `[UNVERIFIED]`. Для операції Substrate вживайте термін **Suspend**; **Pause** — інша, локальна операція snapshot (GLOSSARY).

## Мета
Побачити, що sandbox сесії призупиняється, коли хід завершено, і відновлюється при наступному повідомленні, та зрозуміти, що виживає: **розмова і durable-дані так, пам'ять процесу ні**.

## Що кажуть docs (observed у v1.0.1 `docs/architecture/runtime-and-lifecycle.md`)
- «Idle» — це межа task-а, а не таймер. Після завершення ходу (terminal або input-required) lifecycle worker призупиняє Actor і записує durable snapshot (`VOLUMES`).
- Session логічно залишається `READY`; Substrate ingress відновлює Actor при наступній взаємодії. Публічних команд suspend/resume для Session немає.
- Історія розмови живе в PostgreSQL (CNPG у Production install, вбудований у Simple install), не в процесі. `sessions.idleTtl` (за замовчуванням 7 днів) видаляє покинуті сесії; це **не** таймер suspend.
- Suspend може відбутись за кілька секунд після відповіді; новий хід, що прийшов раніше, може його скасувати.

## Кроки
1. Візьміть `SESSION_ID` з L1.4. У другому терміналі: `./observe.sh <SESSION_ID>` (read-only).
2. Надішліть: `kagent agent invoke --session <ID> --task "What word did I ask you to remember?" --stream`
3. Після відповіді спостерігайте 30–60 секунд. Занотуйте будь-яку зміну pod-ів чи стану Actor.
4. Зачекайте хвилину і спитайте знову: `... --task "Repeat it, and say what time it is for you."`; занотуйте затримку до першого токена (вартість resume).
5. Подумайте: що прийшло з PostgreSQL (історія) і що було б втрачено, якби агент тримав стан лише у змінній Go?

## Очікуваний вивід (inferred)
Агент відповідає «pelican» після паузи. Спостерігач може показати зміну pod/Actor; стан Session сам по собі лишається `RUNTIME_STATE_READY`. Другий виклик повільніший за перший.

## Checkpoint
Нотатка з 3 рядків: що ви спостерігали після ходу, виміряна затримка resume, один приклад стану, що виживе, і один, що ні.

## Усунення проблем
| Симптом | Рішення |
|---|---|
| У pod-ах нічого не змінюється | Стан Actor може бути не pod-ом; тому лаба — «observe». Спробуйте `kubectl get -A` для CRD Substrate, які знайдете: назви ресурсів [UNVERIFIED] |
| Агент забув «pelican» | Інший session ID або історія не збереглась: запишіть це як знахідку, не приховуйте |
| Дуже швидкий другий виклик | Suspend ще не відбувся; зачекайте довше і повторіть |

## Докази
| Пункт | Статус |
|---|---|
| Auto-suspend на межі task-а, resume через Substrate ingress, Session лишається READY | observed (docs, v1.0.1) |
| Fidelity snapshot `VOLUMES` для idle suspend | observed (docs) |
| «Пам'ять процесу не виживає» | inferred з fidelity snapshot; [UNVERIFIED] експериментом |
| Затримка resume | [UNVERIFIED]: числа не заявляються |
| Як побачити стан Actor через kubectl | [UNVERIFIED] |
| Запуск | не запускалось: UNTESTED |
