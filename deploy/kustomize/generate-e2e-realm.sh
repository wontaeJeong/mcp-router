#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)
source_realm="$root/infra/local/keycloak/mcp-router-local-realm.json"

command -v jq >/dev/null 2>&1 || {
  printf '%s\n' 'jq is required' >&2
  exit 69
}

jq '
  (.clients[] | select(.clientId == "mcp-router-admin") | .secret) = "${ADMIN_OIDC_CLIENT_SECRET}" |
  (.clients[] | select(.clientId == "mcp-router-admin") | .redirectUris) = ["http://localhost:18080/admin/oidc/callback"] |
  (.clients[] | select(.clientId == "mcp-router-admin") | .webOrigins) = ["http://localhost:18080"] |
  (.users[].credentials[]?.value) = "${E2E_USER_PASSWORD}"
' "$source_realm"
