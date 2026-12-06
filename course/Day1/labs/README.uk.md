# Лабораторні Day 1 — індекс

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: L1.1 — ЧАСТКОВО ПЕРЕВІРЕНО 2026-12-06 (Local deploy); усі інші лаби — UNTESTED.** Що встановити спершу: [PREREQUISITES](../PREREQUISITES.uk.md). Переписано 2026-11-27 згідно з ADR-0001, 0002, 0003, 0008 (з поправкою) і 0009. Pins: kagent `v1.0.1` / fork `kagent-dev/substrate v1.0.0` / agentgateway `v1.7.0`; kind `v0.33.0` із вузлом `v1.37.0` (запасний варіант kind `v0.31.0` + вузол `v1.35.0` + feature gates Pod Certificate, не запускали). Lock-файл `course/platform/platform-lock.json` фіксує решту того, що побудовано.
English: [README.md](README.md). Лекція: [../Lecture.uk.md](../Lecture.uk.md). Зміни слайдів і діаграм: [../SLIDE-TODO-2026-11-27.md](../SLIDE-TODO-2026-11-27.md).

> **Побудовано частково.** Основа Platform repo, lock-файл, команда bootstrap і bootstrap Job для Substrate існують у `course/platform/` і один раз виконались (2026-12-04). Dev container, адаптерів і шести компонентів Platform не існує. У деяких теках лаб досі лежать допоміжні скрипти від 2026-11-15, що кодують старий дизайн (`L1.1-kind-cluster/create-cluster.sh`, `L1.2-kagent-install/install.sh`, `L1.3-agentgateway/kubernetes/install.sh`). Де крок потребує того, чого немає, написано `[UNVERIFIED]`. «Очікуваний вивід» — це `inferred`, якщо не сказано `observed`.

## Оновлення 2026-12-06 — Gitea, Keycloak, SSO і одна адреса для кожного UI

**Статус тепер: L1.1 — ЧАСТКОВО ПЕРЕВІРЕНО (Local deploy, macOS arm64), разом з ідентичністю. Усі інші лаби — UNTESTED.** Запис: [DRY-RUN-GA-2026-12-06](../../../research/dry-runs/DRY-RUN-GA-2026-12-06.uk.md). Цей блок замінює для Keycloak рядок «Не побудовано» з блоку 2026-12-04 нижче.

- **Нове в Platform:** Gitea (Platform repo, який ArgoCD читає на Day 1), Keycloak через свій оператор із realm `platform`, SSO для ArgoCD (через Dex), UI kagent і UI agentgateway (через oauth2-proxy) та Gateway `platform-ingress`.
- **Один шаблон адрес:** `http://<name>.localhost:8080` для `argocd`, `kagent`, `agentgateway`, `keycloak`, `gitea`. Без port-forward. Один користувач, `learner`; пароль у кластері (`task password`).
- **Нові обов'язкові інструменти:** Go (агенти написані на Go з ADK) і `kubectl-ate`. Необов'язково: Task, для `task up`, `task status`, `task urls`, `task push`, `task test`. Повний список — у [PREREQUISITES](../PREREQUISITES.uk.md).
- **Доведено одним прогоном з нуля:** 20 Applications Synced і Healthy, три входи, тестовий Agent у стані Ready, створена Session. 44 checkpoints пройдено, 1 пропущено.
- **Не доведено:** виклик моделі (у прогоні не було ключа), тож трафік L1.3, чат і trace L1.4 та L1.5 досі UNTESTED. Codespace не запускали.
- **Не побудовано:** cert-manager, OTel Collector, Langfuse, agentevals, CI runner, keycloak-config-cli, dev container.
- **Модель — Ollama Cloud** (`gpt-oss:120b`) через gateway; ключ — `OLLAMA_API_KEY`. Текст нижче та в L1.3 і L1.4, де названо OpenAI і `OPENAI_API_KEY`, застарів. Виклик із ключем не запускали.
- **Знайте для Day 3:** **контролер** kagent досі приймає неавтентифіковані виклики; SSO захищає лише шлях через UI.

## Оновлення 2026-12-04 — що тепер існує і що довів прогін

**Статус тепер: L1.1 — ЧАСТКОВО ПЕРЕВІРЕНО (Local deploy, macOS arm64). Усі інші лаби — UNTESTED.** Запис: [DRY-RUN-GA-2026-12-04](../../../research/dry-runs/DRY-RUN-GA-2026-12-04.uk.md).

