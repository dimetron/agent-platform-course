# Recording of lab L3.6 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a Platform where the lab's prerequisites are in place (see the README:
# the namespace l36, the two Secrets, the L3.2 image; platform/.rendered/00-services.yaml names that image);
# CLUSTER names the kind cluster (default: platform). It types the lab's own commands and prints no secret.
# Recorded 2026-12-13 on an existing Platform.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 760
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' K=../../../platform/bootstrap/kagent-cli.sh && clear"
Enter
Sleep 500ms
Show
Type `# L3.6: the workbench sends "Bearer placeholder"; the egress gateway decides what the service sees`
Enter
Sleep 1s
Type `kubectl apply -f platform/.rendered/00-services.yaml -f platform/10-workbench.yaml`
Enter
Sleep 6s
Hide
Type `kubectl -n l36 rollout status deploy/publish deploy/echo; kubectl -n kagent wait --for=condition=Ready sandboxtemplate/l36-workbench --timeout=300s; clear`
Enter
Sleep 110s
Show
Type `ID=$($K sandbox create l36-workbench --request-id l36-$(date +%s) --name l36 | awk 'NR==2{print $1}'); echo sandbox $ID`
Enter
Sleep 25s
Type `call() { $K sandbox exec $ID -- python -c "$(cat platform/call.py)" $1 2>&1 | grep -v ^Process; }`
Enter
Sleep 2s
Type `# 1. the policy names the host and nothing else`
Enter
Sleep 1s
Type `call publish`
Enter
Sleep 18s
Type `# 2. the policy names a Secret: the gateway injects it, the sandbox still holds none`
Enter
Sleep 1s
Type `kubectl apply -f platform/20-policy-secret.yaml && sleep 10 && call publish`
Enter
Sleep 32s
Type `# 3. a second host gets a JWT that Substrate issues for this Actor`
Enter
Sleep 1s
Type `kubectl apply -f platform/30-policy-actor-jwt.yaml && sleep 10 && call echo`
Enter
Sleep 32s
Type `# 4. suspend and resume: the policy follows the Actor`
Enter
Sleep 1s
Type `$K sandbox suspend $ID >/dev/null && $K sandbox resume $ID >/dev/null && sleep 6 && call publish`
Enter
Sleep 45s
Sleep 4s
Hide
Type `$K sandbox delete $ID`
Enter
Sleep 8s
