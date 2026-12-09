# L1.4 — Hello `Agent` through the gateway

Pins: kagent `v1.0.1` / agentgateway `v1.8.1` / fork `v1.0.1`; kind `v0.33.0` + node `v1.37.0`. Ukrainian: [README.uk.md](README.uk.md).

> **Role changed (small).** Same objects, new delivery and a new last step: in the Production install the manifest is committed to your Platform repo and ArgoCD syncs it, and you finish by finding the request as a **trace in Langfuse**. `kubectl apply -f hello.yaml` stays as the fallback and as the way to do it on the Simple-install cluster. `hello.yaml` still references the Harness `kagent-default` and the gateway Service of the 2026-11-15 design; check both against what the Platform repo creates.

> **Update 2026-12-07.** The Platform's gateway already has one `AgentgatewayBackend` named `llm`, for the model provider chosen at bootstrap (Ollama Cloud, OpenAI, Anthropic, Google AI Studio or OpenRouter; [Platform README](../../../platform/README.md)), and the Secret `llm-secret`. Superseded in this lab: any text that treats OpenAI as the only provider or names another backend or Secret, and the model name in `hello.yaml` (use the default model of your provider, or `LLM_MODEL`). The Agent still calls the gateway only. The rest of the text is not rewritten.

## Goal
Create an `Agent` that runs as a Substrate actor in a gVisor sandbox, whose model calls go through agentgateway, and chat with it from the CLI and the UI.

## Concepts you touch
- `ModelConfig` `gateway-openai`: `openAI.baseUrl` points at the in-cluster gateway Service; no `apiKeySecret`.
- `Agent` `hello`: `spec.template.inline` (model + prompt) and `spec.harnessRef: kagent-default` (runtime + Substrate settings). The Harness is not embedded.
- Compile pipeline (observed): Agent → template + harness → revision → ActorTemplate → golden snapshot. `Ready` means the golden snapshot exists.

## Steps
1. Read [hello.yaml](hello.yaml). Production install: add it to your Platform repo, commit, let ArgoCD sync. Fallback or Simple install: `kubectl apply -f hello.yaml`
2. Wait: `kubectl get agent hello -n kagent -w` until `Ready`.
3. Chat from the CLI: `./chat.sh` (session create, then two `agent invoke` calls). Note the printed `SESSION_ID`.
4. Chat from the UI: `kagent dashboard`, open Agents → hello → new chat.

6. Open Langfuse on localhost and find the trace for your request. Prompt and response content are captured by default in Learner environments.

## Expected output
```
agent.api.kagent.dev/hello created
NAME    ...  READY
hello   ...  True
SESSION_ID=<uuid>
I'm the Day 1 hello agent... (two sentences)
```

## Checkpoint
The agent answers in the CLI, a gateway log line (or request counter) proves the call went through the gateway, **and** the trace is visible in Langfuse (Simple-install cluster: no Langfuse, skip the trace).

## Fallback (gateway not working)
Edit `ModelConfig` to use `default-model-config`'s provider settings directly: remove `baseUrl`, add `apiKeySecret` with a Secret you create from `OPENAI_API_KEY` (`kubectl create secret generic openai -n kagent --from-literal=OPENAI_API_KEY="$OPENAI_API_KEY"`; compare with `default-model-config`). Or just set `modelConfig.name: default-model-config` in the Agent.

## Troubleshooting
| Symptom | Fix |
|---|---|
| Agent never `Ready` | `kubectl describe agent hello -n kagent`: conditions `Accepted`, `ResolvedRefs`, `Compatible`, `Ready`; does `kagent-default` exist? |
| Model call times out | Substrate builds a per-actor egress allowlist from the `baseUrl` host; IPs are not supported. |
| 404 from gateway | `baseUrl` must end in `/v1`; the client appends `/chat/completions` |
| `session create` output has no ID | Run with `--output-format json` and read `.session.id` (inferred from the proto) |
