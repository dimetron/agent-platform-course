# Recording of Day 4 demo 4 (a document, a router, a rejected graph) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Needs the kagent v1.0.1 checkout that the harness README names (course/harness/workflow-agent/_kagent).
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13, offline.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 600
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && cd ../../../harness/workflow-agent && clear"
Enter
Sleep 800ms
Show
Type `# Day 4, demo 4: a workflow as a document; the engine refuses a bad graph`
Enter
Sleep 1s
Type `go test ./... 2>&1 | tail -4`
Enter
Sleep 60s
Type `go run ./cmd/workflow-agent validate examples/llm-router.yaml`
Enter
Sleep 15s
Type `# an anti-example: the engine refuses it and says why`
Enter
Sleep 1s
Type `go run ./cmd/workflow-agent validate examples/anti/converging_routes.yaml`
Enter
Sleep 12s
Sleep 4s
