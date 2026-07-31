#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/verification-signals.sh
. "$root/../../scripts/verification-signals.sh"
rendered_dir=${1:?usage: verify-schema.sh RENDERED_DIRECTORY}
kubeconform_version=v0.7.0
tools_dir=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-kubeconform.XXXXXX")
cleanup() { rm -rf "$tools_dir"; }
verification_install_signal_handlers

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) printf '%s\n' 'unsupported kubeconform architecture' >&2; exit 69 ;;
esac
archive="$tools_dir/kubeconform.tar.gz"
curl --fail --silent --show-error --location \
  "https://github.com/yannh/kubeconform/releases/download/$kubeconform_version/kubeconform-$os-$arch.tar.gz" \
  --output "$archive"
tar -xzf "$archive" -C "$tools_dir" kubeconform

for manifest in "$rendered_dir"/*.yaml; do
  "$tools_dir/kubeconform" -strict -summary -skip ExternalSecret "$manifest"
done
