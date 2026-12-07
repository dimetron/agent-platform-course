# L2.4 ADK Go workflow graph: routing + parallel + HITL, run locally

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Частину B додано 2026-12-07 (ADR-0020): код LLM node (`CLASSIFIER=llm`); цикл і tool node — дизайн; UNTESTED.** Частина A нижче не змінилась і моделі не потребує.
> **Статус: НЕ ПЕРЕВІРЕНО (UNTESTED), чернетка 2026-11-15** — kagent v1.0.1 / agentgateway v1.8.1 (стек ADR-0008, accepted 2026-11-27; оновлено 2026-11-27). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Без кластера, моделі й мережі під час запуску. Завантаження Go-модулів один раз потребує мережі.
> ADK Go `v2.9.0` від 2026-12-07 (керований harness kagent v1.0.1 лінкує `v2.6.0`; власний код цієї лаби використовує `v2.9.0`). Що запускалось: `go vet`, `go test` (5 тестів) і piped-сесія console у scratch-копії (Go 1.27.4, 2026-11-15), `observed locally`. Це локальний запуск автора, **не** записаний dry run: мітка курсу лишається UNTESTED.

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
go mod tidy          # go.mod pins google.golang.org/adk/v2 v2.9.0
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

## Checkpoint (Part A)

- `go test ./...` проходить; запуск console надрукував `refund issued` після `yes`.
- Ви можете назвати чотири помилки валідатора і два правила, які маєте перевіряти самі.
- Ви можете сказати, чому цей граф ще не працює на керованому harness kagent.

## Part B (UNTESTED, додано 2026-12-07): LLM node замінює `classify`; цикл і tool node лишаються дизайном

> **Код є для LLM node; refinement loop і tool node — лише дизайн.** `main.go` на ADK Go `v2.9.0`. `observed locally` 2026-12-07 (Go 1.27.4): `go test` проходить (5 тестів частини A і 5 нових, що використовують fake model). Проти gateway Platform зі справжньою моделлю **не** запускали: усе UNTESTED (ADR-0020). Контекст: [Lecture](../../Lecture.uk.md), розділи 8.1 і 8.2. Частина A не змінилась, а без `CLASSIFIER` працює офлайн-граф.

**Мета.** Замінити keyword `classify` на LLM node, потім прочитати, як два шаблони, яких немає в частині A (router з LLM-міткою, iterative refinement loop), його розширили б. **Версія:** код лаб курсу використовує ADK Go `v2.9.0`; керований harness kagent v1.0.1 лінкує `v2.6.0`.

**Потрібна модель.** Єдиний крок Дня 2, що її потребує. `CLASSIFIER=llm` будує `openaimodel` на `OPENAI_BASE_URL` (типово gateway Platform, `http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1`) з `MODEL_NAME` (типово `gpt-5-mini`). API-ключ не читається: його додає gateway. З ноутбука цей URL не резолвиться; доступ до gateway (port-forward або вхід `*.localhost:8080`) — `[UNVERIFIED]`.

### B1. Router: LLM node замінює `classify` (код)

```bash
CLASSIFIER=llm OPENAI_BASE_URL=<gateway url> go run . console
```

З `CLASSIFIER=llm` `classify` — це `single_turn` LLM agent node (`llmagent.ModeSingleTurn`, `workflow.NewAgentNode`), зареєстрований у `workflowagent.Config.SubAgents`. Вузол-функція `route_key` (`normalizeKey`) відображає слово моделі на `REFUND`, `BUG` або `OTHER` і ставить `Event.Routes`. **Відповідь не за сценарієм іде в `OTHER`.** Три ребра `StringRoute` і решта графа — з частини A.

**Очікується (дизайн для живого запуску):** входи частини A доходять до тих самих трьох гілок; неоднозначний (`my invoice page crashed`) може відрізнятись між запусками, бо модель — єдина недетермінована частина. **Офлайн (observed locally автором коду лаби):** тести `TestLLMGraphIsValid`, `TestLLMClassifierDrivesTheRoute`, `TestLLMClassifierRefundBranch`, `TestLLMClassifierOffScriptFallsToOther` і `TestNormalizeKey` проходять з fake `model.LLM`.

### B2. Iterative refinement loop на гілці bug (лише дизайн: коду немає)

Замініть `handle_bug` циклом: `draft_reply` (LLM node), потім `review` (LLM node або функція). Якщо `review` каже `REVISE`, **умовне** зворотне ребро повертає до `draft_reply`; на `DONE` або коли лічильник дійшов до 3, другий route веде в `bug_done`, власний термінал.

```go
// review emits Routes = []string{"REVISE"} or {"DONE"}; a counter in State bounds the loop
edges = append(edges,
    workflow.Edge{From: review, To: draft, Route: workflow.StringRoute("REVISE")},
    workflow.Edge{From: review, To: bugDone, Route: workflow.StringRoute("DONE")})
```

Ліміт ваш: рахуйте ітерації в State (`ctx.State()`), віддавайте `DONE` на 3, задайте `NodeConfig.Timeout` на LLM-вузлах. У ADK немає sentinel-помилки для вичерпаного циклу. Від ADK v2.7 запуск ще й обмежений 500 викликами моделі (`RunConfig.MaxLLMCalls`, `ADK_MAX_LLM_CALLS`); не покладайтеся на це як на свій ліміт. **Очікується (дизайн):** валідатор приймає граф, бо зворотне ребро умовне; безумовне відхиляється з `ErrUnconditionalCycle` (частина A, крок 3).

### B3. Необов'язково: tool node (лише дизайн: коду не додавали)

```go
lookup, _ := functiontool.New(functiontool.Config{Name: "lookup_invoice", Description: "Look up an invoice"}, lookupInvoice)
lookupNode, _ := workflow.NewNamedToolNode("lookup_invoice", lookup, workflow.NodeConfig{})
```

**Очікується (дизайн):** вузол виконується без виклику моделі; його вихід — результат tool і стає входом `prepare`.

### Part B checkpoint

- `go test ./...` проходить; з `CLASSIFIER=llm` ті самі три входи доходять до тих самих трьох гілок, а відповідь не за сценарієм іде в `OTHER`.
- Ви можете сказати, чому мітку нормалізують у коді, перш ніж вона стає route.
- Ви можете сказати, у котрому з чотирьох шаблонів вирішує код, модель чи людина.

### Part B evidence

| Claim | Label | Source | Run result |
|---|---|---|---|
| LLM node, `route_key`, fallback: тести проходять з fake model на ADK v2.9.0 | `observed locally` | `go test`, 2026-12-07, Go 1.27.4 | pass (scratch) |
| `NewAgentNode` запускає агента `single_turn` за замовчуванням як вузол графа | `observed` | `workflow/agent_node.go`, `agent/llmagent/llmagent.go` (v2.9.0) | не запускали наживо |
| Живий запуск через gateway Platform класифікує коректно | `[UNVERIFIED]` | немає | `[ ]` |
| Умовне зворотне ребро проходить валідатор; безумовне відхиляється | `observed` (правило), `[UNVERIFIED]` (цей граф, коду немає) | `workflow/validation.go` | `[ ]` |
| `NewNamedToolNode` обгортає function tool | `observed` | `workflow/tool_node.go` (v2.9.0) | коду немає |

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
