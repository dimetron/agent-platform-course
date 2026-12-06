# L2.3 A `byo` harness in ADK Go: build, digest-pin, deploy

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Статус: НЕ ПЕРЕВІРЕНО (UNTESTED), чернетка 2026-11-15** — kagent v1.0.1 / agentgateway v1.7.0 (стек ADR-0008, accepted 2026-11-27; оновлено 2026-11-27). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> Що запускалось: `go build` і `go vet` для `main.go` у scratch-копії (Go 1.27.4, 2026-11-15), `observed locally`. Збірка image, push у registry, apply на кластері та кожен чат **не запускались**.

## Goal

Написати цикл самому (Go ADK агент), запакувати як image, закріпити digest і запустити як kagent `Harness` з `byo: {}`. Наприкінці ви вмієте сформулювати контракт `byo` і сказати, що дає платформа (`app.New`), а що ваше (цикл).

## The `byo` contract (`observed`, kagent v1.0.1 `configuration-and-compilation.md`, `go/core/test/byoa2a/main.go`)

| Item | Detail |
|---|---|
| Image | явний `workload.image`, закріплений `@sha256:<64 hex>`; патерн CRD відхиляє теги |
| Command | явний непорожній `workload.command`; `args` опційні |
| Bootstrap | компілятор кладе незмінний bundle у PostgreSQL; runtime забирає його через `KAGENT_BOOTSTRAP_JSON` і пише `/config` (`config.MaterializeFromBootstrap(ctx, "/config")`). Замінює `MaterializeFromEnv` з alpha14 |
| Config format | `/config/config.json` — ProtoJSON `ADKConfig` `{runtime, agent}`; корінь BYO може не мати моделі; image має реалізувати поля, які використовує |
| A2A | private A2A на `runtime.port` (80); Go-image отримує сервер, обгортку TaskStore і `/readyz` від `app.New` |
| TaskStore | tasks створюються й завершуються через `runtime.control_plane_url`; upstream A2A-сервера лише з in-memory store **недостатньо** |
| Version match | "Bootstrap requires matching controller and runtime images": збирайте проти **того самого** kagent, що й controller |
| Egress | endpoints — повні DNS-імена; виклики моделі потребують дозволеного origin, для BYO image `[UNVERIFIED]` |
| Env | `Harness.spec.env` лише літерали; secret-backed env у v1.0.1 немає |

## Files

| File | Purpose |
|---|---|
| `main.go` | агент: bootstrap → `llmagent` над OpenAI-сумісним endpoint → executor `adka2a` → `app.New` |
| `go.mod`, `go.sum` | `google.golang.org/adk/v2 v2.6.0`, `a2a-go/v2 v2.7.0`, `replace` на checkout kagent v1.0.1 |
| `Dockerfile` | два етапи, обидва base images закріплені digest |
| `build-push.sh` | `docker buildx build --push` у `localhost:5001`, друкує `IMAGE_REF=...@sha256:...` |
| `harness-and-agent.yaml` | Harness `adk-go-byo` + Agent `adk-go-byo` (image навмисно placeholder) |
| `apply.sh` | підставляє placeholders, застосовує, чекає Ready |

### Version note

Facts note називає ADK Go `v2.5.0` тим, "що лінкує kagent". У kagent v1.0.1 `go/go.mod` насправді вимагає `google.golang.org/adk/v2 v2.6.0` і `a2a-go/v2 v2.7.0` (`observed` 2026-11-15). Ця лаба використовує їх: оскільки `go.mod` робить `replace` `kagent/go` на checkout, minimal version selection у Go підніме ADK Go до `v2.6.0`, навіть якщо написати `v2.5.0` (самостійна L2.4 лишається на `v2.5.0`, який теж компілюється). Використовуйте версію, яку має ваш тег kagent; змішування не підтримується.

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

**Observed locally (scratch-копія, 2026-11-15):** обидві команди завершуються з кодом 0 без виводу. Це доводить, що код компілюється проти kagent v1.0.1 і ADK Go v2.6.0. Про поведінку це не доводить нічого.

### 3. Build and push; read the digest

```bash
./build-push.sh
```

**Expected:** скрипт перевіряє, що checkout на `v1.0.1`, збирає під архітектуру вузла, пушить `localhost:5001/day2-adk-byo:l2-3` і друкує

```text
IMAGE_REF=localhost:5001/day2-adk-byo@sha256:<64 hex>
```

Експортуйте: `export IMAGE_REF=localhost:5001/day2-adk-byo@sha256:...`. Тег — лише handle для push; Harness отримує digest. `localhost:5001` резолвиться всередині вузлів kind, коли існують registry і mirror `hosts.toml` для containerd, як їх налаштовує власний `setup-kind.sh` kagent (`observed`). **День 2 нічого не встановлює (ADR-0001), а чи Platform Дня 1 надає цей registry — `[UNVERIFIED]`**; якщо ні, ця лаба лишається build-only, доки курс не вирішить, куди пушити `byo`-образи.

