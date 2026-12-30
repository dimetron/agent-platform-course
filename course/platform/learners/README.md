# Each learner's own agents, in their own namespace

Every folder `learners/<name>/` of this Platform repo becomes two ArgoCD Applications. `learner-<name>-namespace` is the Platform's part: the namespace `learner-<name>` and the Harness `kagent-default` in it. `learner-<name>` is yours: it applies the YAML files of the folder to that namespace. Several people can share one Platform: each has a folder, a namespace and an Application of their own, and an Agent name in one namespace does not clash with the same name in another.

The objects that do this are the ApplicationSets `learner-namespaces` and `learners` (`apps/templates/wave7-learners.yaml`). It lists the folders under `learners/` in Git again and again and keeps one Application for each. Allow about three minutes from the push to the new Application.

```bash
cp -r learners/_example learners/alex           # from course/platform; use your own name
# edit learners/alex/agent.yaml: change metadata.name and the system prompt
task push                                        # or git push, if your Platform repo is on GitHub
kubectl get applications -n argocd -l platform/learner=alex
kubectl get agents -n learner-alex               # Ready=True after the sync
```

Rules for a folder:

- The folder name is your name in the Platform: lower case letters, digits and hyphens. The namespace is `learner-<name>`.
- A folder whose name starts with `_` is left out. `learners/_example` is such a folder: copy it.
- Plain YAML files (`*.yaml`) in the folder itself; subfolders are not read. No Helm templates. Leave `metadata.namespace` out: ArgoCD puts everything in your namespace.
- Only kagent's own kinds (Agent, RemoteMCPServer, EgressPolicy and the others of `kagent.dev`) and ConfigMaps, and only in `learner-<name>`. The AppProject `learners` refuses anything else: a folder cannot add a Role, a Secret or a Deployment, and cannot write to `kagent` or to another learner's namespace.
- The model: `modelConfig: { name: learner-model-config, namespace: kagent }`. It is the Platform's default model through agentgateway, and only namespaces with the label `platform/learner=true` may use it (the Platform sets that label on your namespace). `default-model-config` refuses other namespaces.
- `task push` writes the list of folders to `learners/names.yaml`; Substrate needs each name to let your namespace use the model key. With your own Platform repo (`PLATFORM_REPO_URL`), add your name to that file yourself.
- No secrets in Git. A ModelConfig of your own would need a Secret in your namespace, which a folder cannot add.
- Your Agents run on the Platform's worker pool in `kagent`; their snapshots go to their own prefix, `s3://ate-snapshots/learner-<name>/`.

## This folder or `agents/`

|  | `learners/<name>/` | `agents/<name>/` |
|---|---|---|
| Namespace | `learner-<name>`, one per person | `kagent`, shared |
| ArgoCD Application | two per person: `learner-<name>-namespace` (the Platform's) and `learner-<name>` (yours) | one per agent: `agent-<name>` |
| AppProject | `learners` | `learner-agents` |
| For | each learner's own agents | the agents of the team that runs the Platform |

To turn both ApplicationSets off, set `learners.enabled` to `false` in `apps/values.yaml`.
