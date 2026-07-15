# PRD Issues

## Complete delivery scope

- Decision: approved
- Approved at: 2026-07-13
- Resolution: resolved by executable implementation evidence

The approved delivery scope adds Kustomize environment overlays, external PostgreSQL, External Secrets, Argo CD, immutable image digests, image scanning, SBOM and provenance generation, Cosign signing, and CI-only signature verification. The disposable e2e overlay is the only permitted in-cluster PostgreSQL exception.

Todo 12 supplies rendered manifests, external dependency wiring, migration ordering, digest pinning, release workflow gates, and disposable Argo CD acceptance. The sanitized record is `.omo/evidence/task-12-complete-prd-delivery.json`; the AC report is `docs/review/prd-revalidation-2026-07-15.md`.

## Cross-cutting delivery ownership

- Decision: approved
- Approved at: 2026-07-13
- Resolution: resolved by executable implementation evidence

Integration owns only `apps/router/Dockerfile`, root `.dockerignore`, `.github/workflows`, `deploy/`, and release-verification scripts as cross-cutting delivery paths. Sessions C and D retain their own Dockerfiles. The delivery implementation remains within those boundaries.

## Rewrite operation contract

- Decision: approved
- Approved at: 2026-07-13
- Resolution: implementation evidence is supplied by the rewrite engine, Admin API, Admin Web, and local integration verification

The declarative request operation set is exactly `set`, `delete`, and `replace_body`. Response rewriting and executable rewrite languages remain prohibited. Resolution requires engine, persistence, Admin API, and Admin Web evidence.
