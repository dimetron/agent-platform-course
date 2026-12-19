#!/usr/bin/env bash
# Print an access token of a user of the Platform's realm. Usage: ./get-token.sh alice|bob
# The users come from Git (course/platform/components/keycloak/values.yaml, realmConfig); they share one
# generated password, which this script reads from the cluster and never prints. Ran 2026-12-13.
#   CLUSTER=demo ./get-token.sh bob        another cluster name (default: platform)
set -euo pipefail
CLUSTER="${CLUSTER:-platform}"; CTX="kind-$CLUSTER"
KC="${KC:-http://keycloak.localhost:8080}"
U="${1:?alice|bob}"
pw="$(kubectl --context "$CTX" -n keycloak get secret platform-realm-secrets -o jsonpath='{.data.REALM_USERS_PASSWORD}' | base64 -d)"
tok="$(curl -sS --max-time 10 -d grant_type=password -d client_id=platform-cli -d "username=$U" --data-urlencode "password=$pw" \
  "$KC/realms/platform/protocol/openid-connect/token" | jq -r '.access_token // empty')"
[[ -n "$tok" ]] || { echo "no token for $U (is the user in realmConfig, and did the Application keycloak sync?)" >&2; exit 1; }
printf '%s\n' "$tok"
