# Демо D7 — MCP-клієнт перелічує і викликає Agents через власний MCP endpoint kagent

> Переклад з `README.md` (джерело: англійська).

День 3, розділ 5 (Extensions). kagent `v1.0.1`. Запускали 2026-12-13 на Platform.

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці.

kagent віддає MCP endpoint за адресою `kagent-controller.kagent.svc:8083/mcp`: 27 інструментів, серед них `list_agents` та `invoke_agent`. Ним може користуватися будь-який MCP-клієнт; тут це три виклики через curl.

```bash
kubectl -n kagent port-forward svc/kagent-controller 8083 &
./mcp.sh tools/list | jq -r '.result.tools[].name' | column -c 110
./mcp.sh tools/call '{"name":"list_agents","arguments":{"namespace":"kagent"}}' | jq -r '.result.content[0].text'
./mcp.sh tools/call '{"name":"invoke_agent","arguments":{"agent":{"namespace":"kagent","name":"k8s-agent"},"message":"How many nodes does this cluster have? One sentence."}}' | jq -r '.result.content[0].text'
```

Що сказати: викликач бачить усі Agents, бо контролер на Platform працює в режимі `insecure`; чия область авторизації діє зі справжнім входом, тут не показано. На Platform той самий endpoint стоїть ще й за gateway — `/mcp/kagent-api` на порту 8080, з virtual key.
