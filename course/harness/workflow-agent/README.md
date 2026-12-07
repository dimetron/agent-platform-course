# workflow-agent: a declarative workflow as a `byo` harness on stock kagent

> **Status: UNTESTED on the Platform (draft 2026-12-07)** — kagent v1.0.1, ADK Go v2.9.0, agentgateway v1.8.1 (ADR-0008 stack; ADR-0020). Ukrainian: [README.uk.md](README.uk.md).
> What ran: `go build`, `go vet` and `go test` on a laptop, offline (section 9). The image build, the registry push, the deploy on the Platform, any chat, human-in-the-loop through the kagent UI and suspend/resume are **not run**.

## 1. What it is

A generic image that runs one `adk.declarative/v0.2` **AgentSystem** document (YAML: agents, graph nodes, CEL routes, callbacks) as a kagent `Harness` with `byo: {}`. The image holds no workflow-specific Go code. You give it a document, kagent gives it the model, the A2A server and the session store, exactly as in [L2.3](../../Day2/labs/L2.3-byo-harness-adk-go/README.md).

It is the course's version of the branch `feat/adk-declarative-workflows` (`dimetron/kagent`, commit `5e0ffea3`, Apache-2.0): the engine is that branch's `go/adk/pkg/declarative`, vendored; the runtime is that branch's `go/adk/examples/declarative/main.go`, changed so that it needs **no CRD change and no patched controller**. It compiles against `kagent/go` at tag v1.0.1.

