#!/usr/bin/env sh

tools=${tools:?}
registry=${registry:?}
source=${source:?}
root=${root:?}
bare=${bare:?}
work=${work:?}
cluster=${cluster:?}

fail() {
  printf 'Argo CD verification failed: %s\n' "$1" >&2
  exit 1
}

require_tools() {
  for tool in curl docker git jq kubectl openssl tar yq; do
    command -v "$tool" >/dev/null 2>&1 || fail "$tool is required"
  done
}

install_pinned_tools() {
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) fail 'unsupported host architecture' ;;
  esac
  case "$os-$arch" in
    darwin-amd64)
      kind_sha=4f0b6e3b88bdc66d922c08469f05ef507d4903dd236e6319199bb9c868eed274
      argocd_sha=32088d799a3ecf14fa7d3605d9d48912d8e29796aa4727676edddbdd0c69bda0
      ;;
    darwin-arm64)
      kind_sha=ceaf40df1d1551c481fb50e3deb5c3deecad5fd599df5469626b70ddf52a1518
      argocd_sha=2e30073fd07b5d671a11c607b328499e9081d1a1a897f6022a25e54b7e9d72e2
      ;;
    linux-amd64)
      kind_sha=517ab7fc89ddeed5fa65abf71530d90648d9638ef0c4cde22c2c11f8097b8889
      argocd_sha=bfc45149df6dc8408cee3c1c66e865adde1439d8f419657513b56704d73f1e4d
      ;;
    linux-arm64)
      kind_sha=7ea2de9d2d190022ed4a8a4e3ac0636c8a455e460b9a13ccf19f15d07f4f00eb
      argocd_sha=c7993dac72edb79c036cf1a62f6ea888af4726cd0ff9aa4c1ed904419f2d992a
      ;;
    *) fail 'unsupported host platform' ;;
  esac
  curl --fail --silent --show-error --location \
    --connect-timeout 15 --max-time 180 --retry 2 --retry-all-errors \
    "https://github.com/kubernetes-sigs/kind/releases/download/v0.30.0/kind-$os-$arch" \
    --output "$tools/kind"
  curl --fail --silent --show-error --location \
    --connect-timeout 15 --max-time 300 --retry 2 --retry-all-errors \
    "https://github.com/argoproj/argo-cd/releases/download/v3.1.8/argocd-$os-$arch" \
    --output "$tools/argocd"
  [ "$(openssl dgst -sha256 -r "$tools/kind" | cut -d ' ' -f 1)" = "$kind_sha" ] \
    || fail 'kind v0.30.0 checksum mismatch'
  [ "$(openssl dgst -sha256 -r "$tools/argocd" | cut -d ' ' -f 1)" = "$argocd_sha" ] \
    || fail 'Argo CD CLI v3.1.8 checksum mismatch'
  chmod 0755 "$tools/kind" "$tools/argocd"
  "$tools/kind" version | grep -F '0.30.0' >/dev/null || fail 'kind v0.30.0 pin failed'
  "$tools/argocd" version --client --short | grep -F 'v3.1.8' >/dev/null || fail 'Argo CD CLI v3.1.8 pin failed'
}

start_registry() {
  docker run --detach --restart=always --name "$registry" \
    --publish 127.0.0.1:5001:5000 \
    registry:2@sha256:a3d8aaa63ed8681a604f1dea0aa03f100d5895b6a58ace528858a7b332415373 >/dev/null
}

copy_source() {
  mkdir -p "$source"
  tar -C "$root" \
    --exclude=.git --exclude=.codegraph --exclude=.omo --exclude=node_modules \
    --exclude='.argocd-verify.*' \
    --exclude=.env --exclude='.env.*' \
    --exclude=deploy/kustomize/overlays/e2e/secrets.env \
    -cf - . | tar -C "$source" -xf -
  git -C "$source" init -q
  git -C "$source" config user.name 'MCP Router acceptance'
  git -C "$source" config user.email 'acceptance@example.invalid'
}

