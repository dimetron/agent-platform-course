# Demo D7 — an MCP client lists and invokes Agents through kagent's own MCP endpoint

Day 3, section 5 (Extensions). kagent `v1.0.1`. Ran 2026-12-13 on the Platform; Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder.

kagent serves an MCP endpoint at `kagent-controller.kagent.svc:8083/mcp`: 27 tools, among them `list_agents` and `invoke_agent`. Any MCP client can use it; here it is three calls with curl.

```bash
kubectl -n kagent port-forward svc/kagent-controller 8083 &
./mcp.sh tools/list | jq -r '.result.tools[].name' | column -c 110
./mcp.sh tools/call '{"name":"list_agents","arguments":{"namespace":"kagent"}}' | jq -r '.result.content[0].text'
./mcp.sh tools/call '{"name":"invoke_agent","arguments":{"agent":{"namespace":"kagent","name":"k8s-agent"},"message":"How many nodes does this cluster have? One sentence."}}' | jq -r '.result.content[0].text'
```

What to say: the caller sees every Agent, because the controller runs in `insecure` mode on the Platform; whose authorization scope applies with a real login is not shown here. On the Platform the same endpoint is also behind the gateway, as `/mcp/kagent-api` on port 8080, with a virtual key.
