#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.8.1 (GA candidate, pending approval)
# Lab helper (read-only): shows the pieces L1.2 expects after kagent install.
set -u
echo "--- namespaces ---";            kubectl get ns kagent ate-system
echo "--- pods kagent ---";           kubectl get pods -n kagent
echo "--- pods ate-system ---";       kubectl get pods -n ate-system
echo "--- CRDs api.kagent.dev ---";   kubectl get crd | grep 'api.kagent.dev'
echo "--- WorkerPool ---";            kubectl get workerpools -A
echo "--- Harnesses ---";             kubectl get harnesses -n kagent
echo "--- ModelConfig ---";           kubectl get modelconfigs -n kagent
echo "--- default-model-config ---";  kubectl get modelconfig default-model-config -n kagent -o jsonpath='{.spec.model}{"  "}{.spec.openAI.apiFormat}{"\n"}'
