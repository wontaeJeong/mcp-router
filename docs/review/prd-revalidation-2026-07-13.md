# PRD Revalidation, 2026-07-13

## Scope

This report rechecks the PRD delivery additions approved on 2026-07-13. It preserves the historical findings in `prd-validation.md` and records only verified current repository state.

## Verified current behavior

- The public MCP route shape is `/{mcp_name}/mcp`; the seeded local route is `/mock/mcp`.
- The Admin API route shape is `/api/v1/*`; legacy `/api/admin/*` paths are rejected.
- The local lifecycle provides `make dev`, `make seed`, Inspector CLI smoke commands, and disposable integration verification with cleanup.
- On 2026-07-15, `make test-inspector` passed against `http://127.0.0.1:8080/mock/mcp` with Inspector 0.22.0 and removed its disposable resources.
- The checked-in tree includes the four mandatory PR quality jobs and secure Kustomize base plus `dev`, `staging`, `production`, and `e2e` overlays. Hosted CI and Argo CD release acceptance remain pending until push and Todo 12.

## Delivery revalidation

| Requirement | Status | Evidence |
| --- | --- | --- |
| Kustomize overlays and external PostgreSQL contract | PASS | `deploy/kustomize/verify.sh` renders and validates every overlay. |
| External Secrets wiring | PASS | Production-like overlays pass policy/schema and ESO v0.20.4 server-side dry-run validation. |
| Argo CD Application and migration PreSync | NOT TESTED | No Argo CD manifests exist. |
| Immutable digest promotion | PARTIAL | Kustomize image references require digests; Argo CD promotion and the release workflow remain Todo 12. |
| Scan, SBOM, provenance, Cosign, CI-only verification | NOT TESTED | No release workflow or verification script exists. |

Todo 12 must supply implementation and executable evidence before final acceptance can mark these requirements PASS.
