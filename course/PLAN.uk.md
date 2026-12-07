# План збирання курсу — 4 дні в `course/` (2026-11-15)

**Статус:** чернетка. Усі лабораторні **UNTESTED**; жодного прогону не записано. Час — Europe/Prague.
**English:** [PLAN.md](PLAN.md).

План упорядковує наявні матеріали курсу в одну чернетку на кожен день: `Lecture.md` (+ `Lecture.uk.md`), `slides.html` і `labs/` з інсталяцією та прикладами коду. Це результат дослідження, огляду навичок проєкту й огляду запропонованих матеріалів.

## 1. Підсумок дослідження

Факти й докази: [`research/notes/GA-STACK-FACTS-2026-11-15.md`](../research/notes/GA-STACK-FACTS-2026-11-15.md) (shallow-клони kagent `v1.0.1`, agentgateway `v1.7.0`, форку `v1.0.0`). <!-- pin:evidence -->

| Питання | Відповідь | Доказ |
|---|---|---|
| Яку версію вчать чернетки? | **Кандидатський GA-стек**, позначений *очікує затвердження*: kagent `v1.0.1`, форк `kagent-dev/substrate v1.0.0`, agentgateway `v1.7.0`, kind node `v1.35.0`, agentevals `v0.13.0`, Langfuse `v4.80.0`, pi-go `v0.4.0`. | Правило Дмитра «лише GA для нових матеріалів» (PROPOSAL-2026-11-07); стек із PROPOSAL-2026-11-13 <!-- pin:evidence --> |
| Який пін курсу записано? | kagent `v1.0.0-rc1` + форк `v1.0.0-rc1` (PIN-MOVE-2026-11-02). `AGENTS.md` досі каже alpha14 — **застаріло**. Тут не змінено. | `research/notes/PIN-MOVE-2026-11-02-rc1.md` |
| Чи змінилася форма Agent порівняно зі старими демо? | Форма `template` + `harnessRef` така сама, як в alpha14. GA додає Harness за замовчуванням (`kagent-default`, `codex-default`, `claude-default`), `default-model-config`, `EgressPolicy`, `SandboxTemplate`, `ModelProviderConfig`. Усі CRD лишаються `api.kagent.dev/v1alpha3`. | `observed` у v1.0.1 |
| Як слухачі встановлюють? | `kagent install` (шлях розробки: Substrate, atelet, вбудований Postgres, kagent). Чистий Helm потребує власних Substrate і Postgres; його подаємо як продакшн-шлях. | `observed` |
| Що нового в agentgateway v1.7.0? | Standalone-конфіг `llm.models[]`, CEL `mcpAuthorization.rules`, CRD `AgentgatewayBackend`/`Policy`/`Model`; loopback заблоковано для динамічних backend. | `observed` <!-- pin:evidence --> |
| Версія ADK Go | kagent v1.0.1 лінкує ADK Go `v2.6.0` (виправлено 2026-11-15 під час збирання дня 1); найновіший тег — `v2.7.1`. Приклади коду — на `v2.5.0` (компілюються; `go build` дня 1 пройшов), доки курс не вирішить інакше. | `observed` + `[UNVERIFIED]` для 2.7 |

## 2. Огляд навичок проєкту

| Навичка | Для чого в цьому збиранні | Висновок |
|---|---|---|
| `course-research` | Перевірка піна, нотатка з фактами | Підходить. Її перевірка піна досі має alpha14 за замовчуванням — оновити після рішення щодо піна. |
| `course-design` | Форма лекції (результат → концепт → демо → лаба → checkpoint) | Підходить. Шаблон націлений на `modules/<module>/`; макет днів у `course/` новий і записаний тут. |
| `course-slides` | Фірмовий стиль, правила щільності, арка сесії | Підходить, але інструмент — Marp. Презентації днів — `slides.html` (запитаний формат) на дизайн-системі курсу ([`design-system/`](design-system/README.uk.md), 2026-11-15): стиль kagent.dev, ті самі правила щільності. |
| `course-diagrams` | Mermaid у `Lecture.md` | Підходить; у слайдах діаграми зроблено в HTML (`.flow`, `.stack`), тож рендерер не потрібен. |
| `course-review` | Фінальний прохід: піни, мітки доказів, паритет EN/UK | Її `check-pins.sh` вважає піном alpha14, тому позначає GA-теги як дрейф. Очікувано, доки пін не перенесено. |
| `course-lab-testing` | Не запускалася (у цій сесії немає кластера) | Лаби лишаються UNTESTED; кожна має «Checkpoint», який може записати майбутній dry run. |
| `github-pr-cite`, `github-pr-harvest` | Для чернеток не потрібні | — |
| `sketch-diagram-animation` (перенесено зі знімка `skills/` у `.claude/skills/` 2026-11-15) | Анімовані діаграми в презентаціях | Підходить; рушій без змін через `course/diagrams/build.sh` з темою kagent. Інші навички знімка містять шляхи `/workspace/...`; не використано. |

## 3. Огляд запропонованих матеріалів і куди вони йдуть

