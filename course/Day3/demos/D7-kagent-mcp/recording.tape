# Recording of demo D7 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a running Platform; CLUSTER names the kind cluster (default: platform).
# It types the demo's own commands and prints no secret. Recorded 2026-12-13 on an existing Platform.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 640
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && kubectl --context kind-${CLUSTER:-platform} -n kagent port-forward svc/kagent-controller 8083:8083 >/dev/null 2>&1 & sleep 3; clear"
Enter
Sleep 6s
Show
Type `# D7: kagent's own MCP endpoint. Which tools does it offer?`
Enter
Sleep 1s
Type `./mcp.sh tools/list | jq -r '.result.tools[].name' | column -c 110`
Enter
Sleep 6s
Type `# list the Agents`
Enter
Sleep 1s
Type `./mcp.sh tools/call '{"name":"list_agents","arguments":{"namespace":"kagent"}}' | jq -r '.result.content[0].text' | jq -c '[.agents[].name]'`
Enter
Sleep 6s
Type `# talk to one of them: a new Session starts`
Enter
Sleep 1s
Type `./mcp.sh tools/call '{"name":"invoke_agent","arguments":{"agent":{"namespace":"kagent","name":"k8s-agent"},"message":"How many nodes does this cluster have? One sentence."}}' | jq -r '.result.content[0].text'`
Enter
Sleep 40s
Sleep 4s
Hide
Type `kill %1`
Enter
Sleep 2s
