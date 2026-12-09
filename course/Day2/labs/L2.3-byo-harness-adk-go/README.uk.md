# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Запущено на Platform 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`, один прогін, одна машина; нотатка про прогін):** кроки 3-6 частини A і tool та guard з частини B спрацювали після двох виправлень файлів лаби (ім'я registry, яке atelet може завантажити; `EgressPolicy` для gateway). Ключ `last_namespace` і agent-runtime spans **не** спостерігались; MCP (B1) — дизайн. Код частини B додано 2026-12-07.
> — kagent v1.0.1 / agentgateway v1.8.1 (оновлено 2026-11-27). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Що запускалось: `go build` і `go vet` для `main.go` у scratch-копії (Go 1.27.4, 2026-11-15), `observed locally`. 2026-12-07 на Platform (`observed 2026-12-07, kind platform, macOS arm64`): збірка і push image, apply, Agent `Ready`, Session, чат, tool, guard, suspend і resume, durable session. **Не запускалось:** кластер з нуля (цей був оновлений), Linux і amd64, `DEMO_TOOLS=off`, сам ключ `last_namespace`, agent-runtime spans, MCP.

## Goal

Написати цикл самому (Go ADK агент), запакувати як image, закріпити digest і запустити як kagent `Harness` з `byo: {}`. Наприкінці ви вмієте сформулювати контракт `byo` і сказати, що дає платформа (`app.New`), а що ваше (цикл).

## The `byo` contract

| Item | Detail |
|---|---|
| Image | явний `workload.image`, закріплений `@sha256:<64 hex>`; патерн CRD відхиляє теги |
| Command | явний непорожній `workload.command`; `args` опційні |
| Bootstrap | компілятор кладе незмінний bundle у PostgreSQL; runtime забирає його через `KAGENT_BOOTSTRAP_JSON` і пише `/config` (`config.MaterializeFromBootstrap(ctx, "/config")`). Замінює `MaterializeFromEnv` з alpha14 |
| Config format | `/config/config.json` — ProtoJSON `ADKConfig` `{runtime, agent}`; корінь BYO може не мати моделі; image має реалізувати поля, які використовує |
| A2A | private A2A на `runtime.port` (80); Go-image отримує сервер, обгортку TaskStore і `/readyz` від `app.New` |
| TaskStore | tasks створюються й завершуються через `runtime.control_plane_url`; upstream A2A-сервера лише з in-memory store **недостатньо** |
| Version match | "Bootstrap requires matching controller and runtime images": збирайте проти **того самого** kagent, що й controller |
| Egress | endpoints — повні DNS-імена; виклики моделі потребують дозволеного origin: BYO image не має ModelConfig, тож gateway дозволяють через `EgressPolicy` (`observed 2026-12-07`) |
| Env | `Harness.spec.env` лише літерали; secret-backed env у v1.0.1 немає |

## Files

| File | Purpose |
|---|---|
| `main.go` | агент: bootstrap → `llmagent` над OpenAI-сумісним endpoint → executor `adka2a` → `app.New` |
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.9.0`, `a2a-go/v2 v2.8.0` (піднято з `v2.7.0` kagent через ADK v2.9.0), `replace` на checkout kagent v1.0.1 |
| `Dockerfile` | два етапи, обидва base images закріплені digest |
| `build-push.sh` | `docker buildx build --push` у `REGISTRY` (типово `localhost:5001`), друкує `IMAGE_REF=<PULL_REGISTRY>/...@sha256:...`; `PULL_REGISTRY` — ім'я, з якого завантажує atelet (див. крок 3) |
| `harness-and-agent.yaml` | Harness `adk-go-byo` + Agent `adk-go-byo` + `EgressPolicy` для gateway (image навмисно placeholder) |
| `apply.sh` | підставляє placeholders, застосовує, чекає Ready; необов'язкові `AGENT_NAME`, `MODEL_NAME` (типово `gpt-oss:120b`), `GATEWAY_URL`, `NS`, `WAIT` |

### Version note

Facts note називає ADK Go `v2.5.0` тим, "що лінкує kagent". У kagent v1.0.1 `go/go.mod` насправді вимагає `google.golang.org/adk/v2 v2.6.0` і `a2a-go/v2 v2.7.0`. Їх лінкує керований harness kagent. Код лаби перейшов на ADK Go `v2.9.0` 2026-12-07 (`observed locally`: збирається й проходить vet проти checkout v1.0.1; Go `>= 1.26.10`); чи образ, зібраний так, працює з controller v1.0.1,. Старий текст: оскільки `go.mod` робить `replace` `kagent/go` на checkout, minimal version selection у Go підніме ADK Go до `v2.6.0`, навіть якщо написати `v2.5.0` (самостійна L2.4 лишається на `v2.5.0`, який теж компілюється). Використовуйте версію, яку має ваш тег kagent; змішування не підтримується.

## Steps

### 1. Get the kagent source at the tag you run

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
```

