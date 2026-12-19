# День 4, демо 7 — цикл evals на workflow Agent

Переклад з [README.md](README.md) (джерело — англійська). Запускалось 2026-12-19 на Platform (наявний кластер, kagent `1.0.2`, сховище trace Phoenix `23.1.0`).

**Запис:** [recording.gif](recording.gif), зроблено [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці, після першої команди нижче.

Демо показує годину hill climbing на Agent `writer-critics` ([RESULTS.md](../../../harness/workflow-agent/evals/RESULTS.md)) у три кроки: коміти прогону, збережені оцінювання і одне оцінювання наживо.

Перед записом створіть тимчасовий Agent із прийнятого документа (Agent самої Platform не чіпаємо):

```bash
cd course/harness/workflow-agent/evals
go run . apply -name zz-opt-after -doc ../../../platform/components/agents/workflows/writer-critics.yaml
```

Запис:

```bash
git log --reverse --format='%s' --grep='^eval' -- . | cut -c1-90
go run . show results/round0-tune.json results/round2-tune.json results/round9-tune.json
go run . run -agent zz-opt-after -set tune -parallel 4 | head -6
```

`show` друкує один рядок на кожне збережене оцінювання: baseline, прийнятий раунд і прийнятий документ, запущений ще раз. `run` надсилає агенту 13 кейсів для налаштування, читає кожну відповідь та її trace з Phoenix і друкує оцінку gate, частку проходжень із першого ходу та вартість запуску. Оцінювання наживо запускає кожен кейс один раз, тому його цифри коливаються більше, ніж збережені, які є середнім трьох повторів.

Прибирання:

```bash
go run . delete -name zz-opt-after
```
