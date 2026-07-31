#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd "$(dirname "$0")/.." && pwd)
temp_root=$(mktemp -d)

cleanup() {
  rm -rf "$temp_root"
}

exit_for_signal() {
  status=$1
  trap - EXIT HUP INT TERM
  cleanup
  exit "$status"
}

trap cleanup EXIT
trap 'exit_for_signal 129' HUP
trap 'exit_for_signal 130' INT
trap 'exit_for_signal 143' TERM

fail() {
  printf 'integration wrapper test failed: %s\n' "$1" >&2
  exit 1
}

make_sandbox() {
  sandbox=$1
  mkdir -p "$sandbox/scripts" "$sandbox/bin" "$sandbox/tmp"
  cp "$root/scripts/test-integration.sh" "$sandbox/scripts/test-integration.sh"
  chmod +x "$sandbox/scripts/test-integration.sh"

  cat >"$sandbox/scripts/init-local-env.sh" <<'EOF'
#!/usr/bin/env sh
set -eu
mkdir -p "$LOCAL_KEYCLOAK_DIR"
printf '%s\n' 'KEYCLOAK_ADMIN=test' 'KEYCLOAK_ADMIN_PASSWORD=test' >"$LOCAL_ENV_FILE"
EOF
  cat >"$sandbox/scripts/migrate.sh" <<'EOF'
#!/usr/bin/env sh
set -eu
test -z "${FAKE_CONTINUED_FILE:-}" || : >"$FAKE_CONTINUED_FILE"
EOF
  cp "$sandbox/scripts/migrate.sh" "$sandbox/scripts/seed.sh"
  cp "$sandbox/scripts/migrate.sh" "$sandbox/scripts/test-migration-interruption.sh"
  chmod +x "$sandbox/scripts/init-local-env.sh" "$sandbox/scripts/migrate.sh" "$sandbox/scripts/seed.sh" "$sandbox/scripts/test-migration-interruption.sh"

  cat >"$sandbox/bin/docker" <<'EOF'
#!/usr/bin/env sh
set -eu
if [ "$1" = 'inspect' ]; then
  if [ "${FAKE_TRANSIENT_UNHEALTHY:-0}" = '1' ]; then
    count=$(cat "$FAKE_HEALTH_COUNT_FILE" 2>/dev/null || printf '0')
    count=$((count + 1))
    printf '%s\n' "$count" >"$FAKE_HEALTH_COUNT_FILE"
    if [ "$count" -lt 3 ]; then
      printf '%s\n' 'unhealthy'
    else
      printf '%s\n' 'healthy'
    fi
  else
    printf '%s\n' 'healthy'
  fi
  exit 0
fi
case " $* " in
  *' down '*)
    test -z "${FAKE_CLEANUP_FILE:-}" || : >"$FAKE_CLEANUP_FILE"
    exit 0
    ;;
  *' ps -q '*)
    printf '%s\n' 'fake-container-id'
    exit 0
    ;;
  *' up '*)
    if [ "${FAKE_TRANSIENT_UNHEALTHY:-0}" = '1' ]; then
      case " $* " in
        *' --wait '*)
          count=$(cat "$FAKE_HEALTH_COUNT_FILE" 2>/dev/null || printf '0')
          [ "$count" -ge 3 ] || exit 17
          ;;
      esac
    fi
    if [ "${FAKE_DOCKER_HOLD:-0}" = '1' ]; then
      : >"$FAKE_DOCKER_STARTED_FILE"
      trap 'exit 0' HUP INT TERM
      while :; do /bin/sleep 1; done
    fi
    ;;
esac
EOF
  cat >"$sandbox/bin/node" <<'EOF'
#!/usr/bin/env sh
set -eu
test -d .omo/evidence || exit 42
: >"$FAKE_NODE_FILE"
EOF
  chmod +x "$sandbox/bin/docker" "$sandbox/bin/node"
}

evidence_sandbox="$temp_root/evidence"
make_sandbox "$evidence_sandbox"
FAKE_NODE_FILE="$evidence_sandbox/node-ran" \
  TMPDIR="$evidence_sandbox/tmp" \
  PATH="$evidence_sandbox/bin:$PATH" \
  sh "$evidence_sandbox/scripts/test-integration.sh" >/dev/null 2>&1 || fail 'clean checkout did not create .omo/evidence before Node ran'
test -f "$evidence_sandbox/node-ran" || fail 'clean checkout did not reach the Node integration driver'

transient_sandbox="$temp_root/transient-unhealthy"
make_sandbox "$transient_sandbox"
transient_cleanup="$transient_sandbox/cleanup-ran"
transient_output="$transient_sandbox/output"
set +e
FAKE_TRANSIENT_UNHEALTHY=1 \
  FAKE_HEALTH_COUNT_FILE="$transient_sandbox/health-count" \
  FAKE_NODE_FILE="$transient_sandbox/node-ran" \
  FAKE_CLEANUP_FILE="$transient_cleanup" \
  TMPDIR="$transient_sandbox/tmp" \
  PATH="$transient_sandbox/bin:$PATH" \
  sh "$transient_sandbox/scripts/test-integration.sh" >"$transient_output" 2>&1
transient_status=$?
set -e
test "$transient_status" -eq 0 || fail 'transient unhealthy state aborted before the readiness deadline'
test -f "$transient_sandbox/node-ran" || fail 'transient unhealthy state did not recover into integration execution'
test -f "$transient_cleanup" || fail 'transient unhealthy recovery did not preserve cleanup'

for signal_case in HUP INT TERM; do
  signal_sandbox="$temp_root/signal-$signal_case"
  make_sandbox "$signal_sandbox"
  started="$signal_sandbox/docker-started"
  cleanup="$signal_sandbox/cleanup-ran"
  continued="$signal_sandbox/continued"
  output="$signal_sandbox/output"

  FAKE_DOCKER_HOLD=1 \
    FAKE_DOCKER_STARTED_FILE="$started" \
    FAKE_CLEANUP_FILE="$cleanup" \
    FAKE_CONTINUED_FILE="$continued" \
    TMPDIR="$signal_sandbox/tmp" \
    PATH="$signal_sandbox/bin:$PATH" \
    perl -MPOSIX -e 'POSIX::setsid(); $SIG{HUP} = $SIG{INT} = $SIG{TERM} = "DEFAULT"; exec @ARGV' sh "$signal_sandbox/scripts/test-integration.sh" >"$output" 2>&1 &
  wrapper_pid=$!

  attempts=0
  while [ ! -f "$started" ] && [ "$attempts" -lt 100 ]; do
    sleep 0.05
    attempts=$((attempts + 1))
  done
  if [ ! -f "$started" ]; then
    kill -TERM -"$wrapper_pid" 2>/dev/null || true
    wait "$wrapper_pid" 2>/dev/null || true
    fail "$signal_case subprocess did not reach the controlled hold point"
  fi

  kill -"$signal_case" -"$wrapper_pid"
  set +e
  wait "$wrapper_pid"
  status=$?
  set -e

  case "$signal_case:$status" in
    HUP:129|INT:130|TERM:143) ;;
    *) fail "$signal_case exited with status $status" ;;
  esac
  test -f "$cleanup" || fail "$signal_case did not run cleanup"
  test ! -f "$continued" || fail "$signal_case continued into migration after cleanup"
  test ! -d "$signal_sandbox/tmp/mcp-router-task7-integration.lock" || fail "$signal_case left the integration lock behind"
done

printf '%s\n' 'integration wrapper subprocess tests passed'
