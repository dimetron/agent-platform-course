name: agent-memory-platform
description: Install, configure or debug agent memory in the Platform under course/platform (the agent-memory ArgoCD Application - kbnook, an MCP server with notebooks of markdown notes kept in RustFS). Use when giving an Agent a memory, adding a notebook, changing the bucket, the default notebook or the kbnook version, reading the notes from the S3 store, or when the RemoteMCPServer agent-memory is not Accepted or a note is lost or refused.

# Agent memory in the Platform

The image is `images.agentMemory` in `platform-lock.json`, by digest.

Status: `observed` on 2026-12-20 on an existing cluster (macOS arm64, Istio Add-on on), applied with `kubectl`, not through ArgoCD and not from scratch. In Git the Agents `agent-builder`, `monitor-*`, `claude` and `pi-go` have the memory tools; two of them ran with the tools as temporary copies (`monitor-kagent`, `claude`), `pi-go` and `agent-builder` did not. No Day teaches it.

## Where things are

| What | Where |
|---|---|
| The Application `agent-memory` (wave 6) | `apps/templates/wave6-kagent-gateway.yaml` |
| Deployment, Service, NetworkPolicy | `components/agent-memory/templates/agent-memory.yaml` |
| The bucket, the copy of the S3 credentials, the rule into `ate-system` | `components/agent-memory/templates/s3.yaml` (Sync hook Job `agent-memory-s3`) |
| Bucket, prefix, default notebook | `components/agent-memory/values.yaml` |
| The namespace `agent-memory` | `components/namespaces/namespaces.yaml` |
| The gateway backend, the route `/mcp/agent-memory`, the RemoteMCPServer `agent-memory` in `kagent` | `components/agentgateway/templates/mcp.yaml` (the list `$servers`; Application `agentgateway-routes`) |
| The check | `5-mcp-through-gateway` in `course/Day1/labs/e2e/test-day1-install.sh` |

## How it works

- kbnook serves MCP over Streamable HTTP on port 8080: `/mcp` is the default notebook (`KBNOOK_NOTEBOOK`, here `agents`), `/mcp/<notebook>` another one. Ten tools: `notebook_list`, `notebook_create`, `note_write`, `note_read`, `note_edit`, `note_list`, `note_search`, `note_delete`, `adr_create`, `adr_update`.
- A notebook is a folder of markdown files with frontmatter (Open Knowledge Format v0.2). With `KBNOOK_DATA=s3://agent-memory/notebooks` the files are objects in the Platform's RustFS: `notebooks/bundles/<notebook>/<note>.md`, plus `index.md`, `log.md` and `notebooks/notebooks/<notebook>.json`. There is no database and no volume: the pod is stateless.
- An Agent gets the memory by naming the RemoteMCPServer `agent-memory` under `tools`, with the tool names it may call. The call goes Agent, agentgateway (virtual key), kbnook.

## Rules that bite

