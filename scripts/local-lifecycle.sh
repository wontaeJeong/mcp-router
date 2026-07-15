#!/usr/bin/env sh
set -eu

action="${1:-}"
case "$action" in
  status|down|clean|clean-all) ;;
  *) printf 'usage: %s status|down|clean|clean-all\n' "$0" >&2; exit 2 ;;
esac

: "${MCP_ROUTER_LISTEN_ADDR:=:8080}"
: "${DATABASE_URL:=postgres://unused:unused@postgres:5432/unused?sslmode=disable}"
: "${POSTGRES_DB:=unused}"
: "${POSTGRES_USER:=unused}"
: "${POSTGRES_PASSWORD:=unused}"
: "${OIDC_ALLOWED_AUDIENCES:=unused}"
: "${OIDC_ALLOWED_ALGORITHMS:=RS256}"
: "${OIDC_LOGIN_ID_CLAIM:=loginid}"
: "${OIDC_GROUPS_CLAIM:=groups}"
: "${OIDC_CLOCK_SKEW:=30s}"
: "${OIDC_MAX_TOKEN_AGE:=15m}"
: "${ADMIN_OIDC_CLIENT_ID:=unused}"
: "${ADMIN_OIDC_CLIENT_SECRET:=unused}"
: "${ADMIN_OIDC_REDIRECT_URL:=http://localhost/unused}"
: "${ADMIN_ALLOWED_GROUPS:=unused}"
: "${ADMIN_GROUPS_CLAIM:=groups}"
: "${ADMIN_LOGIN_ID_CLAIM:=loginid}"
: "${ADMIN_COOKIE_SECURE:=false}"
: "${MCP_ROUTER_SECRET_KEY:=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=}"
: "${ALLOW_PRIVATE_UPSTREAMS:=true}"
: "${MCP_ROUTER_MAX_BODY_BYTES:=2097152}"
: "${KEYCLOAK_ADMIN:=unused}"
: "${KEYCLOAK_ADMIN_PASSWORD:=unused}"
export MCP_ROUTER_LISTEN_ADDR DATABASE_URL POSTGRES_DB POSTGRES_USER POSTGRES_PASSWORD
export OIDC_ALLOWED_AUDIENCES OIDC_ALLOWED_ALGORITHMS OIDC_LOGIN_ID_CLAIM OIDC_GROUPS_CLAIM OIDC_CLOCK_SKEW OIDC_MAX_TOKEN_AGE
export ADMIN_OIDC_CLIENT_ID ADMIN_OIDC_CLIENT_SECRET ADMIN_OIDC_REDIRECT_URL ADMIN_ALLOWED_GROUPS ADMIN_GROUPS_CLAIM ADMIN_LOGIN_ID_CLAIM ADMIN_COOKIE_SECURE
export MCP_ROUTER_SECRET_KEY ALLOW_PRIVATE_UPSTREAMS MCP_ROUTER_MAX_BODY_BYTES KEYCLOAK_ADMIN KEYCLOAK_ADMIN_PASSWORD

case "$action" in
  status) exec docker compose --profile dev ps --all ;;
  down) exec docker compose --profile dev down --remove-orphans ;;
  clean) exec docker compose --profile dev down --volumes --remove-orphans ;;
  clean-all)
    cleanup_status=0
    docker compose --profile dev down --volumes --remove-orphans --rmi local || cleanup_status=$?
    rm -rf infra/local/generated
    rm -f .env
    printf '%s\n' 'removed local containers, volumes, locally built images, and generated environment'
    exit "$cleanup_status"
    ;;
esac
