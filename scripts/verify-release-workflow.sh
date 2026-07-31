#!/usr/bin/env sh
set -eu

mode=${1:---template}
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
# shellcheck source=scripts/verification-signals.sh
. "$root/scripts/verification-signals.sh"
workflow="$root/.github/workflows/release-images.yml"
router_dockerfile="$root/apps/router/Dockerfile"
admin_dockerfile="$root/apps/admin-web/Dockerfile"
go_mod="$root/go.mod"
production_app="$root/deploy/argocd/application-production.yaml"
production_overlay="$root/deploy/kustomize/overlays/production/kustomization.yaml"
production_environment="$root/deploy/kustomize/overlays/production/environment-patch.yaml"
base_config="$root/deploy/kustomize/base/configmap.yaml"
e2e_environment="$root/deploy/kustomize/overlays/e2e/e2e-patch.yaml"
project="$root/deploy/argocd/project.yaml"
trusted_proxy_placeholder=REPLACE_WITH_INGRESS_PROXY_CIDRS
promotion_work=

cleanup() {
  [ -z "$promotion_work" ] || rm -rf "$promotion_work"
}
verification_install_signal_handlers

fail() {
  printf 'release contract failure: %s\n' "$1" >&2
  exit 1
}

case "$mode" in
  --template|--release) ;;
  *) fail 'usage: verify-release-workflow.sh [--template|--release]' ;;
esac

for command in actionlint git jq yq; do
  command -v "$command" >/dev/null 2>&1 || fail "$command is required"
done
[ -f "$workflow" ] || fail 'release-images workflow is missing'
actionlint "$workflow"

grep -F 'FROM golang:1.26.5-alpine@sha256:' "$router_dockerfile" >/dev/null || fail 'Router must build with the fixed Go 1.26.5 toolchain'
grep -F 'FROM alpine:3.23@sha256:' "$router_dockerfile" >/dev/null || fail 'Router runtime must use the pinned Alpine 3.23 base'
grep -F 'apk upgrade --no-cache' "$router_dockerfile" >/dev/null || fail 'Router runtime packages must be upgraded before release'
grep -F 'apk upgrade --no-cache' "$admin_dockerfile" >/dev/null || fail 'Admin Web runtime packages must be upgraded before release'
grep -F 'github.com/jackc/pgx/v5 v5.9.0' "$go_mod" >/dev/null || fail 'Router must use the fixed pgx release'
grep -F 'github.com/go-jose/go-jose/v4 v4.1.4' "$go_mod" >/dev/null || fail 'Router must use the fixed go-jose release'
if grep -F 'golang.org/x/crypto ' "$go_mod" >/dev/null; then
  grep -F 'golang.org/x/crypto v0.52.0' "$go_mod" >/dev/null || fail 'Router must use the fixed x/crypto release'
fi

if grep -Eq 'uses:[[:space:]]+[^ @]+@[^ #[:space:]]+([[:space:]]+#.*)?$' "$workflow"; then
  unpinned=$(grep -E 'uses:[[:space:]]+' "$workflow" | grep -Ev '@[0-9a-f]{40}[[:space:]]+# v[0-9]' || true)
  [ -z "$unpinned" ] || fail 'every action must use a full SHA with a release-version comment'
fi

grep -F 'platforms: linux/amd64,linux/arm64' "$workflow" >/dev/null || fail 'release platforms are not explicit'
workflow_json=$(yq -o=json '.' "$workflow")
for job in build-candidates verify-platforms attest-candidates publish-release-tags; do
  printf '%s' "$workflow_json" | jq -e --arg job "$job" '
    [.jobs[$job].steps[] | select(.id == "image")][0] as $image |
    ($image.env.REPOSITORY == "${{ github.repository }}") and
    ($image.run | contains("tr '\''[:upper:]'\'' '\''[:lower:]'\''")) and
    ($image.run | contains("repository=ghcr.io/%s"))
  ' >/dev/null || fail "$job must normalize the GHCR repository name"
done
if grep -F 'ghcr.io/${{ github.repository }}' "$workflow" >/dev/null; then
  fail 'GHCR image references must not preserve mixed-case repository names'
