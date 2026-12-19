# Recording of lab L2.1 (Day 2 demo 1: read the chain) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13 on an existing Platform.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 1100
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# L2.1: from an Agent to its revision, Harness, WorkerPool and Actor template`
Enter
Sleep 1s
Type `kubectl apply -f assistant-agent.yaml`
Enter
Sleep 5s
Hide
Type `kubectl wait --for=condition=Ready agent/assistant -n kagent --timeout=600s; clear`
Enter
Sleep 150s
Show
Type `AGENT=assistant NS=kagent ./trace-agent.sh`
Enter
Sleep 25s
Sleep 4s
