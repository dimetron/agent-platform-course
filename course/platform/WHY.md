# Why the Platform is installed this way

This page gives the reason for each part of the automation. The steps themselves are in [README.md](README.md) and in lab L1.1.

## One script, then Git

`bootstrap/bootstrap.sh` does the only steps that are commands. Everything after it is a file in Git that ArgoCD applies.

| Step of the script | Why a script does it |
|---|---|
| 1. the kind cluster, proxy ARP on each node | ArgoCD cannot make the cluster it runs in. gVisor needs proxy ARP on the node for traffic between pods, and kind does not set it. |
| 2. ArgoCD, with its configuration, in one apply | ArgoCD cannot install itself. The configuration (URL, sign-in, health checks) goes in with the first apply, so its pods start once and are not restarted. |
| 3. the provider key as a Secret | A key must never be in Git. The script reads it from your shell or from `.env` and writes a Secret. |
| 4. the root Application | It is the one object that tells ArgoCD where the Platform repo is. |

The rule: if ArgoCD can do it, the script does not. That is why the script is short and why you can read it in one sitting.

## The root Application and its children

The root Application `platform` renders the chart in `apps/`. The chart holds one ArgoCD Application for each component. This is the "app of apps" pattern.

- **One Application for one component.** When Keycloak fails, the Application `keycloak` is red and the others are not. You see where to look.
- **A chart, not a list of files.** A switch (the trace store, an Add-on, the model provider) is one value of the root Application. `bootstrap.sh`, the installer and `task` set values; they do not edit files.
- **Versions in one file.** `platform-lock.json` is a values file of the root chart. A version is written once, and `task check-versions` compares that file with what is published.

## Sync waves

A wave is a number on an Application. ArgoCD starts wave N+1 only when every Application of wave N is Synced and Healthy.

| Wave | What is in it | Why here |
|---|---|---|
| -1 | namespaces | everything else lives in one |
| 0 | CRDs and operators | an object of a custom kind is refused until its CRD exists; an operator must run before its objects mean anything |
| 1 | generated secrets, the Substrate CA pools | later components read them at start |
| 2 | databases, the pod-certificate controller, Phoenix | a component that keeps data needs its database first; Phoenix needs only its namespace, so it starts early beside other slow ones |
| 3 | the trust-bundle gate | it waits until the certificates' trust bundles exist; without them the next wave would start pods that cannot get a certificate |
| 4 and 5 | Agent Substrate, Keycloak | the runtime for agents and the sign-in |
| 6 | kagent, agentgateway, the observability parts | they use the databases, the runtime and the sign-in |
| 7 | routes, the browser entry point, the collector | a route needs the gateway and the service it points to |
| 8 | agents | an Agent needs kagent, a model route and its tool servers |

A wave takes as long as its slowest Application. So a slow component is placed in the earliest wave it can run in.

Waves between Applications work only because ArgoCD is told how to judge the health of an Application (`bootstrap/argocd/argocd-cm.yaml`). Without that check an Application counts as healthy the moment it exists, and the next wave starts too early.

## Gitea in the cluster

ArgoCD reads from a Git repository. When you do not name one (`PLATFORM_REPO_URL`), the script installs a small Gitea in the cluster and pushes your working tree to it. You get GitOps on a laptop without an account anywhere, and `task push` is your `git push`. With your own repository on GitHub, Gitea is not installed.

## `task`

`task` only gives short names to commands. Each task is one or two lines you can read in `Taskfile.yml` and run by hand; `task` is optional. The reason for it is the cluster name, the context and the port: a task fills them in, so a command from the lab works on your cluster as written.

| You want to | Task | What it runs |
|---|---|---|
| install | `task up` | `bootstrap/bootstrap.sh` |
| see the state | `task status`, `task health` | `kubectl get applications`, `bootstrap/health.sh` |
| publish a change | `task push` | `bootstrap/push-to-gitea.sh` |
| prove the install | `task test` | `course/Day1/labs/e2e/test-day1-install.sh` with `REUSE=1` |
| talk to an agent | `task chat` | the `kagent` CLI |
| remove everything | `task down` | `kind delete cluster` |

## The install test

`test-day1-install.sh` asks the cluster the questions of labs L1.1, L1.3 and L1.4 and writes one line for each: PASS, FAIL, SKIP or WARN. A SKIP is not a pass: it means the question was not asked, and the line says why. The test is the proof of an install because a green ArgoCD page shows that objects exist, not that an agent answers.
