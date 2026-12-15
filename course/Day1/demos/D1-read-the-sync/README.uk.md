# День 1, демо 1 — прочитати sync

> Переклад з `README.md` (джерело: англійська).

Запускали 2026-12-13.

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці.

На занятті це демо — UI ArgoCD. Запис показує ті самі факти з термінала, на працюючій Platform:

```bash
task -s -d ../../../platform status
kubectl get ns kagent ate-system
kubectl get harnesses,modelconfigs -n kagent
```

Кожна Application має стан `Synced` і `Healthy`. На кластері запису були ввімкнені Add-on Istio та Tailscale, тож перелік довший, ніж у типовій інсталяції.
