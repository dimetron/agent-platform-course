---
name: grafana-platform
description: Install, configure or debug the optional Grafana of the Platform under course/platform (the grafana ArgoCD Application, GRAFANA=true), its dashboards and the metrics behind them. Use when adding or changing a dashboard, when a panel is empty or says "No metrics", when Prometheus must scrape another component, or when grafana.localhost does not answer. To query metrics from the terminal use gcx-cli.
---

# Grafana in the Platform

Status: installed with `task up` on k3s, 2026-12-30: Application Healthy, route and dashboards answer. Not tried: kind, an install from scratch.

## How it is installed here

| Piece | Where |
|---|---|
| The switch | `GRAFANA=true` in `.env` or the shell; `bootstrap.sh` sets `grafana.enabled`. It needs `ISTIO=true` and `istio.kiali.enabled`: Prometheus comes with them. No row in the installer TUI |
| `grafana` (wave 4) | `apps/templates/wave1-9-grafana.yaml`, `components/grafana`, image `images.grafana`; namespace `istio-system` |
| The route | `components/ingress` (`grafana: true` from the app-of-apps): `http://grafana.localhost:<port>`, 8080 on kind, 30080 on k3s |
| The dashboards | one JSON file each in `components/grafana/dashboards/`; `resources.json` is also the home page |
| The metrics | Prometheus of `components/istio`; what it reads about the cluster is `files/cluster-scrape.yml`, and what it may reach is `templates/scrape-access.yaml` |

| Dashboard (file) | Reads |
|---|---|
| Platform: cluster status (`resources.json`, home) | the kubelet, ArgoCD |
| Platform: workloads (`workloads.json`) | the kubelet |
| Platform: models and tools (`models.json`) | `agentgateway_*` |
| Platform: PostgreSQL (`postgres.json`) | `cnpg_*` |
| Platform: Substrate workers (`substrate-workers.json`) | `ate_worker_*`, `ate_workerpool_*` and the kubelet. Both `ate-api-server` pods report every worker: take `max by (k8s_pod_name)`, or every number doubles |
| Platform: Substrate actors (`substrate-actors.json`) | `ate_actor_*`, `atelet_snapshot_*` |
| Platform: mesh traffic (`mesh.json`) | `istio_*` from the waypoints and ztunnel |

## Add or change a dashboard

1. Find the metric first: `gcx metrics list-names -d prometheus --limit 0` (skill `gcx-cli`). When it is not there, add the scrape (next section). A panel cannot show what Prometheus does not read.
2. Copy the nearest file in `components/grafana/dashboards/`. Change `uid`, `title` and `description`; keep `"editable": false`, the tag `platform` and the data source uid `prometheus`. Give each panel an `id` of its own and a `description` that says what the number means.
3. Use `$__rate_interval` inside `rate()`. A total that is read from a counter starts at zero when its pod restarts: say so in the description.
4. A count of bad things needs a zero that depends on the data, for example `count(bad) or count(all) * 0`. With `or vector(0)` the panel says "0 problems" when the scrape is broken.
5. Red, orange and green are for state only. Lists use one color. No second y axis.
6. `task push`, when the user asked for a deployment (`AGENTS.md`). The pod restarts by itself.
7. Run `scripts/check-dashboards.sh http://grafana.localhost:<port>`: it asks Grafana every query of every dashboard and fails on an error. Then open the page.

Nothing can be saved in the browser: visitors are Viewers and there is no admin account.

## Let Prometheus read another component

1. Add a job to `components/istio/files/cluster-scrape.yml`. Keep only the metrics that a panel uses (`metric_relabel_configs`, `action: keep`): the memory limit is 384Mi.
2. To find pods in a namespace, Prometheus needs a Role there: add the namespace to the list in `templates/scrape-access.yaml`.
3. **Before you add a NetworkPolicy, see whether another one already selects the pod.** The first policy on a pod blocks everything that it does not name. `agentgateway-pg` and `keycloak-pg` have none: a policy that only lets Prometheus in would cut them off from their own clients.
4. Check it: `kubectl get --raw /api/v1/namespaces/istio-system/services/prometheus:9090/proxy/api/v1/targets | jq -r '.data.activeTargets[]|[.scrapePool,.health,.lastError]|@tsv'`

## Rules

- **No sign-in.** Never add Grafana to `tailscale.expose`. On k3s the NodePort answers on the node's addresses, not only on `127.0.0.1`.
- **The history is short.** Prometheus keeps `retention` (`components/istio/values.yaml`) and loses it when its pod is replaced, unless its data is on a volume.

## Known failures

- **A panel is empty right after a push:** `rate()` needs two scrapes (about a minute), and the size of the node is read every 2 minutes ("CPU used", "Memory used").
- **A whole dashboard is empty:** its scrape job is down or missing. Use the command in step 4 above.
- **"Containers started, last hour" is about the number of all containers:** the node restarted.
- **`gcx` or another Go program says `no such host` for `grafana.localhost`:** see `gcx-cli`.
