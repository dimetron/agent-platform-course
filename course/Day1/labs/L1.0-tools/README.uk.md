# L1.0 — Learner environment та інструменти

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

**Статус: `check-tools.sh` запущено 2026-12-06 (macOS arm64, Local deploy); шлях через Codespace — UNTESTED.** Повний список із командами встановлення: [PREREQUISITES](../../PREREQUISITES.uk.md). Pins: kagent `v1.0.1` / fork `v1.0.1` / agentgateway `v1.8.1`; kind `v0.33.0` + вузол `v1.37.0`. English: [README.md](README.md).

> **Роль змінилась.** Раніше ця лаба була «встановити інструменти на ноутбук». Тепер це «отримати **Learner environment**, що може запустити всю Platform»: **Codespace** (dev container із prebuild) або **Local deploy** (ваша машина). Обидва доступні лише на localhost (ADR-0003). **Ще не побудовано:** dev container. Lock-файл — це `course/platform/platform-lock.json`, а `check-tools.sh` оновлено 2026-12-06 під Production install.

## Мета
Одне Learner environment, де працює Docker і кожен інструмент має зафіксовану версію, перевірену одним read-only скриптом.

## Кроки
1. Оберіть:
   - **Codespace:** відкрийте Platform repo (зроблений із template курсу, `[UNVERIFIED]`: не існує) у Codespace, щоб стартував prebuild. Інструменти й завантажені образи приходять із dev container (`[UNVERIFIED]`: не існує). Розмір машини вирішується лише після записаного dry run (ADR-0003).
   - **Local deploy:** встановіть інструменти зі списку в [PREREQUISITES](../../PREREQUISITES.uk.md).
2. Перевірка:
   ```bash
   ./check-tools.sh
   ```
   Скрипт перелічує те, що потрібно для Production install (docker, kind, kubectl, git, jq, curl), те, що потрібно лабам (go, kubectl-ate, kagent версії `1.0.1`), і те, що необов'язково (task, helm). Він також повідомляє, чи вільний порт 8080. Він нічого не встановлює. Та сама перевірка: `task tools` з `course/platform`.
3. Переконайтесь, що Docker запущений: `docker info | head -n 5` (у Codespace — docker-in-docker, ADR-0003).

## Очікуваний вивід (observed 2026-12-06, версії скорочено)
```
--- needed by the Production install ---
docker   ok   Docker version ...
kind     ok   kind v0.33.0 go...
kubectl  ok   Client Version: v1.37.x   # v1.35.x only on the fallback
git      ok   git version ...
jq       ok   jq-1.8.x
curl     ok   curl 8.x
--- needed for the labs ---
go          ok   go version go1.27.x
kubectl-ate ok   /Users/<you>/.local/bin/kubectl-ate
kagent      ok   {..."kagent_version":"1.0.1"}
--- optional ---
task        ok   3.54.0
helm        ok   v3.18.x or newer
port     8080 on 127.0.0.1 is free
```
`kagent` має надрукувати `1.0.1`: старіший CLI у PATH (на тестовому хості був `0.7.2`) не може працювати з цією Platform, і тоді скрипт друкує `WRONG VERSION` і завершується з ненульовим кодом. `go` обов'язковий: агенти цього курсу написані на Go з ADK. `helm` потрібен лише для Simple install (L1.2).

## Checkpoint
Вставте вивід `./check-tools.sh` без рядків `MISSING` і `WRONG VERSION` (або еквівалент dev container, `[UNVERIFIED]`).

## Усунення проблем
| Симптом | Причина / виправлення |
|---|---|
| Codespace довго стартує | Prebuild може бути не готовий; тоді образи завантажуються при старті, що ламає бюджет встановлення 20–30 хвилин (ADR-0001). Рішення інструктора |
| `kagent: command not found` | Потрібен лише для Simple install і як клієнт. `get-kagent` ставить у `/usr/local/bin` (`KAGENT_INSTALL_DIR`) і може використати sudo |
| `get-kagent` ставить іншу версію | Він приймає `--version`; завжди передавайте `--version v1.0.1` |
| Docker daemon не запущений | Запустіть Docker Desktop / `systemctl start docker` |
| Немає доступу до Platform з телефона чи іншого пристрою | Так і задумано: лише localhost. Це Add-on Tailscale, а не Day 1 |

## Докази
| Пункт | Статус |
|---|---|
| Два Learner environment, лише localhost, Tailscale — Add-on | documented (ADR-0003) |
| Ціль kind `v0.33.0` + вузол `v1.37.0`; запасний `v0.31.0` + `v1.35.0` | documented (поправка ADR-0008) |
| `get-kagent` приймає `--version` | observed (kagent v1.0.1 `scripts/get-kagent`) |
| patch-версії helm `v3.18.x`, kubectl `v1.37.x` | [UNVERIFIED] |
| Dev container, prebuild | не існують |
| Lock-файл | `course/platform/platform-lock.json` (версії та digests чартів; digests образів ще немає) |
| `check-tools.sh` | запущено 2026-12-06, macOS arm64; kagent CLI `0.7.2` на хості він, як і задумано, позначив `WRONG VERSION`; на хості був helm `v4.3.2`, Production install його не використовує |
