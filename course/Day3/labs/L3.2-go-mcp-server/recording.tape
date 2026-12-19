# Recording of lab L3.2 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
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
Type `# L3.2: a Go MCP server, registered in kagent, used by an Agent`
Enter
Sleep 1s
Type `kubectl apply -f k8s/.rendered/10-deployment.yaml`
Enter
Sleep 4s
Type `kubectl -n kagent rollout status deploy/course-tools-mcp`
Enter
Sleep 25s
Type `kubectl apply -f k8s/20-remotemcpserver.yaml -f k8s/30-agent.yaml`
Enter
Sleep 5s
Hide
Type `kubectl -n kagent wait --for=condition=Ready agent/tools-demo --timeout=300s; clear`
Enter
Sleep 150s
Show
Type `kubectl -n kagent get remotemcpserver course-tools -o jsonpath='{.status.conditions[0].message}{"\n"}'`
Enter
Sleep 4s
Type `kubectl -n kagent get agent tools-demo`
Enter
Sleep 4s
Type `task -s -d ../../../platform chat AGENT=tools-demo TASK="Use get-sum to add 2 and 3."`
Enter
Sleep 45s
Sleep 3s
