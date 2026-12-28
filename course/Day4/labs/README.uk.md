# Лаби Дня 4 — спостережуваність, evals, експлуатація, capstone

> Переклад з [README.md](README.md) (джерело — англійська). Pins: kagent `v1.0.1`, форк Substrate `v1.0.1`, agentgateway `v1.8.1`, kind `v0.33.0` з вузлом `v1.37.0`; кожен інший компонент — версія з lock-файлу вашого Platform repo. Жодна лаба не має записаного запуску.

**День 4 нічого не встановлює.** Сховище trace, agentevals і один спільний OTel Collector працюють з Дня 1, встановлені ArgoCD з вашого Platform repo. Ці лаби читають їх, налаштовують через pull request, ставлять на них gate і експлуатують.

`platform.sh`, `versions.env`, template-репозиторій, checker-скрипти і CI runner **ще не існують**. Файли в теках лаб від 2026-11-15 (`01-prereqs.sh`, `03-install-langfuse.sh`, `04-install-collector.sh`, `02-secrets.sh`, кроки `kagent install`, `04-uninstall.sh`) писали під старий задум «встановити на Дні 4». Вони **застарілі: не запускайте їх**. Вони лишаються в теці як довідка про те, що має виражати Platform repo, доки лаби не перепишуть (відкритий пункт у `SLIDE-TODO-2026-11-27.md`).

## Оновлення 2026-12-18 — сховище trace тепер Phoenix; L4.1 переписано під нього

