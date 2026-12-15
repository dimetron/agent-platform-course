# Recording of lab L4.2's offline demo (Day 4 demo 2: watch the gate flip) with VHS: vhs recording.tape
# Run it from this folder with AGENTEVALS_SRC (a checkout of agentevals v0.13.0) and AGENTEVALS (the CLI of
# 01-setup-cli.sh) exported. No cluster, no model call: it scores a recorded trace. Recorded 2026-12-13, offline.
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
Type `# L4.2: the same recorded trace, scored twice; the second time one expected tool is renamed`
Enter
Sleep 1s
Type `./04-offline-demo.sh 2>&1 | grep -E "PASS|FAIL|Expected|Actual|helm_|exit"`
Enter
Sleep 25s
Sleep 4s
