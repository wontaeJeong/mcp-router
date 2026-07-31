#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=scripts/verification-signals.sh
. "$root/../../scripts/verification-signals.sh"
rendered=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-rendered.XXXXXX")
cleanup() { rm -rf "$rendered"; }
verification_install_signal_handlers

"$root/render.sh" "$rendered"
"$root/verify-policy.sh" "$rendered"
"$root/verify-schema.sh" "$rendered"
"$root/test-negative.sh" "$rendered"
if [ "${SKIP_KIND:-0}" != 1 ]; then
  "$root/verify-kind.sh" "$rendered"
fi
printf '%s\n' 'deployment verification passed'
