{{/* The namespaces of the Clusters, each once, as a JSON list. */}}
{{- define "postgresBackup.namespaces" -}}
{{- $ns := list }}
{{- range $c := .Values.clusters }}{{ $ns = append $ns $c.namespace }}{{ end }}
{{- $ns | uniq | toJson }}
{{- end }}
