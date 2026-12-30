# Enterprise Agent Platform on Kubernetes and Agent Substrate — матеріали курсу

> Переклад з [README.md](README.md) (джерело — англійська). · **Як виглядає Platform:** [знімки екрана](course/platform/screens/README.uk.md)

Навчальні матеріали Crash Course **«AI-агенти на ADK 2.x у Kubernetes»** від FWDays Academy (10–19 грудня 2026). Ментор: Дмитро Рашко.

Pins: kagent `v1.0.2`, fork `kagent-dev/substrate v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` з вузлом `v1.37.0`, ADK Go `v2.9.1` з Go `1.27.5`. Усі версії — у [`course/platform/platform-lock.json`](course/platform/platform-lock.json).

## З чого почати

1. Встановіть інструменти: [`course/Day1/PREREQUISITES.uk.md`](course/Day1/PREREQUISITES.uk.md)
2. Перевірте їх: `course/Day1/labs/L1.0-tools/check-tools.sh` (або `task tools`)
3. Platform, яку ви встановлюєте в День 1: [`course/platform/`](course/platform/README.uk.md)
4. Чотири дні: [`course/README.uk.md`](course/README.uk.md)
5. Слайди в браузері, із записаними демо: <https://dimetron.github.io/agent-platform-course/>

## Task: короткі назви команд

[Task](https://taskfile.dev) запускає команди курсу з кореня цього репозиторію. Він необов'язковий: кожен task виконує один скрипт або одну команду `kubectl` чи `kagent`, яку можна запустити й вручну. `task --list` показує всі.

```bash
go install github.com/go-task/task/v3/cmd/task@v3.54.0
task tools                        # перевірити інструменти (нічого не встановлює)
task install                      # встановити закріплені kind, Task, kubectl-ate і kagent CLI у ~/.local/bin та $(go env GOPATH)/bin
export OLLAMA_API_KEY=...         # або OPENAI_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY: достатньо одного
task up                           # створити kind-кластер і встановити Platform
task status                       # усі Applications Synced і Healthy? (task watch стежить за ними)
task urls password                # адреси UI і пароль learner
```

kagent CLI звертається до контролера kagent у кластері; кожен task відкриває port-forward на час однієї команди.

| Task | Що робить |
|---|---|
| `task agents` · `task agent AGENT=hello` | список Agents, один Agent |
| `task templates` | список AgentTemplates |
| `task apply FILE=agent.yaml` | створити або оновити Agent чи AgentTemplate |
| `task chat AGENT=hello TASK="Привіт"` | почати Session і отримати відповідь потоком; друкує id Session |
| `task chat SESSION=<id> TASK="..."` | продовжити цю розмову |
| `task sessions` · `task session SESSION=<id>` · `task session-delete SESSION=<id>` | ваші Sessions |
| `task actors` | Actors в Agent Substrate за цими Sessions (`kubectl ate`) |
| `task kagent -- <args>` | будь-яка інша команда kagent CLI, напр. `task kagent -- agent session list` |
| `task kagent-version` | версія CLI і сервера: обидві мають бути `1.0.1` |
| `task ui` | відкрити kagent UI |
| `task down` | видалити кластер з усіма даними (спершу перепитує) |

Кластер з іншою назвою: `CLUSTER=<name> task <task>` (типово `platform`).

## Codespace

Замість власної машини можна взяти GitHub Codespace: **Code → Codespaces → New with options**, тип машини 4-core або більший. Dev container встановлює всі інструменти закріплених версій; далі виконайте `task up` у його терміналі. UI відкривайте за адресою `http://<name>.localhost:8080` на своїй машині через VS Code desktop або `gh codespace ports forward 8080:8080`. Деталі: [`course/Day1/PREREQUISITES.uk.md`](course/Day1/PREREQUISITES.uk.md), розділ 6.

## Домашні завдання

Чотири завдання, доказ для кожного і спосіб здачі — у [`course/HOMEWORK.uk.md`](course/HOMEWORK.uk.md). Коротко: зробіть власний репозиторій із цього, додайте ментора (`dimetron`) у collaborators і покладіть кожне завдання в `homework/hwN/README.md` з доказами, названими в завданні. Тека `homework/` лежить у корені вашого власного репозиторію, **не** в `course/`: `course/` належить цьому репозиторію, і його файли можуть бути перезаписані, коли ви берете з нього нові зміни. Не комітьте ключі та паролі; `.env` Git ігнорує. Дедлайн: 25 грудня 2026.

## Skills для вашого coding-агента

У теці `.claude/skills/` — по одному skill на кожен компонент Platform: як його встановлено тут, як змінити конфігурацію, на чому можна спіткнутися і як перевірити. Claude Code підхоплює їх сам, коли ви відкриваєте цей репозиторій; будь-який інший агент може прочитати файли `SKILL.md`. Почніть з `argocd-platform`: там таблиця ArgoCD Applications і skill для кожної (`platform-foundations`, `substrate-platform`, `kagent-platform`, `agentgateway-platform`, `keycloak-sso`, `cnpg-postgres`, `langfuse-selfhost`, `otel-collector`, `kubectl-ate`). Skills написані для робочого репозиторію ментора, тому згадують також `AGENTS.md` та інші skills, яких тут немає.

## Назви записів, яких тут немає

Ці матеріали — копія теки `course/` з робочого репозиторію ментора. Вони подані звичайним текстом, а не посиланнями, бо цих файлів тут немає.
