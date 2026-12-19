# Recording of lab L2.4 (Day 2 demo 2: the workflow graph, locally) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13, offline.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 560
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# L2.4: an ADK workflow with a human approval step; no cluster, no model`
Enter
Sleep 1s
Type `go test ./...`
Enter
Sleep 25s
Type `go run . console`
Enter
Sleep 10s
Type `refund for invoice 42`
Enter
Sleep 5s
Type `yes`
Enter
Sleep 5s
Ctrl+D
Sleep 2s
Sleep 4s
