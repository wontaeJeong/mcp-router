#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
cd "$root"
env_file="${LOCAL_ENV_FILE:-.env}"
keycloak_dir="${LOCAL_KEYCLOAK_DIR:-infra/local/generated/keycloak}"

if [ -f "$env_file" ] && [ -f "$keycloak_dir/mcp-router-local-realm.json" ]; then
  LOCAL_ENV_FILE="$env_file" LOCAL_KEYCLOAK_DIR="$keycloak_dir" node <<'NODE'
const { readFileSync, renameSync, statSync, writeFileSync } = require("node:fs");
const envFile = process.env.LOCAL_ENV_FILE;
const keycloakDir = process.env.LOCAL_KEYCLOAK_DIR;
if (envFile === undefined || keycloakDir === undefined) throw new Error("local output paths are required");
const localUid = String(statSync(keycloakDir).uid);
const current = readFileSync(envFile, "utf8");
const line = `LOCAL_UID=${localUid}`;
const env = /^LOCAL_UID=.*$/m.test(current)
  ? current.replace(/^LOCAL_UID=.*$/m, line)
  : `${current.replace(/\n?$/, "\n")}${line}\n`;
writeFileSync(`${envFile}.tmp`, env, { mode: 0o600 });
renameSync(`${envFile}.tmp`, envFile);
NODE
  printf '%s\n' 'local environment already initialized'
  exit 0
fi

umask 077
mkdir -p "$keycloak_dir"
export LOCAL_ENV_FILE="$env_file" LOCAL_KEYCLOAK_DIR="$keycloak_dir"
node <<'NODE'
const { randomBytes } = require("node:crypto");
const { readFileSync, renameSync, statSync, writeFileSync } = require("node:fs");
const envFile = process.env.LOCAL_ENV_FILE;
const keycloakDir = process.env.LOCAL_KEYCLOAK_DIR;
if (envFile === undefined || keycloakDir === undefined) throw new Error("local output paths are required");

const password = () => randomBytes(24).toString("base64url");
const postgresPassword = password();
const adminClientSecret = password();
const values = new Map([
  ["LOCAL_UID", String(statSync(keycloakDir).uid)],
  ["DATABASE_URL", `postgres://mcp_router:${postgresPassword}@postgres:5432/mcp_router?sslmode=disable`],
  ["POSTGRES_PASSWORD", postgresPassword],
  ["ADMIN_OIDC_CLIENT_SECRET", adminClientSecret],
  ["MCP_ROUTER_SECRET_KEY", randomBytes(32).toString("base64")],
  ["KEYCLOAK_ADMIN_PASSWORD", password()],
]);
const template = readFileSync(".env.example", "utf8");
const env = template.split("\n").map((line) => {
  const separator = line.indexOf("=");
  if (separator === -1) return line;
  const key = line.slice(0, separator);
  return values.has(key) ? `${key}=${values.get(key)}` : line;
}).join("\n");
writeFileSync(`${envFile}.tmp`, env, { mode: 0o600 });
renameSync(`${envFile}.tmp`, envFile);

const realm = readFileSync("infra/local/keycloak/mcp-router-local-realm.json", "utf8")
  .replace("__ADMIN_OIDC_CLIENT_SECRET__", adminClientSecret);
writeFileSync(`${keycloakDir}/mcp-router-local-realm.json.tmp`, realm, { mode: 0o600 });
renameSync(`${keycloakDir}/mcp-router-local-realm.json.tmp`, `${keycloakDir}/mcp-router-local-realm.json`);
NODE

printf '%s\n' 'generated uncommitted local environment and Keycloak import'
