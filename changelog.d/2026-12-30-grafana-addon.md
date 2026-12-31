# Optional Grafana with seven dashboards, turned on with GRAFANA=true

- **Area:** Platform, Day 1-4, Skills
- **Changed:** `GRAFANA=true` in `.env` installs Grafana 13.4.1 at `http://grafana.localhost:8080`, without a
  sign-in and read-only. The home page shows the status of the cluster; the other dashboards show workloads,
  models and tools, PostgreSQL, the workers and actors of Agent Substrate, and mesh traffic. The Prometheus of the
  Istio Add-on now also reads the kubelet, Substrate,
  ArgoCD, agentgateway and the databases, also when Grafana is off. Grafana needs that Prometheus, so it also
  needs `ISTIO=true`; without it `bootstrap.sh` says so and leaves Grafana off. New skills: `grafana-platform` and
  `gcx-cli`.
- **Action needed:** none; Grafana is off by default. To use it, set both switches and run `task up`. With the
  Istio Add-on on, the next `task push` restarts Prometheus, which then starts with an empty history.
- **Checked:** every combination of the switches renders as described. Installed on k3s: all Applications
  Healthy, all scrape targets up, every query of every dashboard answers without an error
  (`check-dashboards.sh`), and `gcx` 1.12.0 reads metrics and dashboards without a token and is refused a write.
  Not tested: an install from scratch, kind, the new checks of the install test, how the pages look in a browser.
