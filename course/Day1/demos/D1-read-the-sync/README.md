# Day 1, demo 1 — read the sync

Ran 2026-12-13. Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder.

In class this demo is the ArgoCD UI. The recording shows the same facts from the terminal, on a running Platform:

```bash
task -s -d ../../../platform status
kubectl get ns kagent ate-system
kubectl get harnesses,modelconfigs -n kagent
```

Every Application is `Synced` and `Healthy`. The cluster of the recording had the Istio and Tailscale Add-ons on, so its list is longer than a default install's.
