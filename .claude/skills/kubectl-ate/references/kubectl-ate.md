# kubectl-ate reference summary

Source: <https://github.com/agent-substrate/substrate/blob/main/docs/reference/kubectl-ate.md>, upstream `main` at commit `90c70ed99d806e449f2061c81c67e1be0adc6e67`, read 2026-12-07 (Europe/Prague). The course pin is the fork `kagent-dev/substrate` tag `v1.0.1` (since 2026-12-07); the copy of this file read here is from tag `v1.0.0`, and it is not re-read at `v1.0.1` (372 lines against 487 on main). Paraphrased; evidence `documented` unless marked.

> "Actors, workers, and actor templates are not Kubernetes CRDs." (fork v1.0.0 wording)

## Running and connecting

- Install by building `./cmd/kubectl-ate` with `go install`, or run from source. The course uses the pinned release binary instead (see SKILL.md).
- By default the CLI reads `~/.kube/config`, finds the `ate-api-server` pods and port-forwards for its gRPC calls. `--endpoint` bypasses the tunnel (for a pod in a namespace labelled `ate.dev/api-access=true`); the CLI still reads the server CA from the cluster.
- `--token-file` picks the credential; the default is a token for the shared `ate-client` ServiceAccount. `--trace` requests a server-side trace (kind overlay ships OTel Collector and Jaeger in `otel-system`).
- Global flags: `--kubeconfig`, `--context`, `--endpoint`, `--token-file`, `-o table|json|yaml`, `--preview`, `--trace`, `-v` (stackable), `--version`.

## Resources and commands

- **Get**: `get actors -a <atespace> | -A`, `get actor <name> -a <atespace> [-o yaml]`, `get workers [name] [-n ns] [-a atespace] [-l selector] [--sandbox-class gvisor|microvm]`, `top workers`. No default atespace.
- **Actor columns**: ATESPACE, NAME, TEMPLATE (`<atespace>/<name>`), STATE (RESUMING, RUNNING, SUSPENDING, SUSPENDED, CRASHED, DELETING, REVERTING), WORKER POD (`<none>` while suspended), WORKER IPS, VERSION (increments on each transition), AGE.
- **Worker columns**: NAME (opaque), POOL, STATE (ACTIVE, UNAVAILABLE, DRAINING), ACTORS (`allocated/capacity`), CPU(MILLICORES), MEMORY, POD, AGE.
- **Atespaces**: `create|get|delete atespace`. The isolation boundary; must exist before an actor is created in it; delete only when empty.
- **Actor templates**: immutable; `create actor-template -f`, `get actor-templates -a`, `delete actor-template` (also deletes the golden actor and golden snapshot). Columns: ATESPACE, NAME, GOLDEN TAG (`DISABLED` if opted out, empty while building), ERROR, AGE.
- **Lifecycle**: `create actor NAME --template T -a AS [--tag TAG]`, `update actor --template|--worker-selector` (template change needs SUSPENDED), `resume`, `suspend [--mode=sync]` (default: snapshot stays on the node, uploaded in the background), `revert` (back to last external snapshot), `delete`.
- **proxy actor**: forwards local ports to an Actor using client identity `spiffe://cluster.local/ns/ate-system/sa/atenet-client`, which the install must allow.
- **Snapshots and tags**: suspending creates a durable snapshot. `get tags -a|-A`, `create tag NAME -a AS --actor A [--scope published]`, `update tag --scope published|atespace`, `delete tag`; a tag owns its own copy of the snapshot.
- **Egress policies**: one per actor. `get|create|update|delete egress-policy <actor> -a AS [-f policy.yaml]`; update replaces the whole policy and needs matching `uid` and `version`; delete accepts `--uid` and `--version`.
- **Logs**: `logs actor NAME -a AS [-f] [-c container] [--source containers|lifecycle]`; streams only while RUNNING; stream is aggregated across worker reassignment.
- **Admin**: `admin make-ca-pool`, `make-jwt-pool`, `list-jwt-keys`, `add-jwt-key`, `activate-jwt-key`, `remove-jwt-key` (JWT key rotation).

## Differences: upstream main vs fork v1.0.0

| Topic | main | fork v1.0.0 |
|---|---|---|
| Resource list in description | adds CSI drivers, external volume classes | no |
| CSI Drivers section (`create/get/update/delete csi-driver`, `--preview`, `ExternalVolumes` gate) | yes | absent |
| External Volume Classes section | yes | absent |
| External Volumes section (`get external-volume(s)`) | yes | absent |
| `delete atespace` emptiness note | also lists external volumes | actors, templates, tags |
| Egress Policies intro links | includes a Network Egress guide | does not |
| Control-plane-only note | adds CSI drivers and external volume classes | actors, workers, templates |
| Everything else | same | same |

## What the installed binary lists

`kubectl-ate version v1.0.0 commit=563df06f6be751c101539986896c17c55aa22a9d built=2026-11-06 darwin/arm64`.
Top level: `admin completion create delete get help logs proxy resume revert suspend top update`.
`get`: `access-policy actor actor-template atespace egress-policy tag worker`. `top`: `worker`. `logs`: `actor`. `proxy`: `actor`. `admin`: the six subcommands above. `access-policy` is in `--help` but not in the reference (`get access-policy (-a <atespace> | --global)`). No csi-driver or external-volume command exists.
`logs actor` flags: `-a -c -f --source all|containers|lifecycle`; `-c _sandbox` shows runsc diagnostics.

## Observed output, kind `platform`, macOS arm64, 2026-12-07

```
$ kubectl ate get actors -A          # four rows, shortened
ATESPACE NAME             TEMPLATE                      STATE                  WORKER POD VERSION
kagent   session-01a24b…  kagent/e2e-hello-138cff1763d3 ACTOR_STATE_SUSPENDED  <none>     1
kagent   session-01a24b31… kagent/e2e-hello-e8cb746ab56d ACTOR_STATE_SUSPENDED <none>     6
$ kubectl ate get workers
POOL           STATE                ACTORS  CPU(MILLICORES)  MEMORY
kagent-default WORKER_STATE_ACTIVE  0/1000  0/12000          0/16358948Ki
$ kubectl ate top worker
POOL           CLASS   STATUS  CPU(CORES) MEMORY(bytes)
kagent-default gvisor  FREE    2m         18Mi
$ kubectl ate get tags -A    # SCOPE TAG_SCOPE_PUBLISHED, STATE Ready, FIDELITY SNAPSHOT_FIDELITY_VOLUMES
$ kubectl get workerpools -A
NAMESPACE NAME           DESIRED REPLICAS READY SANDBOXCONFIG   RESOLVED
kagent    kagent-default 1       1        1     gvisor-default  True
```

Every command also printed the `no --token-file given` Warning (stderr). Not run: `logs actor`, `proxy actor`, `get egress-policy`, `get access-policy`, any create/update/delete/suspend/resume/revert/admin command, `--trace`.
