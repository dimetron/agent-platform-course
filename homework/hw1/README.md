# Homework 1 (Day 1)

Labs L1.0–L1.5. Branch: `homework1`.

## 1. ArgoCD: all Applications Synced and Healthy

27 Applications, 27 Synced, 27 Healthy, 0 OutOfSync, 0 Degraded.

![ArgoCD applications](screenshots/argocd-applications.png)

## 2. kagent UI after sign-in

Signed in as `learner`. The `hello` agent runs on `kagent-default`.

![kagent UI](screenshots/kagent-ui-hello-chat.png)

TODO: add a screenshot of the Keycloak SSO sign-in step if the mentor needs to see it.

## 3. Hello `Agent` manifest

Committed in this repository:

- [course/platform/components/hello-agent/hello.yaml](../../course/platform/components/hello-agent/hello.yaml)
- [course/platform/apps/templates/hello-agent.yaml](../../course/platform/apps/templates/hello-agent.yaml) (the ArgoCD Application that syncs it)

## 4. Hello agent in the CLI and its trace in Langfuse

Output of `./chat.sh` (L1.4):

```
agent.api.kagent.dev/hello condition met
SESSION_ID=01a2759c-b45c-758f-b2b3-484674c43090
Hello! I'm the Day 1 hello agent, designed to assist with your initial queries and guide you through your tasks. How can I help you today?
What should I do with the word 'pelican'?
Input required to continue this Session.
Keep SESSION_ID=01a2759c-b45c-758f-b2b3-484674c43090 for L1.5
```

The second answer is a question: the model called the `ask_user` tool instead of just confirming, so the Session is waiting for input. The same Session in the kagent UI:

![kagent UI, same Session](screenshots/kagent-ui-hello-chat.png)

Trace of this Session in Langfuse (filter `sessionId:01a2759c-b45c-758f-b2b3-484674c43090`, 9 observations: `a2a.request`, `invoke_agent hello`, `generate_content qwen...`, `HTTP POST`, `ask_user`):

![Langfuse trace](screenshots/langfuse-trace.png)

## 5. L1.5 note (suspend and resume)

Session `01a2759c-b45c-758f-b2b3-484674c43090`, watched with `./observe.sh`.

1. **After the turn:** the Actor went `ACTOR_STATE_SUSPENDED worker: <none>` -> `ACTOR_STATE_RUNNING` on worker `kagent-default-7965d96fb5-r4dhg` -> back to `SUSPENDED worker: <none>` within about 3 seconds after the answer (19:45:24 RUNNING, 19:45:27 SUSPENDED; second turn 19:46:20 and 19:46:24). Between turns there is no worker.
2. **Resume delay:** I never saw `RESUMING`. The state went from `SUSPENDED` (19:44:52) to `RUNNING` (19:44:55) in one 3-second step, so the resume took under 3 seconds. The first turn was `RUNNING` for about 30 seconds (19:44:55 to 19:45:24), the second, about 40 seconds after suspend, for about 15 seconds (19:46:08 to 19:46:20); most of that time is the model answering, not the resume.
3. **Survives / does not survive:** the conversation history survives suspend because it is stored in PostgreSQL (`kagent-pg`), not in the process. Anything held only in the memory of the agent process (for example a Go variable) does not survive.

<details>
<summary>observe.sh output (state changes only)</summary>

```
19:44:08 - 19:44:52  ACTOR_STATE_SUSPENDED worker: <none>
19:44:55 - 19:45:24  ACTOR_STATE_RUNNING   worker: kagent/kagent-default-7965d96fb5-r4dhg
19:45:27 - 19:46:05  ACTOR_STATE_SUSPENDED worker: <none>
19:46:08 - 19:46:20  ACTOR_STATE_RUNNING   worker: kagent/kagent-default-7965d96fb5-r4dhg
19:46:24 - 19:55:29  ACTOR_STATE_SUSPENDED worker: <none>
```

</details>

## 6. What would I keep in DurableDir, and what in memory?

When a turn ends, kagent suspends the Actor. A suspend keeps the files in the `DurableDir` (`/data`), but running processes and their memory are lost; on resume the containers start cold. So:

**Keep in DurableDir (`/data`) or PostgreSQL** (anything that must still be there after a suspend):
- the conversation and Session state (for example `/data/sessions.db`);
- the facts the user asked the agent to remember;
- results of work already done, and files the agent produced;
- anything that is slow or costly to rebuild.

**Keep in memory** (anything I can lose and rebuild):
- temporary variables and caches;
- partial results of the current turn;
- open connections and child processes. They do not survive suspend, so I reopen them after resume.

Rule: if losing it would be a bug, write it to `/data` or the database. If losing it only costs a little time, memory is fine.
