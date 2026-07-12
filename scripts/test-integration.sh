#!/usr/bin/env sh
set -eu

if grep -Fq 'router integration pending' apps/router/cmd/router/main.go; then
  printf '%s\n' 'integration tests require Integration wiring: cmd/router still reports /mcp/{slug} as pending' >&2
  exit 2
fi

if ! docker compose --profile dev ps --services --status running | grep -Fxq router; then
  printf '%s\n' 'integration tests require the dev Compose profile; start it with make dev' >&2
  exit 2
fi

token="$(USER=dev-user ./scripts/token.sh)"
MCP_ROUTER_INTEGRATION=1 ./scripts/inspector-router.sh \
  --cli http://localhost:8080/mcp/mock \
  --transport http \
  --header "Authorization: Bearer $token" \
  --method tools/list
MCP_ROUTER_INTEGRATION=1 ./scripts/inspector-router.sh \
  --cli http://localhost:8080/mcp/mock \
  --transport http \
  --header "Authorization: Bearer $token" \
  --method tools/call \
  --tool-name get_weather \
  --tool-arg city=Seoul \
  --tool-arg unit=celsius
