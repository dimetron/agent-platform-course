# Your own agents, one folder each

Every folder `agents/<name>/` of this Platform repo becomes one ArgoCD Application, `agent-<name>`. ArgoCD applies the YAML files of the folder to the namespace `kagent`. You add a folder and push: an Application and an Agent appear. You remove the folder and push: both go.

The object that does this is the ApplicationSet `learner-agents` (`apps/templates/wave7-learner-agents.yaml`). It lists the folders under `agents/` in Git again and again and keeps one Application for each. Allow about three minutes from the push to the new Application, and about two minutes for a removed folder to go.

```bash
cp -r agents/_example agents/my-agent          # from course/platform
# edit agents/my-agent/agent.yaml: change metadata.name and the system prompt
CLUSTER=platform ./bootstrap/push-to-gitea.sh  # or git push, if your Platform repo is on GitHub
kubectl get applications -n argocd -l platform/learner-agent=true
kubectl get agent my-agent -n kagent           # Ready=True after the sync
task chat AGENT=my-agent TASK="Hi"
```

Rules for a folder:

- The folder name is the Application name after `agent-`: lower case letters, digits and hyphens.
- A folder whose name starts with `_` is left out. `agents/_example` is such a folder: copy it.
- Plain YAML files (`*.yaml`) in the folder itself; subfolders are not read. No Helm templates.
- Only kagent's own kinds (Agent, ModelConfig, RemoteMCPServer, EgressPolicy and the others of `kagent.dev`) and ConfigMaps, and only in the namespace `kagent`. The AppProject `learner-agents` refuses anything else: a folder here cannot add a Role, a Secret or a Deployment. The Application then stays `OutOfSync` and its sync fails with "resource ... is not permitted in project learner-agents"; nothing of the folder is created.
- No secrets in Git. A ModelConfig names the Secret `agentgateway-virtual-keys`, which the Platform makes.

## This folder or `components/agents/custom/`

Both deliver an agent from Git. They differ in what ArgoCD shows you.

|  | `agents/<name>/` | `components/agents/custom/<file>.yaml` |
|---|---|---|
| ArgoCD Application | one for each agent: `agent-<name>` | all in the Application `agents`, with the Platform's own agents |
| Status and history | for each agent by itself | for all agents together |
| What a file may hold | kagent's kinds and ConfigMaps | anything the Application `agents` may create |
| Who writes there | you | you, and the agent `agent-builder` |

To turn the ApplicationSet off, set `learnerAgents.enabled` to `false` in `apps/values.yaml`.
