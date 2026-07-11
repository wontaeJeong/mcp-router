# Parallel Development

## Bootstrap invariant

All feature branches start from the bootstrap commit containing this document. Read `AGENTS.md`, architecture/security contracts, relevant ADRs, and `contracts/openapi/admin.yaml` before editing.

## Ownership

| Session | Branch | Exclusive paths |
|---|---|---|
| A Router Core | `feat/router-core` | `apps/router/internal/authn`, `identity`, `routing`, `proxy`, `rewrite`, `security` |
| B Admin API | `feat/admin-api` | `apps/router/internal/admin`, `session`, `store`, `audit`, `apps/router/migrations`, `contracts/openapi` |
| C Admin Web | `feat/admin-web` | `apps/admin-web` |
| D Local Lab | `feat/local-lab` | `apps/mock-mcp`, `infra/local`, `scripts`, `compose.yaml`, local Make targets |
| Integration | `integration/mcp-router` | `apps/router/cmd/router`, cross-module wiring/tests, final README |

Feature sessions do not edit another session's paths or perform composition-root wiring. If a shared contract must change, write `docs/integration-notes/<session>.md` with the requested signature, reason, migration impact, and affected tests. Integration resolves those notes after branch merges.

## Worktrees

```bash
git worktree add ../mcp-router-router-core -b feat/router-core
git worktree add ../mcp-router-admin-api -b feat/admin-api
git worktree add ../mcp-router-admin-web -b feat/admin-web
git worktree add ../mcp-router-local-lab -b feat/local-lab
```

Run the matching prompt from `mcp-router-opencode-prompts/02_session_a_router_core.md` through `05_session_d_local_lab.md` in each worktree.

## Merge order

Merge Router Core, Admin API, Admin Web, then Local Lab into `main`. Create `integration/mcp-router` and run `mcp-router-opencode-prompts/06_integration.md`. Integration alone resolves cross-module adapters and edits `cmd/router`.

## Contract change rules

- Public Go types, OpenAPI DTOs, migrations, rewrite semantics, and security behavior require matching docs in the same commit.
- Preserve field names and semantic units; do not add compatibility aliases for unshipped drafts.
- Generate clients from OpenAPI when Session C introduces the typed client; do not duplicate DTOs by hand.
- Every branch runs its owned tests plus `make check` before handoff.
