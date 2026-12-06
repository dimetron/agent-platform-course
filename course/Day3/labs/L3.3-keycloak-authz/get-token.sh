#!/usr/bin/env bash
# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
# Print an access token. Usage: ./get-token.sh alice|bob|agent-svc     (needs the Keycloak port-forward on localhost:8080)
# alice and bob use the LAB-ONLY password grant of client course-cli; agent-svc uses client_credentials.
set -euo pipefail
KC="${KC:-http://localhost:8080}"
sec() { kubectl -n keycloak get secret keycloak-lab -o "jsonpath={.data.$1}" | base64 -d; }
U="${1:?alice|bob|agent-svc}"
T="$KC/realms/course/protocol/openid-connect/token"
case "$U" in
  alice|bob) curl -sS "$T" -d grant_type=password -d client_id=course-cli -d username="$U" --data-urlencode password="$(sec "$U-password")" | jq -r .access_token ;;
  agent-svc) curl -sS "$T" -d grant_type=client_credentials -d client_id=agent-svc --data-urlencode client_secret="$(sec agent-svc-secret)" | jq -r .access_token ;;
  *) echo "unknown user $U" >&2; exit 2 ;;
esac
