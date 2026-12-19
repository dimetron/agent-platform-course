# Recording of Day 1 demo 1 (read the sync) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13 on an existing Platform.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 1000
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# Day 1, demo 1: what ArgoCD installed, read from the terminal`
Enter
Sleep 1s
Type `task -s -d ../../../platform status`
Enter
Sleep 6s
Type `kubectl get ns kagent ate-system`
Enter
Sleep 4s
Type `kubectl get harnesses,modelconfigs -n kagent`
Enter
Sleep 5s
Sleep 4s
