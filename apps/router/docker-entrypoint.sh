#!/usr/bin/env sh
set -eu

case "${1:-router}" in
  router)
    if [ "$#" -gt 0 ]; then
      shift
    fi
    exec /usr/local/bin/router "$@"
    ;;
  migrate)
    shift
    if [ -z "${DATABASE_URL:-}" ]; then
      printf '%s\n' 'DATABASE_URL is required for migrations' >&2
      exit 64
    fi
    case "$DATABASE_URL" in
      postgres://*|postgresql://*) ;;
      *)
        printf '%s\n' 'DATABASE_URL must use a PostgreSQL URL scheme' >&2
        exit 64
        ;;
    esac

    for migration in /usr/local/share/mcp-router/migrations/*.up.sql; do
      migration_name="${migration##*/}"
      {
        printf '%s\n' \
          'BEGIN;' \
          "SELECT pg_advisory_xact_lock(hashtext('mcp-router-migrations'));" \
          'CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now());' \
          "SELECT NOT EXISTS (SELECT 1 FROM schema_migrations WHERE name = :'migration') AS apply_migration \\gset" \
          '\if :apply_migration'
        sed '1{/^BEGIN;$/d;};${/^COMMIT;$/d;}' "$migration"
        printf '%s\n' \
          "INSERT INTO schema_migrations (name) VALUES (:'migration');" \
          '\endif' \
          'COMMIT;'
      } | PGCONNECT_TIMEOUT="${PGCONNECT_TIMEOUT:-10}" psql --no-psqlrc --set=ON_ERROR_STOP=1 --set="migration=$migration_name" --dbname="$DATABASE_URL"
    done
    ;;
  *)
    printf 'usage: %s router|migrate\n' "$0" >&2
    exit 64
    ;;
esac
