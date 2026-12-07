# workflow-agent: декларативний workflow як `byo` harness на стандартному kagent

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Статус: НЕ ПЕРЕВІРЕНО на Platform (UNTESTED), чернетка 2026-12-07** — kagent v1.0.1, ADK Go v2.9.0, agentgateway v1.8.1 (стек ADR-0008; ADR-0020). English: [README.md](README.md).
> Що запускалось: `go build`, `go vet` і `go test` на ноутбуці, офлайн (розділ 9). Збірка image, push у registry, deploy на Platform, будь-який чат, human-in-the-loop через kagent UI і suspend/resume **не запускались**.

## 1. Що це

Універсальний image, який запускає один документ `adk.declarative/v0.2` **AgentSystem** (YAML: агенти, вузли графа, CEL-маршрути, callbacks) як kagent `Harness` з `byo: {}`. В image немає Go-коду, специфічного для workflow. Ви даєте документ, kagent дає модель, A2A-сервер і сховище сесій, так само як у [L2.3](../../Day2/labs/L2.3-byo-harness-adk-go/README.md).

Це версія курсу для гілки `feat/adk-declarative-workflows` (`dimetron/kagent`, коміт `5e0ffea3`, Apache-2.0): рушій це `go/adk/pkg/declarative` цієї гілки (vendored); runtime це `go/adk/examples/declarative/main.go` цієї гілки, змінений так, що йому **не потрібні ні зміни CRD, ні пропатчений controller**. Компілюється проти `kagent/go` за тегом v1.0.1.