- **Існує:** основа Platform repo [`course/platform/`](../../platform/README.uk.md) (lock-файл, конфігурація kind, bootstrap, app-of-apps) і тест встановлення [`e2e/test-day1-install.sh`](e2e/test-day1-install.sh). `L1.0-tools/check-tools.sh` оновлено під Production install.
- **Доведено одним прогоном:** кластер на Kubernetes 1.37 без feature gates, ArgoCD, 16 Applications Synced і Healthy, Substrate, дві бази CloudNativePG, kagent, об'єкти gateway, тестовий Agent у стані Ready і створена Session.
- **Не доведено:** виклик моделі (у прогоні не було ключа), тож трафік L1.3, чат і trace L1.4 та L1.5 — UNTESTED. Codespace не запускали.
- **Не побудовано:** Keycloak, cert-manager, OTel Collector, Langfuse, agentevals, CI runner, dev container. Текст нижче, де сказано, що Platform repo «не існує», застарів; текст про ці шість компонентів досі є цільовим дизайном.

### Тест встановлення

```bash
cd course/Day1/labs/e2e
./test-day1-install.sh                              # fresh cluster "platform-e2e", deleted at the end
CLUSTER=platform REUSE=1 ./test-day1-install.sh     # check the cluster you built in L1.1
OPENAI_API_KEY=... KAGENT_CLI=/path/to/kagent-v1.0.1 ./test-day1-install.sh   # also the chat checkpoint (never run)
```

Він пише один рядок ledger на checkpoint (`PASS`, `FAIL`, `SKIP`, `INFO`) і теку з доказами та завершується з ненульовим кодом за будь-якого `FAIL`. `SKIP` не є успіхом.

## Чим тепер є Day 1

Day 1 ставить **всю Platform** через **Production install** на ArgoCD із власного **Platform repo** учня, в перші 20–30 хвилин із prebuild Codespace (ADR-0001, 0002). Компоненти: kind, ArgoCD, cert-manager (для ClickHouse operator Langfuse, не для Substrate), kagent, Agent Substrate з gVisor, agentgateway, Keycloak (operator) із SSO, CNPG PostgreSQL, S3 store, OTel Collector, Langfuse, agentevals і self-hosted CI runner. Day 2–4 нічого не встановлюють. `kagent install` — це **Simple install**: показується коротко і є запасним варіантом, коли sync не вдається.

## Лабораторні (ID і папки не змінились; ролі змінились)

| Лаба | Роль тепер | Потрібно | Код на диску (стан) |
|---|---|---|---|
| [L1.0 tools](L1.0-tools/README.uk.md) | Learner environment готове: Codespace із prebuild або інструменти Local deploy | [PREREQUISITES](../PREREQUISITES.uk.md) | `check-tools.sh` (оновлено 2026-12-06) |
| [L1.1 kind cluster](L1.1-kind-cluster/README.uk.md) | **Роль змінилась:** кластер + `proxy_arp` + bootstrap ArgoCD + **Production install** + вхід через SSO | L1.0 | `kind-config.yaml`, `create-cluster.sh` (старий дизайн, застарілі) |
| [L1.2 kagent install](L1.2-kagent-install/README.uk.md) | **Роль змінилась:** **Simple install**, запасний варіант; зміст збережено | L1.0 + кластер kind, `OPENAI_API_KEY` | `install.sh`, `verify.sh` (для цієї ролі актуальні) |
| [L1.3 agentgateway](L1.3-agentgateway/README.uk.md) | **Роль змінилась:** перевірити gateway Platform; standalone-режим — побічна вправа | L1.1 (або L1.0 для standalone) | `standalone/`, `kubernetes/` (імперативні; для режиму Kubernetes замінені) |
| [L1.4 hello agent](L1.4-hello-agent/README.uk.md) | hello `Agent` через gateway, потім його trace у Langfuse | L1.1 + L1.3 | `hello.yaml`, `chat.sh` |
| [L1.5 suspend and resume](L1.5-suspend-resume/README.uk.md) | спостерігаємо **Suspend** і resume; що переживає | L1.4 | `observe.sh` |
| [L1.6 ADK Go hello](L1.6-adk-go-hello/README.uk.md) | необов'язково: той самий агент на ADK Go | L1.0, доступний gateway | `main.go`, `go.mod` |

Пропозиції перейменувань — у `SLIDE-TODO-2026-11-27.md`, не на диску.

## Передумови

