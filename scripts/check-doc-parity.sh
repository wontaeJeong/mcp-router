#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
failures=0

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  failures=$((failures + 1))
}

require() {
  file=$1
  text=$2
  if ! grep -Fq -- "$text" "$root/$file"; then
    fail "$file is missing $text"
  fi
}

reject() {
  file=$1
  text=$2
  if grep -Fq -- "$text" "$root/$file"; then
    fail "$file contains stale $text"
  fi
}

compare_pair() {
  english=$1
  korean=$2
  if ! node - "$root/$english" "$root/$korean" <<'EOF'
const fs = require("node:fs");

const [englishPath, koreanPath] = process.argv.slice(2);
const read = (path) => fs.readFileSync(path, "utf8");
const normalize = (value) =>
  value
    .replaceAll("README.ko.md", "README.md")
    .replaceAll("docs/ko/", "docs/")
    .replaceAll("./ko/", "./");
const sortedUnique = (values) => [...new Set(values.map(normalize))].sort();
const matches = (source, pattern) => [...source.matchAll(pattern)].map((match) => match[1] ?? match[0]);
const fencedCommands = (source) => {
  const commands = [];
  for (const match of source.matchAll(/```(?:sh|bash|shell)\n([\s\S]*?)```/g)) {
    for (const line of match[1].split("\n")) {
      const command = line.trim();
      if (command !== "" && !command.startsWith("#")) commands.push(normalize(command));
    }
  }
  return commands;
};
const facts = (source) => ({
  headingLevels: matches(source, /^(#{1,6})\s+/gm),
  fenceLanguages: matches(source, /^```([^\s`]*)/gm),
  fencedCommands: fencedCommands(source),
  paths: sortedUnique(matches(source, /`([^`\n]*(?:\/api\/|\/admin\/|\/healthz|\/readyz|\/mock\/mcp|\/\{mcp_name\}\/mcp)[^`\n]*)`/g)),
  httpValues: sortedUnique(matches(source, /`(https?:\/\/[^`\s]+)`/g)),
  links: sortedUnique(matches(source, /\[[^\]]+\]\(([^)]+)\)/g)),
});

const english = facts(read(englishPath));
const korean = facts(read(koreanPath));
for (const key of Object.keys(english)) {
  if (JSON.stringify(english[key]) !== JSON.stringify(korean[key])) {
    process.stderr.write(`${key} differ: ${englishPath} <> ${koreanPath}\n`);
    process.exitCode = 1;
  }
}
EOF
  then
    fail "$english and $korean have different structural identifiers"
  fi
}

for file in README.md README.ko.md docs/architecture.md docs/ko/architecture.md docs/authentication.md docs/ko/authentication.md docs/security-model.md docs/ko/security-model.md docs/local-development.md docs/ko/local-development.md docs/deployment.md docs/ko/deployment.md docs/argocd-operations.md docs/ko/argocd-operations.md docs/supply-chain.md docs/ko/supply-chain.md; do
  test -f "$root/$file" || fail "missing $file"
done

compare_pair README.md README.ko.md
compare_pair docs/architecture.md docs/ko/architecture.md
compare_pair docs/authentication.md docs/ko/authentication.md
compare_pair docs/security-model.md docs/ko/security-model.md
compare_pair docs/local-development.md docs/ko/local-development.md
compare_pair docs/deployment.md docs/ko/deployment.md
compare_pair docs/argocd-operations.md docs/ko/argocd-operations.md
compare_pair docs/supply-chain.md docs/ko/supply-chain.md

for file in README.md README.ko.md docs/architecture.md docs/ko/architecture.md docs/authentication.md docs/ko/authentication.md docs/local-development.md docs/ko/local-development.md; do
  require "$file" '/{mcp_name}/mcp'
done

for file in README.md README.ko.md docs/architecture.md docs/ko/architecture.md docs/security-model.md docs/ko/security-model.md; do
  require "$file" '/api/v1'
done

for file in README.md README.ko.md docs/architecture.md docs/ko/architecture.md docs/authentication.md docs/ko/authentication.md docs/security-model.md docs/ko/security-model.md docs/local-development.md docs/ko/local-development.md infra/local/compose/README.md; do
  reject "$file" '/mcp/{slug}'
  reject "$file" '/mcp/mock'
  reject "$file" '/api/admin/'
done

require docs/deployment.md 'Kustomize'
require docs/deployment.md 'External Secrets'
require docs/argocd-operations.md 'PreSync'
require docs/supply-chain.md 'CI-only'
require docs/review/prd-revalidation-2026-07-15.md '| AC-27 | PASS |'
reject docs/review/prd-revalidation-2026-07-15.md '| FAIL |'
reject docs/review/prd-revalidation-2026-07-15.md '| PARTIAL |'
reject docs/review/prd-revalidation-2026-07-15.md '| NOT TESTED |'

for target in docs/local-development.md docs/authentication.md docs/architecture.md docs/security-model.md docs/deployment.md docs/argocd-operations.md docs/supply-chain.md docs/review/prd-revalidation-2026-07-15.md docs/ko/local-development.md docs/ko/authentication.md docs/ko/architecture.md docs/ko/security-model.md docs/ko/deployment.md docs/ko/argocd-operations.md docs/ko/supply-chain.md contracts/openapi/admin.yaml; do
  test -f "$root/$target" || fail "README link target is missing: $target"
done

for target in bootstrap dev seed inspector-cli-list inspector-cli-call down test-integration; do
  make -C "$root" -n "$target" >/dev/null 2>&1 || fail "documented Make target cannot be rendered: $target"
done

if [ "$failures" -ne 0 ]; then
  exit 1
fi

printf '%s\n' 'PASS: English and Korean documentation paths and delivery status are aligned'
