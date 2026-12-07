# Лаби Дня 2: Substrate internals, власний harness на ADK Go, workflows

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Статус: НЕ ПЕРЕВІРЕНО (UNTESTED), чернетка 2026-11-15, оновлено 2026-11-27** згідно з ADR-0001, 0008, 0010, 0017. Стек за ADR-0008 (accepted): kagent v1.0.1, fork v1.0.1, agentgateway v1.8.1, kind v0.33.0 + node v1.37.0 (fallback kind v0.31.0 + node v1.35.0). `AGENTS.md` досі каже alpha14, доки не написано `PROPOSAL-2026-11-27-ga-pin.md`.
> English: [README.md](README.md). Лекція: [../Lecture.uk.md](../Lecture.uk.md). Слайди: [../slides.html](../slides.html).
> Мітки доказів: `documented`, `observed` (прочитано в коді чи registry), `inferred`, `[UNVERIFIED]`. Нічого тут не запускалось на кластері. Блоки виводу позначені **expected** і не є записами, окрім тих, де сказано "observed locally".

`platform.sh`, `versions.env`, checker-скриптів і CI **не існує**. Нижче вони не викликаються. **Course adapters для розділів книги теж не існують** («не побудовані; UNTESTED», див. L2.1).

## Оновлення 2026-12-07 — частина B у L2.3 і L2.4 (ADR-0020)

[ADR-0020](../../../docs/adr/0020-adk-workflows-thread-days-2-to-4.md) ставить блок ADK у кожен День. Дві лаби отримують **частину B**, описану як **частково код, частково дизайн** (`UNTESTED`): код лаб використовує ADK Go `v2.9.0`, а керований harness kagent v1.0.1 лінкує `v2.6.0`:

- **L2.3 частина B:** код (`agent.go`) для function tool, одного guard `before_tool` і запису state; MCP toolset — дизайн.
- **L2.4 частина B:** код LLM node (`CLASSIFIER=llm`), що замінює `classify`; iterative refinement loop і tool node — дизайн. Це єдиний крок Дня 2, якому для локального запуску потрібна модель.

Частина A обох лаб не змінилась. Фон — розділи 5 і 8 лекції.

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 2

Production install Дня 1 один раз виконано на цільовому pin (Local deploy, macOS arm64): DRY-RUN-GA-2026-12-04. **Жодну лабу Дня 2 не запускали; усі лаби тут лишаються UNTESTED.** Що додає прогін:

- **Platform, на якій працюють ці лаби, тепер існує** як [`course/platform/`](../../platform/README.uk.md): Substrate, дві бази CloudNativePG, kagent із WorkerPool `kagent-default` і Harness `kagent-default`, `codex-default`, `claude-default`, а також gateway. Namespaces: `kagent`, `ate-system`, `podcertificate-controller-system`.
- **Умови Agent, як їх бачили** на тестовому Agent: `Accepted`, `EgressPoliciesApplied`, `ResolvedRefs`, `Compatible`, `Ready`, з повідомленням Ready "ActorTemplate golden snapshot is ready" (19 с на прогрітому кластері). Використовуйте ці назви в L2.1.
- **Погляд Substrate, як його бачили** з `kubectl ate` `v1.0.0`: `get actor-templates -a kagent` і `get actors -a kagent` працюють без токена і друкують попередження, що ви дієте як спільна ідентичність `system:serviceaccount:ate-system:ate-client`. Actor сесії називається `session-<session id>`, а його template — `kagent/<agent>-<revision prefix>`.
- **Suspend швидкий:** нова Session без жодного turn була `ACTOR_STATE_SUSPENDED` через 6 секунд після створення (бачили один раз).
- **Відкрито для лаб `byo` (L2.3, L2.5):** у Platform немає локального реєстру образів. У книзі використано контейнер `kind-registry`; Platform repo його ще не створює.
- **Ще немає в Platform:** Langfuse, тож жоден крок Дня 2 із trace працювати не може.

## Lab index

