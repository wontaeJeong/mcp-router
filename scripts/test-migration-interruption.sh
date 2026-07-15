#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
cd "$root"

temp_dir=$(mktemp -d "$root/.migration-interruption.XXXXXX")
migration_name='999999_interruption_probe.up.sql'
migration_file="$temp_dir/$migration_name"

psql() {
  docker compose exec -T postgres sh -c 'exec psql -qtAX -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
}

cleanup() {
  printf '%s\n' "DROP TABLE IF EXISTS migration_interruption_probe; DELETE FROM schema_migrations WHERE name = '$migration_name';" | psql >/dev/null 2>&1 || true
  rm -rf "$temp_dir"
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

cat >"$migration_file" <<'EOF'
CREATE TABLE migration_interruption_probe (id INTEGER PRIMARY KEY);
SELECT pg_sleep(30) FROM (SELECT 1) AS mcp_router_interruption_probe;
EOF

MCP_ROUTER_MIGRATIONS_DIR="$temp_dir" ./scripts/migrate.sh up >/dev/null 2>&1 &
migration_pid=$!

attempts=0
while [ "$attempts" -lt 200 ]; do
  active=$(printf "%s\n" "SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid <> pg_backend_pid() AND query LIKE '%mcp_router_interruption_probe%');" | psql)
  [ "$active" = 't' ] && break
  sleep 0.05
  attempts=$((attempts + 1))
done
if [ "${active:-f}" != 't' ]; then
  kill "$migration_pid" 2>/dev/null || true
  wait "$migration_pid" 2>/dev/null || true
  printf '%s\n' 'migration interruption test failed: migration did not reach the interruption point' >&2
  exit 1
fi

printf '%s\n' "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE pid <> pg_backend_pid() AND query LIKE '%mcp_router_interruption_probe%';" | psql >/dev/null
set +e
wait "$migration_pid"
interrupted_status=$?
set -e
[ "$interrupted_status" -ne 0 ] || {
  printf '%s\n' 'migration interruption test failed: interrupted migration exited successfully' >&2
  exit 1
}

table_absent=$(printf "%s\n" "SELECT to_regclass('public.migration_interruption_probe') IS NULL;" | psql)
[ "$table_absent" = 't' ] || {
  printf '%s\n' 'migration interruption test failed: interrupted migration left applied SQL behind' >&2
  exit 1
}
if [ "$(printf "%s\n" "SELECT to_regclass('public.schema_migrations') IS NOT NULL;" | psql)" = 't' ]; then
  recorded=$(printf "%s\n" "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = '$migration_name');" | psql)
  [ "$recorded" = 'f' ] || {
    printf '%s\n' 'migration interruption test failed: interrupted migration was recorded' >&2
    exit 1
  }
fi

cat >"$migration_file" <<'EOF'
CREATE TABLE migration_interruption_probe (id INTEGER PRIMARY KEY);
EOF
MCP_ROUTER_MIGRATIONS_DIR="$temp_dir" ./scripts/migrate.sh up >/dev/null

state=$(printf "%s\n" "SELECT concat_ws('|', to_regclass('public.migration_interruption_probe') IS NOT NULL, (SELECT count(*) FROM schema_migrations WHERE name = '$migration_name'));" | psql)
[ "$state" = 't|1' ] || {
  printf 'migration interruption test failed: retry state was %s\n' "$state" >&2
  exit 1
}

printf '%s\n' 'real PostgreSQL migration interruption/retry test passed'
