# Інструменти Platform

> Переклад з `README.md` (джерело: англійська).

Малі команди на Go з тестами; кожна запускається через `Taskfile.yml` з `course/platform`.

| Тека | Task | Що робить |
|---|---|---|
| `realmctl` | `task users -- list`, `grant`, `revoke`, `add`, `remove`, `role add`, `status`, `apply` | редагує ролі й користувачів realm у `components/keycloak/values.yaml`, а з `apply` проводить зміну через Git до Keycloak |
| `meshctl` | `task mesh`, `task mesh-repair` | Istio Add-on: порівнює pod-и namespace-ів mesh із тим, що обслуговує ztunnel; `repair` перезапускає ті, що лишилися поза mesh |
| `versionctl` | `task check-versions`, `task verify-digests` | друкує зафіксовану й найновішу версію кожного компонента з `platform-lock.json`; `verify` перевіряє, що кожен chart із digest у lock-файлі досі має той самий digest у своєму registry. Нічого не змінює |
| `schedctl` | `task schedule -- list`, `create`, `delete` | показує, створює й видаляє запуски Agent за розкладом (kagent `ScheduledRun`: запуски за cron, для яких немає ні CRD, ні команди в CLI `kagent`) через gRPC API контролера. Перевіряє кожну відповідь і завершується з ненульовим кодом, якщо сервер не показує результат |

Інсталятор TUI — у `../tui`. Щоб перевірити інструмент: `go vet ./... && go test ./...` у його теці.
