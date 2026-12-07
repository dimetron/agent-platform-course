# L4.6 — Цикл оптимізації з Langfuse: dataset, judge, варіанти prompt, pull request

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: ДИЗАЙН, НЕ ПЕРЕВІРЕНО, написано 2026-12-07 для ADR-0020. Цикл як код не існує, і нічого тут не запускали.** Необов'язкове домашнє, близько 1 год читання й паперових кроків, більше, якщо збудуєте елементи. Лекція: [День 4, блок 6](../../Lecture.uk.md). Файли `dataset.jsonl` і `evaluator.json` скопійовано з `dimetron/kagent`, гілка `feat/adk-declarative-workflows`, коміт `5e0ffea3`, Apache-2.0; див. `NOTICE`.

**Мета.** Записати й побудувати настільки, наскільки дозволяє ваша Platform, цикл, що покращує `instruction` одного вузла декларативного агента з L4.5: він оцінює traces агента на dataset Langfuse за допомогою judge LLM, пропонує переписану instruction, перевіряє її, лишає лише якщо вона краща, і відкриває pull request, який переглядає людина.

**Передумови.** L4.5 (документ); Langfuse на Platform за адресою `http://langfuse.localhost:8080` (користувач `learner@platform.localhost`, `documented` у `course/platform/apps/templates/wave1-7-observability.yaml`); блок 2 для eval gate (ще не збудований).

## Цикл

1. **Запустіть агента на dataset; traces потрапляють у Langfuse.** `[UNVERIFIED]`: spans runtime агента в Langfuse 2026-12-07 не бачили (0 spans, причина невідома); span gateway на кожен виклик моделі бачили (`observed`).
2. **Оцініть кожен елемент judge.** `evaluator.json` — це LLM-as-judge з іменем `instruction_following`, булевим виходом і одним реченням обґрунтування. Він відповідає схемі evaluator у `POST /api/public/v2/evaluators` (`documented`). Його `modelConfig` називає `provider: google`, `model: gemini-3.8-flash` — це вибір автора upstream: замініть на модель, до якої може дістатися LLM connection вашого Langfuse (чи ця connection працює з agentgateway — `[UNVERIFIED]`).
3. **Тримайте кожну instruction як prompt у Langfuse.** Один prompt на вузол; кожне збереження — нова версія; labels на кшталт `production` і `candidate-a` вказують на версії (`documented`). Агент **не** читає prompts Langfuse: виробничим джерелом лишається YAML у Git.
4. **Оптимізатор читає невдалі елементи й обґрунтування judge, пропонує переписану instruction, запускає експеримент** через SDK Langfuse для Python або JS/TS (`dataset.run_experiment`); публічного REST endpoint, що створює experiment runs, немає (`documented`).
5. **Прийміть або відхиліть за правилом прийняття** нижче.
6. **Відкрийте pull request**, що редагує текст `instruction:` цього вузла в документі в Platform repo. ArgoCD синхронізує його після merge; на kagent `v1.0.1` документ запечено в образ `byo`, тож merge означає ще й новий образ та новий digest.

## Правило прийняття

Лишайте варіант, **лише якщо** (1) частка пройдених на dataset зростає **і** (2) жоден елемент, що проходив з поточною instruction, не падає з кандидатною. Рівність — це reject. CI-посібник Langfuse називає правило (2) політикою релізу: «No approved passing case may regress» (`documented`, https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md, прочитано 2026-12-07).

## Запобіжники (усі три)

- **Відкладені елементи (held-out).** Оптимізуйте на одних елементах; приймайте на тих, яких оптимізатор не бачив. Тут 10 елементів (3 запитання, 3 вигуки, 4 твердження) — розмір для демонстрації, а не доказ: справжньому циклу потрібно значно більше розмічених елементів (`inferred`).
- **Ліміт бюджету в викликах моделі.** За запуск: кандидати, елементи на кандидата, виклики агента плюс виклики judge. Обмежте частоту на маршруті оптимізатора в agentgateway.
- **Pull request схвалює людина.** Цикл ніколи не робить merge.

**Що означає «auto».** Автоматично: читання збоїв, пропозиція варіантів, запуск експериментів у межах бюджету, порівняння scores, написання diff, відкриття pull request. Вручну: добір dataset і очікуваних значень, написання й калібрування judge, бюджет і правило прийняття, перегляд і merge, будь-яка зміна eval gate. Цикл ніколи не змінює кластер, dataset, evaluator чи gate.

