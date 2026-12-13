{{/* The provider part of an AgentgatewayModel: { type, host, pathPrefix } from apps/values.yaml (model.providers). */}}
{{- define "agw.provider" -}}
{{- if eq .type "openai" }}
provider: OpenAI
{{- else if eq .type "anthropic" }}
provider: Anthropic
{{- else if eq .type "gemini" }}
provider: Gemini
{{- else }}
{{- fail (printf "provider type %q is not one of openai, anthropic, gemini" .type) }}
{{- end }}
{{- with .host }}
# Ollama Cloud and OpenRouter speak the OpenAI API at their own address.
{{- /* A "port" means a server on your own machine (local Ollama): plain http, no TLS. */}}
baseURL: {{ if $.port }}http{{ else }}https{{ end }}://{{ . }}{{ with $.port }}:{{ . }}{{ end }}{{ $.pathPrefix | default "/v1" }}
{{- end }}
{{- end }}
{{/* parentRefs of an AgentgatewayModel: the listener "llm" of the Gateway. */}}
{{- define "agw.llmParent" -}}
parentRefs:
  - group: gateway.networking.k8s.io
    kind: Gateway
    name: agentgateway-proxy
    sectionName: llm
{{- end }}
