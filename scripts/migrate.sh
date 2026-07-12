#!/usr/bin/env sh
set -eu

direction="${1:-}"

case "$direction" in
  up)
    migrated="$(docker compose exec -T postgres sh -c 'psql -qtAX -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT to_regclass('\''public.mcp_routes'\'') IS NOT NULL;"')"
    if [ "$migrated" = "t" ]; then
      printf '%s\n' 'migration already applied' >&2
      exit 0
    fi
    printf '%s\n' 'applying initial migration' >&2
    exec docker compose exec -T postgres sh -c 'exec psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < apps/router/migrations/000001_initial.up.sql
    ;;
  down)
    exec docker compose exec -T postgres sh -c 'exec psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < apps/router/migrations/000001_initial.down.sql
    ;;
  *)
    printf 'usage: %s up|down\n' "$0" >&2
    exit 2
    ;;
esac
