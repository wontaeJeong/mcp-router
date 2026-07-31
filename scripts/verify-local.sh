#!/usr/bin/env sh
set -eu

compose='docker compose --profile dev'
started_here=0

fail() {
  printf 'local verification failed: %s\n' "$1" >&2
  exit 1
}

cleanup() {
  if [ "$started_here" = '1' ]; then
    $compose down >/dev/null
  fi
}

require_env() {
  if [ ! -f .env ]; then
    fail '.env is required for the dev Compose profile; create it from .env.example and set its local-only values'
  fi
}

verify_compose_config() {
  $compose config --quiet
  services="$($compose config --services)"
  for service in postgres keycloak mock-mcp; do
    case "$services" in
      *"$service"*) ;;
      *) fail "dev Compose configuration is missing $service" ;;
    esac
  done
}

verify_static_topology() {
  # shellcheck disable=SC2016 # Embedded Node source requires literal template expressions.
  if ! $compose config --format json | node -e '
    const fs = require("node:fs");
    const config = JSON.parse(fs.readFileSync(0, "utf8"));
    const canonicalIssuer = "http://keycloak.localhost:8180/realms/mcp-router-local";
    const services = config.services ?? {};

    function assert(condition, message) {
      if (!condition) throw new Error(message);
    }

    function environment(service) {
      const value = services[service]?.environment;
      assert(value !== undefined && value !== null, `${service} has no environment`);
      return value;
    }

    function assertPort(service, published, target) {
      const ports = services[service]?.ports ?? [];
      assert(ports.length === 1, `${service} must publish exactly one port`);
      const port = ports[0];
      assert(port.host_ip === "127.0.0.1", `${service} port is not loopback-only`);
      assert(String(port.published) === published && String(port.target) === target,
        `${service} has an unexpected host port mapping`);
    }

    assert(environment("keycloak").KC_HOSTNAME === "http://keycloak.localhost:8180",
      "Keycloak hostname is not the local external URL");
    assert(environment("keycloak").KC_HTTP_PORT === "8180",
      "Keycloak does not listen on the canonical issuer port");
    assert(environment("router").OIDC_ISSUER === canonicalIssuer,
      "Router MCP issuer is not canonical");
    assert(environment("router").ADMIN_OIDC_ISSUER === canonicalIssuer,
      "Router Admin issuer is not canonical");
    assert(environment("router").MCP_ROUTER_LOCAL_PROFILE === "true",
      "Router local profile is not enabled");
    assert(environment("mock-mcp").MOCK_MCP_ENABLE_OBSERVATION === "true",
      "Mock local observation is not enabled");

    const hosts = services.router?.extra_hosts ?? [];
    const hasHostOverride = Array.isArray(hosts)
      ? hosts.some((host) => host.startsWith("keycloak.localhost:") || host.startsWith("keycloak.localhost="))
      : Object.hasOwn(hosts, "keycloak.localhost");
    assert(!hasHostOverride, "Router overrides the Keycloak network alias");
    const aliases = services.keycloak?.networks?.["mcp-router-local"]?.aliases ?? [];
    assert(aliases.includes("keycloak.localhost"), "Keycloak is missing its canonical network alias");

    assertPort("keycloak", "8180", "8180");
    assertPort("mock-mcp", "3000", "3000");
    assertPort("router", "8080", "8080");
    assertPort("admin-web", "8081", "8080");

    for (const [name, service] of Object.entries(services)) {
      for (const port of service.ports ?? []) {
        assert(port.host_ip === "127.0.0.1", `${name} publishes a non-loopback port`);
      }
    }
  '; then
    fail 'dev Compose topology does not enforce the canonical issuer and loopback bindings'
  fi
}

verify_inspector_launcher() {
  ./scripts/inspector.sh --help >/dev/null
}

start_dev_profile() {
  if [ -z "$($compose ps --services --status running)" ]; then
    $compose up --build --detach --wait --wait-timeout 180
    started_here=1
  else
    $compose up --build --detach --wait --wait-timeout 180
  fi
}

