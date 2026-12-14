{{/* Common Application header. Args: dict "name" "wave" ["keep" true] */}}
{{- define "platform.meta" -}}
metadata:
  name: {{ .name }}
  namespace: argocd
  annotations:
    argocd.argoproj.io/sync-wave: {{ .wave | quote }}
    {{- if .keep }}
    # Holds CRDs, namespaces or data: never deleted by a prune of the root Application (Argo CD sync option Delete=false).
    argocd.argoproj.io/sync-options: Delete=false
    {{- end }}
  finalizers:
    - resources-finalizer.argocd.argoproj.io
{{- end }}

{{/* Common sync policy. Args: dict "prune" bool */}}
{{- define "platform.sync" -}}
syncPolicy:
  automated:
    prune: {{ .prune }}
    selfHeal: true
  syncOptions:
    - ServerSideApply=true
    - CreateNamespace=false
  retry:
    limit: 10
    backoff:
      duration: 10s
      factor: 2
      maxDuration: 2m
{{- end }}

{{/* A chart source from the lock file. Args: the lock entry. */}}
{{- define "platform.chart" -}}
repoURL: {{ .repo }}
chart: {{ .chart }}
targetRevision: {{ .version | quote }}
{{- end }}

{{/* A path in this Platform repo. Args: dict "root" "path" */}}
{{- define "platform.path" -}}
repoURL: {{ required "repoURL is required" .root.Values.repoURL }}
targetRevision: {{ .root.Values.targetRevision }}
path: {{ .path }}
{{- end }}

{{/* Sync policy of the Istio Add-on's Applications. istiod changes failurePolicy (Ignore -> Fail) and fills
     in caBundle on its own validating webhooks once it is up; without ignoreDifferences ArgoCD would write
     the chart's value back on every sync. */}}
{{- define "platform.istioSync" -}}
ignoreDifferences:
  - group: admissionregistration.k8s.io
    kind: ValidatingWebhookConfiguration
    jqPathExpressions:
      - .webhooks[]?.failurePolicy
      - .webhooks[]?.clientConfig.caBundle
syncPolicy:
  automated:
    prune: true
    selfHeal: true
  syncOptions:
    - ServerSideApply=true
    - CreateNamespace=false
    - RespectIgnoreDifferences=true
  retry:
    limit: 10
    backoff:
      duration: 10s
      factor: 2
      maxDuration: 2m
{{- end }}
