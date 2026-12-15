# День 4, демо 4 — документ, router, відхилений граф

> Переклад з `README.md` (джерело: англійська).

Запускали 2026-12-13.

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці.

Офлайн, у `course/harness/workflow-agent` (потрібен checkout kagent `v1.0.1`, який називає README harness):

```bash
go test ./...
go run ./cmd/workflow-agent validate examples/llm-router.yaml
go run ./cmd/workflow-agent validate examples/anti/converging_routes.yaml
```

Перший документ валідний. Антиприклад відхилено на етапі `parse`: `function "classify" is not registered`, код виходу 1.
