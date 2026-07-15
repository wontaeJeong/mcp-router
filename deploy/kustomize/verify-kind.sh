#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/verification-signals.sh
. "$root/../../scripts/verification-signals.sh"
rendered_dir=${1:?usage: verify-kind.sh RENDERED_DIRECTORY}
cluster="mcp-router-deploy-$$"
eso_version=v0.20.4
eso_crds=
cleanup() {
  kind delete cluster --name "$cluster" >/dev/null 2>&1 || true
  if [ -n "$eso_crds" ]; then
    rm -f "$eso_crds"
  fi
}
verification_install_signal_handlers

kind create cluster --name "$cluster" --wait 120s
context="kind-$cluster"
eso_crds=$(mktemp "${TMPDIR:-/tmp}/mcp-router-eso-crds.XXXXXX")
curl --fail --silent --show-error --location \
  "https://raw.githubusercontent.com/external-secrets/external-secrets/$eso_version/deploy/crds/bundle.yaml" \
  --output "$eso_crds"
kubectl --context "$context" apply --server-side -f "$eso_crds" >/dev/null
kubectl --context "$context" wait --for=condition=Established --timeout=120s crd/externalsecrets.external-secrets.io >/dev/null

for environment in dev staging production e2e; do
  manifest="$rendered_dir/$environment.yaml"
  yq eval 'select(.kind == "Namespace")' "$manifest" | kubectl --context "$context" apply --server-side -f - >/dev/null
  kubectl --context "$context" apply --server-side --dry-run=server -f "$manifest" >/dev/null
done
