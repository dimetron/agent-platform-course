# Recording of lab L3.5 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a Platform where the lab's prerequisites are in place (see the README);
# CLUSTER names the kind cluster (default: platform). It types the lab's own commands and prints no secret.
# Recorded 2026-12-14 on an existing Platform.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 760
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 500ms
Show
Hide
Type `kubectl --context kind-${CLUSTER:-platform} -n agentgateway-system port-forward svc/agentgateway-proxy 18091:8080 >/dev/null 2>&1 & sleep 3; export VKEY="$(kubectl --context kind-${CLUSTER:-platform} -n kagent get secret agentgateway-virtual-keys -o jsonpath='{.data.mcp}' | base64 -d)" TOKEN="$(../L3.3-keycloak-authz/get-token.sh bob)"; clear`
Enter
Sleep 8s
Show
Type `# L3.5: an A2A client through the Platform's gateway, with its own Keycloak token`
Enter
Sleep 1s
Type `kubectl apply -f gateway/a2a-route.k8s.yaml`
Enter
Sleep 8s
Type `# VKEY (a virtual key of the gateway) and TOKEN (bob's token) are exported, not shown`
Enter
Sleep 1s
Type `export GW=http://localhost:18091 AGENT=kagent/e2e-hello TEXT="Say hello in five words."`
Enter
Sleep 2s
Type `./curl-a2a.sh`
Enter
Sleep 35s
Sleep 4s
Hide
Type `kubectl delete -f gateway/a2a-route.k8s.yaml; kill %1`
Enter
Sleep 6s
