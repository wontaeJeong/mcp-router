# MCP Router Agent Contract

Go and TypeScript monorepo for an authenticated, transparent Remote MCP reverse proxy.

## Read first

- `docs/architecture.md`
- `docs/authentication.md`
- `docs/security-model.md`
- `docs/parallel-development.md`
- `contracts/openapi/admin.yaml`

## Documentation languages

- English documents are the canonical source. Korean counterparts live under `docs/ko/` and `README.ko.md`.
- When changing canonical documentation (`README.md`, enduring `docs/*.md`, or `docs/decisions/*.md`), update its Korean counterpart in the same change. Keep code identifiers, HTTP values, JSON fields, file paths, and security terms exact.
- Do not translate `docs/integration-notes/`; they are time-bound handoff records.

## Commands

- `make bootstrap` installs Go and TypeScript dependencies.
- `make check` runs tests, vet, type checks, and builds.
- `make local` starts the Compose skeleton.
- `make migrate-up` and `make migrate-down` apply the draft migration.

## Non-negotiable contracts

- Current MCP authentication is OIDC ID Token Bearer Mode, not MCP OAuth Authorization Server behavior.
- Never add OAuth discovery, authorization, registration, or token endpoints.
- Never forward inbound `Authorization` or inbound `X-MCP-Router-*` identity headers upstream.
- Preserve Streamable HTTP, SSE, query strings, cancellation, methods, status, headers, and session headers.
- Rewrite only request JSON with declarative `set`, `delete`, and `replace_body` operations on allowed JSON Pointer paths.
- Never log tokens, cookies, session IDs, Authorization, secrets, full claims, or full JSON-RPC arguments.
- All upstream HTTP access, including Admin connection tests, must use the shared SSRF policy.
- Secrets are write-only in APIs and encrypted with AES-256-GCM before PostgreSQL storage.

## File ownership

- Session A: `apps/router/internal/{authn,identity,proxy,rewrite,routing,security}`.
- Session B: `apps/router/internal/{admin,session,store,audit}`, `apps/router/migrations`, `contracts/openapi`.
- Session C: `apps/admin-web`.
- Session D: `apps/mock-mcp`, `infra/local`, `scripts`, `compose.yaml`, and local Make targets.
- Integration Session only: `apps/router/cmd/router`, cross-module wiring/tests, `apps/router/Dockerfile`, root `.dockerignore`, `.github/workflows`, `deploy/`, release-verification scripts, and final `README.md` and `README.ko.md`.
- Sessions C and D retain ownership of their own Dockerfiles.

Do not edit another session's paths. Record requested shared-contract changes under `docs/integration-notes/<session>.md` for integration.

## Engineering rules

- `context.Context` is the first argument for I/O-capable Go methods.
- Use `slog`, `chi`, `httputil.ReverseProxy`, and `pgx`; do not introduce parallel frameworks.
- Wrap Go errors with `%w`; no panic in library code.
- TypeScript is strict; no `any`, type suppression, non-null assertions, or token storage in Web Storage.
- Keep handwritten source files below 250 non-comment lines. Reproducibly generated source is exempt when its header identifies the generator and its regeneration command is documented; never edit generated source manually.
- Update docs and contracts when public types, API DTOs, migrations, or security behavior change.
