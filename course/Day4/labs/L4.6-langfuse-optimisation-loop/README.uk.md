# L4.6 — Цикл оптимізації з Langfuse: dataset, версії prompt, правило прийняття, patch

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: ЧАСТКОВО ПЕРЕВІРЕНО 2026-12-07 (цикл один раз запустили з хоста проти живої Platform); GitOps-половина НЕ ПЕРЕВІРЕНА.** Необов'язкове домашнє, близько 1 год, щоб прочитати, запустити й змінити. Лекція: [День 4, блок 6](../../Lecture.uk.md). Файли `dataset.jsonl` і `evaluator.json` скопійовано з `dimetron/kagent`, гілка `feat/adk-declarative-workflows`, коміт `5e0ffea3`, Apache-2.0; див. `NOTICE`. Go-програма, `baseline-weak.txt` і `out/` — код курсу, написаний 2026-12-07.

**Мета.** Запустити невеликий цикл, що покращує `instruction` вузла `classify` декларативного агента з L4.5 ([`llm-router.yaml`](../../../harness/workflow-agent/examples/llm-router.yaml)): він оцінює instruction на dataset Langfuse, просить модель переписати її, лишає правку лише якщо виконується правило прийняття, зберігає її як версію prompt у Langfuse з label `candidate` і пише patch, який став би pull request. Підвищує й зливає людина.

**Передумови.** L4.5; Langfuse за адресою `http://langfuse.localhost:8080` (project `platform`); model gateway (agentgateway `v1.8.1`, Service `agentgateway-proxy`); Go 1.26 або новіший; `kubectl` з контекстом `kind-platform`. Eval gate (блок 2) не збудований.

## Що таке ця програма

Програма на Go, лише стандартна бібліотека (`go.mod` без залежностей), близько 1100 рядків з тестами.

| Файл | Що робить |
|---|---|
| `main.go` | прапорці, цикл, звіт |
| `loop.go` | завантаження dataset, детермінований поділ, scorer, правило прийняття, prompt для proposer |
| `langfuse.go` | клієнт REST + OTLP для Langfuse (`Recorder`); рахує HTTP-статус кожного endpoint; ніколи не друкує ключ чи тіло відповіді |
| `model.go` | клієнт gateway (OpenAI-сумісний `POST /v1/chat/completions`) і ліміт викликів |
| `yamlpatch.go` | читає й замінює блок `instruction: \|` одного вузла; пише unified diff |
| `stub.go`, `loop_test.go` | офлайн-підробка моделі та тести |

Кроки одного запуску:

1. **Seed.** Instruction вузла `classify` з `llm-router.yaml` стає prompt Langfuse `llm-router/classify` з label `production`, якщо його ще немає.
2. **Dataset.** `dataset.jsonl` стає dataset Langfuse `llm-router-classify` (`expected` стає `expectedOutput`). 10 елементів ділять **детерміновано**: усередині кожного label елементи впорядковані за `sha256(input)`, перший іде в held-out, тож 3 елементи held-out (по одному на label), 7 для tuning.
3. **Evaluate.** Для кожного елемента instruction — це system-повідомлення, текст елемента — user-повідомлення. Оцінка: точний збіг нормалізованої відповіді (малі літери, без пунктуації по краях) з `expected`. Це **детермінований scorer**; LLM-as-judge з `evaluator.json` **не** використовували (балакуча відповідь просто хибна, так само її побачив би CEL-вузол роутера). Кожен запуск іде в Langfuse як dataset run: один OTLP trace на елемент, один dataset run item, що зв'язує елемент і trace, одна оцінка `exact_match` на елемент, одна оцінка `exact_match_rate` на запуск.
4. **Propose.** Модель отримує поточну instruction і **tuning**-елементи, які вона хибно класифікувала (повідомлення, expected, got), і повертає одну переписану instruction. Held-out елементи їй ніколи не показують.
5. **Decide** за правилом прийняття нижче.
6. **При прийнятті** версія prompt пропозиції отримує label `candidate` (ніколи `production`) і пишеться `out/<patch>`: unified diff, що змінює `instruction` вузла `classify` у `llm-router.yaml`. Нічого не комітять і pull request не відкривають.
7. **Звіт:** оцінки за раундами, прийнято чи відхилено і чому, кількість викликів, посилання Langfuse, HTTP-статус кожного endpoint.

## Запуск

Спершу офлайн (підроблена модель, нічого нікуди не пишеться):

```sh
cd course/Day4/labs/L4.6-langfuse-optimisation-loop
go vet ./... && go test ./...
go run . -stub -baseline-file baseline-weak.txt -out /tmp/l46-stub
```

Проти Platform. Ключі читають із Secret кластера в середовище цього shell; ніколи не виводьте їх і не пишіть у файл:

