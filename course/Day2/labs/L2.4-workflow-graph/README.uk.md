# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Статус: НЕ ПЕРЕВІРЕНО (UNTESTED), чернетка 2026-11-15** — kagent v1.0.1 / agentgateway v1.7.0 (стек ADR-0008, accepted 2026-11-27; оновлено 2026-11-27). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Без кластера, моделі й мережі під час запуску. Завантаження Go-модулів один раз потребує мережі.
> ADK Go `v2.5.0` на диску: pin у lock-файлі — `v2.6.0` (її лінкує kagent v1.0.1), тож ця самостійна лаба на одну minor-версію позаду і перейде на `v2.6.0` (`go.mod` ще не змінено) (на v2.6.0 теж проходить). Що запускалось: `go vet`, `go test` (5 тестів) і piped-сесія console у scratch-копії (Go 1.27.4, 2026-11-15), `observed locally`. Це локальний запуск автора, **не** записаний dry run: мітка курсу лишається UNTESTED.

> **Preview.** Прийнята в межах фіксованого Дня 2, але позначена як preview: API ADK workflow, правила валідатора і локальний дизайн `adk.declarative/v0.2` ще можуть змінитись. Авторська лаба курсу, незалежна від Platform (без інсталяції, без кластера).

## Goal

Побудувати й запустити малий граф workflow на ADK Go з: routing (`StringRoute`), parallel fan-out і join та кроком human-in-the-loop. Потім зламати граф чотирма способами й прочитати, що каже валідатор.

## Why this is local

Керований harness kagent **не** запускає граф. Він запускає дерево LlmAgent з `ADKConfig`. Щоб розмістити граф на kagent, поставте його як `byo` image (проводка L2.3) або чекайте на harness із підтримкою графів. Декларативний формат `adk.declarative/v0.2` з `demos/harness-adk-go-workflow/` — локальний дизайн, **не** upstream-можливість ADK `[UNVERIFIED]`; ця лаба використовує Go API, що є в `google.golang.org/adk/v2/workflow` від v2.0.0 (`documented`).

## The graph

```mermaid
flowchart LR
  S([START]) --> C[classify]
  C -- REFUND --> P[prepare]
  C -- BUG --> B[handle_bug]
  C -- OTHER --> O[handle_other]
  P --> PO[check_policy]
  P --> HI[check_history]
  PO --> J{{gather: join}}
  HI --> J
  J --> A[approve: HITL]
  A --> F[finish_refund]
```

## Steps

### 1. Run

```bash
go mod tidy          # go.mod pins google.golang.org/adk/v2 v2.5.0 (will move to v2.6.0)
go vet ./... && go test ./...
go run . console
```

На запрошенні введіть `refund for invoice 42`, потім відповідайте на питання `yes`.

**Observed locally (piped stdin, 2026-11-15)** — console друкує запрошення `User ->` і не показує piped-ввід:

```text
User -> 
Agent -> 
Agent -> Approve refund? (policy: refunds under 100 EUR need no manager (request: refund for invoice 42) | history: customer has 0 refunds in 90 days (request: refund for invoice 42)) Answer yes or no.
User -> 
Agent -> refund issued
```

З `no` останній рядок — `refund declined`. З `the app crashed` вивід — `bug queue: the app crashed`; з `hello` — `general queue: hello`. Вихід Join приходить в `approve` як `map[string]any` за іменем попередника (`check_policy`, `check_history`).

Вивід `go test`: `ok  example.invalid/day2-workflow` (observed locally).

### 2. Read the code

| Piece | Code | Rule |
|---|---|---|
| routing | `workflow.NewEmittingFunctionNode` емітить `Event.Routes = []string{...}`; ребро `Route: workflow.StringRoute("REFUND")` | кожна взаємовиключна гілка закінчується **власним** термінальним вузлом |
| parallel | два unconditional ребра `prepare -> check_policy`, `prepare -> check_history` | обидві завжди виконуються |
| join | `workflow.NewJoinNode("gather")` | бар'єр над **усіма** вхідними ребрами; ніколи не routьте в нього умовно |
| HITL | emit `workflow.NewRequestInputEvent(...)` зі свіжим `InterruptID`, повернути `workflow.ErrNodeInterrupted` | відповідь стає входом наступника; для resume потрібні persisted session events |
| host | `workflowagent.New` + `full.NewLauncher()` | launcher дає `console` і web UI |