1. **Every Agent on `agent-memory` shares the notebook `agents`.** The gateway's backend has one fixed path (`/mcp`), so the URL cannot name a notebook per Agent. For notes of its own an Agent calls `notebook_create` once and then passes `notebook` in every call; a call that names a notebook nobody created is refused (`not found`).
2. **Notebooks separate data, not callers.** Whoever reaches kbnook reads and writes every notebook. Here only the gateway's pods reach it (NetworkPolicy), and the gateway wants a virtual key. `KBNOOK_TOKEN` is not set; do not expose the Service another way without it.
3. **The S3 store must support conditional writes** (`If-Match`, `If-None-Match` on PutObject): kbnook refuses a write whose `if_version` is stale. RustFS `1.0.3` does.
4. **`note_delete` is a tool like the others.** Give an Agent only the tools it needs; leave `note_delete` and `notebook_create` out unless the Agent's job needs them.
5. **Deleting the bucket deletes the memory.** The bucket is not an ArgoCD resource (the Job makes it), so no prune removes it; a new cluster starts empty. RustFS's own volume goes with the cluster.
6. **The namespace is outside the Istio mesh** (the Add-on's list `ambientNamespaces` does not name it). The gateway, in the mesh, reached it and the NetworkPolicy matched.
7. **The image tag has no `v`:** `ghcr.io/dimetron/kbnook:0.0.6`, while the Git tag is `v0.0.6` (the pin since 2026-12-26; its pod ran in the install from scratch that day, no memory tool call was made). A new version is a pin change: lock file, proposal, Dmytro's yes.

## Giving an Agent a memory

```yaml
# in the Agent's tools list, as in components/agents/custom/k8s-agent.yaml
- mcp:
    server: { kind: RemoteMCPServer, name: agent-memory }
    tools: [note_search, note_read, note_write, note_edit, note_list]
```

Tell the Agent in its system prompt when to read (search the notebook before a task of a kind it has done before) and when to write (a fact that will matter next Session, with a title and a one-line description). Without that it will not call the tools. Every Agent shares one notebook, so its prompt also names an id prefix for its notes (`monitor-kagent/`, `claude/`). `observed` 2026-12-20: a copy of `monitor-kagent` wrote `monitor-kagent/last-report` and, in a new Session, reported what changed since it; a copy of `claude` wrote a note when asked to remember a fact and found it in a new Session.

Who has the tools today: `agent-builder` (`components/agents/templates/agent-builder.yaml`), the monitors (`monitors.yaml`), `claude` and the AgentTemplate `pi-go` (`components/harnesses/templates/`). `pi-go` needs no new EgressPolicy: the gateway's host is already in `pi-go-model-egress`.

## Evaluators for the memory tools

With the trace store `phoenix`, three of the default evaluators watch the memory (`components/agents/values.yaml`, `phoenixEvaluators`; how they are installed and changed: `phoenix-evaluators-platform`, `phoenix-rubric-evaluators`).

| Evaluator | Kind | Scores | Labels |
|---|---|---|---|
| `memory_tool_outcome` | code | every call of a memory tool (`execute_tool note_*`, `adr_*`, `notebook_*`) | `ok`, `not_found`, `conflict`, `failed` |
| `memory_note_hygiene` | code | the same calls | `ok`; `tool_not_allowed` (a tool outside the five the Platform gives); `secret` (a written note carries something like a key or a password); `no_prefix` (a written note is not under `<agent>/`) |
| `memory_recall_grounded` | rubric (one model call per answer) | the final answer of an agent whose system prompt has the memory section (the words "outlives the Session") | `yes`, `no`, `not_applicable` |

- The code evaluators read `gen_ai.tool.name`, `gen_ai.tool.call.arguments` and `gen_ai.tool.call.result`, the attributes kagent `1.1.0` writes on a tool span (`1.0` wrote `gcp.vertex.agent.tool_response`; `tool_call_failed` reads both since 2026-12-20).
- A failed call on kagent's ADK Harness has no result on its span, only `error.type` and the status message: `memory_tool_outcome` reads the message for `not found` and `conflict`.
- `observed` 2026-12-20 on real turns of `monitor-adk` and on `claude`'s tool test: `ok` for reads and writes, `tool_not_allowed` for `note_delete`, `adr_create` and `adr_update`; the rubric answered `yes` on a report that cited its note. Its first wording also judged facts from GitHub and answered `no` on a correct report; the sentence now says other tools are not judged. `secret`, `no_prefix` and `conflict` were seen only on made-up inputs.
- `secret` is a list of marks in `memory_note_hygiene.py` (`sk-`, `ghp_`, `bearer `, `password=`, ...): it misses a secret without a mark and flags a note that only talks about one.
- The rubric sees only agents on kagent's own ADK Harness: the Claude Harness sends other spans.

## Known failures

- **`claude` calls `note_delete`, `adr_create` and other tools its Agent does not list.** The Claude Harness does not apply the `tools` list of an MCP server: the model gets all ten tools. `memory_note_hygiene` labels such a call `tool_not_allowed`. To stop it and not only see it, a per-tool rule at the gateway is needed (lab L3.3); the Platform has none for this server.

- **`pi-go` has the server in its AgentTemplate and no `note_` tool at run time.** The pi-go Harness (`v0.4.9`, kagent `1.1.0`) gives the model none of the MCP servers of its template: asked for its tools, it listed only its own (read, write, bash, ...), neither `note_search` nor `k8s_get_resources`. That is a limit of the Harness, not of this component; the entry in the template is ready for the version that loads them. **Cause and fix (2026-12-20):** kagent `1.1.0` no longer sets `KAGENT_CONFIG_JSON`; the workload gets `KAGENT_BOOTSTRAP_JSON` and must fetch its configuration from the controller, which pi-go `v0.4.9` does not do. The fix is pi-go pull request 511 (`dimetron/pi-go`, open, in no release). With an image built from that branch the Agent `pi-go` listed the tools of all four servers, got exactly the five `note_` tools of its list, and wrote and read `pi-go/mcp-check`. The cluster runs that image from the local registry (`192.168.97.2:5000/dimetron/pi-go-kagent@sha256:958b7655...`, root Application parameter `harnesses.piGo.image`); the lock file still pins `v0.4.9`, which has the fault.

- **The pod stays in `CreateContainerConfigError`:** the Secret `agent-memory-s3` is missing; the Job writes it. `kubectl -n agent-memory logs job/agent-memory-s3`.
- **The Job says "the S3 store did not answer":** RustFS is not up, or the NetworkPolicy `rustfs-from-agent-memory` in `ate-system` is missing.
- **RemoteMCPServer `agent-memory` not Accepted:** the route or the backend `mcp-agent-memory` in `agentgateway-system` is missing (Application `agentgateway-routes`), or the pod is not ready.

## How to verify

```sh
C="--context kind-platform"
kubectl $C -n agent-memory get deploy,job
kubectl $C -n agent-memory logs deploy/agent-memory | tail -3      # "serving on http" with data s3://agent-memory/notebooks
kubectl $C -n kagent get remotemcpserver agent-memory -o jsonpath='{.status.conditions[0].message}{"\n"}'   # Discovered 10 MCP tools
```

Render without a cluster: `helm template t course/platform/components/agent-memory --set image=x --set toolsImage=y`.

Not run: a sync through ArgoCD, an install from scratch, `pi-go` and `agent-builder` with the tools, two writers at once, a restart of RustFS, the install without the Istio Add-on.
