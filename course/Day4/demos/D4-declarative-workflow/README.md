# Day 4, demo 4 — a document, a router, a rejected graph

Ran 2026-12-13. Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder.

Offline, in `course/harness/workflow-agent` (it needs the kagent `v1.0.1` checkout that the harness README names):

```bash
go test ./...
go run ./cmd/workflow-agent validate examples/llm-router.yaml
go run ./cmd/workflow-agent validate examples/anti/converging_routes.yaml
```

The first document is valid. The anti-example is refused at the `parse` stage: `function "classify" is not registered`, exit status 1.
