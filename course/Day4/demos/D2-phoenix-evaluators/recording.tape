# Recording of Day 4 demo 2 (Phoenix scores one turn) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder against a running Platform whose trace store is Phoenix (the default);
# CLUSTER names the kind cluster (default: platform). It prints no secret. Recorded 2026-12-19 on an existing Platform (kagent 1.0.2, Phoenix 23.1.0).
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 720
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 800ms
Show
Type `# Day 4, demo 2: Phoenix scores every new answer; the evaluators come from Git`
Enter
Sleep 1s
Type `./evaluators.sh`
Enter
Sleep 5s
Type `./sampling.sh 1   # for the demo the two judges score every answer`
Enter
Sleep 4s
Type `SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent); echo $SID`
Enter
Sleep 10s
Type `task -s -d ../../../platform chat SESSION=$SID TASK="How many namespaces does this cluster have?"`
Enter
Sleep 35s
Type `clear; ./scores.sh $SID`
Enter
Sleep 75s
Type `./sampling.sh 0.1   # back to one answer in ten`
Enter
Sleep 6s
Hide
Type `task -s -d ../../../platform session-delete SESSION=$SID`
Enter
Sleep 8s
