#!/usr/bin/env sh
set +x
set -eu

root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
cd "$root"
# shellcheck source=scripts/verification-signals.sh
. "$root/scripts/verification-signals.sh"

temp_dir=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-inspector.XXXXXX")
cleanup() {
  unset MCP_INSPECTOR_TOKEN MCP_INSPECTOR_LIST_FILE MCP_INSPECTOR_CALL_FILE MCP_INSPECTOR_ERROR_FILE MCP_INSPECTOR_PROBE_FILE
  rm -rf "$temp_dir"
}
verification_install_signal_handlers

token=$(USER=dev-user ./scripts/token.sh)
export MCP_INSPECTOR_TOKEN="$token"
export MCP_INSPECTOR_LIST_FILE="$temp_dir/tools-list.json"
export MCP_INSPECTOR_CALL_FILE="$temp_dir/tool-call.json"
export MCP_INSPECTOR_ERROR_FILE="$temp_dir/invalid-tool.json"
export MCP_INSPECTOR_PROBE_FILE="$temp_dir/probes.json"

node ./scripts/test-inspector.mjs --probe
pnpm --dir infra/local/inspector exec mcp-inspector --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $token" --method tools/list >"$MCP_INSPECTOR_LIST_FILE"
pnpm --dir infra/local/inspector exec mcp-inspector --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $token" --method tools/call --tool-name get_weather --tool-arg city=Seoul --tool-arg unit=celsius >"$MCP_INSPECTOR_CALL_FILE"
pnpm --dir infra/local/inspector exec mcp-inspector --cli http://127.0.0.1:8080/mock/mcp --transport http --header "Authorization: Bearer $token" --method tools/call --tool-name invalid_tool >"$MCP_INSPECTOR_ERROR_FILE"

node ./scripts/test-inspector.mjs
