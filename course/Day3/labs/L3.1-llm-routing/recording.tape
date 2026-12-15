# Recording of lab L3.1 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a Platform where the lab's prerequisites are in place (see the README);
# CLUSTER names the kind cluster (default: platform). It types the lab's own commands and prints no secret.
# Recorded 2026-12-13 on a cluster installed from scratch.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 560
Set Padding 18
Set TypingSpeed 20ms
Sleep 4s
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 500ms
Type `# L3.1 part C: failover on the Platform. openai-secret holds a wrong key on purpose`
Enter
Sleep 1s
Type `kubectl apply -f k8s/02-failover-backend.yaml`
Enter
Sleep 5s
Type `kubectl -n agentgateway-system get agentgatewaypolicy llm-failover-eviction -o jsonpath='{.status.ancestors[0].conditions[*].message}{"\n"}'`
Enter
Sleep 4s
Type `# six calls: three 401 from the primary, then the fallback answers`
Enter
Sleep 1s
Type `./test.sh platform`
Enter
Sleep 40s
Sleep 3s