### 2. Read the code, then compile it

Спершу прочитайте `main.go` зверху донизу. Чотири пронумеровані коментарі позначають чотири завдання: bootstrap, **ваш loop**, sessions, `app.New`.

```bash
ln -s "$KAGENT_SRC" ../_kagent          # go.mod: replace github.com/kagent-dev/kagent/go => ../_kagent/go
go build -o /dev/null . && go vet .
```

**Observed locally (scratch-копія, 2026-11-15):** обидві команди завершуються з кодом 0 без виводу. Це доводить, що код компілюється проти kagent v1.0.1 і ADK Go v2.9.0 (2026-12-07; v2.6.0 2026-11-15). Про поведінку це не доводить нічого.

### 3. Build and push; read the digest

```bash
./build-push.sh
```

**Expected:** скрипт перевіряє, що checkout на `v1.0.1`, збирає під архітектуру вузла, пушить `localhost:5001/day2-adk-byo:l2-3` і друкує

```text
IMAGE_REF=localhost:5001/day2-adk-byo@sha256:<64 hex>
```

Експортуйте: `export IMAGE_REF=localhost:5001/day2-adk-byo@sha256:...`. Тег — лише handle для push; Harness отримує digest. `localhost:5001` резолвиться всередині вузлів kind, коли існують registry і mirror `hosts.toml` для containerd, як їх налаштовує власний `setup-kind.sh` kagent.

**Оновлення 2026-12-07.** Образ `byo` з іншої лабораторної, harness workflow Дня 4 (`course/harness/workflow-agent/`, зібраний на ADK Go `v2.9.0`), запустили на Platform зі stock controller kagent `v1.0.1`: Agent `Ready=True`, Session, три ходи чату, suspend і resume (нотатка про прогін). **Сама L2.3 запустилась пізніше того ж дня, нижче.** Як той образ дійшов до atelet: у Platform немає registry, а Substrate atelet завантажує образ сам, усередині власного pod, а не через containerd вузла. Проти lab registry (`registry:2` у namespace `lab-registry`) спробували три імені образу: `localhost:30500/...` не працює (`localhost` це pod atelet: `connection refused`), `registry.lab-registry.svc.cluster.local[:5000]/...` не працює (atelet говорить звичайним http лише з `localhost` і адресами RFC 1918: `server gave HTTP response to HTTPS client` або зависання на 30 с на порту 443), а **ClusterIP** Service (`10.96.43.37/...@sha256:...`) працює. Тож `localhost:5001` нижче на Platform у нинішньому вигляді не є робочим іменем образу; використовуйте ім'я з ClusterIP. `build-push.sh` цієї лаби тепер має ту саму змінну `PULL_REGISTRY` (виправлення 2026-12-07).

**Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** `REGISTRY=localhost:30500 PULL_REGISTRY=10.96.43.37 KAGENT_SRC=... ./build-push.sh` з push через `kubectl port-forward -n lab-registry svc/registry 30500:80` тривав близько 50 с для `linux/arm64` і надрукував `IMAGE_REF=10.96.43.37/day2-adk-byo@sha256:9de46a077a0deddd1d5e513e95c1a41023822a0f0933e9295e77d6294ce451a4`. Копія `KAGENT_SRC` не мала git-тега, тож scratch `git init` і `git tag -a v1.0.1` задовольнили перевірку скрипта (клон тега її задовольняє).

