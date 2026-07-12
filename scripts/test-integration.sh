#!/usr/bin/env sh
set -eu

root=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
cd "$root"

compose_project="mcp-router-task7-$$"
lock_dir="${TMPDIR:-/tmp}/mcp-router-task7-integration.lock"
if ! mkdir "$lock_dir" 2>/dev/null; then
  printf '%s\n' 'integration test is already running; wait for its cleanup before retrying' >&2
  exit 2
fi
export COMPOSE_PROJECT_NAME="$compose_project"

env_file=$(mktemp)
override=$(mktemp)
gateway=$(mktemp "$root/.integration-nginx.XXXXXX")

cleanup() {
  docker compose --project-name "$compose_project" --profile dev -f compose.yaml -f "$override" down --volumes --remove-orphans >/dev/null 2>&1 || true
  rm -f "$override" "$gateway" "$env_file"
  rmdir "$lock_dir"
}

trap cleanup EXIT HUP INT TERM

cat >"$env_file" <<'EOF'
MCP_ROUTER_LISTEN_ADDR=:8080
DATABASE_URL=postgres://mcp_router:local-test-password@postgres:5432/mcp_router?sslmode=disable
POSTGRES_DB=mcp_router
POSTGRES_USER=mcp_router
POSTGRES_PASSWORD=local-test-password
OIDC_ALLOWED_AUDIENCES=mcp-inspector-dev
OIDC_ALLOWED_ALGORITHMS=RS256
OIDC_LOGIN_ID_CLAIM=loginid
OIDC_GROUPS_CLAIM=groups
OIDC_CLOCK_SKEW=30s
OIDC_MAX_TOKEN_AGE=15m
ADMIN_OIDC_CLIENT_ID=mcp-router-admin
ADMIN_OIDC_CLIENT_SECRET=local-development-only-admin-client-secret
ADMIN_OIDC_REDIRECT_URL=http://localhost:8080/admin/oidc/callback
ADMIN_ALLOWED_GROUPS=mcp-router-admins
ADMIN_GROUPS_CLAIM=groups
ADMIN_LOGIN_ID_CLAIM=loginid
ADMIN_COOKIE_SECURE=false
MCP_ROUTER_SECRET_KEY=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
ALLOW_PRIVATE_UPSTREAMS=true
MCP_ROUTER_MAX_BODY_BYTES=2097152
KEYCLOAK_ADMIN=admin
KEYCLOAK_ADMIN_PASSWORD=local-test-password
EOF

set -a
. "$env_file"
set +a

cat >"$gateway" <<'EOF'
server {
  listen 3001;
  location /mcp {
    proxy_set_header Host localhost;
    proxy_pass http://mock-mcp:3000;
  }
}
EOF

cat >"$override" <<EOF
services:
  router:
    environment:
      OIDC_REWRITE_ALLOWED_CLAIMS: department,employee_id
  mock-gateway:
    image: nginx:1.27-alpine
    profiles: [dev]
    depends_on:
      mock-mcp:
        condition: service_healthy
    volumes:
      - "$gateway:/etc/nginx/conf.d/default.conf:ro"
    networks: [mcp-router-local]
EOF

docker compose --project-name "$compose_project" --env-file "$env_file" --profile dev -f compose.yaml -f "$override" up --build --detach --wait >/dev/null
./scripts/migrate.sh up >/dev/null
./scripts/seed.sh >/dev/null
node ./scripts/test-integration.mjs