| | Гілка | Цей harness на стандартному kagent v1.0.1 |
|---|---|---|
| Як документ потрапляє в контейнер | ConfigMap, `AgentTemplate.spec.workflowFrom`, controller валідує і доставляє як `agent.workflow` | шлях у env, inline env, ConfigMap через `systemPromptFrom` або вбудований в image (розділ 3) |
| Валідація | при reconcile: некоректний документ ставить `Compatible=False` | **при старті pod**: процес завершується з повідомленням валідатора; читайте лог pod |
| Prompt sources `instruction_from` | `config_map` вбудовує controller; `secret` і `env` обробляються | **лише `env: NAME`** (літерал з `Harness.spec.env`). `config_map` і `secret` відхиляються при завантаженні з `must be resolved by the kagent controller` |
| Документ у provenance ревізії | так, з його SHA-256 | ні. Документ ідентифікує digest вбудованого image; для інших каналів задайте `WORKFLOW_DOCUMENT_SHA256` |
| Мітки автора вузла в chat UI | так (`AuthorMetadataKey`, PR #3675) | ні: у kagent v1.0.1 такої metadata немає (`observed`, `go/api/a2a`); відповіді йдуть окремими artifacts |
| Інструмент `bash` | зареєстрований | лише з `WORKFLOW_ENABLE_BASH=true` |
| Потрібно | controller, CRD та image форку | стандартні controller і CRD v1.0.1 |

## 2. Формат документа в одній таблиці

Авторитетний опис: [`docs/architecture/workflow-agents.md`](https://github.com/dimetron/kagent/blob/5e0ffea3a901ba0325a8c47525772e5237b6d24f/docs/architecture/workflow-agents.md) на закріпленому коміті (`documented`). Валідатор це vendored `internal/declarative/validate.go`; невідомі ключі є помилками.

| Частина | Що ви пишете | Примітки |
|---|---|---|
| Envelope | `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, `agents:` | перший агент є root |
| Класи агентів | `Workflow`, `LlmAgent`, `SequentialAgent`, `ParallelAgent`, `LoopAgent` | `LlmAgent` вимагає `model` та `instruction` |
| Вузли Workflow | `function`, `cel`, `tool`, `llm`, `agent`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl` | `function`, `dynamic` потребують Go, зареєстрованого в image: цей harness **не реєструє жодного**, тож документи тут використовують `cel`, `llm`, `agent`, `join`, `tool` (harness tools, MCP) |
| Edges | `edges: [{from, to, route?}]`, `START`, `DEFAULT` | взаємовиключні routes не мають сходитись на вузлі, що не є join |
| CEL | вузли `cel`: `vars`, `routes` (перший збіг виграє), `output`, `state_delta`; `retry.when`; callbacks `before_model`/`after_model`/`before_tool`/`after_tool` як `when` + `reject`/`accept` | типи перевіряються і вартість обмежується при завантаженні |
| `model:` | будь-яка мітка, наприклад `reviewer` | перетворюється на модель Agent (розділ 4); `stub` це офлайн-модель |
| Tools | harness tools `read_file`, `write_file`, `list_files` (і `bash`, якщо ввімкнено); `mcp_servers` з Streamable HTTP URL | для MCP URL потрібен дозвіл egress `[UNVERIFIED]` |

## 3. Як документ потрапляє всередину (докази)

Що може нести `byo` Harness у kagent v1.0.1 (clone тегу `v1.0.1`, `observed` 2026-12-07):

| Факт | Де |
|---|---|
| `Harness.spec` має рівно `kagent`/`codex`/`claude`/`byo`, `workload` (image, command, args), `env`, `substrate`. **Немає volumes, немає монтування ConfigMap, немає `envFrom`.** | `go/api/v1alpha3/harness_types.go:132-163` |
| `env` це список літералів `name`/`value`, не більше 100; env з Secret "відкладено" | `harness_types.go:154-157`, `runtime_types.go:8-20` |
| Actor має не більше **32** змінних середовища, кожне значення не більше **32 768** символів (перевіряє kagent; сам controller додає близько 9) | `go/core/internal/substrate/actor_template.go:34,100-101,257-258`; `docs/architecture/telemetry.md:160` |
| Єдині volumes actor: `data`, `egress-trust`, `actor-identity` | `actor_template.go:122-126` |
| `AgentTemplate.systemPromptFrom` (ключ ConfigMap у тому ж namespace) резолвиться при reconcile і потрапляє **дослівно** в `ADKAgentConfig.instruction`, якщо `promptTemplate` не задано | `go/core/internal/translator/template.go:29-43`, `compiler.go:292-296`, `adkconfig/builder.go:115` |
| Цей config їде в bootstrap bundle (config разом з agent card: 256 KiB), а не в env | `docs/architecture/configuration-and-compilation.md` "Configuration delivery" |

Отже змонтований файл (дизайн гілки) на стандартному v1.0.1 неможливий. Harness читає документ з першого з наявних джерел (`cmd/workflow-agent/document.go`, з тестами):

| # | Канал | Як | Розмір | Для чого |
|---|---|---|---|---|
| a | шлях до файлу в image: env `WORKFLOW_DOCUMENT=/etc/workflow/examples/<file>.yaml` | image містить усі файли з `examples/` | image | вибір серед вбудованих прикладів без перезбірки |
| b | env `WORKFLOW_DOCUMENT_YAML` | документ inline в `Harness.spec.env` | 32 768 символів на значення з боку kagent; тестова фікстура kagent цитує ліміт Substrate **4096 байт** на значення env `[UNVERIFIED]`, тож тримайте документ малим | крихітний документ |
| c | AgentTemplate `systemPromptFrom` (або `systemPrompt`) | agent instruction містить документ; береться, якщо містить `adk.declarative/` | bundle 256 KiB | **шлях через ConfigMap**: `manifests/agent-from-configmap.yaml`, `DOCUMENT_FILE=... ./apply.sh` |
| d | вбудований в image під час збірки | `--build-arg WORKFLOW_DOCUMENT=<path>`, копіюється в `/etc/workflow/agent-system.yaml` | image | типовий варіант і шлях Day 4: digest ідентифікує документ |

Порядок, перший збіг виграє: `WORKFLOW_DOCUMENT` (файл має існувати), `WORKFLOW_DOCUMENT_YAML`, документ в instruction, вбудований файл. Прозова instruction на кшталт "You are a concise assistant." ігнорується. На кластері не запускалось: твердження, що instruction приходить дослівно, є `observed` лише в коді.

## 4. Моделі та ключі

Кожна мітка `model:` у документі перетворюється на модель `modelConfig` Agent у доставленому config (`default-model-config` у маніфестах, ModelConfig Platform, що йде через gateway): мітка це ім'я, модель обирає Platform. Так робить runtime гілки. Base URL у ModelConfig це agentgateway, тож pod **не має ключа провайдера**, і його немає ні в image, ні в `Harness.spec.env`. Без `modelConfig` в Agent мітки стають іменами моделей OpenAI-сумісної кінцевої точки `OPENAI_BASE_URL` (повне DNS-ім'я, без ключа); якщо змінна не задана, старт завершується помилкою замість виклику api.openai.com. `WORKFLOW_STUB_MODEL=true` відповідає на кожен виклик офлайн-заглушкою.

## 5. Файли

```text
course/harness/workflow-agent/
  go.mod  go.sum            ADK Go v2.9.0, a2a-go v2.8.0; replace kagent/go => ./_kagent/go (v1.0.1 checkout, git-ignored)
  cmd/workflow-agent/       main.go (wiring), document.go (channels), registry.go (models, tools), *_test.go
  internal/declarative/     the vendored engine and its tests (Apache-2.0, see CHANGES.md)
  examples/                 llm-router.yaml, writer-critics.yaml, anti/*.yaml (rejected on purpose)
  manifests/                harness-and-agent.yaml (baked document), agent-from-configmap.yaml (ConfigMap)
  Dockerfile  build-push.sh  apply.sh
  LICENSE  NOTICE  CHANGES.md  README.md  README.uk.md
```

## 6. Збірка і deploy (НЕ ПЕРЕВІРЕНО, жодного разу не запускалось)

Потрібні Platform з Day 1, Docker з buildx і registry на `localhost:5001`, який також припускає L2.3 (`[UNVERIFIED]`, що Platform його надає; див. примітку в L2.3).

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
cd course/harness/workflow-agent
./build-push.sh                                  # bakes examples/llm-router.yaml; prints IMAGE_REF=...@sha256:...
export IMAGE_REF=localhost:5001/workflow-agent@sha256:<64 hex>
./apply.sh                                       # Harness + Agent "workflow-agent"; waits for Ready
```

Інший вбудований документ без перезбірки: розкоментуйте `WORKFLOW_DOCUMENT` у `manifests/harness-and-agent.yaml`. Документ із ConfigMap:

```bash
DOCUMENT_FILE=examples/writer-critics.yaml ./apply.sh      # Agent "workflow-agent-cm"
```

Перевірте, який документ завантажив pod: у стартовому логу є `workflow document source=... sha256=...`.

## 7. Чат (потрібен gateway з Day 1)

```bash
kagent agent session create --agent workflow-agent -n kagent
kagent agent invoke --session <ID> --task "Why is the sky blue?" -n kagent
```

Очікується для `llm-router`: відповідь класифікатора, потім одна відповідь обробника (`answer_question`). Не запускалось. Human-in-the-loop (вузли `hitl`) через kagent UI це `[UNVERIFIED]`: у гілці немає мосту `adk_request_input`.

## 8. Зламайте навмисно

Вбудуйте або доставте `examples/anti/converging_routes.yaml`: pod має не стартувати з `non-JoinNode fan-in`. Чотири документи в `examples/anti/` це форми, які рушій відхиляє; `fan_out_without_gather` відхиляється на першому ході, а не при старті.

## 9. Офлайн-тести та докази

```bash
cd course/harness/workflow-agent
ln -s "$KAGENT_SRC" _kagent                      # once; go.mod replaces kagent/go with it
go build ./... && go vet ./... && go test ./...
```

Мережа і ключ не потрібні: модель це скриптована заглушка. Тести: vendored тести рушія; кожен приклад завантажується і виконує один хід зі скриптованою моделлю з перевіркою **обраного маршруту** (`llm-router`: чотири відповіді класифікатора, три обробники і off-script `DEFAULT`; `writer-critics`: публікація при схваленні, зупинка на ході 5); чотири anti-pattern документи відхиляються; чотири канали доставки та їхній порядок; закріплення digest; prompt sources, які розв'язав би controller; model resolver; kagent executor, що стрімить artifacts.

| Твердження | Мітка | Деталі |
|---|---|---|
| Збирається, проходить vet і всі тести: пакети kagent v1.0.1 + ADK Go v2.9.0 (типово) | `observed locally` | go1.27.4 darwin/arm64, 2026-12-07; потрібен `a2a-go v2.8.0`. Власний `adk/pkg/agent.CreateLLM` kagent **не** компілюється на ADK v2.9.0 (його типи моделей не мають `Capabilities()`), тому harness створює модель через `openaimodel` з ADK (CHANGES.md, пункт 10): лише OpenAI-сумісний ModelConfig |
| Те саме, ADK Go v2.6.0 (запасний варіант, `-tags adk_v26`) | `observed locally` | проходить; без тегу падає `adk29.go:12:44: undefined: adkmodel.Capabilities` |
| Збирається, проходить vet і всі тести: kagent `main` (`ef26b1d`, 2026-12-04) + ADK Go v2.9.0 | `observed locally` | без тегу; `replace` на checkout main, `substrate v1.1.0-alpha1`, перегенерований `go.sum` |
| Image на v2.9.0 працює з controller v1.0.1 | `[UNVERIFIED]` | доведено лише компіляцію; контракт bootstrap, TaskStore і snapshots з цією комбінацією не перевірялись |
| Рушію треба лише прибрати `ParseConfig` | `observed locally` | CHANGES.md, пункти 2-3 |
| Збірка image, push у registry | не запускалось | |
| Deploy на Platform, Agent `Ready`, `workloadImage` дорівнює digest | не запускалось | `kubectl apply --dry-run=server` обох маніфестів проти CRD `kind-platform` (v1.0.1) пройшов із фіктивним digest; сирі файли відхиляються за шаблоном digest, як і задумано |
| Чат, виклик моделі через agentgateway, egress з actor | не запускалось | `[UNVERIFIED]` |
| HITL через kagent UI, suspend/resume зі snapshot | не запускалось | `[UNVERIFIED]` |
| Instruction доходить до runtime дослівно (канал c) | `observed` лише в коді v1.0.1 | жодного разу не запускалось |

Рядки результату (`go1.27.4 darwin/arm64`, 2026-12-07, `observed locally`). Помилок 0 в усіх запусках; кількість тестів виміряно раніше на v2.6.0: 86 верхнього рівня, 219 з підтестами.

```text
# kagent v1.0.1 packages + ADK Go v2.9.0 (default build)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.436s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.762s

# kagent v1.0.1 packages + ADK Go v2.6.0 (go build -tags adk_v26; go.mod: adk v2.6.0, a2a-go v2.7.0)
go build -tags adk_v26 ./...  -> exit 0
go vet -tags adk_v26 ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.420s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.707s

# kagent main ef26b1d + ADK Go v2.9.0 (go.mod replace -> main, substrate v1.1.0-alpha1)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.248s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.450s

# what fails if the harness keeps kagent's agent.CreateLLM on ADK v2.9.0
_kagent/go/adk/pkg/agent/agent.go:479:10: cannot use ... (value of type *models.OpenAIModel) as "google.golang.org/adk/v2/model".LLM
  value in return statement: *models.OpenAIModel does not implement ... (missing method Capabilities)   (same for Mistral, Ollama, Bedrock, Anthropic, SAP AI Core)
```

Запуски з `-tags adk_v26` і проти `main` використали scratch-копії цієї папки з перегенерованим `go.sum`.

## 10. Використання на Day 4 (L4.5)

Шлях `course/harness/workflow-agent`. Учасник збирає image з checkout v1.0.1 (`KAGENT_SRC`, `./build-push.sh`), задає `IMAGE_REF`, запускає `./apply.sh` і спілкується з `workflow-agent`. Щоб запустити **власний** документ: `WORKFLOW_DOCUMENT=path/to/doc.yaml ./build-push.sh` (вбудований, digest змінюється разом з документом) або `DOCUMENT_FILE=doc.yaml ./apply.sh` (ConfigMap, без перезбірки). Спершу офлайн-перевірка: `go test ./...`. У лабораторній скажіть, що гілка не є upstream, шлях controller (`workflowFrom`) це preview, а ця папка `UNTESTED` на Platform.

## 11. Ліцензія

Репозиторій курсу має ліцензію MIT. **Ця папка містить код під Apache-2.0** (vendored рушій і runtime, похідний від нього): див. [LICENSE](LICENSE), [NOTICE](NOTICE) і [CHANGES.md](CHANGES.md). Зберігайте їх разом із кодом, якщо копіюєте його деінде.
