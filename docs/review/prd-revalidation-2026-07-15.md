# PRD Revalidation, 2026-07-15

## Scope and commands

This report records current executable evidence for AC-01 through AC-27 and the completed delivery path. Evidence contains no token, cookie, session ID, database URL, password, or application secret.

- `make check`
- `make test-integration`
- `make test-inspector`
- `make verify-deploy`
- `make verify-release-workflow`
- `make verify-argocd`
- `actionlint .github/workflows/ci.yml .github/workflows/release-images.yml`
- `shellcheck -x scripts/verify-argocd.sh scripts/verify-argocd-lib.sh`

## Acceptance criteria

The columns below implement the PRD section 25 fields: evidence, executed tests, modifications, and remaining problems for every AC.

| AC | Status | Evidence | Executed tests | Modifications | Remaining problems |
| --- | --- | --- | --- | --- | --- |
| AC-01 | PASS | A disposable Keycloak ID token reaches Router `/mock/mcp`; integration and Inspector tool listing succeed. | `make test-integration`; `make test-inspector` | Added authenticated live Router and Inspector acceptance. | None. |
| AC-02 | PASS | Missing and invalid tokens return 401 without a Mock call. | `make test-integration`; `make test-inspector` | Added denial-path upstream-call assertions. | None. |
| AC-03 | PASS | `/mock/mcp` reaches the seeded Mock MCP; old paths return 404. | `make test-integration`; `make check` | Aligned route paths and removed legacy aliases. | None. |
| AC-04 | PASS | Proxy coverage includes POST, GET, DELETE, query, streaming, cancellation, and MCP session headers. | `make check` | Completed transparent Streamable HTTP forwarding tests. | None. |
| AC-05 | PASS | Rewrite tests modify top-level fields, params, and the full JSON-RPC body. | `make check`; `make test-integration` | Completed declarative request-body rewrite execution. | None. |
| AC-06 | PASS | `set`, `delete`, and `replace_body` pass engine, Preview, and upstream assertions. | `make check`; `make test-integration` | Added all three operation paths across API and runtime. | None. |
| AC-07 | PASS | Verified login ID, groups, and allowed custom claims reach live rewrites. | `make check`; `make test-integration` | Added typed verified-identity rewrite sources. | None. |
| AC-08 | PASS | Live evidence preserves array, number, boolean, and object JSON types. | `make test-integration` | Preserved typed values through template evaluation. | None. |
| AC-09 | PASS | Schema API and Admin Web expose only configured fixed and allowed claim metadata. | `make check` | Added safe rewrite-context metadata API and picker. | None. |
| AC-10 | PASS | Denied claims and raw token inputs are rejected and absent upstream. | `make check`; `make test-integration` | Added claim allowlisting and sensitive-source rejection. | None. |
| AC-11 | PASS | Admin Preview and Mock MCP received JSON structures match. | `make test-integration` | Added preview/live structural equivalence acceptance. | None. |
| AC-12 | PASS | Admin Web drives the API-backed claim picker without manual template entry. | `make check` | Added schema-backed claim selection UI. | None. |
| AC-13 | PASS | UI tests cover JSON Pointer, claim, raw JSON, `replace_body`, name, priority, and conflicts. | `make check` | Added complete rule-builder validation. | None. |
| AC-14 | PASS | Admin handler and browser-session tests allow configured administrator membership only. | `make check` | Added group-based Admin authorization. | None. |
| AC-15 | PASS | Normal users are rejected from Admin UI and API surfaces. | `make check`; `make test-integration` | Added UI/API authorization denial paths. | None. |
| AC-16 | PASS | Proxy and live Mock observations show no inbound Authorization or ID token forwarding. | `make check`; `make test-integration` | Added mandatory inbound credential scrubbing. | None. |
| AC-17 | PASS | Mock evidence contains rewritten claims and `authorizationPresent=false`. | `make test-integration` | Added sanitized Mock request observations. | None. |
| AC-18 | PASS | Disposable Compose startup, migration, seed, acceptance, and cleanup complete via Make targets. | `make test-integration` | Added deterministic disposable local lifecycle. | None. |
| AC-19 | PASS | MCP Inspector 0.22.0 completes initialize, tools, call, rewrite, invalid-tool, and missing-token checks. | `make test-inspector` | Added pinned official Inspector acceptance. | None. |
| AC-20 | PASS | Unit and live checks distinguish liveness from PostgreSQL-backed readiness. | `make check`; `make test-integration` | Added database-aware readiness behavior. | None. |
| AC-21 | PASS | Repeated migration and seed runs preserve one route and rule set. | `make check`; `make test-integration` | Made migration and seed execution idempotent. | None. |
| AC-22 | PASS | Redaction checks and evidence scanning reject credential signatures. | `make check`; `make test-integration`; `./scripts/verify-ci-evidence.sh` | Added structured redaction and sanitized evidence gates. | None. |
| AC-23 | PASS | SSRF tests enforce scheme, address, redirect, DNS, and dial-time boundaries. | `make check` | Centralized SSRF policy across proxy and Admin connection tests. | None. |
| AC-24 | PASS | README commands render and disposable quick-start commands fail explicitly when invalid. | `make check`; `make test-integration`; `make test-inspector` | Aligned English and Korean operator documentation with executable targets. | None. |
| AC-25 | PASS | Base plus all environment overlays render; production-like overlays use external PostgreSQL and External Secrets, while only e2e contains disposable dependencies. | `make verify-deploy` | Added secure Kustomize base and dev, staging, production, and e2e overlays. | None. |
| AC-26 | PASS | Argo CD sync records a successful PreSync migration; a failed migration blocks rollout, self-heal restores drift, and rollback restores P1. | `make verify-argocd` | Added AppProject, environment Applications, migration hooks, and disposable kind acceptance. | None. |
| AC-27 | PASS | Rendered workloads use immutable digests; release validation enforces Trivy HIGH/CRITICAL gating, SPDX SBOM, provenance, keyless signing, and identity-scoped Cosign verification. | `make verify-release-workflow`; `make verify-argocd` | Added the release workflow, signed promotion gate, and digest-pinned deployment flow. | Hosted publication evidence is recorded after the protected test-tag run. |

## Delivery evidence

Kustomize render, policy, schema, negative, and kind server-side checks pass. Argo CD acceptance uses kind v0.30.0, Kubernetes v1.34.0, and Argo CD v3.1.8 and proves digest pulls, PreSync migration, self-heal, migration-failure blocking, rollback, and cleanup. `.github/workflows/release-images.yml` passes actionlint and source policy validation for immutable action pins, GHCR Router/Admin builds, Trivy gating, Syft SPDX JSON, SLSA provenance, scoped keyless Cosign signing, and CI-only verification. Published release records are produced only by a protected `v*` tag run.