### 3. Break it: four validator rules

`main_test.go` будує чотири невалідні графи. Прочитайте його, потім спробуйте кожен вручну в `main.go`:

| Mistake | What ADK does | Test |
|---|---|---|
| два unconditional ребра в не-join вузол (`a -> c`, `b -> c`) | відхиляє, `ErrUnsupportedFanIn` ("use a JoinNode to converge branches") | `TestFanInWithoutJoinIsRejected` |
| `a -> b -> a` без route | відхиляє, `ErrUnconditionalCycle`; цикл потребує **умовного** зворотного ребра | `TestUnconditionalLoopIsRejected` |
| agent-вузол з `Mode: ModeTask` | відхиляє; task-агентів використовують як sub-agents chat-координатора або через `RunNode` з function-вузла | `TestTaskModeNodeIsRejected` |
| вузол, недосяжний зі START | відхиляє | `TestUnreachableNodeIsRejected` |

Два правила, які ADK **не** перевіряє (`documented` у doc join-вузла, плюс настанови курсу):

1. **Convergent routes.** Взаємовиключні routed-гілки можуть сходитись у не-join вузол і проходити валідацію ADK (перевірка fan-in рахує лише unconditional ребра). Дизайн harness у `demos/harness-adk-go-workflow/` забороняє це для безпеки; тримайте гілки окремо.
2. **Fan-out without gather.** Fan-out, гілки якого ніколи не зустрічаються в join, лишає кілька термінальних виходів. Чи top-level граф тоді падає, чи звітує лише один — `[UNVERIFIED]`; sub-workflows передають рівно один термінальний вихід (`ErrMultipleOutputs`). Збирайте те, що розгалужуєте.

Умовний routing у join — найгірший: join чекає на попередника, який ніколи не спрацює, і запуск може звітувати успіх із пропущеним наступним (`documented` у design note, тут `[UNVERIFIED]`).

### 4. Extend (homework)

Додайте умовне ребро `LoopBack` з `approve` до `prepare`, коли відповідь `retry`. Потрібен route на вузлі, що вирішує; тримайте його умовним, інакше валідатор відхилить цикл.

## Checkpoint

- `go test ./...` проходить; запуск console надрукував `refund issued` після `yes`.
- Ви можете назвати чотири помилки валідатора і два правила, які маєте перевіряти самі.
- Ви можете сказати, чому цей граф ще не працює на керованому harness kagent.

## Troubleshooting

| Symptom | Cause |
|---|---|
| `go: ... requires go >= 1.27.3` | старий toolchain |
| console показує web URL або виходить | використовуйте `go run . console`; є інші режими launcher |
| текст запрошення з'являється двічі | console друкує запит і pending-стан; очікувано |
| `ErrDuplicateNodeName` | імена вузлів мають бути унікальні; ім'я agent-вузла — ім'я агента |
| після HITL запуск починається знову | console launcher тримає стан сесії в пам'яті; перезапуск губить призупинений запуск |

## Evidence table

| Claim | Label | Source | Run result |
|---|---|---|---|
| Типи вузлів і routes існують у `workflow` від v2.0.0 | `documented` | `demos/harness-adk-go-workflow/DESIGN.md`, дерево adk-go | — |
| Чотири правила валідатора відхиляють як описано | `observed locally` | `go test`, ADK Go v2.5.0 (також v2.6.0), 2026-11-15 | pass (scratch) |
| Запуск console: route, fan-out, join, HITL, reply | `observed locally` | piped console, 2026-11-15 | як вище |
| Convergent routes проходять валідацію ADK | `documented` | `workflow/validation.go` `validateFanIn` (v2.5.0) | `[ ]` |
| Поведінка fan-out без gather на top-level | `[UNVERIFIED]` | — | `[ ]` |
| Керований harness kagent не запускає граф | `documented` | `configuration-and-compilation.md` (harness kagent компілює `ADKConfig`) | — |
