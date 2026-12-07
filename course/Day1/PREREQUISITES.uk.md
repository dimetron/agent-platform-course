# День 1 — передумови: що встановити до першого заняття

> Переклад з `PREREQUISITES.md` (англійською). Версії, команди та код ідентичні.

**Статус: перевірено на одній машині, 2026-12-06 (macOS arm64, Local deploy). Linux, Windows із WSL2 і Codespace — UNTESTED.** Pins: kagent `v1.0.1` / fork `kagent-dev/substrate v1.0.1` / agentgateway `v1.8.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [PREREQUISITES.md](PREREQUISITES.md). Скрипт перевірки: [`labs/L1.0-tools/check-tools.sh`](labs/L1.0-tools/check-tools.sh).

Зробіть це **до** Дня 1. Заняття починається зі встановлення Platform, а не зі встановлення інструментів. Заплануйте 30–60 хвилин, більшість часу піде на завантаження.

## 1. Ваша машина

| Що | Потрібно | Навіщо |
|---|---|---|
| Операційна система | macOS (arm64 або amd64) чи Linux. Windows: WSL2, `[UNVERIFIED]` | kind запускає кластер як контейнер Docker |
| Пам'ять для Docker | щонайменше 12 GiB, краще 16 GiB | з Langfuse і OTel Collector вузол використав близько 6,7 GiB (2026-12-07); agentevals і CI runner ще не додано, і вони збільшать це число |
| Вільний диск для Docker | 20 GiB | образ вузла, близько 40 образів контейнерів, три бази даних |
| Порт `8080` на `127.0.0.1` | вільний | кожен UI Platform доступний на `http://<name>.localhost:8080` |
| Інтернет | ghcr.io, quay.io, docker.io, github.com, cr.agentgateway.dev, docker.gitea.com і хост вашого провайдера моделі: ollama.com, api.openai.com, api.anthropic.com, generativelanguage.googleapis.com або openrouter.ai | образи, чарти і два завантаження CLI; із сервера курсу нічого не тягнеться |
| Браузер | Chrome, Edge або Firefox. Safari: `[UNVERIFIED]` | браузер має відкривати імена `*.localhost`; ці три спрямовують їх на вашу машину без жодних налаштувань |

Docker Desktop: пам'ять задається в **Settings → Resources**. Перевірка: `docker info --format '{{.MemTotal}}'`.

## 2. Інструменти

Версії закріплено. Ніколи не використовуйте в інсталяторах скорочення `latest`.

