#!/bin/sh
set -eu

root=${1:-$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)}
failures=0

require_file() {
  if [ ! -f "$root/$1" ]; then
    printf 'FAIL: missing required file: %s\n' "$root/$1" >&2
    exit 1
  fi
}

require_text() {
  file=$1
  text=$2
  if ! grep -Fq -- "$text" "$root/$file"; then
    printf 'FAIL: %s is missing required contract: %s\n' "$file" "$text" >&2
    failures=$((failures + 1))
  fi
}

reject_text() {
  file=$1
  text=$2
  if grep -Fq -- "$text" "$root/$file"; then
    printf 'FAIL: %s contains forbidden stale contract: %s\n' "$file" "$text" >&2
    failures=$((failures + 1))
  fi
}

for file in .github/workflows/ci.yml AGENTS.md PRD.md docs/architecture.md docs/authentication.md docs/security-model.md contracts/openapi/admin.yaml; do
  require_file "$file"
done

node_pin_count=$(grep -Fc 'node-version: 24.0.0' "$root/.github/workflows/ci.yml")
if [ "$node_pin_count" -ne 3 ]; then
  printf 'FAIL: CI must use Node.js 24.0.0 in all three Node jobs\n' >&2
  failures=$((failures + 1))
fi
reject_text .github/workflows/ci.yml 'node-version: 22.12.0'

require_text AGENTS.md 'OIDC ID Token Bearer Mode'
require_text AGENTS.md 'Never add OAuth discovery, authorization, registration, or token endpoints.'
# shellcheck disable=SC2016 # Contract literal deliberately contains Markdown code spans.
require_text AGENTS.md '`set`, `delete`, and `replace_body`'
# shellcheck disable=SC2016 # Contract literal deliberately contains Markdown code spans.
require_text AGENTS.md 'Integration Session only: `apps/router/cmd/router`, cross-module wiring/tests, `apps/router/Dockerfile`, root `.dockerignore`, `.github/workflows`, `deploy/`, release-verification scripts, and final `README.md` and `README.ko.md`.'
require_text AGENTS.md 'Sessions C and D retain ownership of their own Dockerfiles.'
# shellcheck disable=SC2016 # Contract literal deliberately contains Markdown code spans.
reject_text AGENTS.md 'declarative `set` and `delete` operations'

# shellcheck disable=SC2016 # Contract literal deliberately contains Markdown code spans.
require_text PRD.md '`set`, `delete`, `replace_body`'
require_text PRD.md 'Kustomize'
require_text PRD.md 'External Secrets'
require_text PRD.md 'Argo CD'
require_text PRD.md 'immutable image digest'
require_text PRD.md 'external PostgreSQL'
require_text PRD.md 'SBOM'
require_text PRD.md 'provenance'
require_text PRD.md 'Cosign'
require_text PRD.md 'CI-only signature verification'
reject_text PRD.md 'Kubernetes 배포'

require_text PRD.md '/{mcp_name}/mcp'
require_text PRD.md '/api/v1/me'
# shellcheck disable=SC2016 # Contract literal deliberately contains Markdown code spans.
require_text docs/architecture.md '`replace_body`'
require_text docs/authentication.md 'OIDC ID Token Bearer Mode'
require_text contracts/openapi/admin.yaml '/admin/login:'
require_text contracts/openapi/admin.yaml '/admin/oidc/callback:'

for endpoint in '/.well-known/oauth-protected-resource' '/.well-known/oauth-authorization-server' '/register' '/authorize' '/token'; do
  require_text docs/security-model.md "$endpoint"
done

require_file docs/review/prd-issues.md
require_text docs/review/prd-issues.md 'Decision: approved'
require_text docs/review/prd-issues.md 'Resolution: resolved by executable implementation evidence'

if [ "$failures" -ne 0 ]; then
  printf 'FAIL: %s governance contract assertion(s) failed\n' "$failures" >&2
  exit 1
fi

printf '%s\n' 'PASS: governance contracts are consistent'
printf '%s\n' 'PASS: OIDC bearer mode and forbidden OAuth endpoints are preserved'
