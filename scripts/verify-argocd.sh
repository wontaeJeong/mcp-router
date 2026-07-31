#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d "$root/.argocd-verify.XXXXXX")
tools="$work/tools"
source="$work/source"
bare="$work/git"
cluster="mcp-router-argocd-$$"
registry="mcp-router-registry-$$"
lock="${TMPDIR:-/tmp}/mcp-router-verify-argocd.lock"
lock_acquired=0
port_forward_pid=
context=
phase=setup
router_digest=
admin_digest=
mock_digest=
git_digest=
p1_sha=
p2_sha=
failure_sha=
failure_operation_phase=
failure_hook_phase=
acceptance_complete=0
mkdir -p "$tools" "$bare" "$work/home"
# shellcheck source=scripts/verification-signals.sh
. "$root/scripts/verification-signals.sh"
# shellcheck source=scripts/verify-argocd-lib.sh
. "$root/scripts/verify-argocd-lib.sh"
# shellcheck source=scripts/verify-argocd-cluster.sh
. "$root/scripts/verify-argocd-cluster.sh"
# shellcheck source=scripts/verify-argocd-evidence.sh
. "$root/scripts/verify-argocd-evidence.sh"
# shellcheck source=scripts/verify-argocd-acceptance.sh
. "$root/scripts/verify-argocd-acceptance.sh"

cleanup() {
  status=$1
  if [ "$status" -ne 0 ]; then
    printf 'Argo CD verification stopped during phase: %s\n' "$phase" >&2
    dump_failure_state
  fi
  if [ -n "$port_forward_pid" ]; then
    kill "$port_forward_pid" >/dev/null 2>&1 || true
    wait "$port_forward_pid" >/dev/null 2>&1 || true
    port_forward_pid=
  fi
  if [ "$status" -eq 0 ]; then
    "$tools/kind" delete cluster --name "$cluster" >/dev/null || status=1
    docker rm --force "$registry" >/dev/null || status=1
    rm -rf "$work" || status=1
  else
    [ ! -x "$tools/kind" ] || "$tools/kind" delete cluster --name "$cluster" >/dev/null 2>&1 || true
    docker rm --force "$registry" >/dev/null 2>&1 || true
    rm -rf "$work"
  fi
  if [ "$lock_acquired" -eq 1 ]; then
    if [ "$status" -eq 0 ]; then
      rmdir "$lock" >/dev/null || status=1
    else
      rmdir "$lock" >/dev/null 2>&1 || true
    fi
  fi
  if [ "$status" -eq 0 ] && [ "$acceptance_complete" -eq 1 ]; then
    finalize_evidence || status=1
  fi
  return "$status"
}
verification_install_signal_handlers
mkdir "$lock" 2>/dev/null || fail 'another Argo CD verification is already running'
lock_acquired=1

set_phase() {
  phase=$1
  printf 'acceptance phase: %s\n' "$phase"
}

set_phase static-contracts
require_tools
"$root/scripts/verify-release-workflow.sh" --template
set_phase pinned-tools
install_pinned_tools
set_phase registry
start_registry
set_phase temporary-git
copy_source
write_random_secret
set_phase image-build-and-push
build_and_push_images
set_phase promotion-revisions
prepare_git_revisions
set_phase kind-cluster
create_cluster
set_phase git-daemon
install_git_daemon
set_phase image-pull-preflight
preflight_images
set_phase platform-bootstrap
bootstrap_platform
set_phase argocd-install
install_argocd
set_phase argocd-login
login_argocd
set_phase initial-sync
sync_initial_revision
set_phase self-heal
verify_self_heal
set_phase failure-revision
create_failure_revision
set_phase migration-failure-and-rollback
verify_failure_and_rollback
set_phase cleanup-and-evidence
acceptance_complete=1
printf '%s\n' 'Argo CD release acceptance passed'