Типове сховище trace у Platform — Phoenix (`http://phoenix.localhost:8080`, проєкт `kagent`) із сімома оцінювачами; `langfuse` і `tempo` — інші варіанти `OBSERVABILITY_PROVIDER`. **Яка лаба для якого сховища:** L4.1–L4.5 працюють на типовій Platform (виклик score в L4.2 і кроки L4.4, що називають сховище, написано під неї або кажуть, що інакше); **L4.6 викликає API Langfuse і потребує `OBSERVABILITY_PROVIDER=langfuse`**, доки її не портовано (`research/proposals/PROPOSAL-2026-12-28-l46-on-phoenix.md`). L4.1 переписано під Phoenix; вона починається з того, як Phoenix встановлено і як це перевірити. L4.2–L4.4 і завдання capstone кажуть «ваше сховище trace»; **кроки про CI runner у кластері — це план**, а описи нижче на цій сторінці писали до зміни: де вони кажуть Langfuse, читайте «ваше сховище trace». Дві теки демо працюють на Platform як є: [demos/D1-linked-trace](../demos/D1-linked-trace/README.uk.md) (один хід і spans його trace — найкоротший шлях через L4.1) і [demos/D2-phoenix-evaluators](../demos/D2-phoenix-evaluators/README.uk.md) (оцінки, які Phoenix ставить на один хід). Домашнє завдання 4 — це L4.3: два drills зі збоями і таблиця runbook у `homework/hw4/`. У L4.3 є вісім drills, сім із файлом у `L4.3-fault-injection/drills/`, усі запускались 2026-12-18; найпростіший — Agent, який називає ModelConfig, якого немає (`kubectl describe agent` тоді показує `ResolvedRefs=False` з іменем відсутнього об'єкта). [demos/D6-ask-what-is-broken](../demos/D6-ask-what-is-broken/README.uk.md) ставить те саме питання агентові. Заняття триває 150 хвилин, а не 180: план — у [Lecture.uk.md](../Lecture.uk.md), «Оновлення 2026-12-18».

## Оновлення 2026-12-07 — дві нові лаби, два демо стають записами

ADR-0020 додає блоки 5 і 6 до живого Дня та дві необов'язкові домашні лаби: **L4.5** (декларативний агент із CEL) і **L4.6** (цикл оптимізації з Langfuse). Демо Kagent Admin Agent і демо Client apps тепер записи, наживо не показуються. Langfuse і один OTel Collector **встановлює** ArgoCD на Дні 1, вони доступні на `http://langfuse.localhost:8080`; span gateway для виклику моделі там бачили 2026-12-07, а spans runtime агента — ні, і agentevals та CI runner досі не збудовано (подробиці: [Lecture.md](../Lecture.md), «Update 2026-12-07»). Де оновлення 2026-12-04 нижче каже, що Collector чи Langfuse немає, читайте це як замінене.

## Оновлення 2026-12-04 — що перший записаний прогін змінює для Дня 4

- **«На День 4 нічого не встановлюється» поки що неправда.** У Platform repo ([`course/platform/`](../../platform/README.uk.md)) **немає OTel Collector, Langfuse, agentevals і CI runner**. L4.1 і L4.2 нема чого читати і нема на чому ставити gate, доки їх не додано до Platform repo.
- **Lock-файл існує:** `course/platform/platform-lock.json` містить версії та digests чартів, які встановлює ArgoCD. Тренування оновлення (L4.4) — це зміна цього файлу і sync. Жодного підняття версії не запускали. Digests образів у ньому ще немає.
- **Ротація CA має конкретну форму.** Прогін створив сім Secrets: `service-dns-ca-pool`, `pod-identity-ca-pool`, `postgres-ca-pool` у `podcertificate-controller-system`; `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs` в `ate-system`. Job у застосунку `substrate-bootstrap` створює лише те, чого немає, тож ротація була б такою: видалити шість CA Secrets, виконати sync цього Application, перезапустити робочі навантаження Substrate і kagent (не запускали).
- **Substrate уже намагається експортувати телеметрію.** Без Collector `ate-api-server` пише в лог "failed to upload metrics … 127.0.0.1:4317: connection refused". Чарти `substrate` і `substrate-atelet` мають значення `otel.endpoint` для Collector; його встановлення не запускали.
- **Шаблон для перевірок:** `course/Day1/labs/e2e/test-day1-install.sh` пише один рядок ledger на checkpoint і завершується з ненульовим кодом у разі помилки. Лаба з внесенням збоїв (L4.3) та eval gate можуть повторити цю форму.

## Індекс

| Лаба | Що | Час | Тека |
|---|---|---|---|
| L4.1 | Читання й перевірка collector і сховища trace (Phoenix), що працюють; один зв'язаний trace; content capture увімк./вимк. | ~1,5 год | [L4.1-otel-langfuse](L4.1-otel-langfuse/README.md) |
| L4.2 | Eval gate: GitHub Actions на runner у кластері, scores у сховище trace, judge через gateway | ~2 год | [L4.2-agentevals-gate](L4.2-agentevals-gate/README.md) |
| L4.3 | Ін'єкція збоїв і runbook налагодження | ~2 год | [L4.3-fault-injection](L4.3-fault-injection/README.md) |
| L4.4 | Експлуатація: PR з patch bump у lock-файлі, план ротації CA pool, порядок відновлення | ~1,5 год | [L4.4-upgrade-drill](L4.4-upgrade-drill/README.md) |
| L4.5 | Декларативний агент із CEL: запустити harness `byo` workflow-agent курсу (`course/harness/workflow-agent/`) на stock `v1.0.1`, зламати документ, preview `workflowFrom`. | ~2 год | [L4.5-declarative-cel-agent](L4.5-declarative-cel-agent/README.uk.md) |
| L4.6 | Цикл оптимізації на Langfuse (потребує `OBSERVABILITY_PROVIDER=langfuse`): dataset, scorer, версії prompt, правило прийняття, patch. | ~1 год | [L4.6-langfuse-optimisation-loop](L4.6-langfuse-optimisation-loop/README.uk.md) |
| L4.2 частина C | Нічний eval як `ScheduledRun` (демо 2b інструктора; для учасника необов'язково) | ~20 хв | [L4.2-agentevals-gate](L4.2-agentevals-gate/README.md) |
| Запис | Kagent Admin Agent (`admin-mcp`, схвалення запису), **наживо не показується**. Лаби Дня 4 немає; лаба збірки — Add-on. `admin-mcp` у цьому репозиторії ще немає | ~10 хв | `research/proposals/PROPOSAL-kagent-admin-agent.md` |
| Запис | Hosted-платформа з Client apps, **наживо не показується**; необов'язковий relay двох провайдерів | ~5 хв | [demo-a2a-providers](demo-a2a-providers/README.md) |
| Capstone | Ваша власна always-on команда агентів (необов'язково, самостійно, ~8 год) | ~8 год | [CAPSTONE.md](CAPSTONE.md) |

## Передумови

- Platform Днів 1–3, що працює у вашому Learner environment (Local deploy або Codespace), синхронізована ArgoCD з вашого Platform repo. Обидва Learner environments доступні лише на localhost.
- Інструменти: `kubectl`, `git`, `jq`, `gh` (для токена runner), CLI `argocd` або UI, CLI `kagent` `v1.0.1`.
- Ваш власний ключ API моделі, що лежить у Secret, який Platform уже використовує. Витрати ваші.
- День 4 додає CI runner, чия вага в Codespace.

## Хронометраж наживо (180 хв)

Повторення 5, телеметрія 25, перерва 10, evals 25 (gate плюс нічний `ScheduledRun`), експлуатація 15, ін'єкція збоїв 20, перерва 10, декларативні агенти 25 (демо 4), цикл оптимізації 20 (демо 5), постановка capstone і підсумок 15, Q&A 10. Повна таблиця в `../Lecture.md`. Демо Admin Agent і Client apps — записи. У bonus pack нічого не перенесено.

## Порядок

L4.1, потім L4.2 (потрібні traces), потім L4.3 (потрібні traces для читання), потім L4.4. Capstone використовує всі чотири. L4.5 і L4.6 — необов'язкове домашнє після Дня 4; L4.6 читає документ, який дає L4.5. Порядок більше не відповідає послідовності встановлення, бо нічого не встановлюється.

## Skip-ahead

Невдала лаба не має блокувати наступну. За задумом ADR-0001 Platform працює з Дня 1, тож skip-ahead тепер про лабу, а не про встановлення.

| Якщо не вийшло | Зробіть |
|---|---|
| L4.1 (немає trace у Phoenix) | Читайте лог exporter `debug` у collector; L4.2 і L4.3 можуть використати збережений файл trace. |
| L4.2 runner не реєструється | Зробіть офлайн-частину (agentevals `samples/`) і прочитайте workflow; концепція gate та сама. |
| L4.3 fault-конфіг gateway | Ламайте лише через kagent: `missing-key`, хибний digest образу, drill з egress. |
| L4.4 | Зробіть PR з lock-файлом лише як сухий diff; план ротації CA напишіть на папері. |
| L4.5 | Зробіть Part A офлайн (тести, документи з `examples/anti/`) і прочитайте Part B; пропустіть збірку образу, якщо немає Docker чи registry, з якого atelet може завантажувати (ім'я з ClusterIP; у Platform його немає). |
| L4.6 | Запустіть офлайн (`go test ./...`) і прочитайте `out/run-2026-12-07.txt`; пропустіть живий запуск (близько 20–30 викликів моделі) і кроки, яким потрібен працюючий агент чи pull request. |

## Прибирання

Прибирання кожної лаби — у її README. День 4 лишає Platform працювати: відкочуйте тимчасові зміни через Git, не робіть `helm uninstall` компонентів Platform. Вимкніть захоплення вмісту повідомлень, якщо використовували реальні дані.
