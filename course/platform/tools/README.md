# Tools of the Platform

Small Go commands with tests, each run through `Taskfile.yml` from `course/platform`. Ukrainian: [README.uk.md](README.uk.md).

| Folder | Task | What it does |
|---|---|---|
| `realmctl` | `task users -- list`, `grant`, `revoke`, `add`, `remove`, `role add`, `status`, `apply` | edits the realm roles and users in `components/keycloak/values.yaml` and, with `apply`, takes the change through Git to Keycloak |
| `meshctl` | `task mesh`, `task mesh-repair` | Istio Add-on: compares the pods of the mesh namespaces with what ztunnel serves; `repair` restarts the ones left outside |
| `versionctl` | `task check-versions` | prints the pinned and the newest version of every component in `platform-lock.json`; it changes nothing |

The installer TUI is in `../tui`. To test one: `go vet ./... && go test ./...` in its folder.
