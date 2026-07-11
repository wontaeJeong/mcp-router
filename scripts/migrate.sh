#!/usr/bin/env sh
set -eu

direction="${1:-}"

case "$direction" in
  up)
    exec docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" < apps/router/migrations/000001_initial.up.sql
    ;;
  down)
    exec docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" < apps/router/migrations/000001_initial.down.sql
    ;;
  *)
    printf 'usage: %s up|down\n' "$0" >&2
    exit 2
    ;;
esac
