# День 4, демо 6 — спитати агента, що зламалось

Запускали 2026-12-18 на Platform (наявний кластер, сховище trace Phoenix). Джерело — англійська: [README.md](README.md).

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці. Записано заново 2026-12-19 на тому самому кластері після оновлення версій (kagent `1.0.2`, Phoenix `23.1.0`); команди й вивід ті самі.

Демо ламає один тимчасовий Agent (drill 1 лаби [L4.3](../../labs/L4.3-fault-injection/README.uk.md): він називає ModelConfig, якого немає) і питає `k8s-agent`, агента Platform лише для читання, чому той не Ready:

```bash
kubectl apply -f ../../labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
kubectl -n kagent get agent zz-drill-model
SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent)
task -s -d ../../../platform chat SESSION=$SID TASK="The Agent zz-drill-model in the namespace kagent is not Ready. Why, and what is the fix?"
```

Агент читає об'єкт своїми інструментами і відповідає умовою (`ResolvedRefs=False`, `resolve ModelConfig "kagent/no-such-model-config": not found`), переліком наявних ModelConfig і командою `kubectl patch`. Він нічого не змінює: інструментів запису в нього немає. Відповідь прийшла приблизно за 6 секунд; формулювання моделі щоразу інше.

Чого він не робить: не читає лог worker pod. Для drill 5 з L4.3 (зламаний документ workflow) статус не називає причини, тож і агент її не назве.

Прибирання:

```bash
task -s -d ../../../platform session-delete SESSION=$SID
kubectl delete -f ../../labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
```

Окремого Admin Agent з інструментами запису і кроком схвалення в Platform немає; це демо показує половину цієї ідеї — читання — на тому, що встановлено.
