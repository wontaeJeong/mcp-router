#!/usr/bin/env sh
set -eu

script_dir=$(CDPATH='' cd "$(dirname "$0")" && pwd)

"$script_dir/migrate.sh" up
printf '%s\n' 'seeding local mock route and rewrite rule' >&2
exec docker compose exec -T postgres sh -c 'exec psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "$script_dir/seed.sql"
