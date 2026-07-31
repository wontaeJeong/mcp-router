#!/usr/bin/env sh
set -eu

if [ "${MCP_ROUTER_INTEGRATION:-}" != "1" ]; then
  printf '%s\n' 'router-targeted Inspector is Integration-dependent; set MCP_ROUTER_INTEGRATION=1 after /mock/mcp is wired' >&2
  exit 2
fi

script_dir=$(CDPATH='' cd "$(dirname "$0")" && pwd)
exec "$script_dir/inspector.sh" "$@"
