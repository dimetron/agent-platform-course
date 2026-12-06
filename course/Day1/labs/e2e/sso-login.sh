#!/usr/bin/env bash
# Signs in the way a browser does: follows START_URL to Keycloak's login form, posts the user and password,
# follows the redirects back, and leaves the application's session cookie in JAR.
# Usage: sso-login.sh START_URL USER PASSWORD JAR      (prints "<http status> <last url>")
set -euo pipefail
start=$1; user=$2; pass=$3; jar=$4
# Keycloak marks its cookies Secure for a browser that treats *.localhost as a secure origin, and curl then
# drops them on plain http. It does not do that for Safari, so the test presents Safari's user agent.
ua='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15'
page="$(curl -fsS --max-time 20 -A "$ua" -L -c "$jar" -b "$jar" "$start")"
action="$(printf '%s' "$page" | sed -n 's/.*action="\([^"]*login-actions[^"]*\)".*/\1/p' | head -n1 | sed 's/&amp;/\&/g')"
[ -n "$action" ] || { echo "no Keycloak login form behind $start" >&2; exit 1; }
curl -sS --max-time 30 -A "$ua" -L -c "$jar" -b "$jar" -o /dev/null -w '%{http_code} %{url_effective}\n' \
  --data-urlencode "username=$user" --data-urlencode "password=$pass" -d credentialId= "$action"