```sh
kubectl --context kind-platform port-forward -n agentgateway-system svc/agentgateway-proxy 18080:80 &
export LANGFUSE_PUBLIC_KEY=$(kubectl --context kind-platform -n langfuse get secret langfuse-init -o jsonpath='{.data.public-key}' | base64 -d)
export LANGFUSE_SECRET_KEY=$(kubectl --context kind-platform -n langfuse get secret langfuse-init -o jsonpath='{.data.secret-key}' | base64 -d)

go run .                                                                        # the real baseline
go run . -baseline-file baseline-weak.txt -patch-name llm-router.demo.patch     # demonstration baseline

kill %1                                                                         # stop the port-forward
```

| Прапорець / env | За замовчуванням | Значення |
|---|---|---|
| `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY` | немає, обов'язкові | ключі project; без них програма завершується, якщо не `-stub` |
| `LANGFUSE_HOST`, `LANGFUSE_PROJECT` | `http://langfuse.localhost:8080`, `platform` | URL Langfuse, id project (для посилань) |
| `GATEWAY_URL`, `MODEL` | `http://localhost:18080`, `gpt-oss:120b` | model gateway (port-forward вище) і назва моделі |
| `-rounds` | 3 | максимум раундів пропозицій, по одному кандидату |
| `-max-calls` | 80 | **жорсткий ліміт** викликів моделі (рахується кожна спроба, повтори теж); запуск зі значеннями за замовчуванням потребує не більше 10 + 3 x 11 = 43 |
| `-baseline-file` | немає | текстовий файл як baseline замість YAML; тоді prompt зберігається як `llm-router/classify-demo`, тож демонстрація ніколи не чіпає справжній prompt |
| `-patch-name`, `-out` | `llm-router.patch`, `out` | куди пишеться patch |
| `-stub` | вимк. | офлайн-підробка моделі; `go test` використовує те саме |

## Правило прийняття

Лишайте кандидата, **лише якщо** виконуються всі три умови, інакше лишається поточна версія:

1. оцінка **tuning** строго зростає (рівність — відхилення);
2. **жоден held-out елемент**, що був правильним з поточною instruction, не стає хибним з кандидатом;
3. оцінка **held-out** не падає.

Умова 2 — це політика «жоден схвалений passing-випадок не має регресувати» з CI-посібника Langfuse (`documented`, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, прочитано 2026-12-07), застосована до held-out частини. Правило — це код у `Decide`, і він протестований.

## Guard rails

- **Held-out поділ.** Оптимізатор бачить лише tuning-помилки; прийняття дивиться ще й на елементи, яких він не бачив. 10 елементів — демонстраційний розмір, не доказ: справжньому циклу потрібно значно більше розмічених елементів (`inferred`). Шум між запусками реальний: див. таблицю доказів.
- **Ліміт викликів.** Примусово в коді (`Capped`), а не за домовленістю. Додатково обмежте швидкість маршруту оптимізатора в agentgateway.
- **Підвищує людина.** Цикл завжди ставить лише `candidate`; перенесення `production` — дія людини в Langfuse. Джерело production лишається YAML у Git; агент не читає prompt з Langfuse.
- **Pull request і eval gate** стоять між patch і Platform: patch — це файл; pull request відкриває людина; gate (блок 2, не збудований) має пройти; зливає людина. ArgoCD синхронізує після merge; на kagent `v1.0.1` документ запечено в образ `byo`, тож merge означає ще й новий образ і digest.

**Що означає «auto».** Автоматично: прогін dataset, оцінка, пропозиція, порівняння, збереження версії, запис patch. Вручну: добір dataset і міток `expected` (дві спірні: «Tell me a story» має label `statement`, «Can you explain how a Kubernetes controller works» без `?` має label `question`), вибір scorer, бюджету й правила, підвищення `candidate`, відкриття, перегляд і merge PR, eval gate. Програма ніколи не змінює кластер, label `production` чи git.

## Що запускали (2026-12-07)

Повний вивід консолі: [`out/run-2026-12-07.txt`](out/run-2026-12-07.txt) (перевірено: ключів у ньому немає). Patch демонстраційного запуску: [`out/llm-router.demo.patch`](out/llm-router.demo.patch); `git apply --check` приймає його щодо `llm-router.yaml`.

| Запуск | Раунд | Tuning | Held-out | Рішення | Виклики моделі |
|---|---|---|---|---|---|
| Production baseline (instruction з YAML) | baseline | 7/7 | 3/3 | виправляти нічого, цикл зупиняється, patch немає | 10 |
| Демонстраційний baseline «Classify the message.» | baseline | 0/7 | 0/3 | | 10 |
| | раунд 1 | 7/7 | 2/3 | ACCEPT: tuning 0 до 7, held-out 0 до 2, без регресії held-out | 21 |

Демонстраційний baseline навмисно слабкий і **не** є instruction Platform. Прийнятий кандидат (prompt `llm-router/classify-demo` версія 3, label `candidate`) усе одно помилився на «Tell me a story» (`question`) — це спірний label вище. Та сама команда, запущена хвилинами раніше з тим самим кодом, але з довшим друком у консоль, дала в раунді 1 кандидата з 7/7 і 3/3 (10/10): `gpt-oss:120b` при temperature 0 через gateway не детермінована, тож один запуск — це приклад, а не вимір. Traces, runs і версія prompt того попереднього запуску теж є в project Langfuse.

