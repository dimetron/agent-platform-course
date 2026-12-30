# Tools of the Platform

Small Go commands with tests, each run through `Taskfile.yml` from `course/platform`. Ukrainian: [README.uk.md](README.uk.md).

| Folder | Task | What it does |
|---|---|---|
| `realmctl` | `task users -- list`, `grant`, `revoke`, `add`, `remove`, `role add`, `status`, `apply` | edits the realm roles and users in `components/keycloak/values.yaml` and, with `apply`, takes the change through Git to Keycloak |
| `meshctl` | `task mesh`, `task mesh-repair` | Istio Add-on: compares the pods of the mesh namespaces with what ztunnel serves; `repair` restarts the ones left outside |
| `versionctl` | `task check-versions`, `task verify-digests` | prints the pinned and the newest version of every component in `platform-lock.json`; `verify` checks that each chart with a digest in the lock file is still that digest in its registry. It changes nothing |
| `schedctl` | `task schedule -- list`, `create`, `delete` | lists, creates and deletes scheduled runs of an Agent (kagent `ScheduledRun`: cron runs, which have no CRD and no `kagent` CLI command) through the controller's gRPC API. It checks every answer and exits non-zero when the server does not show the result |

The installer TUI is in `../tui`. To test one: `go vet ./... && go test ./...` in its folder.
