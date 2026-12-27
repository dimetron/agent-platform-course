# Ваші власні агенти: одна тека на агента

Кожна тека `agents/<name>/` цього Platform repo стає одним ArgoCD Application з назвою `agent-<name>`. ArgoCD застосовує YAML-файли теки до namespace `kagent`. Ви додаєте теку і робите push: з'являються Application і Agent. Ви видаляєте теку і робите push: зникають обидва.

Це робить ApplicationSet `learner-agents` (`apps/templates/wave7-learner-agents.yaml`). Він знову і знову читає список тек у `agents/` в Git і тримає по одному Application на кожну. Від push до нового Application минає близько трьох хвилин, а видалена тека зникає приблизно за дві.

```bash
cp -r agents/_example agents/my-agent          # з course/platform
# відредагуйте agents/my-agent/agent.yaml: змініть metadata.name і system prompt
CLUSTER=platform ./bootstrap/push-to-gitea.sh  # або git push, якщо ваш Platform repo на GitHub
kubectl get applications -n argocd -l platform/learner-agent=true
kubectl get agent my-agent -n kagent           # Ready=True після sync
task chat AGENT=my-agent TASK="Hi"
```

Правила для теки:

- Назва теки є назвою Application після `agent-`: малі латинські літери, цифри і дефіси.
- Теку, назва якої починається з `_`, ApplicationSet пропускає. `agents/_example` є такою текою: скопіюйте її.
- Звичайні YAML-файли (`*.yaml`) у самій теці; вкладені теки не читаються. Без Helm-шаблонів.
- Лише власні kinds kagent (Agent, ModelConfig, RemoteMCPServer, EgressPolicy та інші з `kagent.dev`) і ConfigMap, і лише в namespace `kagent`. AppProject `learner-agents` відхиляє все інше: тека тут не може додати Role, Secret чи Deployment. Application тоді залишається `OutOfSync`, а його sync падає з повідомленням "resource ... is not permitted in project learner-agents"; з теки не створюється нічого.
- Жодних секретів у Git. ModelConfig називає Secret `agentgateway-virtual-keys`, який створює Platform.

## Ця тека чи `components/agents/custom/`

Обидва шляхи доставляють агента з Git. Різниця в тому, що показує ArgoCD.

|  | `agents/<name>/` | `components/agents/custom/<file>.yaml` |
|---|---|---|
| ArgoCD Application | окремий на кожного агента: `agent-<name>` | усі в Application `agents`, разом з агентами самої Platform |
| Статус та історія | для кожного агента окремо | для всіх агентів разом |
| Що може містити файл | kinds kagent і ConfigMap | усе, що може створити Application `agents` |
| Хто туди пише | ви | ви та агент `agent-builder` |

Щоб вимкнути ApplicationSet, встановіть `learnerAgents.enabled` у `false` в `apps/values.yaml`.