verify_token() {
  token_output=$(mktemp)
  token_errors=$(mktemp)
  trap 'rm -f "$token_output" "$token_errors"; cleanup' EXIT HUP INT TERM

  if ! make -s token USER=dev-user >"$token_output" 2>"$token_errors"; then
    fail 'make token USER=dev-user did not obtain a local ID token'
  fi
  token=$(cat "$token_output")
  [ -n "$token" ] || fail 'make token USER=dev-user produced empty stdout'
  case "$token" in
    *[!A-Za-z0-9._-]*|*.*.*.*|*..*|.*|*.) fail 'make token USER=dev-user wrote non-token stdout' ;;
  esac

  printf '%s' "$token" | node -e '
    let source = "";
    process.stdin.on("data", (chunk) => { source += chunk; });
    process.stdin.on("end", () => {
      try {
        const parts = source.split(".");
        if (parts.length !== 3) throw new Error("not a JWT");
        const payload = Buffer.from(parts[1], "base64url").toString("utf8");
        const claims = JSON.parse(payload);
        if (claims.iss !== "http://keycloak.localhost:8180/realms/mcp-router-local" ||
             typeof claims.sub !== "string" || claims.sub.length === 0 ||
             claims.loginid !== "dev-user" ||
             claims.preferred_username !== "dev-user" ||
             claims.department !== "engineering" ||
             claims.employee_id !== "local-employee-1001" ||
             !Array.isArray(claims.groups) || !claims.groups.includes("mcp-router-users") ||
             !Array.isArray(claims.roles) || !claims.roles.includes("local-rewrite-user")) {
          throw new Error("unexpected local user claims");
        }
      } catch (error) {
        if (error instanceof SyntaxError || error instanceof TypeError ||
            (error instanceof Error &&
             (error.message === "not a JWT" || error.message === "unexpected local user claims"))) {
          process.exitCode = 1;
          return;
        }
        throw error;
      }
    });
  ' || fail 'dev-user token claims do not match the local realm contract'

  admin_token=$(make -s token USER=dev-admin 2>/dev/null)
  printf '%s' "$admin_token" | node -e '
    let source = "";
    process.stdin.on("data", (chunk) => { source += chunk; });
    process.stdin.on("end", () => {
      try {
        const claims = JSON.parse(Buffer.from(source.split(".")[1], "base64url").toString("utf8"));
        if (!Array.isArray(claims.groups) || !claims.groups.includes("mcp-router-admins")) {
          throw new Error("missing admin group");
        }
      } catch (error) {
        if (error instanceof SyntaxError || error instanceof TypeError ||
            (error instanceof Error && error.message === "missing admin group")) {
          process.exitCode = 1;
          return;
        }
        throw error;
      }
    });
  ' || fail 'dev-admin token is missing the local admin group claim'
}

verify_seed_idempotency() {
  ./scripts/migrate.sh up >/dev/null
  second_migration=$(./scripts/migrate.sh up 2>&1)
  case "$second_migration" in
    *'migration already applied'*) ;;
    *) fail 'second migration did not report its idempotent state' ;;
  esac
  ./scripts/seed.sh >/dev/null
  ./scripts/seed.sh >/dev/null

  seed_state=$(docker compose exec -T postgres sh -c '
    psql -qtAX -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "
      SELECT concat_ws(chr(124),
        (SELECT count(*) FROM mcp_routes WHERE slug = \$q\$mock\$q\$),
        (SELECT count(*) FROM rewrite_rules WHERE name = \$q\$Inject local requester metadata\$q\$),
        (SELECT concat_ws(chr(124), slug, upstream_url, upstream_auth_mode, enabled)
         FROM mcp_routes WHERE slug = \$q\$mock\$q\$));"
  ')
  case "$seed_state" in
    '1|1|mock|http://mock-mcp:3000/mcp|none|t') ;;
    *) fail 'second seed did not preserve the expected route and rewrite configuration' ;;
  esac
}

verify_mock_and_inspector() {
  curl --fail --silent --show-error --max-time 10 http://localhost:3000/healthz >/dev/null
  curl --fail --silent --show-error --max-time 10 \
    --request POST \
    --header 'Accept: application/json, text/event-stream' \
    --header 'Content-Type: application/json' \
    --header 'X-MCP-Router-Subject: local-test' \
    --header 'X-MCP-Router-LoginID: local-test' \
    --header 'X-MCP-Router-Groups: local-test' \
    --header 'X-MCP-Router-Issuer: local-test' \
    --header 'X-MCP-Router-Request-ID: local-test' \
    --data '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' \
    http://localhost:3000/mcp >/dev/null
  curl --fail --silent --show-error --max-time 10 http://localhost:3000/local-test/observation \
    | node -e '
      let source = "";
      process.stdin.setEncoding("utf8");
      process.stdin.on("data", (chunk) => { source += chunk; });
      process.stdin.on("end", () => {
        try {
          const observation = JSON.parse(source);
          const expected = {
            authorizationPresent: false,
            routerSubjectPresent: true,
            routerLoginIdPresent: true,
            routerGroupsPresent: true,
            routerIssuerPresent: true,
            routerRequestIdPresent: true,
          };
          for (const [key, value] of Object.entries(expected)) {
            if (observation[key] !== value) throw new Error("unexpected observation presence");
          }
        } catch (error) {
          if (error instanceof SyntaxError || error instanceof TypeError ||
              (error instanceof Error && error.message === "unexpected observation presence")) {
            process.exitCode = 1;
            return;
          }
          throw error;
        }
      });
    ' || fail 'Mock observation does not prove Authorization stripping and trusted header presence'
  ./scripts/inspector-router.sh --cli http://127.0.0.1:8080/mock/mcp --transport http --method tools/list >/dev/null 2>&1 && fail 'Router Inspector lock was unexpectedly bypassed'
  lock_status=$?
  [ "$lock_status" = '2' ] || fail 'Router Inspector lock returned an unexpected status'
  make -s inspector-cli-list
  make -s inspector-cli-call
}

require_env
verify_compose_config
verify_static_topology
verify_inspector_launcher
trap cleanup EXIT HUP INT TERM
start_dev_profile
verify_token
verify_seed_idempotency
verify_mock_and_inspector
printf '%s\n' 'local verification passed (direct dependencies only; Router /mock/mcp and Admin same-origin checks remain Integration-owned)'
