# L2.1 Розділи 3-5 книги на Substrate Platform, потім ті самі об'єкти під kagent Agent

> Переклад з `README.md` (англійська, джерело). Технічні терміни, код, команди, шляхи та імена CRD/полів лишаються англійською.
> **Статус: НЕ ПЕРЕВІРЕНО (UNTESTED), оновлено 2026-11-27.** Замінює L2.1 лише з trace від 2026-11-15 (ADR-0017). Стек за ADR-0008: kagent v1.0.1, fork v1.0.1, kind v0.33.0 + node v1.37.0 (fallback v0.31.0 + v1.35.0). English: [README.md](README.md). Індекс: [../README.uk.md](../README.uk.md).
> **Частина A поки не може запускатись: course adapters не побудовані; UNTESTED.** Частині B (скрипти trace у цій папці) потрібна лише Platform.
> Папка зберігає стару назву, бо тут лежать скрипти частини B.

## Goal

1. **Частина A.** Пройти розділи 3-5 книги з її детермінованим агентом проти Substrate, який ваша Platform уже запускає: WorkerPool, ActorTemplate і golden Tag; ємність, router, 503 і request parking; snapshot fidelity (MEMORY fidelity vs VOLUMES fidelity), Suspend, Pause і forks.
2. **Частина B.** Показати ті самі об'єкти Substrate під kagent `Agent`: Agent → `harnessRef` → WorkerPool → SandboxConfig → revision → golden snapshot. Session у kagent працює як один Actor.

## Credit and licence

