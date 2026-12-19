# Recording of Day 4 demo 7 (the eval loop on a workflow Agent) with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder against a running Platform whose trace store is Phoenix (the default), where the
# throwaway Agent zz-opt-after exists (see the README); kubectl's current context must be that cluster.
# It prints no secret. Recorded 2026-12-19 on an existing Platform.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 720
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && cd ../../../harness/workflow-agent/evals && clear"
Enter
Sleep 800ms
Show
Type `# Day 4, demo 7: one hour of hill climbing on writer-critics, one commit for each step`
Enter
Sleep 1s
Type `git log --reverse --format='%s' --grep='^eval' -- . | cut -c1-90`
Enter
Sleep 4s
Type `# the stored evaluations: the baseline, the accepted round, the accepted document run again`
Enter
Sleep 1s
Type `go run . show results/round0-tune.json results/round2-tune.json results/round9-tune.json`
Enter
Sleep 8s
Type `# now live: the accepted document, 13 tuning cases, graded from the reply and the trace`
Enter
Sleep 1s
Type `go run . run -agent zz-opt-after -set tune -parallel 4 | head -6`
Enter
Sleep 100s
Sleep 5s
