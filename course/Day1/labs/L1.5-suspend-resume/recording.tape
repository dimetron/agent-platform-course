# Recording of lab L1.5 (Day 1 demo 4: ask again after the Suspend) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13 on an existing Platform.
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
Type `# L1.5: a turn ends, the Actor is suspended; the next turn resumes it`
Enter
Sleep 1s
Type `SID=$(task -s -d ../../../platform session-new AGENT=hello); echo $SID`
Enter
Sleep 12s
Type `task -s -d ../../../platform chat SESSION=$SID TASK="Remember the word pelican."`
Enter
Sleep 30s
Type `kubectl ate get actors -a kagent | grep -E "NAME|$SID"`
Enter
Sleep 8s
Type `# the worker is free; ask again`
Enter
Sleep 1s
Type `task -s -d ../../../platform chat SESSION=$SID TASK="What word did I ask you to remember?"`
Enter
Sleep 40s
Type `kubectl ate get actors -a kagent | grep -E "NAME|$SID"`
Enter
Sleep 8s
Sleep 4s
Hide
Type `task -s -d ../../../platform session-delete SESSION=$SID`
Enter
Sleep 8s
