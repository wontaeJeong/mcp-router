# Local Development

## Prerequisites

- Go 1.24 or newer
- Node 24 or newer
- Docker with Compose
- `npx` access to pinned pnpm 11.11.0

## Bootstrap

```bash
cp .env.example .env
```

Fill every blank secret and replace example passwords. `MCP_ROUTER_SECRET_KEY` must decode to 32 random bytes in the final implementation. Never commit `.env`.

```bash
make bootstrap
make check
```

## App shells

```bash
go run ./apps/router/cmd/router
npx --yes pnpm@11.11.0 --filter @mcp-router/admin-web dev
npx --yes pnpm@11.11.0 --filter @mcp-router/mock-mcp dev
```

Bootstrap endpoints:

- Router health: `http://localhost:8080/healthz`
- Router readiness: `http://localhost:8080/readyz`
- Admin Web dev server: Vite's printed URL under `/admin/`
- Mock MCP health: `http://localhost:3000/healthz`
- Mock MCP Streamable HTTP: `http://localhost:3000/mcp`

The Router accepts the public MCP endpoint at `http://localhost:8080/mcp/{slug}`. A registered route maps to its stored upstream URL without a generated MCP method path.

## Compose skeleton

```bash
make local
make down
```

Compose provides PostgreSQL, Keycloak, Router, Admin Web, and Mock MCP topology with the local realm, test identities, seed data, and verification scripts.

## Local rewrite E2E

Run the isolated local verification after bootstrap:

```bash
make test-integration
```

This local-only command starts a fresh Keycloak, Router, and Mock MCP stack, then removes its containers, network, volume, temporary environment, and gateway configuration. It verifies ID-token denial, typed allowlisted-claim rewrite and deletion, `replace_body`, Admin preview and proxy parity, denied and missing claim rejection, Admin group denial, and removal of inbound `Authorization` before the Mock MCP request. Its evidence records statuses, hashes, booleans, and stable error labels only. It does not print or retain tokens, secrets, cookies, session IDs, full claims, header values, or full request arguments.

## Migrations

With PostgreSQL healthy:

```bash
make migrate-up
make migrate-down
```

The down migration is destructive. Use it only against disposable local databases. Session B owns all migration changes after bootstrap.
