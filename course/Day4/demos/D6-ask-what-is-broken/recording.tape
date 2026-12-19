# Recording of Day 4 demo 6 (ask an agent what is broken) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder against a running Platform; kubectl's current context must be that cluster.
# It creates one broken throwaway Agent (drill 1 of lab L4.3), asks k8s-agent about it and deletes both the
# Agent and the Session. It prints no secret. Recorded 2026-12-19 on an existing Platform (kagent 1.0.2, Phoenix 23.1.0).
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 820
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# Day 4, demo 6: break one Agent, then ask an agent why it is not Ready`
Enter
Sleep 1s
Type `kubectl apply -f ../../labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml`
Enter
Sleep 12s
Type `kubectl -n kagent get agent zz-drill-model`
Enter
Sleep 4s
Type `SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent)`
Enter
Sleep 10s
Type `task -s -d ../../../platform chat SESSION=$SID TASK="The Agent zz-drill-model in the namespace kagent is not Ready. Why, and what is the fix?"`
Enter
Sleep 40s
Sleep 5s
Hide
Type `task -s -d ../../../platform session-delete SESSION=$SID; kubectl delete -f ../../labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml`
Enter
Sleep 12s
