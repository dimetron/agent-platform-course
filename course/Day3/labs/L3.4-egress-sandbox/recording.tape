# Recording of lab L3.4 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a Platform where the lab's prerequisites are in place (see the README);
# CLUSTER names the kind cluster (default: platform). It types the lab's own commands and prints no secret.
# Recorded 2026-12-13 on a cluster installed from scratch.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 600
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 500ms
Show
Hide
Type `K=../../../platform/bootstrap/kagent-cli.sh; kubectl -n kagent wait --for=condition=Ready sandboxtemplate/py-tools --timeout=300s ; clear`
Enter
Sleep 20s
Show
Type `# L3.4: a sandbox has no egress until a policy allows a host`
Enter
Sleep 1s
Type `A=$($K sandbox create py-tools --request-id a-$(date +%s) --name demo-a | awk 'NR==2{print $1}'); echo sandbox $A`
Enter
Sleep 25s
Type `$K sandbox exec $A -- python -c "$(cat probe.py)"`
Enter
Sleep 35s
Type `# allow PyPI: an EgressPolicy, and the template refers to it`
Enter
Sleep 1s
Type `kubectl apply -f 10-egresspolicy-pypi.yaml -f 21-sandboxtemplate-with-egress.yaml`
Enter
Sleep 6s
Hide
Type `sleep 8; kubectl -n kagent wait --for=condition=Ready sandboxtemplate/py-tools --timeout=300s ; clear`
Enter
Sleep 110s
Show
Type `B=$($K sandbox create py-tools --request-id b-$(date +%s) --name demo-b | awk 'NR==2{print $1}'); echo sandbox $B`
Enter
Sleep 25s
Type `$K sandbox exec $B -- python -c "$(cat probe.py)"`
Enter
Sleep 25s
Sleep 4s
Hide
Type `$K sandbox delete $A; $K sandbox delete $B`
Enter
Sleep 10s
Sleep 3s
