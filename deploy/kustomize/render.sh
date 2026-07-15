#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/verification-signals.sh
. "$root/../../scripts/verification-signals.sh"
output_dir=${1:?usage: render.sh OUTPUT_DIRECTORY}
e2e_env="$root/overlays/e2e/secrets.env"
e2e_realm="$root/overlays/e2e/realm.generated.json"
created_e2e_env=false

cleanup() {
  if [ "$created_e2e_env" = true ]; then
    rm -f "$e2e_env"
  fi
  rm -f "$e2e_realm"
}
verification_install_signal_handlers

command -v kubectl >/dev/null 2>&1 || {
  printf '%s\n' 'kubectl is required' >&2
  exit 69
}
command -v openssl >/dev/null 2>&1 || {
  printf '%s\n' 'openssl is required' >&2
  exit 69
}

mkdir -p "$output_dir"
if [ ! -e "$e2e_env" ]; then
  umask 077
  postgres_password=$(openssl rand -hex 24)
  {
    printf 'DATABASE_URL=postgres://mcp_router:%s@postgres:5432/mcp_router?sslmode=disable\n' "$postgres_password"
    printf 'MCP_ROUTER_SECRET_KEY=%s\n' "$(openssl rand -base64 32 | tr -d '\n')"
    printf 'ADMIN_OIDC_CLIENT_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'POSTGRES_DB=mcp_router\n'
    printf 'POSTGRES_USER=mcp_router\n'
    printf 'POSTGRES_PASSWORD=%s\n' "$postgres_password"
    printf 'KC_BOOTSTRAP_ADMIN_USERNAME=e2e-bootstrap-admin\n'
    printf 'KC_BOOTSTRAP_ADMIN_PASSWORD=%s\n' "$(openssl rand -hex 32)"
    printf 'E2E_USER_PASSWORD=%s\n' "$(openssl rand -hex 24)"
  } >"$e2e_env"
  chmod 0600 "$e2e_env"
  created_e2e_env=true
fi

mode=$(stat -f '%Lp' "$e2e_env" 2>/dev/null || stat -c '%a' "$e2e_env")
if [ "$mode" != 600 ]; then
  printf 'refusing e2e secret environment with mode %s; expected 600\n' "$mode" >&2
  exit 77
fi

"$root/generate-e2e-realm.sh" >"$e2e_realm"

for environment in dev staging production e2e; do
  kubectl kustomize "$root/overlays/$environment" >"$output_dir/$environment.yaml"
done