| Lab | Title | Потрібен кластер | Час | Примітки |
|---|---|---|---|---|
| [L2.1](L2.1-trace-revision/README.uk.md) | **Розділи 3-5 книги** (WorkerPool, ActorTemplate, golden Tag; ємність, router, 503, parking; snapshot fidelity, Suspend, Pause, forks) через adapters, потім ті самі об'єкти під kagent Agent | так | близько 90 хв `[UNVERIFIED]` | замінює старий L2.1 лише з trace (ADR-0017). Частина A **не запускається, доки adapters не побудовані**; частина B (скрипти trace) — запускається |
| [L2.2](L2.2-harness-and-template/README.uk.md) | Custom `Harness` і shared `AgentTemplate`; sessions pinned to revisions | так | 45 хв | авторська лаба курсу, лишається |
| [L2.3](L2.3-byo-harness-adk-go/README.uk.md) | `byo` harness на ADK Go: build, digest-pin, deploy | так + registry | 60-90 хв, плюс частина B (код і дизайн) | авторська, лишається; для чату потрібен gateway з Дня 1; перевірка Ready — ні. **Частина B (додано 2026-12-07, UNTESTED, лише дизайн):** MCP toolset, guard `before_tool`, state сесії |
| [L2.4](L2.4-workflow-graph/README.uk.md) | Граф workflow ADK Go: routing + parallel + HITL, запуск локально. **Preview** | **ні** (частині B для локального запуску потрібна модель) | 30 хв, плюс частина B (код і дизайн) | авторська, лишається; прийнята в межах фіксованого Дня, статус preview. **Частина B (додано 2026-12-07, UNTESTED, лише дизайн):** LLM node замінює `classify`, refinement loop, необов'язковий tool node |
| [L2.5](L2.5-pi-go-byo/README.uk.md) | Bonus: pi-go як `byo` (ескіз) | так | відкрито | авторська, лишається; ескіз `[UNVERIFIED]`, не лаба з оцінкою |

L2.4 частина A і збірка Go в L2.3 працюють без кластера; робіть їх першими, якщо кластер не готовий. Порядок до Дня 3: L2.1, L2.2, L2.3 (частина A, потім прочитати частину B), L2.4 (частина A, потім прочитати частину B). L2.5 за бажанням.

## Day 2 start state (усе вже працює, ADR-0001)

День 2 нічого не встановлює. Стартовий стан — те, що лишив День 1, встановлений через ArgoCD з вашого Platform repo:

| Item | How to check | Source |
|---|---|---|
| Pods Platform Ready: kagent, Substrate (`ate-system`: `ate-api-server`, `ate-controller`, `atelet`, `atenet-router`, `atenet-egress`), agentgateway, спільний S3 store | `kubectl get pods -n ate-system` і `-n kagent` | ADR-0001, ADR-0009 |
| kagent v1.0.1 з fork v1.0.1. Чи ця пара працює на node v1.37.0 — ще не спостерігалось; fallback — kind v0.31.0 + node v1.35.0 з книги | `kubectl get nodes -o wide`, `kagent version` | поправка ADR-0008, `[UNVERIFIED]` |
| Snapshots у спільному S3 store, bucket `ate-snapshots` (RustFS — основний кандидат) | власні інструменти store; команду курсу ще не обрано | ADR-0010, `[UNVERIFIED]` |
| WorkerPool `kagent-default` і Harnesses `kagent-default`, `codex-default`, `claude-default` | `kubectl get workerpools.ate.dev,harnesses -n kagent` | `observed` kagent `configuration-and-compilation.md`; чи Platform, встановлена через Argo, створює ті самі об'єкти — `[UNVERIFIED]` |
| ModelConfig `default-model-config` | `kubectl get modelconfig -n kagent` | `observed` |
| (лише чат L2.3) agentgateway з Дня 1, доступний за повним DNS-іменем | `kubectl get svc -A \| grep agentgateway` | День 1 |
| (L2.1 частина A) `kubectl-ate`, що звітує fork v1.0.1, а також credential і access policy | `kubectl ate --help`, `kubectl ate get atespaces` | `[UNVERIFIED]` на Platform, встановленій через Argo |

**Skip-ahead install у Дні 2 немає.** Якщо checkpoint Дня 1 не пройшов, лагодьте його за checkpoints Дня 1. Старий шлях (клонувати kagent, `setup-kind.sh`, `kagent install`) прибрано, бо він будує другий кластер.

### Книга за посиланням (ADR-0017)

