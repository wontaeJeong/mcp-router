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

The Router mounts `ANY /mcp/{slug}` and routes through the resolver/forwarder path.
Locally seeded routes (for example `mock`) therefore require a valid MCP ID token and a configured upstream route.

## Compose skeleton

```bash
make local
make down
```

Compose provides PostgreSQL, Keycloak, Router, Admin Web, and Mock MCP topology. The checked-in realm only creates the realm; Session D owns clients, claims, test users, seed data, and Inspector scripts.

## Migrations

With PostgreSQL healthy:

```bash
make migrate-up
make migrate-down
```

The down migration is destructive. Use it only against disposable local databases. Session B owns all migration changes after bootstrap.