| Матеріал | Статус | Де використано |
|---|---|---|
| `COURSE_INFO_V2.md` (4 дні, вирішено 2026-11-04) | Джерело правди для програми | Усі дні |
| `PROPOSAL-5-modules.md` | Чернетка, не затверджено; беремо зміст модулів, не структуру | Дні 1–4 |
| `PROPOSAL-2026-11-04-workflows-and-extensions.md` (M-W workflows, M-E extensions) | Очікує затвердження; уже в програмі COURSE_INFO_V2 | День 2 (workflows), день 3 (extensions) — позначено *запропоновано* |
| `demos/day1`–`day4` (маніфести alpha14, приклади ADK Go) | UNTESTED; форма полів у GA досі дійсна | Код лаб, оновлений під GA-значення за замовчуванням |
| `demos/harness-adk-go-workflow/` | Дизайн + скелет; `adk.declarative/v0.2` — `[UNVERIFIED]` в upstream | Workflows дня 2 (preview) |
| `modules/custom-harness-pi-go/` | Конспект, lab sketch, патч | BYO harness дня 2 |
| `modules/substrate-deep-dive/`, `modules/kagent-v1-deep-dive/` | Презентації + нотатки (alpha14) | Концепти днів 1–2 |
| `modules/evals-module/` | Конспект + lab sketch | Evals дня 4 |
| `modules/ax-kagent-substrate-integration/` | AX не сумісний з GA | Лише відступ у дні 1, бонус |
| `research/notes/INSTALL-SETUP-*-2026-10-24.md` | Інсталяція компонентів (alpha14) | Розділи інсталяції лаб, перевірені під GA |
| `research/notes/KEYCLOAK-MCP-AUTHZ-2026-10-24.md` | Дизайн | День 3 |
| `research/internals-daily/` | Уроки 001–016 | Список читання дня 2 |

## 4. План днів

Кожен день: ~3 год наживо (лекція + демо), лаби — домашнє завдання між днями, skip-ahead, щоб невдала лаба не блокувала наступний день.

| День | Тема | Лаби |
|---|---|---|
| **1** | Основи платформи й перший агент у sandbox | L1.0 інструменти · L1.1 kind з feature gates для Substrate · L1.2 `kagent install` і складники · L1.3 agentgateway перед моделлю · L1.4 hello `Agent` через gateway · L1.5 idle suspend/resume · L1.6 той самий агент на ADK Go |
| **2** | Внутрішня будова Substrate, власний harness на ADK Go, workflows | L2.1 простежити Agent до ревізії й golden snapshot · L2.2 власний `Harness` і спільний `AgentTemplate` · L2.3 `byo` harness на ADK Go (збирання, digest-pin, деплой) · L2.4 граф workflow ADK Go з маршрутизацією і HITL (локально) · L2.5 бонус: pi-go v0.4.0 як `byo` |
| **3** | Керований трафік, безпека, розширення | L3.1 маршрутизація між провайдерами й failover · L3.2 MCP-сервер на Go + `RemoteMCPServer` з `headersFrom` · L3.3 Keycloak + авторизація інструментів за claim у JWT · L3.4 `EgressPolicy` і `SandboxTemplate` · L3.5 доступ клієнта через A2A і gateway |
| **4** | Спостережуваність, evals, експлуатація, capstone | L4.1 OTel collector + Langfuse, зв'язані трейси · L4.2 agentevals v0.13.0 як gate у CI · L4.3 внесення збоїв і runbook налагодження · L4.4 тренування оновлення з `kagent install --dry-run` · постановка capstone |

## 5. Контракт файлів для кожного дня

```
course/DayN/
  Lecture.md        лекція EN: результати, таблиця часу, розділи з Mermaid, сценарій демо, checkpoint, джерела
  Lecture.uk.md     український двійник, ті самі заголовки й порядок; технічні терміни англійською
  slides.html       англійська презентація, ../assets/deck.css + deck.js, українські нотатки спікера в <aside class="notes">
  labs/README.md    перелік лаб, передумови, інсталяція, шлях skip-ahead (+ README.uk.md)
  labs/LN.M-<name>/README.md   кроки, очікуваний результат, checkpoint, таблиця доказів (+ README.uk.md)
  labs/LN.M-<name>/*           код: YAML, Go, shell, конфіги — кожен файл починається із заголовка UNTESTED
```

Правила для всіх файлів: версії GA-кандидата з §1, ніколи `latest`; мітки доказів `documented` / `observed` / `inferred` / `[UNVERIFIED]`; жодних посилань на `platform.sh`, `versions.env` чи checker-скрипти так, ніби вони існують; слайди дотримуються щільності `course-slides` (≤6 пунктів, ≤10 рядків коду, один слайд із застереженнями на презентацію).

## 6. Відкриті питання до Дмитра

1. Затвердити кандидатський GA-стек як пін курсу (запис `PIN-MOVE-2026-11-xx-ga.md`) і оновити `AGENTS.md`/`README.md`, де досі alpha14.
2. ADK Go: лишити приклади на `v2.5.0`, вирівняти з `v2.6.0` (що лінкує kagent v1.0.1) чи перенести на `v2.7.1`?
3. Затвердити PROPOSAL-2026-11-04 (workflows у дні 2, extensions у дні 3); чернетки містять їх як *запропоновані*.
4. Інструмент слайдів: HTML-презентації в `course/` (стиль kagent.dev, дизайн-система в `course/design-system/`) чи Marp-презентації FWDays у `modules/` — тримати обидва чи звести до одного? Чи прийнятний стиль kagent.dev для бренду FWDays Academy?
5. Записати dry run GA на свіжому кластері (`course-lab-testing`), перш ніж будь-яку лабу назвати TESTED.
