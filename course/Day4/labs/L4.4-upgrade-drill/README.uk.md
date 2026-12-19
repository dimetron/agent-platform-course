# L4.4 — Drill експлуатації: PR з оновленням lock-файлу, план ротації CA pool, порядок відновлення

> Переклад з [README.md](README.md) (джерело — англійська). Кроки лише для читання 1, 4 (читання терміну дії) і 5 запускались на Platform 2026-12-18. Крок 2 пройшов 2026-12-18 через `task push`, а не через pull request: дев'ять patch-версій п'ятьма push на працюючому кластері, кожен від 53 до 104 с до стану, коли всі Applications Synced і Healthy, потім `task health` OK та install-тест PASS 82, FAIL 0. Крок 3 (відкат) тієї ночі не запускали; він проходив 2026-12-13 і 2026-12-14 (kagent `1.0.2` назад на `1.0.1`, Istio Add-on вгору, вниз і вгору). Одна знахідка для кроку 2: patch-версія chart Phoenix (`15.0.0` на `15.0.1`) несе minor-версію Phoenix (`23.0.0` на `23.1.0`) зі зміненим полем GraphQL, тож читайте `appVersion` і release notes, а не лише версію chart. Саму ротацію не запускали ніколи. Чернетка, переглянута 2026-11-27 за ADR-0002, 0005, 0008, 0009. Час: близько 1,5 год. Ця лаба замінює старий drill «експорт, diff, uninstall»: Platform — це Production install під ArgoCD, тож експлуатація — «змінюй Git, дивись sync», і нічого не видаляється.

**Мета.** Потренуватися експлуатувати те, що вже працює: (1) patch bump у lock-файлі як pull request, який синхронізує ArgoCD; (2) план ротації CA pools Substrate до спливу їх річного терміну; (3) письмовий порядок відновлення і перевірка backup.

> **Застарілі файли.** `01-export-and-diff.sh`, `02-live-vs-export.sh`, `03-backup.sh` (частково), `04-uninstall.sh`, `values-*.yaml` і `cli-config*.yaml` належать до Simple install (`kagent install --dry-run`, `kagent uninstall`). Це лише запасний варіант Дня 1; не запускайте `04-uninstall.sh` на цій Platform: він видалить Platform, якою ви користуєтеся далі.

## Що кажуть джерела

- **Реліз GA, API alpha.** Усі CRD kagent — `api.kagent.dev/v1alpha3` у `v1.0.1`: поля ще можуть змінитися. Перед будь-яким bump kagent читайте diff `go/api/v1alpha3`.
- **Один lock-файл пінить усе.** Версії chart з checksum та digest образів для kagent, форку, agentgateway, Keycloak, CNPG, cert-manager, S3-сховища, сховища trace (типово Phoenix), OTel Collector та решти. ArgoCD забезпечує digests через kustomize `images:`, бо не може запускати Helm post-renderer. Lock-файл — це `course/platform/platform-lock.json`; `task check-versions` друкує кожен пін поруч із найновішим релізом і нічого не змінює.
- **Рухайте частини разом.** kagent і CRD Substrate, control plane та workers; образи контролера й runtime; snapshots старіших образів runtime створюються заново.
- **Substrate до релізу не має шляху оновлення між development-схемами**: зміну БД не відкотить revert у Git. Спершу робіть backup.
- **CA pools.** Створюються PreSync hook Job; спливають через рік; ротація перестворює 6 із 7 secrets. Версію з hook Job ще ніхто не запускав, тож кожен крок ротації нижче.
- **Ingress Substrate:** namespace kagent має `ate.dev/api-access=true`, а allowlist router містить SPIFFE ID контролера; порожній список відхиляє весь трафік actor.

## Кроки

1. **Знайдіть lock-файл і прочитайте його (10 хв).** Lock-файл — це `course/platform/platform-lock.json`. Перелічіть, що він пінить і що має digests, потім запустіть `task check-versions -- --behind` у `course/platform`: він друкує кожен пін поруч із найновішим релізом і нічого не змінює (2026-12-18 він показав 29 компонентів із новішою версією).
2. **Upgrade drill: patch bump у lock-файлі (30 хв).Не** вибирайте версії заздалегідь і не беріть версію з цього README: оберіть компонент, що має новіший **patch**-реліз у списку релізів upstream, і змініть лише цей запис у lock-файлі разом із його checksum або digest. Лише **patch** bump, ніколи minor чи major. Відкрийте pull request. Прочитайте diff і release notes цього patch, змерджте та дивіться sync ArgoCD (UI або `argocd app get`). Очікується: Application стає `OutOfSync`, потім `Synced` і `Healthy`; для компонента-агента після цього `desiredRevision == latestSuccessfulRevision`. Запишіть версію, результат sync і час.
3. **Відкат через Git (10 хв).** Відкотіть pull request, дивіться sync назад. Занотуйте будь-який крок, який Git сам не скасує.
4. **План ротації CA pool (20 хв, на папері).** Знайдіть термін дії CA Secrets: `kubectl get secrets -A | grep -E 'pool|ca-certs'` показує сім (у `ate-system`: `actor-id-ca-pool`, `egress-mitm-ca-pool`, `actor-id-jwt-pool`, `actor-id-ca-certs`; у `podcertificate-controller-system`: `pod-identity-ca-pool`, `postgres-ca-pool`, `service-dns-ca-pool`). Одну дату читає `kubectl -n ate-system get secret actor-id-ca-pool -o jsonpath='{.data.tls\.crt}' | base64 -d | openssl x509 -noout -enddate`; на кластері курсу всі п'ять CA pools закінчуються через рік після встановлення. Визначте нагадування в календарі, наприклад за 60 днів до спливу.
5. **Перевірка backup (15 хв).** Для кожного `Cluster` CNPG (їх перелічує `kubectl get clusters.postgresql.cnpg.io -A`) знайдіть стан його backup (`kubectl get backups.postgresql.cnpg.io,scheduledbackups.postgresql.cnpg.io -A`; на Platform курсу чотири Clusters і **жодного backup не налаштовано** — це ваш перший запис про ризик), єдине S3-сховище зі snapshots Substrate і власний том сховища trace (з Phoenix: `phoenix-data-pvc`, де лежать traces, оцінювачі, datasets і prompts). Напишіть, що ви втратите, якщо кластер зникне.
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
| Patch bump у lock-файлі синхронізується через ArgoCD | — |  |
| Revert PR відновлює попередній стан | — |  |
| CA pools спливають через рік | `documented` |  |
| Ротація перестворює 6 із 7 secrets | — |  |
| Backups існують для кожного кластера CNPG | — |  |

## Прибирання

Видаляти нічого. Відкотіть або змерджте pull request; Platform лишається працювати.

## Джерела

ADR-0002, 0005, 0008, 0009, 0010. kagent `v1.0.1` `helm/README.md`, `docs/installation.md`. `research/notes/BOOK-EXAMPLES-DEEP-DIVE-2026-11-27.md`. Переглянуто 2026-11-27, Europe/Prague.
