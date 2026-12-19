# Evals для workflow Agent: `wfeval`

> Переклад з [README.md](README.md) (джерело — англійська). Прогін і його межі: [RESULTS.md](RESULTS.md).

Невелика програма на Go (лише стандартна бібліотека), яка оцінює декларативний workflow Agent на Platform, і запис однієї години hill climbing з нею на `writer-critics`.

| Файл | Що це |
|---|---|
| `cases.jsonl` | набір evals: 20 кейсів, кожен — вхід і те, що має бути у правильній відповіді |
| `grade.go` | детерміновані оцінювачі та поділ на кейси для налаштування і відкладені |
| `main.go` | `apply` (тимчасовий Agent із документа), `run`, `regrade`, `show` (рядок на кожне збережене оцінювання), `delete` |
| `results/` | кожне оцінювання прогону у JSON |
| `RESULTS.md` | правила, записані до підйому, кожен раунд і рішення, результат, чого він не показує |

```sh
go vet ./... && go test ./...
go build -o wfeval .
./wfeval apply -name zz-opt-try -doc ../../../platform/components/agents/workflows/writer-critics.yaml
./wfeval run -agent zz-opt-try -set tune -repeat 3 -parallel 4 -label try -out results/try-tune.json
./wfeval run -agent zz-opt-try -set heldout -repeat 3 -parallel 4 -label try -out results/try-heldout.json
./wfeval delete -name zz-opt-try
```

Потрібні `kubectl` з контекстом `kind-platform`, CLI `kagent` і Phoenix на `http://phoenix.localhost:8080` (траєкторію і токени читаємо з trace). `apply` відмовляє імені, яке не починається з `zz-`, тож не може перезаписати Agent самої Platform. Для відкладеного набору програма друкує і зберігає лише оцінку.