### 4. Declare the Harness and Agent

```bash
./apply.sh
```

`apply.sh` відмовляється від посилання без `@sha256:`. Спершу спробуйте сирий файл, щоб побачити відмову CRD:

```bash
kubectl apply -n kagent -f harness-and-agent.yaml     # expected: rejected, image does not match the digest pattern
```

**Expected після `apply.sh`:** Agent стає Ready (golden Actor стартує, `/readyz` відповідає на 8081, snapshot знято; близько хвилини `[inferred]`), а скрипт друкує `latestSuccessfulRevision` і `workloadImage`, що дорівнює вашому `IMAGE_REF`.

**Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** з `AGENT_NAME=l23-adk-go-byo` (скрипт перейменовує Harness, Agent і EgressPolicy) три об'єкти створено; `Accepted`, `ResolvedRefs`, `Compatible` і `EgressPoliciesApplied` були True; `Ready=True` ("ActorTemplate golden snapshot is ready") з'явився через 5 с після apply, це не вимірювання холодного старту; `status.workloadImage` дорівнював `IMAGE_REF`. Сирий файл відхилено, як написано вище (патерн `spec.workload.image`; placeholder origin в `EgressPolicy` теж відхиляється).

**Навіщо `EgressPolicy` (виправлення цієї лаби, 2026-12-07).** `byo` Harness не має ModelConfig, тож ніщо не дає його runtime доступу до origin gateway. Перший чат без політики завершився `agent run failed`, а в логу worker pod було `dial tcp: lookup agentgateway-proxy.agentgateway-system.svc.cluster.local on 169.254.17.1:53: no such host`. `harness-and-agent.yaml` тепер містить `EgressPolicy` (origin `http://agentgateway-proxy.agentgateway-system.svc.cluster.local`) і `Agent.spec.egressPolicyRefs`; `apply.sh` виводить origin із `GATEWAY_URL`. Після застосування та сама Session відповіла без перезапуску.

### 5. Chat (needs the Day 1 gateway)

```bash
kagent agent session create --agent adk-go-byo -n kagent
kagent agent invoke --session <ID> --task "Say hello in one sentence." -n kagent
```

kagent CLI потрібен port-forward до controller (`kubectl port-forward -n kagent svc/kagent-controller 18083:8083`) і `--api-url http://localhost:18083 --gateway-url http://localhost:18083`, як у `course/Day1/labs/e2e/test-day1-install.sh`, розділ 6. **Observed 2026-12-07:** Session створено (стан `RUNTIME_STATE_READY`); "Say hello in one sentence." відповів "Hello!" (`observed 2026-12-07, kind platform, macOS arm64`).

Агент читає `OPENAI_BASE_URL` з `Harness.spec.env` і не має ключа; agentgateway його додає. Якщо `GATEWAY_URL` відрізняється від типового в `apply.sh`, експортуйте його спершу. Без gateway цей крок падає на виклику моделі — це очікувано; перевірка Ready на кроці 4 все одно зараховується.

### 6. Break it on purpose: durable or not?

1. `kagent agent invoke --session <ID> --task "My name is Ada."`
2. Зачекайте, поки хід завершиться і Actor suspend (це робить controller; публічного керування suspend для Session немає), або видаліть worker pod.
3. `kagent agent invoke --session <ID> --task "What is my name?"`

Compiler задає `session_db_url` і для BYO Harness. Якщо його використано, sqlite session store у `/data` (DurableDir) переживає suspend і агент пам'ятає. Якщо ні, `main.go` логує "no session_db_url" і використовує in-memory sessions, а відповідь губиться при заміні. **Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`): durable-випадок.** На "My name is Ada." відповіли, Actor був `ACTOR_STATE_SUSPENDED` у `kubectl ate get actors -a kagent` одразу після відповіді, а "What is my name?" у тій самій Session відповів "Your name is Ada." У логу worker pod є рядок `durable session store` і запити sqlite ADK (`session/database/service.go`); `no session_db_url` не було. Читайте лог контейнера (`kubectl ate logs actor ...` або worker pod): рядок `durable session store` проти `no session_db_url` (stdout Actor потрапляє в лог worker pod: `kubectl logs -n kagent <worker pod>`).

