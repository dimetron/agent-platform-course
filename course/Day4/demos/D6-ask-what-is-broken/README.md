# Day 4, demo 6 — ask an agent what is broken

Ran 2026-12-18 on the Platform (an existing cluster, trace store Phoenix). Ukrainian: [README.uk.md](README.uk.md).

**Recording:** [recording.gif](recording.gif), made with [VHS](https://github.com/charmbracelet/vhs) from [recording.tape](recording.tape). To record again: `vhs recording.tape` in this folder. Recorded again on 2026-12-19 on the same cluster after its version bumps (kagent `1.0.2`, Phoenix `23.1.0`); the commands and the output are the same.

The demo breaks one throwaway Agent (drill 1 of lab [L4.3](../../labs/L4.3-fault-injection/README.md): it names a ModelConfig that does not exist) and asks `k8s-agent`, the Platform's read-only agent, why it is not Ready:

```bash
kubectl apply -f ../../labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
kubectl -n kagent get agent zz-drill-model
SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent)
task -s -d ../../../platform chat SESSION=$SID TASK="The Agent zz-drill-model in the namespace kagent is not Ready. Why, and what is the fix?"
```

The agent reads the object with its tools and answers with the condition (`ResolvedRefs=False`, `resolve ModelConfig "kagent/no-such-model-config": not found`), the ModelConfigs that do exist, and a `kubectl patch` command. It changes nothing: it has no write tools. The answer took about 6 seconds; a model's wording differs from run to run.

What it does not do: read a worker pod's log. For drill 5 of L4.3 (a broken workflow document) the status does not name the cause, so the agent cannot name it either.

Clean up:

```bash
task -s -d ../../../platform session-delete SESSION=$SID
kubectl delete -f ../../labs/L4.3-fault-injection/drills/1-missing-modelconfig.yaml
```

The Platform has no separate Admin Agent with write tools and an approval step; this demo shows the read-only half of that idea with what is installed.
