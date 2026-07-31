#!/usr/bin/env sh
set -eu

direction="${1:-}"
migrations_dir="${MCP_ROUTER_MIGRATIONS_DIR:-apps/router/migrations}"

psql() {
  docker compose exec -T postgres sh -c 'exec psql --no-psqlrc -qtAX -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"' sh "$@"
}

apply_migration() {
  migration_file=$1
  migration_name=${migration_file##*/}
  {
    printf '%s\n' \
      'BEGIN;' \
      "SELECT pg_advisory_xact_lock(hashtext('mcp-router-migrations'));" \
      'CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now());' \
      "SELECT NOT EXISTS (SELECT 1 FROM schema_migrations WHERE name = :'migration') AS apply_migration \\gset" \
      '\if :apply_migration'
    sed '1{/^BEGIN;$/d;};${/^COMMIT;$/d;}' "$migration_file"
    printf '%s\n' \
      "INSERT INTO schema_migrations (name) VALUES (:'migration');" \
      '\else' \
      "\echo migration already applied: $migration_name" \
      '\endif' \
      'COMMIT;'
  } | psql --set="migration=$migration_name"
}

revert_migration() {
  migration_file=$1
  migration_name=$2
  {
    printf '%s\n' \
      'BEGIN;' \
      "SELECT pg_advisory_xact_lock(hashtext('mcp-router-migrations'));" \
      'CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now());' \
      "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = :'migration') AS revert_migration \\gset" \
      '\if :revert_migration'
    sed '1{/^BEGIN;$/d;};${/^COMMIT;$/d;}' "$migration_file"
    printf '%s\n' \
      "DELETE FROM schema_migrations WHERE name = :'migration';" \
      '\endif' \
      'COMMIT;'
  } | psql --set="migration=$migration_name"
}

case "$direction" in
  up)
    for migration_file in "$migrations_dir"/*.up.sql; do
      apply_migration "$migration_file"
    done
    ;;
  down)
    revert_migration "$migrations_dir/000003_routable_mcp_names.down.sql" '000003_routable_mcp_names.up.sql'
    revert_migration "$migrations_dir/000002_rewrite_rule_invariants.down.sql" '000002_rewrite_rule_invariants.up.sql'
    revert_migration "$migrations_dir/000001_initial.down.sql" '000001_initial.up.sql'
    printf '%s\n' \
      'BEGIN;' \
      "SELECT pg_advisory_xact_lock(hashtext('mcp-router-migrations'));" \
      'DROP TABLE IF EXISTS schema_migrations;' \
      'COMMIT;' | psql
    ;;
  *)
    printf 'usage: %s up|down\n' "$0" >&2
    exit 2
    ;;
esac
