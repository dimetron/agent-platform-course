# L4.5 — Декларативний агент із CEL: запустити harness курсу, зламати документ, preview `workflowFrom`

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, написано 2026-12-07 для ADR-0020. Нічого в цій лабі не запускали на Platform.** Необов'язкове домашнє, близько 2 год. Harness, який вона використовує, — власний harness курсу в [`course/harness/workflow-agent/`](../../../harness/workflow-agent/README.uk.md); його писали 2026-12-07, і він сам `UNTESTED` на Platform. Приклад документа — `course/harness/workflow-agent/examples/llm-router.yaml` (з `dimetron/kagent@5e0ffea3`, Apache-2.0; атрибуція лежить у тій теці, тож у цій лабі копії немає). Лекція: [День 4, блок 5](../../Lecture.uk.md).

**Мета.** Запустити workflow, записаний як YAML-документ `adk.declarative/v0.2` (CEL для маршрутизації, вузли `llm` для викликів моделі), на stock kagent `v1.0.1` як образ `byo`, навмисно зламати документ і побачити, що додав би шлях через controller (`workflowFrom`, preview).

**Передумови.** L2.3 (Harness `byo`, образ із прив'язкою до digest) і L2.4 (граф workflow на Go). Platform Дня 1 працює; маршрут до моделі через agentgateway (День 3). Docker з buildx, Go, `git`, `kubectl`, CLI `kagent` `v1.0.1`.

## Що правда сьогодні (прочитайте перед стартом)

| Факт | Позначка |
|---|---|
| Формату немає в жодному релізі kagent, зокрема `v1.0.1`. Upstream PR #3673 застарів (stale), #3676 (ядро бібліотеки) закрито 2026-12-06 | `documented` (`research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`, прочитано 2026-12-07) |
| У ADK Go немає ні публічного декларативного loader, ні пакета evaluation | `documented` (та сама нотатка, ADR-0020) |
| Harness курсу вендорить пакет `declarative` з гілки й runtime, похідний від неї, і не потребує змін CRD чи controller на stock `v1.0.1`. Його README повідомляє, що `go build`, `go vet` і `go test` офлайн на ноутбуці пройшли 2026-12-07 | `observed` автором, локально; **автор цієї лаби не перезапускав** |
| Збірка образу, push у registry, розгортання на Platform, чат, `hitl` через UI kagent | не запускалось (так каже README harness) |
| `AgentTemplate.spec.workflowFrom` немає в CRD `v1.0.1`; він є лише в гілці | `observed` (diff гілки) |
| На stock `v1.0.1` хибний документ падає **на старті pod** (читайте лог pod), а не під час reconcile з `Compatible=False` | `documented` (README harness, розділ 1) |

## Part A — офлайн: прочитати, протестувати, зламати документ (45 хв)

1. Прочитайте `course/harness/workflow-agent/README.md`, розділи 1–4 і 9. Прочитайте `examples/llm-router.yaml` (заголовок називає джерело). Намалюйте граф: START, `classify`, `route`, три вузли гілок; позначте правило `routes` за кожною гілкою й ребро, яке бере `DEFAULT`.
2. Запустіть офлайн-тести, як сказано в його розділі 9 (`ln -s "$KAGENT_SRC" _kagent`, потім `go build ./... && go vet ./... && go test ./...`; потрібен checkout kagent `v1.0.1`, без мережі й без ключа; модель — скриптований stub). Очікується: усе проходить. Запишіть вашу версію Go і результат.
3. Зламайте документ. У теці є чотири відхилені документи в `examples/anti/` (`unconditional_cycle`, `converging_routes`, `fan_out_without_gather`, `schema_mismatch`); прочитайте кожен і скажіть, яке правило він порушує. Потім напишіть два власні на копії `llm-router.yaml`: (a) завершіть гілку вузлом `tool`; (b) зробіть два вузли, що працюють паралельно, з однаковим `output_key`. Очікувані повідомлення — у `validate.go` гілки (`observed`): "terminal tool node emits structured output that A2A clients do not display; end the branch with a function node" і "... both write the state key ...; give each its own output_key". Як подати ваш документ тестам чи бінарнику — у README harness (`WORKFLOW_DOCUMENT`); чи потрапляє повідомлення валідатора в лог так, як цитовано, — `[UNVERIFIED]`.

## Part B — запустити як образ `byo` на stock `v1.0.1` (близько 1 год)

Дійте за розділом 6 README harness: зберіть через `./build-push.sh` (він запікає `examples/llm-router.yaml` і друкує `IMAGE_REF=...@sha256:...`), `export IMAGE_REF`, `./apply.sh`, дочекайтеся Ready. Потрібен registry на `localhost:5001`, який припускає й L2.3 (`[UNVERIFIED]`, що Platform його надає).

1. Перевірте рядок у стартовому логу pod `workflow document source=... sha256=...`: цей digest ідентифікує ваш документ.
2. Викличте з десятьма повідомленнями з `../L4.6-langfuse-optimisation-loop/dataset.jsonl`: `kagent agent invoke --session <ID> --task "..." -n kagent`. Очікується для `llm-router`: відповідь класифікатора, потім одна відповідь обробника. Перевірте: на запитання відповідь не довша за три речення; на вигук — одне коротке речення без запитань; нетипова відповідь класифікатора йде на `DEFAULT`.
3. Відкрийте Langfuse (`http://langfuse.localhost:8080`). **2026-12-07 spans runtime агента там не бачили (0 spans, причина невідома)**: що б ви не побачили — це знахідка; запишіть її в таблицю.
4. Зламайте навмисно: запечіть `examples/anti/converging_routes.yaml` і підтвердіть, що pod не стартує з `non-JoinNode fan-in` (README harness, розділ 8).
5. Інші способи доставки документа (env, ConfigMap через instruction Agent) — у README harness, розділ 3; тут вони не обов'язкові.

## Part C — preview: шлях через controller (інструктор, окремий кластер)

`AgentTemplate.spec.workflowFrom` є лише в гілці: ключ ConfigMap, валідується під час reconcile (`Compatible=False`, причина `UnsupportedConfiguration` для хибного документа), доставляється з SHA-256 у provenance ревізії (`documented`). Зберіть controller, CRD і образ `workflow-agent` із коміту `5e0ffea3` на **окремому кластері kind**; змішування controller із гілки та `v1.0.1` порушує «збирати проти того самого kagent, що й controller» (`inferred`). Застосуйте `go/adk/examples/workflow/llm-router/manifests.yaml` із гілки. **Не запускайте `deploy.sh` із гілки**: він жорстко прив'язаний до k3s автора через `ssh k3s` і реєстру `localhost:5001` (`observed`). Не запускалося.

## Докази

| Крок | Результат | Позначка |
|---|---|---|
| A2 офлайн-тести harness | цією лабою не запускались; прогін на ноутбуці автора повідомлено | `observed locally` (README harness) |
| A3 ваші два зламані документи | не запускалось | `UNTESTED` |
| B збірка й push образу | не запускалось | `UNTESTED` |
| B Agent Ready, десять повідомлень розмаршрутизовано | не запускалось | `UNTESTED` |
| B3 spans runtime в Langfuse | не запускалось (2026-12-07 для чату лише через gateway бачили 0) | `[UNVERIFIED]` |
| C `workflowFrom` на окремому кластері | не запускалось | `UNTESTED` |

## Прибирання

Видаліть Agent і Harness (`kubectl delete` того, що створив `apply.sh`); приберіть symlink `_kagent`. Зміни в Platform repo відкотіть через Git. Не редагуйте файли в `course/harness/`.