write_random_secret() {
  secret_file="$source/deploy/kustomize/overlays/e2e/secrets.env"
  realm_file="$source/deploy/kustomize/overlays/e2e/realm.generated.json"
  postgres_password=$(openssl rand -hex 24)
  umask 077
  {
    printf 'DATABASE_URL=postgres://mcp_router:%s@postgres:5432/mcp_router?sslmode=disable\n' "$postgres_password"
    printf 'MCP_ROUTER_SECRET_KEY=%s\n' "$(openssl rand -base64 32 | tr -d '\n')"
    printf 'ADMIN_OIDC_CLIENT_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'POSTGRES_DB=mcp_router\nPOSTGRES_USER=mcp_router\n'
    printf 'POSTGRES_PASSWORD=%s\n' "$postgres_password"
    printf 'KC_BOOTSTRAP_ADMIN_USERNAME=e2e-bootstrap-admin\n'
    printf 'KC_BOOTSTRAP_ADMIN_PASSWORD=%s\n' "$(openssl rand -hex 32)"
    printf 'E2E_USER_PASSWORD=%s\n' "$(openssl rand -hex 24)"
  } >"$secret_file"
  chmod 0600 "$secret_file"
  "$source/deploy/kustomize/generate-e2e-realm.sh" >"$realm_file"
}

build_and_push_images() {
  for image in router admin-web mock-mcp; do
    docker build --file "$root/apps/$image/Dockerfile" \
      --tag "localhost:5001/mcp-router/$image:e2e" "$root"
    docker push "localhost:5001/mcp-router/$image:e2e" >/dev/null
  done
  cat >"$work/git-daemon.Dockerfile" <<'EOF'
FROM alpine:3.22@sha256:310c62b5e7ca5b08167e4384c68db0fd2905dd9c7493756d356e893909057601
RUN apk add --no-cache git git-daemon
ENTRYPOINT ["git", "daemon", "--verbose", "--export-all", "--base-path=/git", "--reuseaddr", "--listen=0.0.0.0", "/git/repository.git"]
EOF
  docker build --file "$work/git-daemon.Dockerfile" \
    --tag localhost:5001/mcp-router/git-daemon:e2e "$work"
  docker push localhost:5001/mcp-router/git-daemon:e2e >/dev/null
  router_digest=$(image_digest router)
  admin_digest=$(image_digest admin-web)
  mock_digest=$(image_digest mock-mcp)
  git_digest=$(image_digest git-daemon)
  for digest in "$router_digest" "$admin_digest" "$mock_digest" "$git_digest"; do
    printf '%s' "$digest" | grep -Eq '^sha256:[0-9a-f]{64}$' || fail 'registry returned an invalid image digest'
  done
  export router_digest admin_digest mock_digest git_digest
}

image_digest() {
  image=$1
  headers="$work/$image-manifest.headers"
  curl --fail --silent --show-error --dump-header "$headers" --output /dev/null \
    --header 'Accept: application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json' \
    "http://127.0.0.1:5001/v2/mcp-router/$image/manifests/e2e"
  while IFS=: read -r name value; do
    case "$(printf '%s' "$name" | tr '[:upper:]' '[:lower:]')" in
      docker-content-digest)
        printf '%s' "$value" | tr -d ' \r\n'
        return
        ;;
    esac
  done <"$headers"
  fail "registry omitted the $image manifest digest"
}

prepare_git_revisions() {
  overlay="$source/deploy/kustomize/overlays/e2e/kustomization.yaml"
  yq -i '(.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/router").digest) = strenv(router_digest)' "$overlay"
  yq -i '(.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/admin-web").digest) = strenv(admin_digest)' "$overlay"
  yq -i '(.images[] | select(.name == "ghcr.io/wontaejeong/mcp-router/mock-mcp").digest) = strenv(mock_digest)' "$overlay"
  git -C "$source" add .
  git -C "$source" add -f deploy/kustomize/overlays/e2e/secrets.env
  git -C "$source" add -f deploy/kustomize/overlays/e2e/realm.generated.json
  git -C "$source" commit -q -m 'test: select e2e image digests'
  p1_sha=$(git -C "$source" rev-parse HEAD)
  export p1_sha
  app="$source/deploy/argocd/application-e2e.yaml"
  yq -i '.spec.source.targetRevision = strenv(p1_sha)' "$app"
  git -C "$source" add deploy/argocd/application-e2e.yaml
  git -C "$source" commit -q -m 'test: select e2e source revision'
  p2_sha=$(git -C "$source" rev-parse HEAD)
  export p2_sha
  git init -q --bare "$bare/repository.git"
  : >"$bare/repository.git/git-daemon-export-ok"
  git -C "$source" remote add acceptance "$bare/repository.git"
  git -C "$source" push -q acceptance HEAD:refs/heads/main
}