Частина A — робота `solo-io/substrate-book-src` (https://github.com/solo-io/substrate-book-src), прикладів до книги Christian Posta *Agent Substrate*, ліцензія **Apache-2.0**. Закріплений коміт `e655c83`. Нічого звідти тут не скопійовано. Якщо adapter колись муситиме скопіювати файл, він несе текст ліцензії та NOTICE (ADR-0017).

`Agentic-AI-The-Hard-Way` Michael Levan (https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way) **не має ліцензії**: лише цитування і посилання. Додаткове читання в `isolated-agent-substrate/`: `microvm.md`, `multiplexing.md`, `worker-packing.md`, `cost-comparison.md` (теми, яких немає в книзі). Автор каже, що їх не запускали наскрізно; ми теж не запускали. Не копіюйте шаблон із літеральним API key з `multiplexing.md`.

## Prerequisites

- Стартовий стан Дня 2 ([../README.uk.md](../README.uk.md)): Platform працює; **ви нічого не встановлюєте** (ADR-0001). Snapshots ідуть у спільний S3 store, bucket `ate-snapshots` (ADR-0010).
- `git`, `kubectl`, `jq`, `kubectl-ate`, що звітує fork v1.0.1, credential і access policy до нього (`[UNVERIFIED]` на Platform, встановленій через Argo).
- Частині A також потрібні три demo-образи книги (agent, webapp, source-control), зібрані й запушені за digest. Книга не публікує жодного (`observed`, deep dive 7.1). Де їх публікує курс — не вирішено.

```bash
git clone https://github.com/solo-io/substrate-book-src "$HOME/src/substrate-book-src"
git -C "$HOME/src/substrate-book-src" checkout e655c83
```

**Ніколи не запускайте `scripts/setup-kind.sh`, `scripts/test-lab.sh` чи `tests/verify_chapters.py` проти вашої Platform.** Перший будує другий кластер; інші видаляють pods Worker і патчать ConfigMaps платформи.

## Adapters: не побудовані; UNTESTED

У тому вигляді, в якому книга постачається, вона не працює проти наявного Substrate (`observed`, deep dive, розділ 5). Course adapter має перевизначити таке. Кожне виправлення — `inferred`.

| # | Override | Чому (джерело в книзі, `observed`) |
|---|---|---|
| 1 | `KUBECTL_CONTEXT` має бути входом; прибрати перевірку `startswith("kind-")` | `lib.sh:13-14` присвоює його безумовно |
| 2 | version gate `kubectl-ate` (`v1.0.0` або коміт `563df06...`) збігається з CLI Platform або послаблений; Linux-бінарник для образу webapp | `lib.sh` `ensure_cli`, `Dockerfile` |
| 3 | Lock-файл: вказати lock курсу (поправка ADR-0008) або пропустити перевірки точних digest | `setup-kind.sh`, `verify_chapters.py:149-153` |
| 4 | Значення Platform (у Platform repo, не в adapter): `atenetRouter.ingressAllowedSPIFFEIDs` містить webapp, `atenetRouter.requestParking.budget`, а `ate-api-authentication` приймає токен ServiceAccount webapp | `substrate-values.yaml`, `setup-kind.sh:92-101` |
| 5 | Імена `book-workbench`, `generic-worker`, `repo-workbench`: параметризуйте лише при колізії | `lib.sh:15-19` |
| 6 | Зібрати й запушити три образи за digest | `deploy-example.sh`, `Dockerfile` |
| 7 | Cluster-scoped RBAC (ClusterRole/Binding, Role в `ate-system`) іде в Platform repo | `platform.yaml.tmpl:43-94` |
| 8 | Перевірки розділів 4 і 5 приймають кількість Worker/ємність, ім'я ConfigMap router, перелік S3 і префікс `gs://ate-snapshots/atespaces/book-workbench/` як входи; без патчів ConfigMap (ArgoCD self-heal) | `verify_chapters.py:96-111, 437-441` |
| 9 | Видалення Worker і restart atelet лише на одноразовому Local deploy | `verify_chapters.py:625-630` |
| 10 | Teardown видаляє за іменем те, що створив Platform repo | `teardown-example.sh:31-32` |

Невідомо: чи Substrate, встановлений через Argo, зберігає імена об'єктів, зашиті в скриптах (`deploy/rustfs`, `atenet-router-agentgateway-config`, `ate-client`) `[UNVERIFIED]`; підключення книги до бази використовує `verify-full` і pod certificates, підтримка CNPG `[UNVERIFIED]` (ризик ADR-0005).

## Part A: розділи книги

Агент — «Repo Workbench» з книги: детермінований 7-кроковий автомат ремонту репозиторію, без LLM (`observed`, `README.md` книги). Команди нижче — так, як їх друкує книга (розділ 3, `observed`), або як їх виконує її verifier (розділи 4 і 5, `inferred`). Запускайте їх через adapter, якого ще немає. Рядки виводу — власні checkpoints книги (`documented`), а не наші записи.

### A1. Розділ 3: WorkerPool, ActorTemplate, golden Tag, Actors

```bash
kubectl get workerpools -n book-workbench
kubectl get pods -n book-workbench
kubectl ate get actor-template repo-workbench -a book-workbench
kubectl ate get actors -a book-workbench                  # expect: none
kubectl ate create actor repo-workbench-1 -a book-workbench --template repo-workbench
kubectl ate get actors -a book-workbench ; kubectl ate get workers
kubectl ate suspend actor repo-workbench-1 -a book-workbench --mode sync
kubectl ate get actor repo-workbench-1 -a book-workbench
```

Просувайте агента у веб-UI книги між suspend і resume (`./scripts/open-workbench.sh` пробрасує порт 8080). **Checkpoints (`documented`):** новий Actor — `ACTOR_STATE_SUSPENDED` без призначеного Worker; resume показує крок 0; другий Actor перевикористовує той самий Worker; після suspend і resume крок, transcript і файли не змінились; повтор застарілого кроку відхиляється з HTTP 409.

### A2. Розділ 4: ємність, router, 503 і parking

```bash
kubectl ate resume actor repo-workbench-2 -a book-workbench      # expect: ResourceExhausted
# запит стану Actor 2 через webapp / router книги                 # expect: HTTP 503 після parking budget
kubectl ate suspend actor repo-workbench-1 -a book-workbench --mode sync   # звільняє Worker; запит у parking тепер може пройти
```

**Checkpoints (`documented`):** один запущений Actor (512 MiB у книзі) заповнює Worker (960 Mi у лабі книги); Actor 2 лишається `SUSPENDED`; router відповідає 503 після budget (лаба книги ставить 5 с, типове значення релізу — 60 с). Числа на нашій Platform — `[UNVERIFIED]`, доки не виміряні. **Не для спільної Platform:** крок відновлення книги (видалити pod Worker, побачити `ACTOR_STATE_CRASHED`, `kubectl ate revert actor ...`, `kubectl ate resume actor ...`) і патч budget 30 с. Лише демо інструктора або одноразовий Local deploy.

### A3. Розділ 5: snapshot fidelity, Suspend, Pause, forks

```bash
kubectl ate suspend actor repo-workbench-1 -a book-workbench --mode async   # локальний snapshot зараз, durable-копія в очікуванні
kubectl ate get actor-template repo-workbench -a book-workbench -o json     # копія, preferredFidelity=SNAPSHOT_FIDELITY_VOLUMES, перейменувати на repo-workbench-data
kubectl ate create actor-template -f -                                      # копія з VOLUMES fidelity
kubectl ate create actor repo-workbench-3 --template repo-workbench-data -a book-workbench
kubectl ate create tag step-6-review --actor repo-workbench-1 -a book-workbench
kubectl ate create actor repo-workbench-4 --tag step-6-review -a book-workbench
```

Перелік об'єктів snapshot у bucket `ate-snapshots` — **робота adapter**: книга робить це через `kubectl exec` у `deploy/rustfs`, що не підходить для спільного store. Команди тут немає.

**Checkpoints (`documented`):** snapshot MEMORY fidelity — 12 об'єктів; async suspend лишає локальний snapshot із durable-копією `PENDING`; з VOLUMES fidelity крок скидається в 0, але полагоджений `src/slugify.py` лишається (`DurableDir`); Actor, fork-нутий з Tag `step-6-review`, відновлюється на кроці 6; видалення fork видаляє його snapshot.

**Pause.** Глосарій визначає Pause як операцію локального snapshot на тому самому Worker, а не стан Actor. Книга цього слова не вживає, а команди Pause у fork v1.0.0 ми не знайшли (`[UNVERIFIED]`, конфлікт відкритий). Не запускайте й не демонструйте команду `pause`; спостережувана поведінка — `suspend --mode async`. <!-- pin:evidence -->

### A4. Ті самі об'єкти, погляд kagent

Залиште відкритими Atespace і список Actors та переходьте до частини B. Session у kagent з'явиться як один Actor у тому самому списку (`kubectl ate get actors -A`, `[UNVERIFIED]`).

## Part B: ті самі об'єкти під kagent Agent

Лише читання. Потрібен Agent `assistant`, якщо його немає:

```bash
kubectl apply -f assistant-agent.yaml
kubectl wait --for=condition=Ready agent/assistant -n kagent --timeout=300s
```

Перший Ready займає близько хвилини: контролер компілює revision, застосовує ActorTemplate в ate-api, а golden runtime стартує і знімається в snapshot (`documented` у `configuration-and-compilation.md`; час — `inferred`).

Порівняйте з частиною A: ActorTemplate у книзі має MEMORY fidelity; templates і Sessions у kagent використовують VOLUMES fidelity (`documented`), тож пам'ять процесу не переживає suspend.

### B1. Read the Agent status

```bash
AGENT=assistant NS=kagent ./trace-agent.sh        # all sections, read-only
```

Секція 1 друкує чотири факти `status`, що важливі:

| Field | Meaning (`observed`, `agent_types.go`) |
|---|---|
| `conditions` | `Accepted`, `ResolvedRefs`, `Compatible`, `Ready` і `EgressPoliciesApplied` |
| `desiredRevision` | revision, скомпільована з поточного spec; порожня, коли компіляція провалилась |
| `latestSuccessfulRevision` | revision, яку прив'язують нові Sessions; лишається старою під час pending або failed змін |
| `workloadImage` | digest-pinned runtime image для desired revision |

**Expected (ілюстративно, формат `[UNVERIFIED]`):**

```text
Accepted=True (Accepted)
ResolvedRefs=True (...)
Compatible=True (...)
Ready=True (...)
desiredRevision=<digest-like id>
latestSuccessfulRevision=<same id once the golden snapshot is ready>
workloadImage=ghcr.io/kagent-dev/...@sha256:...
```

### B2. Find the Harness, pool and sandbox class

Той самий скрипт іде від `spec.harnessRef` до Harness, потім від `spec.substrate.workerPoolRef` до WorkerPool, і друкує `status.sandboxClasses[]`. Дайте відповідь:

1. Який варіант runtime обирає Harness (`kagent`, `codex`, `claude` чи `byo`)?
2. Чи є блок `workload`? (У вбудованих Harnesses його пропущено; release image обирає controller.)
3. Який клас sandbox у pool і до якого `SandboxConfig` він резолвиться (`gvisor-default` чи `microvm`)?

### B3. Ask the schemas, not the docs

```bash
./explain.sh        # kubectl explain for agent.status, harness.spec, workerpool.spec ...
```

Використайте `kubectl explain harness.spec.substrate --api-version=api.kagent.dev/v1alpha3`, щоб побачити обов'язкові поля (`workerPoolRef`, `snapshotPolicy.location`). Якщо встановлено й старий API Agent `kagent.dev`, завжди передавайте `--api-version`.

### B4. Look at what Substrate does

```bash
kubectl get pods -n ate-system
AGENT=assistant ./ate-logs.sh ate-controller
AGENT=assistant ./ate-logs.sh ate-api-server
```

Скрипти знаходять імена pods, а не припускають їх. Формати рядків логів — `[UNVERIFIED]`. Шукайте створення ActorTemplate і досягнення golden Actor snapshot у хвилини навколо створення вашого Agent.

### B5. Optional: see Actors and ActorTemplates (`kubectl ate`)

Actors і ActorTemplates **не** CRD: `kubectl get actor` нічого не повертає (`documented`, fork `docs/reference/kubectl-ate.md`). Їх знає лише control plane.

```bash
kubectl ate get atespaces
kubectl ate get actor-templates -A
kubectl ate get actors -A          # golden actors have a UUID name; Session actors are created suspended
kubectl ate get workers
```

Потрібні credential і access policy (`[UNVERIFIED]` на типовому `kagent install`). Якщо повертає `Unauthenticated` чи `PermissionDenied`, пропустіть крок; далі від нього нічого не залежить.

### B6. Create a Session and watch the state

```bash
kagent agent session create --agent assistant -n kagent
kagent agent session list -n kagent
```

За `runtime-and-lifecycle.md` нова Session створює свій Actor **suspended**; він resume, коли приходить перше повідомлення, і знову suspend, коли хід завершено (`documented`). Надішліть одне повідомлення через `kagent agent invoke --session <ID> --task "hi" -n kagent` і знову виконайте `kagent agent session list`. `STATE` має бути на кшталт `READY`; точні рядки — `[UNVERIFIED]`.

## Expected (summary)

- Частина A (коли adapters існуватимуть): checkpoints під A1, A2 і A3.
- Частина B: Agent `Ready=True`, `latestSuccessfulRevision` задано, `workloadImage` — посилання `@sha256:`; Harness `kagent-default` вказує на WorkerPool `kagent-default`, клас `gvisor`, config `gvisor-default`; pods у ate-system Running.

## Checkpoint

Запишіть зі свого кластера по одному рядку:

1. Розділ 3: у якому стані стартує новий Actor і чи має він призначений Worker? `________`
2. Розділ 4: що ви отримуєте для другого Actor, коли Worker заповнений, і що звільняє запит у parking? `________`
3. Розділ 5: після resume що переживає з VOLUMES fidelity, а що ні? `________`
4. `latestSuccessfulRevision` вашого Agent: `________`
5. Digest `workloadImage`: `________`
6. Ім'я WorkerPool і клас sandbox: `________`
7. Який об'єкт покаже помилку, якщо ModelConfig відсутній? (Відповідь: Agent `status.conditions`, причина в `ResolvedRefs`/`Compatible`.)

## Troubleshooting

| Symptom | Likely cause | Check |
|---|---|---|
| `error: the server doesn't have a resource type "workerpools"` | група CRD `ate.dev`, версія `v1` | використайте `workerpools.ate.dev` |
| Agent ніколи не Ready, `desiredRevision` порожня | компіляція не вдалась (немає ModelConfig чи Harness) | conditions і `warnings` у `kubectl get agent -o yaml` |
| `desiredRevision` є, `latestSuccessfulRevision` порожня | golden snapshot ще не готовий | `ate-logs.sh`, `kubectl get pods -n ate-system` |
| `Compatible=False` | обраний image відсутній або не digest-pinned | `workloadImage`, `workload` Harness |
| Умова WorkerPool `Resolved=False` | SandboxConfig відсутній або невідповідність класу | `kubectl get sandboxconfigs.ate.dev` |
| `kubectl ate` unauthenticated | потрібні токен і policy | пропустіть B5 |
| Частина A: будь-яка команда падає на context, іменах чи образах | adapters не побудовані | зупиніться; сьогодні це очікувано |
| Частина A: `kubectl ate` unauthenticated | потрібні токен і policy | `[UNVERIFIED]` на цій Platform |

## Evidence table (заповнити під час dry run)

| Claim | Label | Source | Run result |
|---|---|---|---|
| Команди й checkpoints розділу 3 книги | `observed` (README), `documented` (verifier) | книга `e655c83` `README.md`, `tests/verify_chapters.py:148-259` | `[ ]` |
| Команди й checkpoints розділів 4 і 5 книги | `inferred` (команди), `documented` (assertions) | `verify_chapters.py:262-453` | `[ ]` |
| Книга працює проти наявного Substrate через adapters | `[UNVERIFIED]`; «як є» не працює | deep dive, розділ 5 | `[ ]` |
| Snapshots потрапляють у bucket `ate-snapshots` спільного store | `[UNVERIFIED]` | ADR-0010 | `[ ]` |
| Порядок конвеєра Agent → compiler → WorkerPool class → revision → ActorTemplate → bundle → golden snapshot → latest | `observed` (docs) | `configuration-and-compilation.md` | `[ ]` |
| Поля status Agent існують з такими іменами | `observed` (types) | `agent_types.go` | `[ ]` |
| Actor нової Session створюється suspended | `documented` | `runtime-and-lifecycle.md` | `[ ]` |
| `kubectl ate` працює на Platform, встановленій через Argo | `[UNVERIFIED]` | — | `[ ]` |
