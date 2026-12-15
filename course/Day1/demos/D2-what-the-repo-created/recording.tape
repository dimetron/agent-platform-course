# Recording of Day 1 demo 2 (what the Platform repo created) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform where that applies; CLUSTER names the kind cluster
# (default: platform) and kubectl's current context must be that cluster. It types the demo's own commands
# and prints no secret. Recorded 2026-12-13 on an existing Platform.
Output recording.gif
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 760
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# Day 1, demo 2: the Agents, AgentTemplates and models that came from the Platform repo`
Enter
Sleep 1s
Type `task -s -d ../../../platform agents`
Enter
Sleep 8s
Type `task -s -d ../../../platform templates`
Enter
Sleep 8s
Type `kubectl get modelconfigs -n kagent`
Enter
Sleep 4s
Sleep 4s