## Checkpoint

- `go build` і `go vet` проходять.
- `IMAGE_REF` закінчується на `@sha256:` і 64 hex-символи.
- Agent `adk-go-byo` `Ready=True`, а `status.workloadImage` дорівнює вашому digest.
- Чат відповідає через gateway (для цього потрібна `EgressPolicy`, крок 4).
- Ви можете відповісти: що `app.New` дає автору BYO і чому версії controller та image мають збігатись?

## Part B (код додано 2026-12-07; tool і guard запущено на Platform 2026-12-07; ключ state не спостерігався; MCP лишається дизайном)

> **Код є для tool, guard і запису state; MCP toolset (B1) — лише дизайн.** Код — `agent.go` у цій теці, на ADK Go `v2.9.0`. `observed locally` 2026-12-07 (Go 1.27.4): збирається й проходить vet проти checkout kagent v1.0.1, а `agent_test.go` проходить зі scripted fake model. На Platform він запустився один раз з `gpt-oss:120b` за gateway (`observed 2026-12-07, kind platform, macOS arm64`; див. B2, B3 і таблицю evidence). Контекст: [Lecture](../../Lecture.uk.md), розділи 5.2, 5.4 і 5.5.

**Мета.** Розширити агента з частини A трьома речами, які вчить блок 5: tool, один guard у callback `before_tool` і State, що має пережити suspend.

**Версія, один раз.** Керований harness kagent v1.0.1 лінкує ADK Go `v2.6.0`; власний ADK-код цієї лаби використовує `v2.9.0`. Така збірка піднімає `a2a-go/v2` з `v2.7.0` до `v2.8.0` у `go.mod` лаби. Чи образ `byo`, зібраний так, коректно працює з controller v1.0.1 під час виконання, `observed` 2026-12-07 для іншого образу (harness workflow Дня 4) і для образу цієї лаби (кроки 3-6 частини A).

### Що робить код (`agent.go`)

| Piece | Name in the code | ADK Go API |
|---|---|---|
| function tool | `describe_namespace`, canned-дані, без доступу до кластера | `functiontool.New` |
| запис state | ключ `last_namespace`, ставиться всередині tool | `ctx.State().Set` |
| before-tool guard | `blockNamespaces`: відхиляє `kube-system`, `kagent`, `agentgateway-system`, повертаючи map з `error` | `llmagent.BeforeToolCallback` у `llmagent.Config.BeforeToolCallbacks` |
| перемикач | `DEMO_TOOLS=off` дає простого агента з частини A | `newLoop` |

`main.go` будує агента через `newLoop`. Перезберіть, запуште, прочитайте новий digest, `./apply.sh` (кроки 3 і 4 частини A). Перевірка офлайн: `go test ./...` запускає `TestToolRunsAndWritesState`, `TestBeforeToolRejectsBlockedNamespace` і `TestDemoToolsOffGivesPlainAgent` проти scripted fake model.

### B1. Додати MCP toolset (лише дизайн: коду немає)

У Platform для цієї лаби MCP-сервера немає. З будь-яким Streamable HTTP MCP-сервером, доступним за **повним DNS-іменем**, зміна була б такою:

```go
mcp, _ := mcptoolset.New(mcptoolset.Config{Endpoint: os.Getenv("MCP_URL")}) // MCP_URL: a literal in Harness.spec.env
// llmagent.Config{..., Toolsets: []tool.Toolset{mcp}}
```

Значення env — лише літерали: жодного токена в `Harness.spec.env`. Чи дозволений egress з `byo` image до цього сервера. День 3 ставить цей hop за agentgateway з ідентичністю викликача. **Очікується (дизайн):** список tools моделі показує tools сервера, а виклик — це event виклику, а за ним event відповіді (лекція 5.4).

