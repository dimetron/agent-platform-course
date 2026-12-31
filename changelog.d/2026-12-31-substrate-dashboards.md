# Grafana shows the workers and actors of Agent Substrate

- **Area:** Platform, Skills
- **Changed:** two more dashboards. "Platform: Substrate workers": ready and missing workers, actors, CPU and memory
  used and booked by each worker, caches by node. "Platform: Substrate actors": how fast agents wake up, what each
  agent uses, snapshots that are not saved yet. The Prometheus of the Istio Add-on now also reads `ate-api-server`,
  `atelet`, `ate-controller` and `atenet-router`; Substrate already published these metrics.
- **Action needed:** none. With the Istio Add-on on, the next `task push` restarts Prometheus, which then starts
  with an empty history.
- **Checked:** on k3s: the Substrate scrape targets are up, every query answers without an error
  (`check-dashboards.sh`), and the number of workers matches the WorkerPool. Not tested: more than one node, how the
  pages look in a browser.
