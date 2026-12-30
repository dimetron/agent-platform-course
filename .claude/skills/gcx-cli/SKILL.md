---
name: gcx-cli
description: Read the Platform's metrics and dashboards from the terminal with gcx, the Grafana CLI. Use when asked for CPU, memory, tokens, tool calls, database or mesh numbers of the running Platform, when a PromQL query must be tried before it goes into a dashboard, or when gcx fails with "no such host", a missing org-id or 403.
---

# gcx on the Platform

Tested with `gcx` 1.12.0 and Grafana 13.4.1 on 2026-12-30. Grafana must be on (`GRAFANA=true`, skill `grafana-platform`). Install: https://github.com/grafana/gcx (release binary with a checksum file, or Homebrew).

## Connect

```sh
kubectl -n istio-system port-forward svc/grafana 3000:3000 &
export GRAFANA_SERVER=http://localhost:3000 GRAFANA_ORG_ID=1
gcx config check
```

- No token and no `gcx login`: a visitor is a Viewer. `gcx login` asks for a credential that this Grafana does not have.
- The port-forward is there because `gcx` asks DNS for `grafana.localhost` and often gets `no such host`; `curl` and browsers resolve `*.localhost` themselves.

## Read

```sh
gcx metrics list-names -d prometheus --limit 0
gcx metrics query -d prometheus 'sum by (namespace) (pod_memory_working_set_bytes)'
gcx metrics query -d prometheus 'sum(rate(node_cpu_usage_seconds_total[5m]))' --since 1h --step 1m
gcx dashboards list --json metadata.name,spec.title
gcx dashboards get platform-models
```

| Question | Query |
|---|---|
| Which Applications are not OK? | `argocd_app_info{sync_status!="Synced"} or argocd_app_info{health_status!="Healthy"}` |
| Share of CPU used | `sum(rate(node_cpu_usage_seconds_total[5m])) / sum(machine_cpu_cores)` |
| Tokens by model, since the gateway started | `sum by (gen_ai_request_model, gen_ai_token_type) (agentgateway_gen_ai_client_token_usage_sum)` |
| Tool calls | `sum by (server, resource) (agentgateway_mcp_requests_total{method="tools/call"})` |
| Is a database down? | `up{job="postgres"} == 0` |

An empty result is not a zero: check that the scrape is up (`up`) before you report "nothing".

## Write

`gcx dashboards create`, `update` and `resources push` answer 403, on purpose. A dashboard changes in Git: `grafana-platform`. The Grafana Cloud commands (`slo`, `irm`, `k6`, `assistant` and others) do not work here.
