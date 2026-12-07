# L4.5 — A declarative CEL agent: run the course harness, break the document, preview `workflowFrom`

> Українською: [README.uk.md](README.uk.md). **Status: UNTESTED, written 2026-12-07 for ADR-0020. Nothing in this lab was run on the Platform.** Optional homework, about 2 h. The harness it uses is the course's own, in [`course/harness/workflow-agent/`](../../../harness/workflow-agent/README.md), which was being written on 2026-12-07 and is itself `UNTESTED` on the Platform. The example document is `course/harness/workflow-agent/examples/llm-router.yaml` (from `dimetron/kagent@5e0ffea3`, Apache-2.0; attribution is kept in that folder, so this lab holds no copy). Lecture: [Day 4, block 5](../../Lecture.md).

**Goal.** Run a workflow written as an `adk.declarative/v0.2` YAML document (CEL for routing, `llm` nodes for model calls) on stock kagent `v1.0.1` as a `byo` image, break the document on purpose, and see what the controller path (`workflowFrom`, preview) would add.

**Prerequisites.** L2.3 (a `byo` Harness, digest-pinned image) and L2.4 (a workflow graph in Go). Day 1 Platform running; a model route through agentgateway (Day 3). Docker with buildx, Go, `git`, `kubectl`, the `kagent` CLI `v1.0.1`.

## What is true today (read before you start)

| Fact | Label |
|---|---|
| The format is not in any kagent release, `v1.0.1` included. Upstream PR #3673 is stale, #3676 (library core) was closed 2026-12-06 | `documented` (`research/notes/ADK-MATERIALS-REVIEW-2026-12-07.md`, read 2026-12-07) |
| ADK Go has no public declarative loader and no evaluation package | `documented` (same note, ADR-0020) |
| The course harness vendors the branch's `declarative` package and a runtime derived from it, and needs no CRD or controller change on stock `v1.0.1`. Its README reports `go build`, `go vet` and `go test` passing offline on a laptop on 2026-12-07 | `observed` by its author, locally; **not rerun by this lab's author** |
| Image build, registry push, deploy on the Platform, a chat, `hitl` through the kagent UI | not run (the harness README says so) |
| `AgentTemplate.spec.workflowFrom` is not in the `v1.0.1` CRDs; it exists on the branch only | `observed` (branch diff) |
| On stock `v1.0.1` an invalid document fails **at pod start** (read the pod log), not at reconcile with `Compatible=False` | `documented` (harness README, section 1) |

## Part A — offline: read, test, break the document (45 min)

1. Read `course/harness/workflow-agent/README.md` sections 1 to 4 and 9. Read `examples/llm-router.yaml` (its header names the source). Draw the graph: START, `classify`, `route`, three branch nodes; mark the `routes` rule behind each branch and the edge that takes `DEFAULT`.
2. Run the offline tests as its section 9 says (`ln -s "$KAGENT_SRC" _kagent`, then `go build ./... && go vet ./... && go test ./...`; needs a `v1.0.1` checkout of kagent, no network, no key; the model is a scripted stub). Expected: all pass. Write down your Go version and the result.
3. Break the document. The folder ships four refused documents in `examples/anti/` (`unconditional_cycle`, `converging_routes`, `fan_out_without_gather`, `schema_mismatch`); read each and say which rule it breaks. Then write two of your own on a copy of `llm-router.yaml`: (a) end a branch on a `tool` node; (b) make two concurrently running nodes write the same `output_key`. Expected messages are in `validate.go` of the branch (`observed`): "terminal tool node emits structured output that A2A clients do not display; end the branch with a function node" and "... both write the state key ...; give each its own output_key". How to feed your document to the tests or the binary is in the harness README (`WORKFLOW_DOCUMENT`); whether the validator message reaches the log as quoted is `[UNVERIFIED]`.

## Part B — run it as a `byo` image on stock `v1.0.1` (about 1 h)

Follow section 6 of the harness README: build with `./build-push.sh` (it bakes `examples/llm-router.yaml` and prints `IMAGE_REF=...@sha256:...`), `export IMAGE_REF`, `./apply.sh`, wait for Ready. Needs the registry on `localhost:5001` that L2.3 also assumes (`[UNVERIFIED]` that the Platform provides it).

1. Check the pod's start log line `workflow document source=... sha256=...`: that digest identifies your document.
2. Invoke with the ten messages of `../L4.6-langfuse-optimisation-loop/dataset.jsonl`: `kagent agent invoke --session <ID> --task "..." -n kagent`. Expected for `llm-router`: a classifier reply, then one handler reply. Check: a question is answered in at most three sentences; an exclamation gets one short sentence with no question; an off-script classifier reply takes `DEFAULT`.
3. Open Langfuse (`http://langfuse.localhost:8080`). **On 2026-12-07 no agent-runtime spans were seen there (0 spans, cause unknown)**: whatever you see is a finding; write it in the table.
4. Break it on purpose: bake `examples/anti/converging_routes.yaml` and confirm the pod fails to start with `non-JoinNode fan-in` (harness README, section 8).
5. Other ways to deliver a document (env, ConfigMap through the Agent's instruction) are in the harness README, section 3; they are not required here.

## Part C — preview: the controller path (instructor, a separate cluster)

`AgentTemplate.spec.workflowFrom` is on the branch only: a ConfigMap key, validated at reconcile (`Compatible=False`, reason `UnsupportedConfiguration` for a bad document), delivered with a SHA-256 in the revision provenance (`documented`). Build the controller, CRDs and `workflow-agent` image from commit `5e0ffea3` on a **separate kind cluster**; mixing a branch controller with `v1.0.1` breaks "build against the same kagent as the controller" (`inferred`). Apply the branch's `go/adk/examples/workflow/llm-router/manifests.yaml`. **Do not run the branch's `deploy.sh`**: it is hard-wired to the author's k3s over `ssh k3s` and a `localhost:5001` registry (`observed`). Not run.

## Evidence

| Step | Result | Label |
|---|---|---|
| A2 offline tests of the harness | not run by this lab; author's laptop run reported | `observed locally` (harness README) |
| A3 your two broken documents | not run | `UNTESTED` |
| B image build and push | not run | `UNTESTED` |
| B Agent Ready, ten messages routed | not run | `UNTESTED` |
| B3 runtime spans in Langfuse | not run (0 seen on 2026-12-07 for the gateway-only chat) | `[UNVERIFIED]` |
| C `workflowFrom` on a separate cluster | not run | `UNTESTED` |

## Cleanup

Delete the Agent and Harness (`kubectl delete` of what `apply.sh` made); remove the `_kagent` symlink. Revert any Platform repo change through Git. Do not edit files under `course/harness/`.
