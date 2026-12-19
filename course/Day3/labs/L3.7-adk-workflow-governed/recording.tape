# Recording of lab L3.7 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a Platform where the lab's prerequisites are in place (see the README);
# CLUSTER names the kind cluster (default: platform). It types the lab's own commands and prints no secret.
# Recorded 2026-12-13 on a cluster installed from scratch.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 720
Set Padding 18
Set TypingSpeed 20ms
Sleep 4s
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 500ms
Type `# L3.7 part 1: the workflow graph under three controls, offline`
Enter
Sleep 1s
Type `go test ./... -v 2>&1 | grep -E -- '--- PASS|^ok'`
Enter
Sleep 25s
Type `go run .`
Enter
Sleep 12s
Sleep 3s
