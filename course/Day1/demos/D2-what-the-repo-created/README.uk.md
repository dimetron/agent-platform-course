# День 1, демо 2 — що створив Platform repo

> Переклад з `README.md` (джерело: англійська).

Запускали 2026-12-13.

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці.

На занятті це демо — UI kagent. Запис показує ті самі об'єкти з термінала:

```bash
task -s -d ../../../platform agents
task -s -d ../../../platform templates
kubectl get modelconfigs -n kagent
```

Назви моделей — з кластера запису; ваші залежать від вашого `.env`.
