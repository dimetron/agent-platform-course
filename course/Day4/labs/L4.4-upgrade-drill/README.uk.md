# L4.4 — Drill експлуатації: PR з оновленням lock-файлу, план ротації CA pool, порядок відновлення

> Переклад з [README.md](README.md) (джерело — англійська). **Статус: НЕ ПЕРЕВІРЕНО, чернетка, переглянута 2026-11-27 за ADR-0002, 0005, 0008, 0009.** Нічого з цього не запускали. Час: близько 1,5 год. Ця лаба замінює старий drill «експорт, diff, uninstall»: Platform — це Production install під ArgoCD, тож експлуатація — «змінюй Git, дивись sync», і нічого не видаляється.

**Мета.** Потренуватися експлуатувати те, що вже працює: (1) patch bump у lock-файлі як pull request, який синхронізує ArgoCD; (2) план ротації CA pools Substrate до спливу їх річного терміну; (3) письмовий порядок відновлення і перевірка backup.

> **Застарілі файли.** `01-export-and-diff.sh`, `02-live-vs-export.sh`, `03-backup.sh` (частково), `04-uninstall.sh`, `values-*.yaml` і `cli-config*.yaml` належать до Simple install (`kagent install --dry-run`, `kagent uninstall`). Це лише запасний варіант Дня 1 (ADR-0002); не запускайте `04-uninstall.sh` на цій Platform: він видалить Platform, якою ви користуєтеся далі. `02-live-vs-export.sh` і `03-backup.sh` — read-only ідеї для адаптації `[UNVERIFIED]`.

## Що кажуть джерела

- **Реліз GA, API alpha.** Усі CRD kagent — `api.kagent.dev/v1alpha3` у `v1.0.1`: поля ще можуть змінитися (`observed`). Перед будь-яким bump kagent читайте diff `go/api/v1alpha3`.
- **Один lock-файл пінить усе (ADR-0008).** Версії chart з checksum та digest образів для kagent, форку, agentgateway, Keycloak, CNPG, cert-manager, S3-сховища, Langfuse, agentevals, OTel Collector, CI runner та решти. ArgoCD забезпечує digests через kustomize `images:`, бо не може запускати Helm post-renderer. Точне розташування lock-файлу в template-репозиторії — `[UNVERIFIED]`: шаблону ще не існує.
- **Рухайте частини разом.** kagent і CRD Substrate, control plane та workers; образи контролера й runtime; snapshots старіших образів runtime створюються заново (`documented`, kagent `helm/README.md`).
- **Substrate до релізу не має шляху оновлення між development-схемами** (`documented`): зміну БД не відкотить revert у Git. Спершу робіть backup (backup CNPG, ADR-0005).
- **CA pools (ADR-0009).** Створюються PreSync hook Job (`kubectl-ate admin make-ca-pool` x5, `make-jwt-pool` x1, `documented` у `setup-kind.sh:50-103` книги); спливають через рік; ротація перестворює 6 із 7 secrets. Версію з hook Job ще ніхто не запускав, тож кожен крок ротації нижче — `[UNVERIFIED]`.
- **Ingress Substrate:** namespace kagent має `ate.dev/api-access=true`, а allowlist router містить SPIFFE ID контролера; порожній список відхиляє весь трафік actor (`documented`, `helm/README.md`).

## Кроки

