# Enterprise Agent Platform on Kubernetes and Agent Substrate — course materials

> Українською: [README.uk.md](README.uk.md) · **What the Platform looks like:** [screenshots](course/platform/screens/README.md)

Learner materials for the FWDays Academy crash course **«AI-агенти на ADK 2.x у Kubernetes»** (10–19 December 2026). Mentor: Dmytro Rashko.

Pins: kagent `v1.0.2`, fork `kagent-dev/substrate v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` with node `v1.37.0`, ADK Go `v2.9.1` with Go `1.27.5`. Every version is in [`course/platform/platform-lock.json`](course/platform/platform-lock.json).

## Start here

1. Install the tools: [`course/Day1/PREREQUISITES.md`](course/Day1/PREREQUISITES.md) · [Ukrainian](course/Day1/PREREQUISITES.uk.md)
2. Check them: `course/Day1/labs/L1.0-tools/check-tools.sh` (or `task tools`)
3. The Platform you install on Day 1: [`course/platform/`](course/platform/README.md)
4. The four Days: [`course/README.md`](course/README.md) · [Ukrainian](course/README.uk.md)
5. The slides in a browser, with the recorded demos: <https://dimetron.github.io/agent-platform-course/>

## Task: short names for the commands

[Task](https://taskfile.dev) runs the course commands from the root of this repository. It is optional: each task runs one script or one `kubectl` or `kagent` command that you can also run by hand. `task --list` shows them all.

```bash
go install github.com/go-task/task/v3/cmd/task@v3.54.0
task tools                        # check the prerequisites (installs nothing)
task install                      # install the pinned kind, Task, kubectl-ate and kagent CLI into ~/.local/bin and $(go env GOPATH)/bin
export OLLAMA_API_KEY=...         # or OPENAI_API_KEY, ANTHROPIC_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY: one is enough
task up                           # create the kind cluster and install the Platform
task status                       # every Application Synced and Healthy? (task watch follows them)
task urls password                # the UI addresses and the learner's password
```

The kagent CLI talks to the kagent controller in the cluster; each task opens a port-forward for the length of one command.

| Task | What it does |
|---|---|
| `task agents` · `task agent AGENT=hello` | list the Agents, show one |
| `task templates` | list the AgentTemplates |
| `task apply FILE=agent.yaml` | create or update an Agent or AgentTemplate |
| `task chat AGENT=hello TASK="Hi"` | start a Session and stream the answer; it prints the Session id |
| `task chat SESSION=<id> TASK="..."` | continue that conversation |
| `task sessions` · `task session SESSION=<id>` · `task session-delete SESSION=<id>` | your Sessions |
| `task actors` | the Agent Substrate Actors behind the Sessions (`kubectl ate`) |
| `task kagent -- <args>` | any other kagent CLI command, e.g. `task kagent -- agent session list` |
| `task kagent-version` | CLI and server version: both must be `1.0.1` |
| `task ui` | open the kagent UI |
| `task down` | delete the cluster and all its data (asks first) |

A cluster with another name: `CLUSTER=<name> task <task>` (the default is `platform`).

## Codespace

Instead of your own machine you can use a GitHub Codespace: **Code → Codespaces → New with options**, machine type 4-core or larger. The dev container installs every tool at its pinned version; then run `task up` in its terminal. Open the UIs at `http://<name>.localhost:8080` from your machine through VS Code desktop or `gh codespace ports forward 8080:8080`. Details: [`course/Day1/PREREQUISITES.md`](course/Day1/PREREQUISITES.md), section 6.

## Homework

The four tasks, the proof each one needs and how to hand in are in [`course/HOMEWORK.md`](course/HOMEWORK.md). In short: make your own repository from this one, add the mentor (`dimetron`) as a collaborator, and put each homework in `homework/hwN/README.md` with the evidence the task names. The folder `homework/` goes at the root of your own repository, **not** under `course/`: `course/` belongs to this repository, and its files can be overwritten when you take new changes from it. Never commit keys or passwords; `.env` is ignored by Git. Deadline: 25 December 2026.

## Skills for your coding agent

`.claude/skills/` holds one skill per Platform component: how it is installed here, how to change its configuration, what bites, and how to verify it. Claude Code loads them by itself when you open this repository; any other agent can read the `SKILL.md` files. Start with `argocd-platform`: it has the table of ArgoCD Applications and the skill for each (`platform-foundations`, `substrate-platform`, `kagent-platform`, `agentgateway-platform`, `keycloak-sso`, `cnpg-postgres`, `langfuse-selfhost`, `otel-collector`, `kubectl-ate`). The skills are written for the mentor's working repository, so they also name `AGENTS.md` and other skills that are not published here.

## Names of records that are not published here

These materials are a copy of the `course/` folder of the mentor's working repository. They are written as plain text, not links, because the files are not published here.
