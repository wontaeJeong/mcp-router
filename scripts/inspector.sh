#!/usr/bin/env sh
set -eu

script_dir=$(CDPATH='' cd "$(dirname "$0")" && pwd)
inspector_dir="$script_dir/../infra/local/inspector"
inspector_bin="$inspector_dir/node_modules/.bin/mcp-inspector"

if [ ! -x "$inspector_bin" ]; then
  printf '%s\n' 'local Inspector is not installed; run make bootstrap' >&2
  exit 1
fi

exec pnpm --dir "$inspector_dir" exec mcp-inspector "$@"