| Інструмент | Версія | Встановлення | Для чого |
|---|---|---|---|
| Docker | поточний Docker Desktop або Engine | [docs.docker.com/get-docker](https://docs.docker.com/get-docker/) | запускає кластер |
| Go | `>= 1.26.6` | [go.dev/dl](https://go.dev/dl/) | агенти цього курсу написані на Go з ADK; ним же встановлюються kind і Task нижче |
| kind | `v0.33.0` | `go install sigs.k8s.io/kind@v0.33.0` | кластер |
| kubectl | `v1.37.x` | [kubernetes.io/docs/tasks/tools](https://kubernetes.io/docs/tasks/tools/) (оберіть `v1.37`) | усе |
| git, jq, curl | будь-які свіжі | ваш менеджер пакетів (`brew install jq`, `apt install jq`) | bootstrap-скрипт |
| `kubectl-ate` | `v1.0.1` | `course/platform/bootstrap/install-kubectl-ate.sh` (звіряє SHA-256 з lock-файлом, ставить у `~/.local/bin`) | CLI Agent Substrate: `kubectl ate get actors` |
| kagent CLI | точно `v1.0.1` | скрипт `get-kagent` з релізу kagent, **з `--version v1.0.1`** | чат і сесії з термінала (L1.4, L1.5) |
| Task | `v3.54.0` (необов'язково) | `go install github.com/go-task/task/v3/cmd/task@v3.54.0` | короткі назви для скриптів: `task up`, `task status`, `task urls` |
| helm | будь-який 3.x або 4.x (необов'язково) | [helm.sh](https://helm.sh/docs/intro/install/) | лише для Simple install (L1.2) і читання чартів |

`go install` кладе бінарні файли в `$(go env GOPATH)/bin`; ця тека і `~/.local/bin` мають бути у вашому `PATH`.

Найчастіша проблема — старіший kagent CLI у `PATH`: CLI `0.7.x` не може працювати з цією Platform. `check-tools.sh` показує це як `WRONG VERSION`.

## 3. Облікові записи і ключі

| Що | Потрібно в День 1 | Примітка |
|---|---|---|
| Один API-ключ LLM-провайдера: Ollama Cloud ([ollama.com](https://ollama.com), **Settings → Keys**), OpenAI ([platform.openai.com/api-keys](https://platform.openai.com/api-keys)), Anthropic ([console.anthropic.com/settings/keys](https://console.anthropic.com/settings/keys)), Google AI Studio ([aistudio.google.com/apikey](https://aistudio.google.com/apikey)) або OpenRouter ([openrouter.ai/settings/keys](https://openrouter.ai/settings/keys)) | так, достатньо одного | експортуйте його як `OLLAMA_API_KEY`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY` або `OPENROUTER_API_KEY` в оболонці, де запускаєте bootstrap. Він потрапляє в один Kubernetes Secret і ніколи — у файл у Git. Ollama Cloud не має безкоштовного тарифу (найдешевший план — $20 на місяць); решта чотири беруть плату за використання |
| Обліковий запис GitHub | для заняття — ні; для домашнього завдання — так | День 1 читає Platform repo з Gitea всередині вашого кластера. Домашнє завдання ви здаєте як посилання на власний репозиторій GitHub, і GitHub потрібен знову для лаби з CI в День 4 |
| Будь-який інший обліковий запис | ні | Keycloak, ArgoCD, Gitea і kagent працюють у вашому кластері; їхні паролі створюються там |

## 4. Перевірка

```bash
git clone https://github.com/dimetron/agent-platform-course.git
cd agent-platform-course/course/Day1/labs/L1.0-tools
./check-tools.sh
```

Очікувано: жодного рядка `MISSING` чи `WRONG VERSION` і рядок `port 8080 on 127.0.0.1 is free`. Скрипт нічого не встановлює. Код завершення `0` лише тоді, коли є кожен обов'язковий інструмент.

## 5. Необов'язково: завантажити образи заздалегідь

Перше встановлення завантажує кілька гігабайтів. Щоб витратити цей час до заняття, а не під час нього, запустіть встановлення один раз удома і видаліть кластер:

```bash
cd course/platform
export OPENAI_API_KEY=...         # or OLLAMA_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY: one is enough
./bootstrap/bootstrap.sh          # or: task up
kubectl --context kind-platform get applications -n argocd -w    # wait until every line is Synced / Healthy
kind delete cluster --name platform                             # the images stay in Docker's cache only partly: see below
```

Видалення кластера видаляє образи, завантажені **всередині** вузла. На машині в кеші лишається образ вузла `kindest/node:v1.37.0`, найбільше окреме завантаження. Якщо можете, просто лишіть кластер і зупиніть Docker; цей шлях (зупинити і запустити зі збереженим кластером) — `[UNVERIFIED]`.

## Що встановлювати **не** треба

ArgoCD, Keycloak, Gitea, CloudNativePG, Agent Substrate, kagent і agentgateway встановлює **сама Platform** у День 1. Не ставте жоден із них вручну.

## Докази

| Пункт | Статус |
|---|---|
| Перелік інструментів і версії | observed 2026-12-06, macOS arm64: bootstrap і тест встановлення працювали саме з цими інструментами |
| `go install sigs.k8s.io/kind@v0.33.0`, `go install …/task@v3.54.0` | `[UNVERIFIED]`: на хості вже були обидва бінарні файли; команди встановлення не запускали |
| Інсталятор `kubectl-ate` | observed 2026-12-06 (darwin-arm64); для трьох інших платформ у lock-файлі є контрольна сума, але їх не запускали |
| Мінімум 12 GiB | inferred з виміряних 6,7 GiB пам'яті вузла з Langfuse (2026-12-07), плюс Docker і запас; на машині з 12 GiB не перевіряли |
| `*.localhost` у браузері | observed з curl і Chrome на macOS; Firefox, Edge і Safari не запускали |
| Провайдери моделей через gateway (один короткий чат на кожного) | observed 2026-12-07 на запущеному кластері kind `platform`, macOS arm64: Ollama Cloud, Google AI Studio і OpenRouter відповіли (HTTP 200). OpenAI: маршрут дійшов до OpenAI, але на тестовому акаунті не було кредитів (HTTP 429 `insufficient_quota`), тож відповідь не спостерігали. Anthropic: маршрут дійшов до Anthropic, але тестовий ключ був недійсний (HTTP 401), тож відповідь не спостерігали. Повний тест встановлення з іншим провайдером, ніж Ollama Cloud, не перезапускали |
| ID моделей за замовчуванням | observed 2026-12-07 у списках моделей провайдерів: OpenAI `gpt-5.4-mini`, Google `gemini-2.5-flash`, OpenRouter `openai/gpt-oss-120b`. Anthropic `claude-haiku-5-5`: `[UNVERIFIED]`, зі списком Anthropic не звіряли |
| Linux, WSL2, Codespace | не запускали: UNTESTED |
