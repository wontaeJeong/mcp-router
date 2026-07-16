#!/usr/bin/env sh
set -eu

fail() {
  printf 'local contract check failed: %s\n' "$1" >&2
  exit 1
}

temp_dir=$(mktemp -d)
trap 'rm -rf "$temp_dir"' EXIT HUP INT TERM
env_file="$temp_dir/local.env"
keycloak_dir="$temp_dir/keycloak"
generator_output=$(LOCAL_ENV_FILE="$env_file" LOCAL_KEYCLOAK_DIR="$keycloak_dir" ./scripts/init-local-env.sh)

node - "$env_file" "$keycloak_dir" <<'NODE' || fail 'generated local files do not preserve private cross-container permissions'
const { readFileSync, statSync } = require("node:fs");
const [envFile, keycloakDir] = process.argv.slice(2);
const realmFile = `${keycloakDir}/mcp-router-local-realm.json`;
const mode = (path) => statSync(path).mode & 0o777;
const env = readFileSync(envFile, "utf8");
const localUid = env.match(/^LOCAL_UID=(\d+)$/m)?.[1];
if (mode(envFile) !== 0o600 || mode(keycloakDir) !== 0o700 || mode(realmFile) !== 0o600) process.exit(1);
if (localUid !== String(statSync(keycloakDir).uid)) process.exit(1);
NODE

while IFS='=' read -r key value; do
  case "$key" in
    POSTGRES_PASSWORD|ADMIN_OIDC_CLIENT_SECRET|MCP_ROUTER_SECRET_KEY|KEYCLOAK_ADMIN_PASSWORD)
      [ -n "$value" ] || fail "$key was not generated"
      case "$generator_output" in
        *"$value"*) fail 'local environment generator printed a secret' ;;
      esac
      ;;
  esac
done < "$env_file"

for target in bootstrap dev down clean clean-all logs status migrate seed token inspector inspector-cli-list inspector-cli-call test test-integration test-inspector; do
  make -n "$target" >/dev/null 2>&1 || fail "Make target $target is missing or cannot be rendered"
done

grep -q 'http://127.0.0.1:8080/mock/mcp' Makefile || fail 'Router Inspector does not use the IPv4 /mock/mcp endpoint'
grep -q 'pnpm --dir infra/local/inspector exec mcp-inspector --cli' scripts/test-inspector.sh || fail 'Inspector acceptance does not use the required pinned CLI command'
grep -q 'MCP_ROUTER_INSPECTOR_ACCEPTANCE=1' Makefile || fail 'Inspector acceptance target does not select the disposable integration driver'
grep -q '/api/v1/me' scripts/test-integration.mjs || fail 'integration driver does not use /api/v1'

if grep -E '/mcp/mock|/api/admin' Makefile scripts/inspector-router.sh scripts/test-integration.mjs scripts/verify-local.sh >/dev/null; then
  fail 'Session D scripts still contain a legacy public path'
fi

grep -q '^MCP_ROUTER_SECRET_KEY=$' .env.example || fail '.env.example must not contain a usable Router secret'
grep -q '^ADMIN_OIDC_CLIENT_SECRET=$' .env.example || fail '.env.example must not contain a usable Admin client secret'
test -x scripts/init-local-env.sh || fail 'local environment generator is missing or not executable'

docker compose --env-file "$env_file" --profile dev config --format json | node -e '
  const config = JSON.parse(require("node:fs").readFileSync(0, "utf8"));
  const test = config.services?.["admin-web"]?.healthcheck?.test;
  const expected = ["CMD", "curl", "--fail", "--silent", "--show-error", "--output", "/dev/null", "http://127.0.0.1:8080/admin/index.html"];
  if (JSON.stringify(test) !== JSON.stringify(expected)) process.exit(1);
' || fail 'Admin Web healthcheck does not probe its successful non-root /admin surface'

docker compose --env-file "$env_file" --profile dev config --format json | node -e '
  const config = JSON.parse(require("node:fs").readFileSync(0, "utf8"));
  const healthcheck = config.services?.keycloak?.healthcheck;
  if (healthcheck?.start_period !== "1m0s" || healthcheck?.retries !== 30) process.exit(1);
