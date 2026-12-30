# Homework

Ukrainian: [HOMEWORK.uk.md](HOMEWORK.uk.md). This page is the only text of the four homework tasks. The lectures, slides and lab READMEs only point here.

## What you need to know first

- **Deadline:** 25 December 2026, the same for all four tasks.
- **Certificate:** you need **homework 1** only. Homework 2, 3 and 4 are optional practice; the mentor reads and comments on them too.
- A task counts when your folder holds the proof the task names and a short description: what you ran, what you saw, what did not work. There are no marks, only "counted" or "not counted".
- The four tasks build on each other. All of them run on the Platform you install in homework 1. Homework 2 puts your own agent on it. Homework 3 puts access rules in front of the tools of an MCP server, by role. Homework 4 breaks the Platform on purpose and repairs it.

## Where to put it and how to hand it in

1. Make your own GitHub repository from a copy of the course repository, `https://github.com/dimetron/agent-platform-course`. It may be private.
2. Add the mentor as a collaborator: **Settings → Collaborators → Add people → `dimetron`**.
3. For each homework make the folder `homework/hwN/` with a file `README.md`: what you ran, what you saw, what did not work. Add the proof the task names (command output, a screenshot).
4. The folder `homework/` goes at the **root of your own repository**, next to `course/`. Do **not** put it under `course/`. The folder `course/` belongs to the course repository: when you take new changes from it, the files in `course/` can be overwritten, and your homework would be lost or would conflict.
5. Use the names `hw1`, `hw2`, `hw3` and `hw4`, not lab numbers.
6. Do not put keys or passwords in the repository. Git ignores the file `.env`; check this before `git push`.
7. On the FWDays platform, hand in **the link to your repository**. Once is enough: the mentor sees the new folders without a new link.

## Homework 1: your own Platform and the first agent

**Labs:** [L1.0](Day1/labs/L1.0-tools/README.md), [L1.1](Day1/labs/L1.1-kind-cluster/README.md), [L1.4](Day1/labs/L1.4-hello-agent/README.md).

Install the Platform on your machine with L1.1. Sign in to the three web interfaces with one login. Ask the hello agent one question with L1.4.

Put in `homework/hw1/`:

- The output of the install test, with no `FAIL` line. Run it with either of these two commands. They are equal, and you may use the second one when you do not have `task`:
  - `task test` (from the root of the repository, or from `course/platform`)
  - `CLUSTER=platform REUSE=1 course/Day1/labs/e2e/test-day1-install.sh` (from the root of the repository)
- A screenshot of ArgoCD in which every Application is `Synced` and `Healthy`. If you keep your cluster and check it again with `REUSE=1`, take the screenshot **after** the test run, so the picture and the test output show the same state.
- The answer of the agent.

If the installation does not work, describe at which step it stopped and what was on the screen. This also counts, if you brought the question to a live session.

## Homework 2: your own agent on ADK Go

**Lab:** [L2.3](Day2/labs/L2.3-byo-harness-adk-go/README.md).

Build your own agent with ADK Go, publish the image in a registry, and deploy it on your Platform as a `byo` harness. Give the image by digest. Ask the agent one question.

Put in `homework/hw2/`:

- Your changed `main.go`. Give the agent your own instruction or your own tool.
- The Harness and Agent manifests.
- A status line in which `Ready=True` and `status.workloadImage` is equal to your digest.
- The answer of the agent.

If the agent does not become Ready, add the output of `kubectl describe agent` and write what you tried.

## Homework 3: controlled access to tools

**Labs:** [L3.2](Day3/labs/L3.2-go-mcp-server/README.md) and [L3.3](Day3/labs/L3.3-keycloak-authz/README.md), part 1.

Deploy an MCP server with three tools behind the gateway. Set up two roles: one sees two tools, the other sees all three.

Put in `homework/hw3/`:

- The list of tools for each role.
- The answer of the gateway to a call without a token.
- The answer to a call of a tool that the role does not have. Write the exact text of the refusal.

## Homework 4: find the cause of a failure

**Lab:** [L4.3](Day4/labs/L4.3-fault-injection/README.md).

Run at least two drills on your own Platform. Break something, find the cause from a documented signal (an object status, an event, a controller log), not by guessing, and put the Platform back in a working state. The failures break only your own Platform.

Put in `homework/hw4/` a runbook table with two rows. Each row has: the symptom, the signal and the command that showed it, the cause, the fix.
