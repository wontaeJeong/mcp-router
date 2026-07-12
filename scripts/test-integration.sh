#!/usr/bin/env sh
set -eu

if ! curl --fail --silent --show-error --max-time 10 http://localhost:8080/readyz >/dev/null; then
  printf '%s\n' 'integration tests require Router readiness endpoint to be available on http://localhost:8080/readyz' >&2
  exit 2
fi

./scripts/seed.sh >/dev/null

if status=$(curl --max-time 10 --silent --output /dev/null --write-out '%{http_code}' http://localhost:8080/mock/mcp); then
  if [ "$status" = '404' ]; then
    printf '%s\n' 'integration tests require local route wiring for /mock/mcp to be present' >&2
    exit 2
  fi
else
  printf '%s\n' 'integration tests require local /mock/mcp endpoint to be reachable' >&2
  exit 2
fi

if ! docker compose --profile dev ps --services --status running | grep -Fxq router; then
  printf '%s\n' 'integration tests require the dev Compose profile; start it with make dev' >&2
  exit 2
fi

token="$(USER=dev-user ./scripts/token.sh)"
./scripts/inspector.sh \
  --cli http://localhost:8080/mock/mcp \
  --transport http \
  --header "Authorization: Bearer $token" \
  --method tools/list
./scripts/inspector.sh \
  --cli http://localhost:8080/mock/mcp \
  --transport http \
  --header "Authorization: Bearer $token" \
  --method tools/call \
  --tool-name get_weather \
  --tool-arg city=Seoul \
  --tool-arg unit=celsius