## Докази

Усі рядки `observed`: `observed 2026-12-07 on kind platform, macOS arm64, Ollama Cloud gpt-oss:120b through agentgateway v1.8.1, Langfuse 4.88.0`.

| Рядок | Результат | Мітка |
|---|---|---|
| `go vet ./... && go test ./...` (офлайн, stub) | проходить | observed 2026-12-07, macOS arm64, Go 1.27.4 |
| Baseline оцінено через gateway | 10/10, 10 викликів | observed (як вище) |
| Цикл зі слабкого baseline: одна пропозиція, прийнята | 0/10 до 10/10 у першому запуску, 0/10 до 9/10 у записаному; 21 виклик | observed (як вище) |
| Ліміт викликів, поділ і правило прийняття | у коді, покрито unit-тестами | observed (офлайн) |
| Patch застосовується до `llm-router.yaml` | `git apply --check` проходить | observed |
| `POST /api/public/v2/datasets`, `POST /api/public/dataset-items` | HTTP 200 | observed |
| `POST /api/public/v2/prompts` (нова версія з label) | HTTP 201 | observed |
| `GET /api/public/v2/prompts/{name}?label=production` | 200, коли prompt існує, 404 до першого seed | observed |
| `PATCH /api/public/v2/prompts/{name}/versions/{v}` (`newLabels`) | HTTP 200 | observed |
| `POST /api/public/otel/v1/traces` (один trace на елемент, заголовок `x-langfuse-ingestion-version: 4`) | HTTP 200 (прийнято; сторінок trace не відкривали) | observed |
| `POST /api/public/dataset-run-items` | HTTP 200, повертає `datasetRunId` (отже REST-виклик таки створює experiment run; раніша примітка, що такого немає, для цього instance хибна) | observed |
| `POST /api/public/scores` (на trace і на `datasetRunId`) | HTTP 200 | observed |
| `GET /api/public/datasets/{name}/runs/{run}`, `GET /api/public/dataset-run-items`, `GET /api/public/v2/scores` | HTTP 404 «not available in events_only mode» | observed: runs і scores тут можна писати, але не читати назад через REST |
| `GET /api/public/v2/observations` | HTTP 200 (показує spans gateway) | observed |
| `DELETE /api/public/v2/prompts/{name}` | HTTP 204; `DELETE /api/public/v2/datasets/{name}` HTTP 405 (пробний dataset `probe-llm-router` лишається в project) | observed |
| Сторінки dataset, run і prompt в UI Langfuse (посилання у виводі консолі), оцінки елементів у вигляді run | посилання зібрано з повернутих id; **не відкривали** | not run |
| LLM-as-judge з `evaluator.json` (`POST /api/public/v2/evaluators`) | не використовували | not run |
| Відкритий pull request, синхронізація ArgoCD, новий образ `byo` | не запускали | UNTESTED |
| Eval gate на pull request | не збудований | UNTESTED |
| Декларативний агент завантажує нову instruction і відповідає краще | не запускали | UNTESTED |
| Spans runtime декларативного агента в Langfuse | 0 бачили 2026-12-07 для чату лише через gateway, причина невідома; traces програми власні й містять лише виклик моделі | `[UNVERIFIED]` |

## Вправи

1. Прочитайте `out/run-2026-12-07.txt`. Який із двох baseline дає циклу роботу і чому перший зупиняється в раунді 1?
2. Змініть вибір held-out (`Split`), щоб «Tell me a story» став tuning-елементом. Чи виправляє це proposer? Чи правило все ще приймає?
3. Додайте до `Decide` четверту охорону: жоден tuning-елемент, що був правильним, не має регресувати. Чого це коштує в прийнятих кандидатах?
4. Замініть scorer на judge з `evaluator.json` через LLM connection вашого Langfuse (чи ця connection працює з agentgateway — `[UNVERIFIED]`).

## Джерела (прочитано 2026-12-07)

https://langfuse.com/docs/prompt-management/get-started.md · https://langfuse.com/docs/evaluation/experiments/datasets.md · https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md · https://langfuse.com/docs/evaluation/experiments/data-model.md · https://langfuse.com/docs/opentelemetry/get-started · https://cloud.langfuse.com/generated/api/openapi.yml (cloud-специфікація, не instance `4.88.0`).

## Файли

`main.go`, `loop.go`, `langfuse.go`, `model.go`, `yamlpatch.go`, `stub.go`, `loop_test.go`, `go.mod`, `baseline-weak.txt`, `dataset.jsonl` і `evaluator.json` (скопійовано без змін), `NOTICE`, `out/run-2026-12-07.txt`, `out/llm-router.demo.patch`.