' || fail 'Keycloak healthcheck does not preserve a bounded cold-start grace period'

# shellcheck disable=SC2016 # The JavaScript template literal must reach Node unchanged.
docker compose --env-file "$env_file" --profile dev config --format json | node -e '
  const config = JSON.parse(require("node:fs").readFileSync(0, "utf8"));
  const localUid = require("node:fs").statSync(process.argv[1]).uid;
  if (config.services?.keycloak?.user !== `${localUid}:0`) process.exit(1);
' "$keycloak_dir" || fail 'Keycloak does not run as the host owner of its private realm import'

docker compose --env-file "$env_file" --profile dev config --format json | node -e '
  const config = JSON.parse(require("node:fs").readFileSync(0, "utf8"));
  const keycloak = config.services?.keycloak;
  const router = config.services?.router;
  const aliases = keycloak?.networks?.["mcp-router-local"]?.aliases ?? [];
  const published = keycloak?.ports?.find((port) => String(port.published) === "8180");
  const hostOverrides = router?.extra_hosts ?? [];
  if (keycloak?.environment?.KC_HTTP_PORT !== "8180") process.exit(1);
  if (!aliases.includes("keycloak.localhost")) process.exit(1);
  if (published?.host_ip !== "127.0.0.1" || String(published?.target) !== "8180") process.exit(1);
  if (hostOverrides.some((entry) => entry.startsWith("keycloak.localhost="))) process.exit(1);
' || fail 'Router cannot reach the canonical Keycloak issuer on the shared Compose network'

if grep -q 'local-test-password' scripts/test-integration.mjs; then
  fail 'integration driver assumes a fixed Keycloak bootstrap password'
fi
grep -q 'process.env.KEYCLOAK_ADMIN_PASSWORD' scripts/test-integration.mjs || fail 'integration driver does not consume the generated Keycloak bootstrap password'
test "$(grep -c '/tmp/mcp-router-kcadm.config' scripts/test-integration.mjs)" -eq 2 || fail 'integration Keycloak CLI does not use its disposable writable config path'
grep -q '000002_rewrite_rule_invariants.up.sql' scripts/migrate.sh || fail 'local migration wrapper does not apply the required schema migration'
node -e '
  const source = require("node:fs").readFileSync("scripts/migrate.sh", "utf8");
  const down = source.indexOf("down)");
  const versionThree = source.indexOf("000003_routable_mcp_names.down.sql", down);
  const versionTwo = source.indexOf("000002_rewrite_rule_invariants.down.sql", down);
  const versionOne = source.indexOf("000001_initial.down.sql", down);
  if (!(down < versionThree && versionThree < versionTwo && versionTwo < versionOne)) process.exit(1);
' || fail 'local migration wrapper does not revert 000003, 000002, and 000001 in reverse order'
grep -q "pg_advisory_xact_lock(hashtext('mcp-router-migrations'))" scripts/migrate.sh || fail 'local migration wrapper does not use the Router migration advisory lock'
grep -q 'ON CONFLICT (route_id, btrim(name))' scripts/seed.sql || fail 'local seed does not match the normalized rewrite-rule uniqueness constraint'

node -e '
  const source = require("node:fs").readFileSync("scripts/test-integration.sh", "utf8");
  const dependencies = source.indexOf("postgres keycloak mock-mcp admin-web mock-gateway");
  const migration = source.indexOf("./scripts/migrate.sh up");
  const seed = source.indexOf("./scripts/seed.sh");
  const router = source.indexOf("up --build --detach --wait --wait-timeout 180", dependencies + 1);
  const driver = source.indexOf("node ./scripts/test-integration.mjs");
  if (!(dependencies < migration && migration < seed && seed < router && router < driver)) process.exit(1);
' || fail 'integration wrapper does not migrate and seed dependencies before waiting for Router readiness'

./scripts/test-integration-wrapper.sh

printf '%s\n' 'local contract check passed'