fi
normalized_repository=$(printf '%s' 'wontaeJeong/mcp-router' | tr '[:upper:]' '[:lower:]')
[ "$normalized_repository" = 'wontaejeong/mcp-router' ] || fail 'mixed-case repository normalization failed'
grep -F '${{ steps.image.outputs.repository }}/${{ matrix.name }}' "$workflow" >/dev/null || fail 'normalized image repository output is unused'
printf '%s' "$workflow_json" | jq -e '
  [.jobs["authorize-release"].steps[] | select((.run // "") | contains("git merge-base --is-ancestor \"$GITHUB_SHA\" origin/main"))][0] as $authorization |
  ($authorization.env.RELEASE_BRANCH == "${{ vars.RELEASE_BRANCH }}") and
  ($authorization.run | contains("git check-ref-format --branch \"$RELEASE_BRANCH\"")) and
  ($authorization.run | contains("git merge-base --is-ancestor \"$GITHUB_SHA\" \"origin/$RELEASE_BRANCH\"")) and
  (.jobs["build-candidates"].needs == "authorize-release") and
  (.jobs["build-candidates"].environment == "release") and
  (.jobs["attest-candidates"].environment == "release") and
  (.jobs["publish-release-tags"].environment == "release")
' >/dev/null || fail 'privileged release jobs require reviewed environment approval and protected-main ancestry'
printf '%s' "$workflow_json" | jq -e '
  .jobs["verify-platforms"].strategy.matrix.include as $platforms |
  ($platforms | length) == 4 and
  ([ $platforms[] | select(.name == "router") | .platform ] | sort) == ["linux/amd64", "linux/arm64"] and
  ([ $platforms[] | select(.name == "admin-web") | .platform ] | sort) == ["linux/amd64", "linux/arm64"]
' >/dev/null || fail 'every release image must verify linux/amd64 and linux/arm64 explicitly'
printf '%s' "$workflow_json" | jq -e '
  [.jobs["verify-platforms"].steps[] | select((.run // "") | contains("trivy image --platform \"$PLATFORM\""))][0].run as $scan |
  ($scan | contains("--exit-code 1")) and
  ($scan | contains("--ignore-unfixed=false")) and
  ($scan | contains("--pkg-types os,library")) and
  ($scan | contains("--severity HIGH,CRITICAL")) and
  ($scan | contains("\"$IMAGE@$digest\""))
' >/dev/null || fail 'Trivy must block all platform- and digest-scoped OS and library HIGH/CRITICAL findings including unfixed findings'
printf '%s' "$workflow_json" | jq -e '
  [.jobs["verify-platforms"].steps[] | select((.run // "") | contains("scan --platform \"$PLATFORM\""))][0].run as $sbom |
  ($sbom | contains("\"$IMAGE@$digest\"")) and ($sbom | contains("spdx-json=$OUTPUT_FILE"))
' >/dev/null || fail 'Syft must generate a digest-bound SPDX JSON SBOM for every platform'
printf '%s' "$workflow_json" | jq -e '
  (.jobs["verify-platforms"].needs == "build-candidates") and
  (.jobs["attest-candidates"].needs == "verify-platforms") and
  (.jobs["publish-release-tags"].needs == "attest-candidates") and
  ([.jobs | to_entries[] | select(.key != "publish-release-tags") | .value.steps[]? |
    select((.run // "") | contains("docker buildx imagetools create --tag"))] | length) == 0 and
  ([.jobs["publish-release-tags"].steps[] | select((.run // "") | contains("docker buildx imagetools create --tag"))] | length) == 1
' >/dev/null || fail 'release tags must publish only after platform verification, provenance, signing, and signature verification'
candidate_tag=$(printf '%s%s' ':sha-$' '{{ github.sha }}')
grep -F "$candidate_tag" "$workflow" >/dev/null || fail 'immutable candidate tag is missing'
grep -F 'docker buildx imagetools create --tag' "$workflow" >/dev/null || fail 'post-scan release tagging is missing'
grep -F 'spdx-json=$OUTPUT_FILE' "$workflow" >/dev/null || fail 'Syft SPDX JSON output is missing'
grep -F 'actions/attest-build-provenance@' "$workflow" >/dev/null || fail 'SLSA provenance is missing'
grep -F 'cosign sign --yes' "$workflow" >/dev/null || fail 'Cosign keyless signing is missing'
grep -F -- "--certificate-identity=\"\$IDENTITY\"" "$workflow" >/dev/null || fail 'Cosign identity verification is missing'
grep -F -- '--certificate-oidc-issuer=https://token.actions.githubusercontent.com' "$workflow" >/dev/null || fail 'Cosign issuer verification is missing'
grep -F 'RELEASE_TAG is required' "$root/scripts/promote-argocd.sh" >/dev/null || fail 'promotion release-tag contract is missing'
grep -F 'cosign verify' "$root/scripts/promote-argocd.sh" >/dev/null || fail 'promotion does not verify supplied digests'
promotion_identity_flag="--certificate-identity=\"\$identity\""
grep -F -- "$promotion_identity_flag" "$root/scripts/promote-argocd.sh" >/dev/null || fail 'promotion does not enforce the exact workflow identity'
grep -F -- '--certificate-oidc-issuer=https://token.actions.githubusercontent.com' "$root/scripts/promote-argocd.sh" >/dev/null || fail 'promotion does not enforce the GitHub OIDC issuer'

verify_promotion_preflight() {
  work=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-promotion.XXXXXX")
  promotion_work=$work
  fixture="$work/repository"
  commands="$work/commands"
  mkdir -p "$fixture/scripts" "$fixture/deploy/kustomize/overlays/dev" "$fixture/deploy/argocd" "$commands"
  cp "$root/scripts/promote-argocd.sh" "$fixture/scripts/promote-argocd.sh"
  cp "$root/deploy/kustomize/overlays/dev/kustomization.yaml" "$fixture/deploy/kustomize/overlays/dev/kustomization.yaml"
  cp "$root/deploy/argocd/application-dev.yaml" "$fixture/deploy/argocd/application-dev.yaml"
  cp "$root/deploy/argocd/project.yaml" "$fixture/deploy/argocd/project.yaml"
  cat >"$commands/cosign" <<'EOF'
#!/usr/bin/env sh
printf '%s\n' "$*" >>"$COSIGN_LOG"
case "${COSIGN_MODE:-fail}" in
  pass) exit 0 ;;
  pass-router) [ "$(wc -l <"$COSIGN_LOG" | tr -d ' ')" -eq 1 ] ;;
  *) exit 1 ;;
esac
EOF
  cat >"$commands/yq" <<'EOF'
#!/usr/bin/env sh
exit 97
EOF
  cat >"$commands/kubectl" <<'EOF'
#!/usr/bin/env sh
exit 98
EOF
  chmod 0755 "$commands/cosign" "$commands/yq" "$commands/kubectl"
  git -C "$fixture" init -q -b main
  git -C "$fixture" config user.name 'Promotion contract test'
  git -C "$fixture" config user.email 'promotion@example.invalid'
  git -C "$fixture" add .
  git -C "$fixture" commit -q -m 'test fixture'
  git init -q --bare "$work/remote.git"
  git -C "$fixture" remote add origin "$work/remote.git"
  git -C "$fixture" push -q -u origin main

  repository_url=https://github.com/example/mcp-router.git
  router_digest=sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
  admin_digest=sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
  release_tag=v1.2.3
  cosign_log="$work/cosign.log"
  promotion="$fixture/scripts/promote-argocd.sh"

  if PATH="$commands:$PATH" COSIGN_LOG="$cosign_log" "$promotion" dev "$repository_url" sha256:invalid "$admin_digest" "$release_tag" >/dev/null 2>&1; then
    rm -rf "$work"
    fail 'promotion accepted an invalid digest'
  fi
  [ ! -e "$cosign_log" ] || { rm -rf "$work"; fail 'promotion contacted Cosign for an invalid digest'; }
  [ -z "$(git -C "$fixture" status --porcelain)" ] || { rm -rf "$work"; fail 'invalid digest changed promotion files'; }

  if PATH="$commands:$PATH" COSIGN_LOG="$cosign_log" "$promotion" dev "$repository_url" "$router_digest" sha256:invalid "$release_tag" >/dev/null 2>&1; then
    rm -rf "$work"
    fail 'promotion accepted an invalid Admin Web digest'
  fi
  [ ! -e "$cosign_log" ] || { rm -rf "$work"; fail 'promotion contacted Cosign before validating every digest'; }
  [ -z "$(git -C "$fixture" status --porcelain)" ] || { rm -rf "$work"; fail 'invalid Admin Web digest changed promotion files'; }

  if PATH="$commands:$PATH" COSIGN_LOG="$cosign_log" COSIGN_MODE=fail "$promotion" dev "$repository_url" "$router_digest" "$admin_digest" "$release_tag" >/dev/null 2>&1; then
    rm -rf "$work"
    fail 'promotion accepted an unsigned digest'
  fi
  [ -z "$(git -C "$fixture" status --porcelain)" ] || { rm -rf "$work"; fail 'unsigned digest changed promotion files'; }

  : >"$cosign_log"
  if PATH="$commands:$PATH" COSIGN_LOG="$cosign_log" COSIGN_MODE=pass-router "$promotion" dev "$repository_url" "$router_digest" "$admin_digest" "$release_tag" >/dev/null 2>&1; then
    rm -rf "$work"
    fail 'promotion accepted an unsigned Admin Web digest'
  fi
  [ "$(wc -l <"$cosign_log" | tr -d ' ')" -eq 2 ] || { rm -rf "$work"; fail 'promotion did not verify Admin Web after Router verification'; }
  [ -z "$(git -C "$fixture" status --porcelain)" ] || { rm -rf "$work"; fail 'unsigned Admin Web digest changed promotion files'; }

  : >"$cosign_log"
  if PATH="$commands:$PATH" COSIGN_LOG="$cosign_log" COSIGN_MODE=pass "$promotion" dev "$repository_url" "$router_digest" "$admin_digest" "$release_tag" >/dev/null 2>&1; then
    rm -rf "$work"
    fail 'promotion preflight fixture unexpectedly reached manifest mutation'
  fi
  identity=https://github.com/example/mcp-router/.github/workflows/release-images.yml@refs/tags/v1.2.3
  grep -Fx "verify ghcr.io/example/mcp-router/router@$router_digest --certificate-identity=$identity --certificate-oidc-issuer=https://token.actions.githubusercontent.com" "$cosign_log" >/dev/null || { rm -rf "$work"; fail 'Router promotion identity is not exact'; }
  grep -Fx "verify ghcr.io/example/mcp-router/admin-web@$admin_digest --certificate-identity=$identity --certificate-oidc-issuer=https://token.actions.githubusercontent.com" "$cosign_log" >/dev/null || { rm -rf "$work"; fail 'Admin Web promotion identity is not exact'; }
  [ "$(wc -l <"$cosign_log" | tr -d ' ')" -eq 2 ] || { rm -rf "$work"; fail 'promotion did not verify exactly two release digests'; }
  [ -z "$(git -C "$fixture" status --porcelain)" ] || { rm -rf "$work"; fail 'signature verification changed promotion files'; }
  rm -rf "$work"
  promotion_work=
}

verify_promotion_preflight

for image in router admin-web; do
  grep -F "name: $image" "$workflow" >/dev/null || fail "$image release image is missing"
done

repo=$(yq '.spec.source.repoURL' "$production_app")
revision=$(yq '.spec.source.targetRevision' "$production_app")
trusted_proxy_cidrs=$(yq 'select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS' "$production_environment")
project_allows_repo=$(repo="$repo" yq '[.spec.sourceRepos[] | select(. == strenv(repo))] | length' "$project")
[ "$project_allows_repo" -eq 1 ] || fail 'AppProject does not allow the production repository'
if [ "$mode" = --release ]; then
  [ "$repo" != 'https://github.com/OWNER/mcp-router.git' ] || fail 'production repoURL OWNER placeholder is unresolved'
  printf '%s' "$revision" | grep -Eq '^[0-9a-f]{40}$' || fail 'production targetRevision is not an immutable Git SHA'
  if grep -Eq 'sha256:(0{64}|1{64}|2{64})' "$production_overlay"; then
    fail 'production image digest placeholder is unresolved'
  fi
  [ -n "$trusted_proxy_cidrs" ] && [ "$trusted_proxy_cidrs" != "$trusted_proxy_placeholder" ] || fail 'production ingress proxy CIDR placeholder is unresolved'
else
  [ "$repo" = 'https://github.com/OWNER/mcp-router.git' ] || fail 'source template production repoURL policy changed'
  [ "$revision" = RELEASE_GIT_SHA ] || fail 'source template targetRevision policy changed'
  [ "$(yq '.data.MCP_ROUTER_TRUSTED_PROXY_CIDRS' "$base_config")" = "" ] || fail 'base source template must not trust proxy CIDRs'
  [ "$(yq 'select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS' "$e2e_environment")" = "" ] || fail 'e2e source template must not trust proxy CIDRs'
  for environment in dev staging production; do
    environment_patch="$root/deploy/kustomize/overlays/$environment/environment-patch.yaml"
    [ "$(yq 'select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS' "$environment_patch")" = "$trusted_proxy_placeholder" ] || fail "$environment source template ingress proxy CIDR placeholder changed"
  done
fi

printf 'release workflow validation passed (%s)\n' "$mode"
