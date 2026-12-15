# Recording of lab L3.3 with VHS (https://github.com/charmbracelet/vhs): vhs recording.tape
# Run it from this folder, against a Platform where the lab's prerequisites are in place (see the README);
# CLUSTER names the kind cluster (default: platform). It types the lab's own commands and prints no secret.
# Recorded 2026-12-13 on a cluster installed from scratch.
Output recording.gif
Require kubectl
Set Shell "bash"
Set FontSize 15
Set Width 1280
Set Height 900
Set Padding 18
Set TypingSpeed 20ms
Hide
Type "export PS1='$ ' && clear"
Enter
Sleep 500ms
Show
Type `# L3.3: roles in the Keycloak token decide which tools a caller has`
Enter
Sleep 1s
Type `kubectl apply -f gateway/mcp-authz.k8s.yaml`
Enter
Sleep 6s
Type `./test.sh`
Enter
Sleep 20s
Type `# give bob the role mcp-admin, through Git`
Enter
Sleep 1s
Type `task -s -d ../../../platform users -- grant bob mcp-admin`
Enter
Sleep 12s
Type `task -s -d ../../../platform users -- apply`
Enter
Sleep 55s
Type `./test.sh 2>&1 | grep -A3 bob`
Enter
Sleep 20s
Sleep 4s
Hide
Type `task -s -d ../../../platform users -- revoke bob mcp-admin && task -s -d ../../../platform users -- apply`
Enter
Sleep 60s
Sleep 3s
