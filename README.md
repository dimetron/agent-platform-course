# Enterprise Agent Platform on Kubernetes and Agent Substrate — course materials

Learner materials for the FWDays Academy crash course **«AI-агенти на ADK 2.x у Kubernetes»** (10–19 December 2026). Mentor: Dmytro Rashko.

**Status: draft.** Only the Day 1 install of the Platform has been run (macOS arm64, 2026-12-06). Every other lab is UNTESTED. Pins: kagent `v1.0.1`, fork `kagent-dev/substrate v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` with node `v1.37.0`.

## Start here

1. Install the tools: [`course/Day1/PREREQUISITES.md`](course/Day1/PREREQUISITES.md) · [українською](course/Day1/PREREQUISITES.uk.md)
2. Check them: `course/Day1/labs/L1.0-tools/check-tools.sh`
3. The Platform you install on Day 1: [`course/platform/`](course/platform/README.md)
4. The four Days: [`course/README.md`](course/README.md) · [українською](course/README.uk.md)

## Homework

Make your own repository from this one, do the work there, and add the mentor (`dimetron`) as a collaborator. Put each homework in `homework/hwN/` with a `README.md` and the evidence the task names. Never commit keys or passwords; `.env` is ignored by Git. Deadline: 25 December 2026.

## Skills for your coding agent

`.claude/skills/` holds one skill per Platform component: how it is installed here, how to change its configuration, what bites, and how to verify it. Claude Code loads them by itself when you open this repository; any other agent can read the `SKILL.md` files. Start with `argocd-platform`: it has the table of ArgoCD Applications and the skill for each (`platform-foundations`, `substrate-platform`, `kagent-platform`, `agentgateway-platform`, `keycloak-sso`, `cnpg-postgres`, `langfuse-selfhost`, `otel-collector`, `kubectl-ate`). The skills are written for the mentor's working repository, so they also name `AGENTS.md` and other skills that are not published here.

## Names of records that are not published here

These materials are a copy of the `course/` folder of the mentor's working repository. Names such as `ADR-0008`, `DRY-RUN-GA-2026-12-06`, `research/notes/...`, `GLOSSARY.md` and `.claude/...` refer to decisions, recorded runs and notes kept in that repository. They are written as plain text, not links, because the files are not published here.

---

# Матеріали курсу

Навчальні матеріали Crash Course **«AI-агенти на ADK 2.x у Kubernetes»** від FWDays Academy (10–19 грудня 2026). Ментор: Дмитро Рашко.

**Статус: чернетка.** Запускали лише встановлення Platform із Дня 1 (macOS arm64, 2026-12-06). Усі інші лабораторні — UNTESTED. Pins: kagent `v1.0.1`, fork `kagent-dev/substrate v1.0.0`, agentgateway `v1.7.0`, kind `v0.33.0` з вузлом `v1.37.0`.

## З чого почати

1. Встановіть інструменти: [`course/Day1/PREREQUISITES.uk.md`](course/Day1/PREREQUISITES.uk.md)
2. Перевірте їх: `course/Day1/labs/L1.0-tools/check-tools.sh`
3. Platform, яку ви встановлюєте в День 1: [`course/platform/`](course/platform/README.uk.md)
4. Чотири дні: [`course/README.uk.md`](course/README.uk.md)

## Домашні завдання

Зробіть власний репозиторій із цього, працюйте в ньому і додайте ментора (`dimetron`) у collaborators. Кожне завдання — у теці `homework/hwN/` з файлом `README.md` і доказами, названими в завданні. Не комітьте ключі та паролі; `.env` Git ігнорує. Дедлайн: 25 грудня 2026.

## Skills для вашого coding-агента

У теці `.claude/skills/` — по одному skill на кожен компонент Platform: як його встановлено тут, як змінити конфігурацію, на чому можна спіткнутися і як перевірити. Claude Code підхоплює їх сам, коли ви відкриваєте цей репозиторій; будь-який інший агент може прочитати файли `SKILL.md`. Почніть з `argocd-platform`: там таблиця ArgoCD Applications і skill для кожної (`platform-foundations`, `substrate-platform`, `kagent-platform`, `agentgateway-platform`, `keycloak-sso`, `cnpg-postgres`, `langfuse-selfhost`, `otel-collector`, `kubectl-ate`). Skills написані для робочого репозиторію ментора, тому згадують також `AGENTS.md` та інші skills, яких тут немає.

## Назви записів, яких тут немає

Ці матеріали — копія теки `course/` з робочого репозиторію ментора. Назви на кшталт `ADR-0008`, `DRY-RUN-GA-2026-12-06`, `research/notes/...`, `GLOSSARY.md` і `.claude/...` позначають рішення, записані запуски й нотатки з того репозиторію. Вони подані звичайним текстом, а не посиланнями, бо цих файлів тут немає.
