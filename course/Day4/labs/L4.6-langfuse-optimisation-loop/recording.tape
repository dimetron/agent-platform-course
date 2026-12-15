# Recording of lab L4.6 (Day 4 demo 5: replay the recorded run and its patch) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13, offline.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 900
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# L4.6: the recorded optimisation run, and the patch it proposed`
Enter
Sleep 1s
Type `grep -n -E "score|[0-9]/[0-9]" out/run-2026-12-07.txt | head -14`
Enter
Sleep 6s
Type `cat out/llm-router.demo.patch`
Enter
Sleep 6s
Type `go vet ./... && go test ./...`
Enter
Sleep 40s
Sleep 4s