### 4. Declare the Harness and Agent

```bash
./apply.sh
```

`apply.sh` відмовляється від посилання без `@sha256:`. Спершу спробуйте сирий файл, щоб побачити відмову CRD:

```bash
kubectl apply -n kagent -f harness-and-agent.yaml     # expected: rejected, image does not match the digest pattern
```

**Expected після `apply.sh`:** Agent стає Ready (golden Actor стартує, `/readyz` відповідає на 8081, snapshot знято; близько хвилини `[inferred]`), а скрипт друкує `latestSuccessfulRevision` і `workloadImage`, що дорівнює вашому `IMAGE_REF` (`inferred`: поле status задокументоване як "image of the desired compiled revision").

### 5. Chat (needs the Day 1 gateway)

```bash
kagent agent session create --agent adk-go-byo -n kagent
kagent agent invoke --session <ID> --task "Say hello in one sentence." -n kagent
```

Агент читає `OPENAI_BASE_URL` з `Harness.spec.env` і не має ключа; agentgateway його додає. Якщо `GATEWAY_URL` відрізняється від типового в `apply.sh`, експортуйте його спершу. Без gateway цей крок падає на виклику моделі — це очікувано; перевірка Ready на кроці 4 все одно зараховується.

### 6. Break it on purpose: durable or not?

1. `kagent agent invoke --session <ID> --task "My name is Ada."`
2. Зачекайте, поки хід завершиться і Actor suspend (це робить controller; публічного керування suspend для Session немає), або видаліть worker pod.
3. `kagent agent invoke --session <ID> --task "What is my name?"`

Якщо compiler задає `ADKAgentConfig.session_db_url` для BYO Harness, sqlite session store у `/data` (DurableDir) переживає suspend і агент пам'ятає. Якщо ні, `main.go` логує "no session_db_url" і використовує in-memory sessions, а відповідь губиться при заміні. **Який випадок вам трапиться — `[UNVERIFIED]`**; читайте лог контейнера (`kubectl ate logs actor ...` або worker pod): рядок `durable session store` проти `no session_db_url`. Змішування executor ADK з TaskStore kagent, HITL і resume зі snapshot — теж `[UNVERIFIED]`.

## Checkpoint

- `go build` і `go vet` проходять.
- `IMAGE_REF` закінчується на `@sha256:` і 64 hex-символи.
- Agent `adk-go-byo` `Ready=True`, а `status.workloadImage` дорівнює вашому digest.
- Ви можете відповісти: що `app.New` дає автору BYO і чому версії controller та image мають збігатись?

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `go: ... requires go >= 1.27.3` | оновіть Go; kagent v1.0.1 заявляє 1.27.3 |
| `replace ../_kagent/go: no such file` | немає symlink з кроку 2 |
| `buildx` не знаходить контекст `kagent` | запускайте `build-push.sh`, а не голий `docker build`; він передає `--build-context kagent=...` |
| Apply відхилено: патерн image | використано тег; використайте digest |
| Apply відхилено: `BYO harnesses must specify workload.command` | відсутній `command` |
| `ImagePullBackOff` або Agent не Ready | вузол не бачить `localhost:5001`; перевірте, що Platform надає registry і mirror `hosts.toml` (`setup-kind.sh` kagent його пише; Platform може ні); невідповідність архітектури (`PLATFORM=linux/arm64\|amd64`) |
| Agent не Ready, помилка bootstrap у логах | версії image і controller різні, або origin control-plane не дозволений golden egress |
| Виклик моделі падає | URL gateway, або egress до хоста gateway не дозволений для BYO image `[UNVERIFIED]` |
| `Compatible=False` | image не digest-pinned або не резолвиться |

## Evidence table

| Claim | Label | Source | Run result |
|---|---|---|---|
| `main.go` компілюється проти kagent v1.0.1 + ADK Go v2.6.0 | `observed locally` | `go build`, `go vet` 2026-11-15 | pass (scratch) |
| Правила CRD `byo` (digest + command) | `observed` | `harness_types.go` | `[ ]` |
| Digests base images | `observed` | `docker buildx imagetools inspect` 2026-11-15 | `[ ]` перечитайте при перезбірці |
| Image працює, `/readyz`, golden snapshot | `[UNVERIFIED]` | — | `[ ]` |
| Durable sessions для BYO ADK-executor агента | `[UNVERIFIED]` | — | `[ ]` |
| Gateway egress з BYO image | `[UNVERIFIED]` | — | `[ ]` |
