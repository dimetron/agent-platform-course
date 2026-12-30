# Власні агенти кожного учасника, у власному namespace

Кожна тека `learners/<name>/` цього Platform repo стає двома ArgoCD Application. `learner-<name>-namespace` - частина Platform: namespace `learner-<name>` і Harness `kagent-default` у ньому. `learner-<name>` - ваш: він застосовує YAML-файли теки в цьому namespace. Одна Platform може бути спільною для кількох людей: у кожного своя тека, свій namespace і свій Application, а ім'я Agent в одному namespace не конфліктує з таким самим ім'ям в іншому.

Це роблять ApplicationSet `learner-namespaces` і `learners` (`apps/templates/wave7-learners.yaml`). Він раз у раз перелічує теки під `learners/` у Git і тримає по одному Application на кожну. Від push до нового Application минає близько трьох хвилин.

```bash
cp -r learners/_example learners/alex           # з course/platform; візьміть своє ім'я
# змініть learners/alex/agent.yaml: metadata.name і system prompt
task push                                        # або git push, якщо ваш Platform repo на GitHub
kubectl get applications -n argocd -l platform/learner=alex
kubectl get agents -n learner-alex               # Ready=True після sync
```

Правила для теки:

- Ім'я теки - ваше ім'я в Platform: малі літери, цифри й дефіси. Namespace - `learner-<name>`.
- Теку, чиє ім'я починається з `_`, пропущено. `learners/_example` саме така: скопіюйте її.
- Звичайні YAML-файли (`*.yaml`) у самій теці; підтеки не читаються. Без Helm-шаблонів. Не пишіть `metadata.namespace`: ArgoCD кладе все у ваш namespace.
- Лише власні kinds kagent (Agent, RemoteMCPServer, EgressPolicy та інші з `kagent.dev`) і ConfigMap, і лише в `learner-<name>`. AppProject `learners` відмовляє в усьому іншому: тека не може додати Role, Secret чи Deployment і не може писати в `kagent` чи в namespace іншого учасника.
- Модель: `modelConfig: { name: learner-model-config, namespace: kagent }`. Це модель Platform за замовчуванням через agentgateway, і користуватися нею можуть лише namespace з міткою `platform/learner=true` (Platform ставить її на ваш namespace). `default-model-config` відмовляє іншим namespace.
- `task push` записує список тек у `learners/names.yaml`; Substrate потребує кожне ім'я, щоб ваш namespace міг використовувати ключ моделі. З власним Platform repo (`PLATFORM_REPO_URL`) додайте своє ім'я в цей файл самі.
- Жодних секретів у Git. Власний ModelConfig потребував би Secret у вашому namespace, а тека не може його додати.
- Ваші Agents працюють на worker pool Platform у `kagent`; їхні snapshots ідуть у власний префікс, `s3://ate-snapshots/learner-<name>/`.

## Ця тека чи `agents/`

|  | `learners/<name>/` | `agents/<name>/` |
|---|---|---|
| Namespace | `learner-<name>`, по одному на людину | `kagent`, спільний |
| ArgoCD Application | два на людину: `learner-<name>-namespace` (Platform) і `learner-<name>` (ваш) | по одному на агента: `agent-<name>` |
| AppProject | `learners` | `learner-agents` |
| Для чого | власні агенти кожного учасника | агенти команди, що веде Platform |

Щоб вимкнути обидва ApplicationSet, задайте `learners.enabled: false` в `apps/values.yaml`.