L2.1 використовує `solo-io/substrate-book-src` (https://github.com/solo-io/substrate-book-src), приклади до книги Christian Posta *Agent Substrate*. Ліцензія: **Apache-2.0**. Курс лише посилається і нічого не копіює. Закріплений коміт: `e655c83`. Слухачі клонують її самі, поза цим репозиторієм:

```bash
git clone https://github.com/solo-io/substrate-book-src "$HOME/src/substrate-book-src"
git -C "$HOME/src/substrate-book-src" checkout e655c83
```

Ніколи не запускайте її `scripts/setup-kind.sh`. Деталі, список overrides для adapter і checkpoints — у [L2.1](L2.1-trace-revision/README.uk.md).

## Install: tools for Day 2

| Tool | Навіщо | Check |
|---|---|---|
| Go `1.27.3` або новіший | `go/go.mod` kagent v1.0.1 заявляє `go 1.27.3`; BYO-образ компілюється з ним | `go version` |
| Docker з `buildx` | L2.3 збирає один image і пушить у локальний registry | `docker buildx version` |
| `ko` | опційна альтернатива Docker. **Не потрібен і не використовується в лабах.** Якщо використаєте, все одно треба push у registry і прочитати **digest**, бо `byo` image має бути digest-pinned | `ko version` |
| kubectl / jq / git | інспекція, скрипти, клонування книги (сам kind — День 1; v0.33.0 за ADR-0008) | `kubectl version --client` |
| kagent CLI v1.0.1 | `agent session create`, `agent invoke` (не `install`: День 2 нічого не встановлює) | `kagent version` |
| `kubectl ate` | читати Actors і ActorTemplates (вони не CRD). Збірка з fork: `git clone --depth 1 --branch v1.0.0 https://github.com/kagent-dev/substrate && cd substrate && go install ./cmd/kubectl-ate`. Потрібні credential (`--token-file`) і access policy, див. `docs/guides/authentication.md` форка: `[UNVERIFIED]` на Platform, встановленій через Argo. **Обов'язковий для L2.1 частини A**, в інших лабах опційний | `kubectl ate --help` |

Усі лаби використовують змінні середовища для секретів (`OPENAI_API_KEY`). Жоден файл тут не містить ключа.

### Чому локальний registry, а не `kind load`

`byo` Harness має посилатись на `image@sha256:<digest>`. `kind load docker-image` копіює image у containerd вузла під тегом; manifest digest, потрібний Harness, там не гарантований `[inferred]`. Registry повертає справжній manifest digest при push, який і читає `build-push.sh`. Скрипти припускають registry на `localhost:5001` (kind registry із власного `setup-kind.sh` kagent). **Чи Platform Дня 1 надає цей registry і куди слухачі пушать, не вирішено** (`[UNVERIFIED]`); доки не вирішено, трактуйте L2.3 як build-only. Якщо є лише `kind load`, також трактуйте L2.3 як build-only.

## Cleanup

```bash
kubectl delete -n kagent agent adk-go-byo support-a support-b pi-go --ignore-not-found
kubectl delete -n kagent harness adk-go-byo day2-kagent pi-go --ignore-not-found
kubectl delete -n kagent agenttemplate support-persona --ignore-not-found
kubectl delete -n kagent workerpools.ate.dev day2-pool --ignore-not-found
rm -f course/Day2/labs/_kagent        # only if build-push.sh created the symlink
# Об'єкти книги (L2.1 частина A): власний teardown-example.sh книги не запускається (він припускає свій кластер); teardown adapter не побудовано.
# НЕ видаляйте kind-кластер чи registry: кластер — спільна Platform для Днів 3 і 4.
```

Видалення Harness, на який ще посилаються Agents, лишає ці Agents не Ready; спершу видаляйте Agents (порядок вище).

## Evidence summary for Day 2

| Claim used in the labs | Label | Source |
|---|---|---|
| `Agent` = template + `harnessRef`; Harness не вбудовується | `observed` | kagent v1.0.1 `go/api/v1alpha3/agent_types.go` |
| `byo` потребує digest-pinned `workload.image` і `workload.command` | `observed` | CEL-правила `harness_types.go` |
| Harness не має status; Agent звітує revisions, `workloadImage`, conditions | `observed` | `configuration-and-compilation.md`, `agent_types.go` |
| Substrate: 7 станів Actor (enum); окрему команду Pause не знайдено, але глосарій визначає Pause як операцію локального snapshot: не розв'язано | `observed` (стани), `[UNVERIFIED]` (Pause) | fork v1.0.1 `api/ateapi/v1/ateapi.proto` L880-887; `GLOSSARY.md` |
| Маніфести строго декодуються в Go-типи v1.0.1 | `observed locally` 2026-11-15 | scratch-тест у `$TMPDIR`; CEL-правила й admission **не** перевірялись |
| `go build` / `go vet` L2.3, `go test` і console-запуск L2.4 | `observed locally` 2026-11-15 | scratch-копії, Go 1.27.4, див. кожну лабу |
| Розділи 3-5 книги: об'єкти, команди, checkpoints | `documented` (README і verifier книги, коміт `e655c83`); команди розділів 4 і 5 `inferred` | `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md` |
| Adapters книги | не побудовані; UNTESTED | — |
| Лаби книги проти наявного Substrate «як є» | ні (зашиті кластер, імена, образи, значення Platform) | deep dive, розділ 5, `observed` у коді |
| Частина B у L2.3 і L2.4: кроки й очікувані результати | LLM node, tool, guard і state — код з офлайн-тестами (`observed locally`); цикл, tool node і MCP — дизайн; імена прочитано в коді ADK Go `v2.9.0` і kagent `v1.0.1` | 2026-12-07; без запуску на кластері |
| Усе, що потребує кластера | `[UNVERIFIED]` | кластера в цій сесії не було |