| | The branch | This harness on stock kagent v1.0.1 |
|---|---|---|
| Document reaches the container | ConfigMap, `AgentTemplate.spec.workflowFrom`, controller validates and delivers it as `agent.workflow` | env path, inline env, `systemPromptFrom` ConfigMap, or baked into the image (section 3) |
| Validation | at reconcile: an invalid document sets `Compatible=False` | **at pod start**: the process exits with the validator's message; read the pod log |
| Prompt sources `instruction_from` | `config_map` inlined by the controller; `secret` and `env` handled | **only `env: NAME`** (a literal from `Harness.spec.env`). `config_map` and `secret` are refused at load with `must be resolved by the kagent controller` |
| Document recorded in revision provenance | yes, with its SHA-256 | no. The baked image digest identifies the document; for the other channels, set `WORKFLOW_DOCUMENT_SHA256` to pin it |
| Per-node author labels in the chat UI | yes (`AuthorMetadataKey`, PR #3675) | no: kagent v1.0.1 has no such metadata (`observed`, `go/api/a2a`); replies stream as separate artifacts |
| `bash` tool | registered | registered only with `WORKFLOW_ENABLE_BASH=true` |
| Needs | the fork's controller, CRDs and image | stock v1.0.1 controller and CRDs |

## 2. The document format in one table

Authoritative reference: [`docs/architecture/workflow-agents.md`](https://github.com/dimetron/kagent/blob/5e0ffea3a901ba0325a8c47525772e5237b6d24f/docs/architecture/workflow-agents.md) at the pinned commit (`documented`). The validator is the vendored `internal/declarative/validate.go`; unknown keys are errors.

| Part | What you write | Notes |
|---|---|---|
| Envelope | `apiVersion: adk.declarative/v0.2`, `kind: AgentSystem`, `agents:` | the first agent is the root |
| Agent classes | `Workflow`, `LlmAgent`, `SequentialAgent`, `ParallelAgent`, `LoopAgent` | `LlmAgent` needs `model` and `instruction` |
| Workflow nodes | `function`, `cel`, `tool`, `llm`, `agent`, `join`, `workflow`, `parallel_worker`, `dynamic`, `hitl` | `function`, `dynamic` need Go registered in the image: this harness registers **none**, so documents here use `cel`, `llm`, `agent`, `join`, `tool` (harness tools, MCP) |
| Edges | `edges: [{from, to, route?}]`, `START`, `DEFAULT` | mutually exclusive routes must not converge on a non-join node |
| CEL | `cel` nodes: `vars`, `routes` (first match wins), `output`, `state_delta`; `retry.when`; callbacks `before_model`/`after_model`/`before_tool`/`after_tool` as `when` + `reject`/`accept` | type-checked and cost-limited at load |
| `model:` | any label, for example `reviewer` | resolves to the Agent's model (section 4); `stub` is the offline model |
| Tools | harness tools `read_file`, `write_file`, `list_files` (and `bash` if enabled); `mcp_servers` with a Streamable HTTP URL | an MCP URL needs an egress allowance `[UNVERIFIED]` |

## 3. How the document gets in (evidence)

What a `byo` Harness can carry on kagent v1.0.1 (clone of tag `v1.0.1`, `observed` 2026-12-07):

| Fact | Where |
|---|---|
| `Harness.spec` has exactly `kagent`/`codex`/`claude`/`byo`, `workload` (image, command, args), `env`, `substrate`. **No volumes, no ConfigMap mount, no `envFrom`.** | `go/api/v1alpha3/harness_types.go:132-163` |
| `env` is a list of literal `name`/`value`, at most 100; secret-backed env is "deferred" | `harness_types.go:154-157`, `runtime_types.go:8-20` |
| An actor has at most **32** environment variables, each value at most **32,768** characters (kagent checks it; the controller itself adds about 9) | `go/core/internal/substrate/actor_template.go:34,100-101,257-258`; `docs/architecture/telemetry.md:160` |
| The only volumes an actor gets are `data`, `egress-trust`, `actor-identity` | `actor_template.go:122-126` |
| `AgentTemplate.systemPromptFrom` (a same-namespace ConfigMap key) is resolved at reconcile and placed **verbatim** in `ADKAgentConfig.instruction` when `promptTemplate` is unset | `go/core/internal/translator/template.go:29-43`, `compiler.go:292-296`, `adkconfig/builder.go:115` |
| That config travels in the bootstrap bundle (config plus agent card: 256 KiB), not in env | `docs/architecture/configuration-and-compilation.md` "Configuration delivery" |

So a mounted file (the branch's design) is not possible on stock v1.0.1. The harness reads the document from the first of these that exists (`cmd/workflow-agent/document.go`, tested):

| # | Channel | How | Size | Use it for |
|---|---|---|---|---|
| a | file path in the image: env `WORKFLOW_DOCUMENT=/etc/workflow/examples/<file>.yaml` | the image ships every file of `examples/` | image | choosing among the shipped examples without a rebuild |
| b | env `WORKFLOW_DOCUMENT_YAML` | the document inline in `Harness.spec.env` | 32,768 characters per value kagent-side; a kagent test fixture quotes a **4096-byte** Substrate limit for an env value `[UNVERIFIED]`, so keep it small | a tiny document |
| c | AgentTemplate `systemPromptFrom` (or `systemPrompt`) | the agent instruction holds the document; used when it contains `adk.declarative/` | 256 KiB bundle | **the ConfigMap path**: `manifests/agent-from-configmap.yaml`, `DOCUMENT_FILE=... ./apply.sh` |
| d | baked into the image at build time | `--build-arg WORKFLOW_DOCUMENT=<path>`, copied to `/etc/workflow/agent-system.yaml` | image | the default, and the Day 4 path: the digest identifies the document |

Order, first hit wins: `WORKFLOW_DOCUMENT` (must exist), `WORKFLOW_DOCUMENT_YAML`, a document in the instruction, the baked file. A prose instruction such as "You are a concise assistant." is ignored. Not run on a cluster: the claim that the instruction arrives verbatim is `observed` in source only.

## 4. Models and keys

Every `model:` label in the document resolves to the model of the Agent's `modelConfig` in the delivered config (`default-model-config` in the manifests, the Platform's gateway-backed ModelConfig): the label is a name, the Platform decides the model. This is how the branch's runtime does it. The ModelConfig's base URL is agentgateway, so the pod holds **no provider key** and none is in the image or in `Harness.spec.env`. Without a `modelConfig` on the Agent, labels become OpenAI-compatible model names at `OPENAI_BASE_URL` (a full DNS name, no key); if that variable is unset the start fails instead of calling api.openai.com. `WORKFLOW_STUB_MODEL=true` answers every call with the offline stub.

## 5. Files

```text
course/harness/workflow-agent/
  go.mod  go.sum            ADK Go v2.9.0, a2a-go v2.8.0; replace kagent/go => ./_kagent/go (v1.0.1 checkout, git-ignored)
  cmd/workflow-agent/       main.go (wiring), document.go (channels), registry.go (models, tools), *_test.go
  internal/declarative/     the vendored engine and its tests (Apache-2.0, see CHANGES.md)
  examples/                 llm-router.yaml, writer-critics.yaml, anti/*.yaml (rejected on purpose)
  manifests/                harness-and-agent.yaml (baked document), agent-from-configmap.yaml (ConfigMap)
  Dockerfile  build-push.sh  apply.sh
  LICENSE  NOTICE  CHANGES.md  README.md  README.uk.md
```

## 6. Build and deploy (UNTESTED, never run)

Needs the Day 1 Platform, Docker with buildx and the registry on `localhost:5001` that L2.3 also assumes (`[UNVERIFIED]` that the Platform provides it; see the L2.3 note).

```bash
git clone --depth 1 --branch v1.0.1 https://github.com/kagent-dev/kagent "$HOME/src/kagent-v1.0.1"
export KAGENT_SRC="$HOME/src/kagent-v1.0.1"
cd course/harness/workflow-agent
./build-push.sh                                  # bakes examples/llm-router.yaml; prints IMAGE_REF=...@sha256:...
export IMAGE_REF=localhost:5001/workflow-agent@sha256:<64 hex>
./apply.sh                                       # Harness + Agent "workflow-agent"; waits for Ready
```

Another shipped document without a rebuild: uncomment `WORKFLOW_DOCUMENT` in `manifests/harness-and-agent.yaml`. A document from a ConfigMap:

```bash
DOCUMENT_FILE=examples/writer-critics.yaml ./apply.sh      # Agent "workflow-agent-cm"
```

Check the document the pod loaded: the start log has `workflow document source=... sha256=...`.

## 7. Chat (needs the Day 1 gateway)

```bash
kagent agent session create --agent workflow-agent -n kagent
kagent agent invoke --session <ID> --task "Why is the sky blue?" -n kagent
```

Expected for `llm-router`: a classifier reply, then one handler reply (`answer_question`). Not run. Human-in-the-loop (`hitl` nodes) through the kagent UI is `[UNVERIFIED]`: the branch has no `adk_request_input` bridge.

## 8. Break it on purpose

Bake or deliver `examples/anti/converging_routes.yaml`: the pod must fail to start with `non-JoinNode fan-in`. The four documents in `examples/anti/` are the shapes the engine refuses; `fan_out_without_gather` is refused on the first turn, not at start.

## 9. Offline tests and evidence

```bash
cd course/harness/workflow-agent
ln -s "$KAGENT_SRC" _kagent                      # once; go.mod replaces kagent/go with it
go build ./... && go vet ./... && go test ./...
```

No network and no key are needed: the model is a scripted stub. The tests: the vendored engine tests; each example loaded and run one turn with a scripted model, checking the **route taken** (`llm-router`: four classifier replies, three handlers and the off-script `DEFAULT`; `writer-critics`: publish on approval, stop at turn 5); four anti-pattern documents rejected; the four delivery channels and their order; the digest pin; prompt sources the controller would have resolved; the model resolver; the kagent executor streaming artifacts.

| Claim | Label | Detail |
|---|---|---|
| Builds, vets, all tests pass: kagent v1.0.1 packages + ADK Go v2.9.0 (the default) | `observed locally` | go1.27.4 darwin/arm64, 2026-12-07; needs `a2a-go v2.8.0`. kagent's own `adk/pkg/agent.CreateLLM` does **not** compile on ADK v2.9.0 (its model types lack `Capabilities()`), so the harness builds the model with ADK's `openaimodel` instead (CHANGES.md item 10): OpenAI-compatible ModelConfig only |
| Same, ADK Go v2.6.0 (the fallback, `-tags adk_v26`) | `observed locally` | passes; without the tag it fails `adk29.go:12:44: undefined: adkmodel.Capabilities` |
| Builds, vets, all tests pass: kagent `main` (`ef26b1d`, 2026-12-04) + ADK Go v2.9.0 | `observed locally` | no tag; `replace` to the main checkout, `substrate v1.1.0-alpha1`, regenerated `go.sum` |
| A v2.9.0 image runs against the v1.0.1 controller | `[UNVERIFIED]` | only compilation is proven; the bootstrap contract, TaskStore and snapshots were never exercised with this combination |
| The engine needs only `ParseConfig` removed | `observed locally` | CHANGES.md items 2-3 |
| Image build, registry push | not run | |
| Deploy on the Platform, Agent `Ready`, `workloadImage` equals the digest | not run | `kubectl apply --dry-run=server` of both manifests against the `kind-platform` CRDs (v1.0.1) passed with a placeholder digest; the raw files are rejected on the digest pattern, as designed |
| Chat, model call through agentgateway, egress from the actor | not run | `[UNVERIFIED]` |
| HITL through the kagent UI, suspend/resume with a snapshot | not run | `[UNVERIFIED]` |
| The instruction reaches the runtime verbatim (channel c) | `observed` in v1.0.1 source only | never run |

Result lines (`go1.27.4 darwin/arm64`, 2026-12-07, `observed locally`). 0 failures in every run; the count was measured on an earlier v2.6.0 run: 86 top-level tests, 219 with subtests.

```text
# kagent v1.0.1 packages + ADK Go v2.9.0 (default build)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.436s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.762s

# kagent v1.0.1 packages + ADK Go v2.6.0 (go build -tags adk_v26; go.mod: adk v2.6.0, a2a-go v2.7.0)
go build -tags adk_v26 ./...  -> exit 0
go vet -tags adk_v26 ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.420s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.707s

# kagent main ef26b1d + ADK Go v2.9.0 (go.mod replace -> main, substrate v1.1.0-alpha1)
go build ./...  -> exit 0
go vet ./...    -> exit 0
ok  	example.invalid/course/workflow-agent/cmd/workflow-agent	1.248s
ok  	example.invalid/course/workflow-agent/internal/declarative	1.450s

# what fails if the harness keeps kagent's agent.CreateLLM on ADK v2.9.0
_kagent/go/adk/pkg/agent/agent.go:479:10: cannot use ... (value of type *models.OpenAIModel) as "google.golang.org/adk/v2/model".LLM
  value in return statement: *models.OpenAIModel does not implement ... (missing method Capabilities)   (same for Mistral, Ollama, Bedrock, Anthropic, SAP AI Core)
```

The `-tags adk_v26` and `main` runs used scratch copies of this folder with a regenerated `go.sum`.

## 10. Using it from Day 4 (L4.5)

Path `course/harness/workflow-agent`. A learner builds the image from a v1.0.1 checkout (`KAGENT_SRC`, `./build-push.sh`), sets `IMAGE_REF`, runs `./apply.sh`, and chats with `workflow-agent`. To run **their own** document: `WORKFLOW_DOCUMENT=path/to/doc.yaml ./build-push.sh` (baked, the digest changes with the document) or `DOCUMENT_FILE=doc.yaml ./apply.sh` (ConfigMap, no rebuild). Offline check first: `go test ./...`. Say in the lab that the branch is not upstream, the controller path (`workflowFrom`) is a preview, and this folder is `UNTESTED` on the Platform.

## 11. Licence

The course repository is MIT. **This folder carries Apache-2.0 code** (the vendored engine and the runtime derived from it): see [LICENSE](LICENSE), [NOTICE](NOTICE) and [CHANGES.md](CHANGES.md). Keep them with the code if you copy it elsewhere.
