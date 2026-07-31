#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
temp_dir=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-verifier-signals.XXXXXX")

cleanup() {
  rm -rf "$temp_dir"
}
trap cleanup EXIT

fail() {
  printf 'verifier interruption test failed: %s\n' "$1" >&2
  exit 1
}

cat >"$temp_dir/harness.sh" <<EOF
#!/usr/bin/env sh
set -eu
. "$root/scripts/verification-signals.sh"
cleanup() {
  printf '%s\n' cleanup >>"\$CLEANUP_LOG"
}
verification_install_signal_handlers
: >"\$READY_FILE"
while :; do sleep 1; done
EOF
chmod 0755 "$temp_dir/harness.sh"

for signal_case in HUP INT TERM; do
  case "$signal_case" in
    HUP) expected_status=129 ;;
    INT) expected_status=130 ;;
    TERM) expected_status=143 ;;
  esac
  ready="$temp_dir/$signal_case.ready"
  cleanup_log="$temp_dir/$signal_case.cleanup"
  CLEANUP_LOG="$cleanup_log" READY_FILE="$ready" \
    perl -MPOSIX -e 'POSIX::setsid(); $SIG{HUP} = $SIG{INT} = $SIG{TERM} = "DEFAULT"; exec @ARGV' \
    sh "$temp_dir/harness.sh" >/dev/null 2>&1 &
  verifier_pid=$!

  attempts=0
  while [ ! -f "$ready" ] && [ "$attempts" -lt 100 ]; do
    sleep 0.05
    attempts=$((attempts + 1))
  done
  if [ ! -f "$ready" ]; then
    kill -TERM -"$verifier_pid" 2>/dev/null || true
    wait "$verifier_pid" 2>/dev/null || true
    fail "$signal_case subprocess did not reach its hold point"
  fi

  kill -"$signal_case" -"$verifier_pid"
  set +e
  wait "$verifier_pid"
  status=$?
  set -e
  [ "$status" -eq "$expected_status" ] || fail "$signal_case exited with status $status; expected $expected_status"
  [ "$(wc -l <"$cleanup_log" | tr -d ' ')" -eq 1 ] || fail "$signal_case cleanup did not run exactly once"
done

for verifier in \
  scripts/verify-argocd.sh \
  scripts/test-inspector.sh \
  scripts/verify-release-workflow.sh \
  deploy/kustomize/verify.sh \
  deploy/kustomize/render.sh \
  deploy/kustomize/verify-schema.sh \
  deploy/kustomize/verify-kind.sh \
  deploy/kustomize/test-negative.sh; do
  grep -F 'verification-signals.sh' "$root/$verifier" >/dev/null || fail "$verifier does not source the shared signal lifecycle"
  grep -F 'verification_install_signal_handlers' "$root/$verifier" >/dev/null || fail "$verifier does not install signal handlers"
done

printf '%s\n' 'verifier interruption subprocess tests passed'
