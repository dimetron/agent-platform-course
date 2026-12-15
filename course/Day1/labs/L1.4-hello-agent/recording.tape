# Recording of lab L1.4 (Day 1 demo 3: chat with the hello Agent) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13 on an existing Platform.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 640
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# L1.4: one Agent from a manifest, then two turns`
Enter
Sleep 1s
Type `kubectl apply -f hello.yaml`
Enter
Sleep 5s
Hide
Type `kubectl wait --for=condition=Ready agent/hello -n kagent --timeout=600s; clear`
Enter
Sleep 150s
Show
Type `kubectl get agent hello -n kagent`
Enter
Sleep 4s
Type `./chat.sh`
Enter
Sleep 60s
Sleep 4s
