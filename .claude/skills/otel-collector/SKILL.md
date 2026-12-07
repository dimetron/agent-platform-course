---
name: otel-collector
description: Install, configure or debug the Platform's shared OpenTelemetry Collector under course/platform (the otel-collector ArgoCD Application). Use when changing receivers, processors, exporters or pipelines, adding a component that must send traces, changing the Langfuse exporter or its auth Secret, or when spans do not arrive.
---

# The OTel Collector in the Platform

Source: the files below, ADR-0006 (Langfuse receives all traces) and ADR-0011 (one shared collector, TaskStore spans dropped, content capture). The chart and version are `charts.otelCollector` in `platform-lock.json`; `AGENTS.md` wins on pins. Langfuse itself (ingestion rules, keys, ClickHouse) is the `langfuse-selfhost` skill. Collector settings this repo does not set are not described here: read the chart's `values.yaml` at the pinned version and the collector's own docs.

Status: `UNTESTED`. The Application and its checkpoints (`5c-collector`, `6-trace`) are in the install test, but no dated record in `research/dry-runs/` includes them yet.

## How it is installed here

Files: `course/platform/apps/templates/wave1-7-observability.yaml` (`otel-collector`), `components/sso/templates/secrets-job.yaml` (the auth Secret), `components/observability/templates/referencegrant.yaml`, and the senders: `apps/templates/wave6-kagent-gateway.yaml` (kagent), `components/agentgateway/templates/tracing.yaml` (the gateway).

| Item | Value |
|---|---|
| Application | `otel-collector`, wave 7, namespace `observability`, prune on |
| Chart | `opentelemetry-collector`, release `otel`, `mode: deployment`, one replica, requests 50m CPU and 128Mi, limit 512Mi |
| Image | `otel/opentelemetry-collector-contrib`, command `otelcol-contrib` (the `filter` processor is in contrib). The tag is the chart's `appVersion` |
| Address for senders | `otel-opentelemetry-collector.observability.svc.cluster.local`, **4317** gRPC and **4318** HTTP |
| Receivers | `otlp` only; `jaeger`, `zipkin`, `prometheus` and their ports are switched off |
| Processors | `memory_limiter` (80 %, spike 25 %), `filter/taskstore`, `batch` |
| Exporters | `otlphttp/langfuse` to `http://langfuse-web.langfuse.svc.cluster.local:3000/api/public/otel` with the headers `authorization: ${env:LANGFUSE_AUTH}` and `x-langfuse-ingestion-version: "4"`; `debug` (basic) |
| Pipelines | `traces` only: `otlp` -> `memory_limiter, filter/taskstore, batch` -> `otlphttp/langfuse, debug`. `metrics` and `logs` are null |
| Auth Secret | `observability/otlp-langfuse`, key `authorization` = `Basic base64(public-key:secret-key)` of the Langfuse project, written by the `sso-secrets` Job at wave 1 and read as the env var `LANGFUSE_AUTH` |

Who sends today: the kagent controller and every agent runtime (`config.telemetry.traces` and `config.runtimeDefaults.telemetry.traces`, gRPC to 4317), and agentgateway (`AgentgatewayPolicy` `tracing`, gRPC to 4317).

## Add a sender

1. Point it at the Service above: gRPC `:4317` or HTTP `:4318`. Never at Langfuse directly: one collector is the decision (ADR-0011).
2. If the sender names the Service from another namespace through a Gateway API `backendRef`, the `ReferenceGrant` in `components/observability/templates/referencegrant.yaml` must list the sender's kind and namespace. A plain OTLP client needs nothing.
3. If `observability` ever gets a default-deny NetworkPolicy, add an ingress rule for the sender. There is none today.
4. Add a checkpoint to the install test that counts the sender's spans in Langfuse (the `spans` helper in step 5c).

## Rules that bite

1. **Langfuse takes OTLP over HTTP only.** The exporter must be `otlphttp`, never `otlp` (gRPC). The exporter appends `/v1/traces` to the base path `/api/public/otel`.
2. **`x-langfuse-ingestion-version: "4"` must stay** or traces show up minutes late (`documented`, see `langfuse-selfhost`).
3. **The auth header is derived from the Langfuse project keys.** If `langfuse-init` changes, `otlp-langfuse` must be rewritten by the same Job run, and the collector restarted: it reads the Secret into an env var at start.
4. **`filter/taskstore` drops spans on purpose** (ADR-0011): the per-chunk `TaskStoreService/` RPC spans push a trace past the 10 000-span cap. A "missing" TaskStore span is not a fault. `error_mode: ignore` keeps a bad OTTL match from failing the pipeline.
5. **Content is on the spans** when the sender captures it (kagent `captureContent: true`). The collector does not redact. For sensitive data switch capture off at the sender, or add a processor here and record the decision.
6. **A null in `config` removes a default of the chart.** `jaeger: null`, `metrics: null` and so on are deliberate: without them the chart's default receiver or pipeline comes back (`inferred` from the chart's merge of `config`; check with `helm template` before removing one).
7. **`memory_limiter` is first in the pipeline** and the container has a 512Mi limit; raise both together.
8. **Metrics and logs go nowhere.** Adding a pipeline needs a backend and a decision; Langfuse takes traces only.

## Known failures

None was recorded in a dry run; these are `inferred` from the configuration. Confirm in the collector's log.

- **Exporter logs 401:** `otlp-langfuse` does not match the project keys (Langfuse was initialised with other keys, or the Secret is older than `langfuse-init`).
- **Exporter logs 404:** the endpoint path is wrong; it must end in `/api/public/otel`.
- **Exporter logs connection refused:** Langfuse web is not ready (it runs migrations at start); both are wave 7, so the collector retries until Langfuse is up.
- **Pod `CreateContainerConfigError`:** the Secret `otlp-langfuse` is missing; check the `sso-secrets` Job and that `observability` is in its `$namespaces` list.
- **Spans in the `debug` exporter's log but not in Langfuse:** the exporter, not the receiver, is the problem; see the first three.

## How to verify

Read-only; none prints the header.

```sh
C="--context kind-platform"
kubectl $C -n argocd get applications.argoproj.io otel-collector
kubectl $C -n observability rollout status deployment/otel-opentelemetry-collector --timeout=180s
kubectl $C -n observability get secret otlp-langfuse -o jsonpath='{.metadata.name}{"\n"}'
kubectl $C -n observability get svc otel-opentelemetry-collector          # ports 4317 and 4318
kubectl $C -n observability logs deploy/otel-opentelemetry-collector --tail=100 | grep -i -E "error|refused|401|404|langfuse"
kubectl $C -n observability get configmap -o name                        # the rendered collector config is in one of these
```

End to end, the install test's `6-trace` checkpoint: after one chat through the gateway, Langfuse's ClickHouse holds a span named `POST /v1/chat/completions` within 60 s. Render without a cluster: `helm template platform course/platform/apps -f course/platform/platform-lock.json --set repoURL=http://example/platform.git` and read the `otel-collector` Application. A change is `TESTED` only after `task test` and a dated record in `research/dry-runs/` (`course-lab-testing`).