### B2. Guard

Попросіть агента описати `default`: tool виконується й відповідає canned-підсумком. Попросіть `kube-system`.

**Очікується (збігається з unit-тестом):** tool пропускається, модель отримує `{"error": "namespace ... is blocked by policy ..."}` як відповідь tool і каже вам про це. **Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** у свіжій Session "Describe the namespace default." відповів "The default namespace contains three pods, and all of them are currently Ready." (canned-підсумок "3 pods, all Ready"), а "Describe the namespace kube-system." — "Access to the kube-system namespace is blocked; please choose a different namespace." Те, що tool виконався, читається з відповіді: у stdout Actor немає рядка логу tool і немає spans `execute_tool` (див. таблицю evidence). Не запускалось: `DEMO_TOOLS=off`. Задайте `DEMO_TOOLS=off` у `Harness.spec.env`, і в агента tool взагалі немає.

**Скажіть одним реченням:** guard зупинив модель, а не викликача. Будь-що інше в pod усе ще може робити те, що робить tool. Авторизація — справа gateway (День 3).

### B3. State, що переживає suspend

`describe_namespace` пише `last_namespace`. Два turns в одній Session з suspend Actor між ними (його робить controller на межі task); залогуйте значення або спитайте агента про останній namespace.

**Очікується.** Якщо використано `session_db_url` від компілятора, значення лишається після suspend, бо файл sqlite лежить на `/data`. Якщо в логу контейнера `no session_db_url`, його немає: sessions in-memory. Тип значення після відновлення з sqlite.

**Observed 2026-12-07 (`observed 2026-12-07, kind platform, macOS arm64`):** session store був sqlite (`durable session store` у логу), а Actor suspend-ився між turns (крок 6 вище; кожен turn Session з B2 знову стартував Actor зі snapshot). На "What was the last namespace I asked you to describe?" агент відповів "kube-system". Ця відповідь може йти з історії розмови, тож вона **не** показує, що ключ `last_namespace` пережив suspend: ззовні Actor файл sqlite і State ніхто не читає, а цей прогін іншого способу не шукав.

### Part B checkpoint

- `go test ./...` проходить; заблокований namespace отримує map з помилкою, дозволений — підсумок.
- Ви можете сказати, чому guard не є авторизацією.
- Ви знаєте, чи session store був durable (рядок логу) і, чесно, що сам ключ `last_namespace` ззовні Actor прочитати не можна.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `go: ... requires go >= 1.27.5` | оновіть Go; `go.mod` лаби заявляє 1.27.5 |
| `replace ../_kagent/go: no such file` | немає symlink з кроку 2 |
| `buildx` не знаходить контекст `kagent` | запускайте `build-push.sh`, а не голий `docker build`; він передає `--build-context kagent=...` |
| Apply відхилено: патерн image | використано тег; використайте digest |
| Apply відхилено: `BYO harnesses must specify workload.command` | відсутній `command` |
| `ImagePullBackOff` або Agent не Ready | atelet не може завантажити це ім'я образу: `localhost:...` це pod atelet, ім'я `*.svc.cluster.local` пробується лише через https; використайте ClusterIP Service registry (див. примітку «Оновлення 2026-12-07» після кроку 1 збірки; у Platform registry немає); невідповідність архітектури (`PLATFORM=linux/arm64\ | amd64`) |
| Agent не Ready, помилка bootstrap у логах | версії image і controller різні, або origin control-plane не дозволений golden egress |
| Виклик моделі падає, у логу worker `lookup agentgateway-proxy... no such host` | немає egress-дозволу на origin gateway: `byo` Harness не має ModelConfig; застосуйте `EgressPolicy` і `egressPolicyRefs` із `harness-and-agent.yaml` (`observed 2026-12-07`) |
| Виклик моделі падає, інакше | URL gateway |
| `Compatible=False` | image не digest-pinned або не резолвиться |
