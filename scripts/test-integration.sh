#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
cd "$root"

compose_project="mcp-router-task7-$$"
lock_dir="${TMPDIR:-/tmp}/mcp-router-task7-integration.lock"
if ! mkdir "$lock_dir" 2>/dev/null; then
  stale_pid=$(cat "$lock_dir/pid" 2>/dev/null || true)
  if [ -n "$stale_pid" ] && kill -0 "$stale_pid" 2>/dev/null; then
    printf '%s\n' 'integration test is already running; wait for its cleanup before retrying' >&2
    exit 2
  fi
  stale_project=$(cat "$lock_dir/project" 2>/dev/null || true)
  if [ -n "$stale_project" ]; then
    docker compose --project-name "$stale_project" --profile dev down --volumes --remove-orphans >/dev/null 2>&1 || true
  fi
  rm -rf "$lock_dir"
  mkdir "$lock_dir"
fi
export COMPOSE_PROJECT_NAME="$compose_project"
printf '%s\n' "$$" >"$lock_dir/pid"
printf '%s\n' "$compose_project" >"$lock_dir/project"

temp_dir=$(mktemp -d "$root/.integration.XXXXXX")
env_file="$temp_dir/local.env"
keycloak_dir="$temp_dir/keycloak"
override=$(mktemp)
gateway=$(mktemp "$root/.integration-nginx.XXXXXX")

cleanup() {
  if [ "${cleanup_complete:-0}" = '1' ]; then
    return
  fi
  cleanup_complete=1
  docker compose --project-name "$compose_project" --profile dev -f compose.yaml -f "$override" down --volumes --remove-orphans >/dev/null 2>&1 || true
  rm -f "$override" "$gateway"
  rm -rf "$temp_dir"
  rm -rf "$lock_dir"
}

exit_for_signal() {
  status=$1
  trap - EXIT HUP INT TERM
  cleanup
  exit "$status"
}

trap cleanup EXIT
trap 'exit_for_signal 129' HUP
trap 'exit_for_signal 130' INT
trap 'exit_for_signal 143' TERM

LOCAL_ENV_FILE="$env_file" LOCAL_KEYCLOAK_DIR="$keycloak_dir" ./scripts/init-local-env.sh >/dev/null

set -a
# shellcheck source=/dev/null # Generated at runtime by init-local-env.sh.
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
  keycloak:
    volumes:
      - "$keycloak_dir:/opt/keycloak/data/import:ro"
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

wait_for_keycloak() {
  attempts=0
  while [ "$attempts" -lt 90 ]; do
    container_id=$(docker compose --project-name "$compose_project" --env-file "$env_file" --profile dev -f compose.yaml -f "$override" ps -q keycloak)
    if [ -n "$container_id" ]; then
      status=$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container_id" 2>/dev/null || true)
      if [ "$status" = 'healthy' ]; then
        return 0
      fi
    fi
    attempts=$((attempts + 1))
    sleep 2
  done

  printf '%s\n' 'Keycloak did not become healthy within 180 seconds' >&2
  if [ -n "${container_id:-}" ]; then
    docker inspect --format 'keycloak state={{.State.Status}} health={{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}} restarts={{.RestartCount}} oomKilled={{.State.OOMKilled}} exitCode={{.State.ExitCode}} interval={{.Config.Healthcheck.Interval}} timeout={{.Config.Healthcheck.Timeout}} retries={{.Config.Healthcheck.Retries}} startPeriod={{.Config.Healthcheck.StartPeriod}}' "$container_id" >&2 || true
    docker inspect --format '{{range .State.Health.Log}}keycloak health start={{.Start}} end={{.End}} exitCode={{.ExitCode}}{{println}}{{end}}' "$container_id" >&2 || true
  fi
  return 1
}

docker compose --project-name "$compose_project" --env-file "$env_file" --profile dev -f compose.yaml -f "$override" up --build --detach postgres keycloak mock-mcp admin-web mock-gateway >/dev/null
wait_for_keycloak
docker compose --project-name "$compose_project" --env-file "$env_file" --profile dev -f compose.yaml -f "$override" up --detach --wait --wait-timeout 180 postgres keycloak mock-mcp admin-web mock-gateway >/dev/null
./scripts/test-migration-interruption.sh
./scripts/migrate.sh up >/dev/null
./scripts/seed.sh >/dev/null
docker compose --project-name "$compose_project" --env-file "$env_file" --profile dev -f compose.yaml -f "$override" up --build --detach --wait --wait-timeout 180 >/dev/null
mkdir -p .omo/evidence
if [ "${MCP_ROUTER_INSPECTOR_ACCEPTANCE:-0}" = 'debug-hold' ]; then
  sleep 300
elif [ "${MCP_ROUTER_INSPECTOR_ACCEPTANCE:-0}" = '1' ]; then
  ./scripts/test-inspector.sh
else
  node ./scripts/test-integration.mjs
fi
