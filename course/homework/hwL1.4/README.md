## L1.4 — Hello `Agent` через gateway
## hello.yaml

```
apiVersion: api.kagent.dev/v1alpha3
kind: Agent
metadata:
  name: hello
  namespace: kagent
spec:
  template:
    inline:
      description: Day 1 hello agent
      modelConfig:
        name: default-model-config
      systemPrompt: |
        You are the Day 1 hello agent. Answer in two sentences or fewer.
  harnessRef:
    name: kagent-default
```

## ./chat utility output evidence 
```
./chat.sh 
agent.api.kagent.dev/hello condition met
SESSION_ID=01a2661a-cd6a-7bd9-b754-d6893b2c8586
I'm "hello," a Day 1 hello agent: an AI assistant that can read and edit files, search, and run commands in your sandbox workspace. I can also ask you questions when I need clarification before continuing.
I'm "hello," a Day 1 hello agent that can read, edit, and search files and run commands in your sandbox workspace. I'll remember the word "pelican."
Keep SESSION_ID=01a2661a-cd6a-7bd9-b754-d6893b2c8586 for L1.5

```
## hello agent screenshot evidence
![Alt text](hello-agent-p1.png)

## langfuse screenshot evidence
![Alt text](langfuse-p1.png)
![Alt text](langfuse-p2.png)
