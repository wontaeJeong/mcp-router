#!/usr/bin/env sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
scanner="$root/scripts/verify-ci-evidence.sh"
temp_dir=$(mktemp -d "${TMPDIR:-/tmp}/mcp-router-evidence-test.XXXXXX")

cleanup() {
  rm -rf "$temp_dir"
}
trap cleanup EXIT

fail() {
  printf 'CI evidence scanner test failed: %s\n' "$1" >&2
  exit 1
}

expect_rejected() {
  name=$1
  if "$scanner" "$temp_dir/$name.json" >/dev/null 2>&1; then
    fail "$name fixture was accepted"
  fi
}

cat >"$temp_dir/safe.json" <<'EOF'
{"status":"PASS","source":{"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},"checks":{"sessionCleanup":true,"tokenProbeCompleted":true}}
EOF
"$scanner" "$temp_dir/safe.json" >/dev/null || fail 'safe fixture was rejected'

if "$scanner" >/dev/null 2>&1; then
  fail 'empty invocation was accepted'
fi
if "$scanner" "$temp_dir/missing.json" >/dev/null 2>&1; then
  fail 'missing required file was accepted'
fi

for fixture in \
  opaqueToken access_token refresh-token clientSecret csrfToken cookie sessionId encryptionKey fullClaims fullArguments; do
  printf '{"nested":{"items":[{"%s":"synthetic-fixture"}]}}\n' "$fixture" >"$temp_dir/$fixture.json"
  expect_rejected "$fixture"
done

cat >"$temp_dir/unicode-key.json" <<'EOF'
{"nested":{"client\u0053ecret":"synthetic-fixture"}}
EOF
expect_rejected unicode-key

cat >"$temp_dir/bearer-value.json" <<'EOF'
{"detail":"Bearer synthetic-fixture-value"}
EOF
cat >"$temp_dir/basic-value.json" <<'EOF'
{"detail":"Basic c3ludGhldGljLWZpeHR1cmU="}
EOF
cat >"$temp_dir/cookie-value.json" <<'EOF'
{"detail":"Set-Cookie: fixture=value"}
EOF
cat >"$temp_dir/private-key-value.json" <<'EOF'
{"detail":"-----BEGIN PRIVATE KEY-----"}
EOF
cat >"$temp_dir/prefixed-token-value.json" <<'EOF'
{"detail":"ghp_abcdefghijklmnopqrstuvwxyz1234567890"}
EOF
for fixture in bearer-value basic-value cookie-value private-key-value prefixed-token-value; do
  expect_rejected "$fixture"
done

dump_root="$temp_dir/dump-root"
dump_work="$temp_dir/dump-work"
dump_log="$temp_dir/dump.log"
dump_scanner_called="$temp_dir/dump-scanner-called"
source_root=$root
mkdir -p "$dump_root/scripts" "$dump_work"
cat >"$dump_root/scripts/verify-ci-evidence.sh" <<'EOF'
#!/usr/bin/env sh
: >"$SCANNER_CALLED"
exit 1
EOF
chmod 0755 "$dump_root/scripts/verify-ci-evidence.sh"
git -C "$dump_root" init -q -b main
git -C "$dump_root" config user.name 'Evidence fixture'
git -C "$dump_root" config user.email 'evidence@example.invalid'
git -C "$dump_root" add scripts/verify-ci-evidence.sh
git -C "$dump_root" commit -q -m 'fixture'
if (
  root=$source_root
  work=$dump_work
  phase=fixture
  . "$source_root/scripts/verify-argocd-evidence.sh"
  root=$dump_root
  context=
  SCANNER_CALLED=$dump_scanner_called
  export SCANNER_CALLED
  dump_failure_state
) >"$dump_log" 2>&1; then
  fail 'failure dump accepted rejected evidence'
fi
[ -f "$dump_scanner_called" ] || fail 'failure dump harness did not invoke the scanner'
if grep -F 'Sanitized failure dump:' "$dump_log" >/dev/null; then
  fail 'rejected failure dump was announced as sanitized'
fi
for dump in "$dump_root"/.omo/evidence/task-12-argocd-failure-*; do
  [ ! -e "$dump" ] || fail 'rejected failure dump was retained'
done

printf '%s\n' 'CI evidence scanner matrix passed'
