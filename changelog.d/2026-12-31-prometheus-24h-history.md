# Prometheus keeps 24 hours of history on a volume, with rules for CPU and memory

- **Area:** Platform (Istio Add-on), Skills, Docs
- **Changed:** the Prometheus of `components/istio` keeps 24 hours (at most 512MB) on a 1Gi volume. Before, it
  kept 6 hours in an emptyDir, which was empty after a restart of the k3s node. It has recording rules and four
  alerts for CPU, memory and restarts; there is no Alertmanager, so alerts show only in Prometheus. New switch
  `istio.prometheus.enabled`; Kiali needs Prometheus, so it stays while either switch is on. `mesh-repair` checks
  every 120 s instead of 30 s to use less CPU, so it repairs a pod after about 6 minutes instead of 90 seconds.
  istiod waits 500 ms instead of 100 ms before it pushes a changed config. `AGENTS.md` has the rules for agents
  that work on this repository: languages, one worktree per task, the changelog.
- **Action needed:** `task push` with the Add-on on. Prometheus restarts and starts with an empty volume.
  Turning off both `istio.prometheus.enabled` and `istio.kiali.enabled` deletes the history.
- **Checked:** the charts render for all four combinations of the two switches, `promtool` accepts the config and
  the 11 rules, and a server-side dry run on k3s passes. Not deployed: the history after a restart, the alerts and
  the slower `mesh-repair` were not tested on a running Platform.
