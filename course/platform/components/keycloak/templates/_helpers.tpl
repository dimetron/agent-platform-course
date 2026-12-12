{{- define "keycloak.langfuseClient" -}}
{{- $url := .Values.apps.langfuse -}}
{{- dict "clientId" "langfuse" "name" "Langfuse" "protocol" "openid-connect"
    "publicClient" false "standardFlowEnabled" true "directAccessGrantsEnabled" false
    "redirectUris" (list (printf "%s/api/auth/callback/keycloak" $url))
    "webOrigins" (list $url) | toJson -}}
{{- end -}}
