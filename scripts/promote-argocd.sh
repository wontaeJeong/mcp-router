#!/usr/bin/env sh
set -eu

fail() {
  printf 'promotion failed: %s\n' "$1" >&2
  exit 1
}

usage() {
  printf '%s\n' 'usage: promote-argocd.sh ENVIRONMENT REPOSITORY_URL ROUTER_DIGEST ADMIN_DIGEST RELEASE_TAG'
}

if [ "$#" -eq 1 ] && [ "$1" = --help ]; then
  usage
  exit 0
fi
[ "$#" -eq 5 ] || { usage >&2; exit 1; }
environment=$1
repository_url=$2
router_digest=$3
admin_digest=$4
release_tag=$5
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
overlay="$root/deploy/kustomize/overlays/$environment/kustomization.yaml"
application="$root/deploy/argocd/application-$environment.yaml"
project="$root/deploy/argocd/project.yaml"
remote=${PROMOTION_REMOTE:-origin}

case "$environment" in
  dev|staging|production) ;;
  e2e) fail 'e2e promotion is managed only by verify-argocd.sh' ;;
  *) fail 'environment must be dev, staging, or production' ;;
esac
[ -f "$overlay" ] && [ -f "$application" ] || fail 'environment deployment files are missing'
[ "$repository_url" != 'https://github.com/OWNER/mcp-router.git' ] || fail 'repository OWNER placeholder is not releasable'
case "$repository_url" in
  https://github.com/*/*.git) ;;
  *) fail 'repository URL must be https://github.com/OWNER/REPOSITORY.git' ;;
esac
github_repository=${repository_url#https://github.com/}
github_repository=${github_repository%.git}
case "$github_repository" in
  */*/*|/*|*/|*'..'*) fail 'repository URL must identify exactly one GitHub owner and repository' ;;
esac
printf '%s' "$github_repository" | grep -Eq '^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$' || fail 'repository URL contains unsupported GitHub name characters'
printf '%s' "$release_tag" | grep -Eq '^v[0-9A-Za-z][0-9A-Za-z._-]*$' || fail 'RELEASE_TAG is required and must be a v-prefixed Git tag'

for digest in "$router_digest" "$admin_digest"; do
  printf '%s' "$digest" | grep -Eq '^sha256:[0-9a-f]{64}$' || fail "invalid image digest: $digest"
done

for command in cosign git jq kubectl yq; do
  command -v "$command" >/dev/null 2>&1 || fail "$command is required"
done
[ -z "$(git -C "$root" status --porcelain)" ] || fail 'promotion requires a clean index and worktree'
git -C "$root" remote get-url --push "$remote" >/dev/null 2>&1 || fail "Git remote is missing: $remote"
branch=$(git -C "$root" symbolic-ref --quiet --short HEAD) || fail 'promotion requires a checked-out branch'
git -C "$root" push --dry-run "$remote" "HEAD:refs/heads/$branch" >/dev/null || fail 'promotion branch cannot be pushed without force'

image_repository=$(printf '%s' "$github_repository" | tr '[:upper:]' '[:lower:]')
identity="https://github.com/$github_repository/.github/workflows/release-images.yml@refs/tags/$release_tag"
router_image="ghcr.io/$image_repository/router"
admin_image="ghcr.io/$image_repository/admin-web"
cosign verify "$router_image@$router_digest" \
  --certificate-identity="$identity" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com >/dev/null || fail 'Router digest signature verification failed'
cosign verify "$admin_image@$admin_digest" \
  --certificate-identity="$identity" \
  --certificate-oidc-issuer=https://token.actions.githubusercontent.com >/dev/null || fail 'Admin Web digest signature verification failed'

export router_digest admin_digest router_image admin_image
yq -i '(.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/router") | .newName) = strenv(router_image) |
  (.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/router") | .digest) = strenv(router_digest)' "$overlay"
yq -i '(.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/admin-web") | .newName) = strenv(admin_image) |
  (.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/admin-web") | .digest) = strenv(admin_digest)' "$overlay"
git -C "$root" add -- "$overlay"
git -C "$root" commit -m "deploy($environment): promote release digests" -- "$overlay"
p1_sha=$(git -C "$root" rev-parse HEAD)

export repository_url p1_sha
yq -i '
  .spec.source.repoURL = strenv(repository_url) |
  .spec.source.targetRevision = strenv(p1_sha)
' "$application"
yq -i 'with(.spec.sourceRepos; . = (. + [strenv(repository_url)] | unique))' "$project"
git -C "$root" add -- "$application" "$project"
git -C "$root" commit -m "deploy($environment): select release revision" -- "$application" "$project"
p2_sha=$(git -C "$root" rev-parse HEAD)

[ "$environment" != production ] || "$root/scripts/verify-release-workflow.sh" --release
git -C "$root" push "$remote" "HEAD:refs/heads/$branch"
remote_sha=$(git -C "$root" ls-remote --refs "$remote" "refs/heads/$branch" | cut -f1)
[ "$remote_sha" = "$p2_sha" ] || fail 'P2 is not the remote branch tip after push'
git -C "$root" merge-base --is-ancestor "$p1_sha" "$remote_sha" || fail 'P1 is not reachable from the remote branch tip'

kubectl apply -f "$project"
kubectl apply -f "$application"
application_name=$(yq '.metadata.name' "$application")
attempt=0
while [ "$attempt" -lt 120 ]; do
  status=$(kubectl -n argocd get application "$application_name" -o json 2>/dev/null || true)
  if [ -n "$status" ] && printf '%s' "$status" | jq -e --arg revision "$p1_sha" '
    .status.sync.status == "Synced" and
    .status.sync.revision == $revision and
    .status.health.status == "Healthy" and
    .status.operationState.phase == "Succeeded"
  ' >/dev/null; then
    printf 'promotion complete: P1=%s P2=%s\n' "$p1_sha" "$p2_sha"
    exit 0
  fi
  attempt=$((attempt + 1))
  sleep 5
done
fail 'Argo CD did not reconcile the promoted revision within 10 minutes'
