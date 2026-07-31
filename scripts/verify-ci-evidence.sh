#!/usr/bin/env sh
set -eu

[ "$#" -gt 0 ] || {
  printf '%s\n' 'CI evidence requires at least one file' >&2
  exit 1
}

for evidence in "$@"; do
  if [ ! -e "$evidence" ]; then
    printf 'CI evidence is missing: %s\n' "$evidence" >&2
    exit 1
  fi
  if [ ! -f "$evidence" ] || [ -L "$evidence" ]; then
    printf 'CI evidence must be a regular file: %s\n' "$evidence" >&2
    exit 1
  fi
  if [ "$(wc -c <"$evidence")" -gt 262144 ]; then
    printf 'CI evidence exceeds the size limit: %s\n' "$evidence" >&2
    exit 1
  fi
  node - "$evidence" <<'NODE'
const fs = require("node:fs");

const evidence = process.argv[2];
const document = JSON.parse(fs.readFileSync(evidence, "utf8"));
const forbiddenKeys = new Set([
  "token", "opaquetoken", "accesstoken", "refreshtoken", "idtoken", "bearertoken",
  "apikey", "clientsecret", "csrf", "csrftoken", "authorization",
  "cookie", "cookies", "cookievalue", "setcookie",
  "session", "sessionid", "sessionkey", "sessiontoken",
  "encryptionkey", "secretkey", "signingkey", "privatekey",
  "claims", "fullclaims", "rawclaims", "tokenclaims",
  "arguments", "fullarguments", "rawarguments", "jsonrpcarguments",
  "password", "passphrase", "secret", "credential", "credentials",
  "databaseurl", "connectionstring", "connectionuri"
]);
const forbiddenValues = [
  /\b(?:Bearer|Basic)\s+[A-Za-z0-9+/._=~-]+/i,
  /\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\b/,
  /\b[a-z][a-z0-9+.-]*:\/\/[^\s/@:]+:[^\s/@]+@/i,
  /-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----/,
  /\b(?:Cookie|Set-Cookie)\s*:/i,
  /\b(?:AKIA|ASIA)[A-Z0-9]{16}\b/,
  /\b(?:gh[pousr]_[A-Za-z0-9]{20,}|glpat-[A-Za-z0-9_-]{20,}|xox[baprs]-[A-Za-z0-9-]{20,}|sk_live_[A-Za-z0-9]{20,}|npm_[A-Za-z0-9]{20,})\b/,
  /local-development-only/i
];

function scan(value) {
  if (typeof value === "string") {
    if (forbiddenValues.some((pattern) => pattern.test(value))) {
      throw new Error("forbidden value signature");
    }
    return;
  }
  if (Array.isArray(value)) {
    value.forEach(scan);
    return;
  }
  if (value === null || typeof value !== "object") {
    return;
  }
  for (const [key, nestedValue] of Object.entries(value)) {
    const normalizedKey = key.toLowerCase().replace(/[^a-z0-9]/g, "");
    if (forbiddenKeys.has(normalizedKey)) {
      throw new Error("forbidden key class");
    }
    scan(nestedValue);
  }
}

try {
  scan(document);
} catch {
  process.stderr.write(`CI evidence contains a forbidden credential signature: ${evidence}\n`);
  process.exit(1);
}
NODE
done