## Кроки (спочатку на папері)

1. **Зіставте dataset (10 хв).** Кожен рядок `dataset.jsonl` має `input` і `expected`. Елемент dataset Langfuse приймає `input` і `expectedOutput` (`documented`); запишіть зіставлення (`expected` до `expectedOutput`, `inferred`). Зверніть увагу на дві мітки, які читач може оспорити: «Tell me a story» позначено `statement` (це наказовий спосіб), а «Can you explain how a Kubernetes controller works» без знака питання позначено `question`. Вирішіть, які мітки ви лишили б.
2. **Прочитайте judge (10 хв).** Прочитайте `evaluator.json`. Які обмеження він перевіряє для вузла `classify` і для кожного вузла гілки? Чи побачить він системну instruction вузла у вході observation? Це залежить від захоплення вмісту повідомлень (типово увімкнене в Learner environments, ADR-0011): для цього runtime `[UNVERIFIED]`.
3. **Запишіть правило прийняття й бюджет (10 хв).** Правило вище плюс числа: кандидатів за запуск, елементів на кандидата.
4. **Намалюйте оптимізатор як граф (15 хв).** `collect` (tool), `propose` (llm), `evaluate` (tool), `decide` (cel, маршрути `ACCEPT` і `REJECT`), `open_pr` (tool), `approve` (hitl). Пам'ятайте правило валідатора з L4.5: гілка не може закінчуватись голим вузлом `tool`.
5. **Необов'язково, якщо ваш Langfuse працює (30 хв).** Створіть dataset із десяти рядків і prompt для `classify` в UI Langfuse; запустіть prompt experiment з UI на dataset (`documented` можливість); прочитайте вигляд порівняння. Усе в цьому кроці `UNTESTED`.

## Ілюстративний diff pull request

Написано вручну, щоб показати форму результату. **Це не результат жодного запуску**, а формулювання instruction вигадане для прикладу:

```diff
       - id: classify
         type: llm
         model: reviewer
         instruction: |
           Classify the user's message into one of three categories:
-          - "question": ends with '?' or asks for information
+          - "question": ends with '?' or asks for information, even without a question mark
           - "exclamation": expresses strong emotion, often ends with '!'
           - "statement": a neutral declarative sentence
```

## Докази

| Рядок | Результат | Позначка |
|---|---|---|
| Spans runtime декларативного агента в Langfuse | не запускалось (2026-12-07 для чату лише через gateway бачили 0) | `[UNVERIFIED]` |
| Dataset створено з `dataset.jsonl` | не запускалось | `UNTESTED` |
| `evaluator.json` створено через `POST /api/public/v2/evaluators` | не запускалось | `UNTESTED` |
| Judge доходить до моделі через agentgateway | не запускалось | `[UNVERIFIED]` |
| Версії prompt і labels для `classify` | не запускалось | `UNTESTED` |
| Експеримент проти кандидатного Agent через A2A | не запускалось | `UNTESTED` |
| Workflow оптимізатора (від `collect` до `approve`) | не збудовано | `UNTESTED` |
| Правило прийняття на справжній парі до/після | не запускалось | `UNTESTED` |
| Pull request, відкритий циклом, з eval gate на ньому | не запускалось (gate не збудовано) | `UNTESTED` |

## Джерела (прочитано 2026-12-07)

https://langfuse.com/docs/prompt-management/get-started.md · https://langfuse.com/docs/prompt-management/features/prompt-version-control.md · https://langfuse.com/docs/evaluation/experiments/datasets.md · https://langfuse.com/docs/evaluation/experiments/experiments-via-sdk.md · https://langfuse.com/docs/evaluation/experiments/experiments-via-ui.md · https://langfuse.com/docs/evaluation/experiments/experiments-ci-cd.md · https://langfuse.com/docs/evaluation/experiments/data-model.md · https://langfuse.com/docs/evaluation/evaluation-methods/llm-as-a-judge.md · https://cloud.langfuse.com/generated/api/openapi.yml (специфікація cloud, версія «4», а не екземпляр `4.88.0`). `https://langfuse.com/docs/evaluation/experiments/overview.md` відповів 404.

## Файли

`dataset.jsonl`, `evaluator.json` (скопійовано без змін), `NOTICE`.
