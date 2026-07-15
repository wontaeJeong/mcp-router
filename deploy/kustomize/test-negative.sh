#!/usr/bin/env sh
set -eu

rendered_dir=${1:?usage: test-negative.sh RENDERED_DIRECTORY}
root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/verification-signals.sh
. "$root/../../scripts/verification-signals.sh"
work=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-negative.XXXXXX")
e2e_env="$root/overlays/e2e/secrets.env"
cleanup() {
  rm -rf "$work"
  rm -f "$e2e_env"
}
verification_install_signal_handlers

expect_rejected() {
  name=$1
  if "$root/verify-policy.sh" "$work/$name" >/dev/null 2>&1; then
    printf 'negative policy case unexpectedly passed: %s\n' "$name" >&2
    exit 1
  fi
}

cp -R "$rendered_dir" "$work/mutable-image"
mutable_tag=$(printf '%s%s' ':la' 'test')
yq eval '(select(.kind == "Deployment" and .metadata.name == "router") | .spec.template.spec.containers[0].image) = "ghcr.io/wontaejeong/mcp-router/router'"$mutable_tag"'"' -i "$work/mutable-image/production.yaml"
expect_rejected mutable-image

cp -R "$rendered_dir" "$work/privileged"
yq eval '(select(.kind == "Deployment" and .metadata.name == "router") | .spec.template.spec.containers[0].securityContext.allowPrivilegeEscalation) = true' -i "$work/privileged/production.yaml"
expect_rejected privileged

cp -R "$rendered_dir" "$work/private-upstream"
yq eval '(select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.ALLOW_PRIVATE_UPSTREAMS) = "true"' -i "$work/private-upstream/staging.yaml"
expect_rejected private-upstream

cp -R "$rendered_dir" "$work/implicit-proxy-trust"
yq eval '(select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS) = ""' -i "$work/implicit-proxy-trust/staging.yaml"
expect_rejected implicit-proxy-trust

cp -R "$rendered_dir" "$work/egress-deny"
yq eval '(select(.kind == "NetworkPolicy" and .metadata.name == "default-deny-ingress") | .spec.policyTypes) = ["Ingress", "Egress"]' -i "$work/egress-deny/production.yaml"
expect_rejected egress-deny

cp -R "$rendered_dir" "$work/e2e-namespace"
yq eval '(select(.kind == "Namespace") | .metadata.name) = "localhost"' -i "$work/e2e-namespace/e2e.yaml"
expect_rejected e2e-namespace

cp -R "$rendered_dir" "$work/e2e-issuer"
yq eval '(select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.OIDC_ISSUER) = "http://keycloak.localhost:8080/realms/mcp-router-e2e"' -i "$work/e2e-issuer/e2e.yaml"
expect_rejected e2e-issuer

cp -R "$rendered_dir" "$work/e2e-proxy-trust"
yq eval '(select(.kind == "ConfigMap" and .metadata.name == "mcp-router-config") | .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS) = "10.0.0.0/8"' -i "$work/e2e-proxy-trust/e2e.yaml"
expect_rejected e2e-proxy-trust

cp -R "$rendered_dir" "$work/e2e-realm-source"
yq eval '(select(.kind == "ConfigMap" and .metadata.name == "keycloak-realm") | .data."mcp-router-local-realm.json") = "{\"realm\":\"mcp-router-local\"}"' -i "$work/e2e-realm-source/e2e.yaml"
expect_rejected e2e-realm-source

cp -R "$rendered_dir" "$work/e2e-secret"
yq eval 'select(.kind != "Secret")' "$work/e2e-secret/e2e.yaml" >"$work/e2e-secret/e2e.filtered.yaml"
mv "$work/e2e-secret/e2e.filtered.yaml" "$work/e2e-secret/e2e.yaml"
expect_rejected e2e-secret

: >"$e2e_env"
chmod 0644 "$e2e_env"
if "$root/render.sh" "$work/insecure-secret-mode" >/dev/null 2>&1; then
  printf '%s\n' 'render unexpectedly accepted an e2e secret environment without mode 0600' >&2
  exit 1
fi
rm -f "$e2e_env"
