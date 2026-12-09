# L2.2 A custom Harness and a shared AgentTemplate; sessions pinned to revisions

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> — kagent v1.0.1 / agentgateway v1.8.1 (оновлено 2026-11-27). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).

## Goal

1. Створити **Harness** (належить платформі: runtime kagent з compaction, власний WorkerPool).
2. Створити один **AgentTemplate** (належить автору: поведінка) і використати його у **двох Agents**.
3. Відредагувати template і довести, що наявні **Sessions лишаються pinned** до revision, на якій створені, а нові Sessions отримують нову.

## Prerequisites

Стартовий стан Дня 2; `jq`; kagent CLI. `default-model-config` має працювати (Responses API для `gpt-5-mini` на Platform).

## Files

| File | What it is |
|---|---|
| `create-workerpool.sh` | копіює `kagent-default` у другий pool `day2-pool` |
| `harness-day2.yaml` | `Harness` `day2-kagent`: `kagent.compaction`, власний `workerPoolRef` |
| `agenttemplate.yaml` | `AgentTemplate` `support-persona` (prompt завершує відповіді `[v1]`) |
| `agents.yaml` | Agents `support-a` і `support-b`, обидва `template.ref: support-persona` |
| `pin-revisions.sh` | редагує template, порівнює revisions Agents і `preparedRevision` Sessions |

Увесь YAML строго декодується в Go-типи kagent v1.0.1 (`observed locally`, 2026-11-15, scratch-тест). CEL-правила й admission **не** перевірялись.

## Steps

### 1. A second WorkerPool

```bash
./create-workerpool.sh
```

**Expected:** `kubectl get workerpools.ate.dev -n kagent` показує `kagent-default` і `day2-pool`. WorkerPool — ємність платформи, а не властивість Agent; Harness вказує на нього за іменем. Чи другий pool планує без додаткового налаштування оператора.

### 2. The Harness

```bash
kubectl apply -f harness-day2.yaml
kubectl get harness day2-kagent -n kagent -o yaml | sed -n '/^spec:/,$p'
```

У v1.0.1 Harness **не має status**: готовність видно на кожному Agent, що його використовує. Compaction потребує принаймні однієї стратегії; `compactionInterval: 3` підсумовує кожні три завершені виклики користувача. CRD відхиляє `tokenThreshold` без `eventRetentionSize` і `overlapSize` без `compactionInterval`.

Memory (`kagent.memory.modelConfigRef`, embedding ModelConfig) у файлі закоментовано. Вбудований PostgreSQL не має pgvector (facts note), тож memory на лабораторній БД. Пробуйте лише з власною БД.

### 3. Template and two Agents

```bash
kubectl apply -f agenttemplate.yaml -f agents.yaml
kubectl wait --for=condition=Ready agent/support-a agent/support-b -n kagent --timeout=420s
```

Кожен Agent отримує **власні** revision, ActorTemplate і golden snapshot, хоча template спільний (Agent їх поєднує). Порівняйте:

```bash
for a in support-a support-b; do
  kubectl get agent $a -n kagent -o jsonpath="$a {.status.latestSuccessfulRevision}{\"\n\"}"
done
```

**Expected:** два Ready Agents, два ID revision (можуть відрізнятись, бо ідентичність Agent входить у revision `[inferred]`).

### 4. Edit the template; watch the pins

```bash
./pin-revisions.sh
```

Скрипт створює Session S1 на `support-a`, змінює prompt template з `[v1]` на `[v2]`, чекає нової revision на обох Agents, створює S2 і друкує `preparedRevision` для обох Sessions.

**Expected (форма):**

```text
== before the edit
support-a latestSuccessfulRevision: R1
session S1 (...) preparedRevision: R1
== edit the shared AgentTemplate ...
support-a latestSuccessfulRevision: R2
support-b latestSuccessfulRevision: R2'
== S1 is still pinned; a new session S2 gets the new revision
S1 preparedRevision: R1
S2 (...) preparedRevision: R2
```

Далі запитайте обох: `kagent agent invoke --session <S1> --task "say hi" -n kagent` має закінчуватись `[v1]`; S2 — `[v2]`. Модель може ігнорувати маркер; це результат моделі, а не платформи.

### 5. Break it on purpose

Змініть template на хибне посилання, наприклад `modelConfig: {name: does-not-exist}`:

```bash
kubectl patch agenttemplate support-persona -n kagent --type merge -p '{"spec":{"modelConfig":{"name":"does-not-exist"}}}'
kubectl get agent support-a -n kagent -o jsonpath='{.status.latestSuccessfulRevision}{" desired="}{.status.desiredRevision}{"\n"}{range .status.conditions[*]}{.type}={.status} {.reason}{"\n"}{end}'
```

**Expected:** `desiredRevision` порожня, `latestSuccessfulRevision` лишається старою, одна умова failing. Невдала компіляція зберігає попередню успішну revision для **нових** Sessions. Потім поверніть template.

## Checkpoint

- Ви можете показати два Agents з одним `template.ref` і одним `harnessRef`.
- S1 `preparedRevision` != S2 `preparedRevision`, а значення S1 не змінилось після редагування.
- Ви можете пояснити, чому невдале редагування не ламає наявні Sessions.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `harness ... workerPoolRef not found` / Agent `WorkerPoolNotFound` | `day2-pool` відсутній або в іншому namespace; `workerPoolRef` namespace-local |
| Agents не стають Ready на `day2-pool` | — |
| Compaction відхилено при apply | потрібна принаймні одна стратегія; див. повідомлення CEL |
| `kagent agent session get -o json` не має `.session.preparedRevision` | — |
| Revision не змінилась після patch | controller ще компілює: зачекайте; читайте `observedGeneration` на Agent |