- **Codespace:** акаунт GitHub і квота Codespaces. Розмір машини потрапляє в listing лише після записаного dry run, що виміряв усю Platform; 8-core — робоче припущення, близько 15 годин на місяць безкоштовної персональної квоти (ADR-0003, `documented`). Dev container ще не існує.
- **Local deploy:** запущений Docker, macOS (arm64/amd64) або Linux. Windows: WSL2 `[UNVERIFIED]`. Уся Platform значно важча за старий стек `kagent install`; цифри (RAM, CPU, диск) — **`[UNVERIFIED]`: не вимірювались**. Langfuse (ClickHouse, Valkey) — найважча частина (ADR-0006).
- Акаунт GitHub для Platform repo і self-hosted runner. Реєстрація runner потребує токена, який кожен учень створює вручну (ADR-0015).
- Ключ OpenAI у `OPENAI_API_KEY` (або в формі, яку очікує Platform repo, `[UNVERIFIED]`). Ніколи не вставляйте його у файл чи маніфест, що комітиться в Git.
- Доступ в інтернет: образи з ghcr.io, chart-и з OCI-реєстрів, Go-модулі.
- Обидва середовища доступні **лише на localhost**. Tailscale — Add-on і на Day 1 не використовується (ADR-0003).

## Єдиний розділ встановлення

Версії зафіксовані. Скорочення «latest» жодного інсталятора не використовується. У Codespace ці інструменти приходять із dev container (`[UNVERIFIED]`: не існує). Для Local deploy:

| Інструмент | Ціль | Докази |
|---|---|---|
| Docker | поточний Docker Desktop / Engine | `[UNVERIFIED]` |
| kind | `v0.33.0` (запасний `v0.31.0`) | `documented` (ADR-0008); kagent v1.0.1 на цій комбінації — `[UNVERIFIED]` |
| kubectl | `v1.37.x` для вузла `v1.37.0` (`v1.35.x` для запасного) | `inferred` (в межах однієї minor від вузла); точний patch `[UNVERIFIED]` |
| helm | `v3.18.x` | `[UNVERIFIED]` (число з доби старого CI); вирішить lock-файл |
| git, акаунт GitHub | будь-який свіжий | потрібні для Platform repo |
| kagent CLI | `v1.0.1`; у Production install **лише клієнт**, у Simple install — інсталятор | `documented` |
| `kubectl-ate` | `v1.0.0`; встановлюється `course/platform/bootstrap/install-kubectl-ate.sh` із перевіркою контрольної суми. Його ж використовує bootstrap Job | `observed` 2026-12-06 (darwin-arm64) |
| Go | `>= 1.26.6`; **обов'язковий**: агенти цього курсу написані на Go з ADK | `observed` у `go.mod`; на хості був `1.27.4` |
| Task | `v3.54.0`, необов'язковий: короткі назви для скриптів (`course/platform/Taskfile.yml`) | `observed` 2026-12-06 |
| jq, curl | будь-які свіжі | |

Команди встановлення kind і kubectl у нових версіях не перевірялись; користуйтесь сторінками релізів `v0.33.0` / `v1.37.0` (URL `[UNVERIFIED]`). Деталі: [L1.0](L1.0-tools/README.uk.md).

## Шлях «пропустити вперед»

Невдала лаба не повинна блокувати наступну. Коли один кластер будується на Day 1 (ADR-0001), правило таке: «fallback, а не пропуск».

| Якщо не вийшло | Що робити |
|---|---|
| L1.0 (Codespace не стартує, немає Local-інструментів) | Працюйте в парі з сусідом над L1.1–L1.5; інструктор допомагає із середовищем після перерви |
| L1.1 (кластер, ArgoCD або sync wave) | Обмежте діагностику за часом. Потім перестворіть кластер kind і зробіть **L1.2, Simple install**, щоб L1.4 і L1.5 усе одно працювали. Fallback замінює лише kagent, Substrate і його базу; ArgoCD і далі синхронізує всі інші Application (ADR-0019). Домашнє завдання: перебудувати Production install до Day 3. Підключення kagent до Keycloak з тими самими values — `[UNVERIFIED]` |
| L1.2 | Демо інструктора L1.4 і L1.5 на спільному екрані; L1.3 standalone і L1.6 потребують лише Docker, Go і ключ |
| L1.3 | У L1.4 `ModelConfig` може вказувати прямо на OpenAI: приберіть `baseUrl`, додайте `apiKeySecret` (див. fallback у L1.4) |
| L1.4 | L1.5 потребує робочого Agent; подивіться демо інструктора, потім L1.6 |
| L1.6 | Необов'язкова; Day 2 стартує з робочої L1.4 |

## Прибирання

- Local deploy: `kind delete cluster --name <name>` видаляє все (ім'я кластера задає template, `[UNVERIFIED]`; старі лаби використовували `kagent`).
- Codespace: зупиніть, коли простоює (він зупиняється сам); видаліть, щоб звільнити квоту. Він ніколи не є always-on ціллю (ADR-0003).
- Simple install: `kagent uninstall --delete-worker-pools` (прапорець `observed` у v1.0.1) або видаліть кластер.
- Зупиніть будь-який standalone gateway (Ctrl-C) і зніміть `OPENAI_API_KEY` у shell-ах, які вам більше не потрібні.
