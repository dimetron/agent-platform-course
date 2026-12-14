# Інструменти Platform

> Переклад з `README.md` (джерело: англійська).

Малі команди на Go з тестами; кожна запускається через `Taskfile.yml` з `course/platform`.

| Тека | Task | Що робить |
|---|---|---|
| `realmctl` | `task users -- list`, `grant`, `revoke`, `add`, `remove`, `role add`, `status`, `apply` | редагує ролі й користувачів realm у `components/keycloak/values.yaml`, а з `apply` проводить зміну через Git до Keycloak |
| `meshctl` | `task mesh`, `task mesh-repair` | Istio Add-on: порівнює pod-и namespace-ів mesh із тим, що обслуговує ztunnel; `repair` перезапускає ті, що лишилися поза mesh |
| `versionctl` | `task check-versions` | друкує зафіксовану й найновішу версію кожного компонента з `platform-lock.json`; нічого не змінює |

Інсталятор TUI — у `../tui`. Щоб перевірити інструмент: `go vet ./... && go test ./...` у його теці.