1. **Знайдіть lock-файл і прочитайте його (10 хв).** У вашому Platform repo знайдіть lock-файл (формат `scripts/runtime-lock.json` книги, `documented` в ADR-0008). Перелічіть, що він пінить і що має digests.
2. **Upgrade drill: patch bump у lock-файлі (30 хв).** **Не** вибирайте версії заздалегідь і не беріть версію з цього README: оберіть компонент, що має новіший **patch**-реліз у списку релізів upstream, і змініть лише цей запис у lock-файлі разом із його checksum або digest. Лише **patch** bump, ніколи minor чи major. Відкрийте pull request. Прочитайте diff і release notes цього patch, змерджте та дивіться sync ArgoCD (UI або `argocd app get`). Інструктор показує це один раз як демо експлуатації Дня 4 (ADR-0019), а ротація CA pool (крок 4) — його друга половина; демо має статус `UNTESTED`, як і решта. Очікується: Application стає `OutOfSync`, потім `Synced` і `Healthy`; для компонента-агента після цього `desiredRevision == latestSuccessfulRevision`. Увесь drill `UNTESTED`. Запишіть версію, результат sync і час.
3. **Відкат через Git (10 хв).** Відкотіть pull request, дивіться sync назад. Занотуйте будь-який крок, який Git сам не скасує (міграція БД `[UNVERIFIED]`).
4. **План ротації CA pool (20 хв, на папері).** Знайдіть термін дії CA secrets у вашому кластері (`kubectl get secret -n <namespace ate> ...` і прочитайте `notAfter` сертифіката `[UNVERIFIED names]`). Напишіть: скільки днів лишилось; які 6 із 7 secrets перестворюються (5 CA pools і JWT pool, `inferred` з ADR-0009: який лишається — `[UNVERIFIED]`); у якому місці sync waves працює hook Job; що відбувається з працюючими Actors і egress gateway під час ротації `[UNVERIFIED]`; як ви дізнаєтеся, що спрацювало (новий запит actor проходить mTLS). Визначте нагадування в календарі, наприклад за 60 днів до спливу.
5. **Перевірка backup (15 хв).** Для кожного `Cluster` CNPG (kagent, Substrate, Keycloak, Langfuse, agentevals) знайдіть стан його backup `[UNVERIFIED]` і єдине S3-сховище зі snapshots Substrate та blobs Langfuse (ADR-0010). Напишіть, що ви втратите, якщо кластер зникне.
6. **Порядок відновлення, на папері (10 хв).** Lock-файл на старому коміті; ArgoCD з Platform repo; кластери CNPG з backup; sync waves Substrate; kagent; secrets; дочекатися `desiredRevision == latestSuccessfulRevision`.

## Контрольна точка

1. Змерджений (або чорновий) pull request з bump одного patch-запису в lock-файлі та результатом sync ArgoCD.
2. Письмовий план ротації CA з реальною датою спливу з вашого кластера.
3. Порядок відновлення і рядок ризику: «GA release, alpha API (`v1alpha3`)».

## Сигнали збоїв

| Симптом | Причина |
|---|---|
| ArgoCD лишається `OutOfSync` після merge | хибний checksum або digest у lock-файлі; прочитайте помилку sync |
| Image pull падає після bump | digest, якого не існує; хибний запис kustomize `images:` |
| Агент не Ready після bump kagent | ревізію не перебудовано або змінилося поле `v1alpha3`; читайте умови (L4.3) |
| Revert не відновлює поведінку | відбулася міграція БД; відновіть з backup |
| Не вдається прочитати термін CA | імена secrets відрізняються від книги; перелічіть secrets у namespaces Substrate |

## Таблиця доказів

| Твердження | Позначка | Ваш результат |
|---|---|---|
| Patch bump у lock-файлі синхронізується через ArgoCD | `inferred` (ADR-0002, ADR-0008); `UNTESTED` | |
| Revert PR відновлює попередній стан | `[UNVERIFIED]` | |
| CA pools спливають через рік | `documented` (ADR-0009) | |
| Ротація перестворює 6 із 7 secrets | `documented` (ADR-0009); процедура `[UNVERIFIED]` | |
| Backups існують для кожного кластера CNPG | `[UNVERIFIED]` | |

## Прибирання

Видаляти нічого. Відкотіть або змерджте pull request; Platform лишається працювати.

## Джерела

ADR-0002, 0005, 0008, 0009, 0010. kagent `v1.0.1` `helm/README.md`, `docs/installation.md`. `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`. Переглянуто 2026-11-27, Europe/Prague.
