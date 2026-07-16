# Local Development

## Prerequisites

- Go 1.26.5 or newer
- Node 24 or newer
- Docker with Compose
- `npx` access to pinned pnpm 11.11.0

## Start the local stack

```bash
make bootstrap
make dev
make seed
```

`make dev` runs `make init-local-env` first. It creates an uncommitted `.env` and generated Keycloak import with random local-only passwords and a 32-byte Router encryption key. The generated `LOCAL_UID` lets the non-root Keycloak container read the owner-only realm import on native Linux without broadening its file permissions. Never commit either generated file. The command remains attached to Compose; use a second terminal for the commands below.

Local endpoints:

- Router health: `http://localhost:8080/healthz`
- Router readiness: `http://localhost:8080/readyz`
- Admin Web dev server: Vite's printed URL under `/admin/`
- Mock MCP health: `http://localhost:3000/healthz`
- Mock MCP Streamable HTTP: `http://localhost:3000/mcp`

The Router accepts the public MCP endpoint at `http://localhost:8080/{mcp_name}/mcp`. The seeded route is `http://localhost:8080/mock/mcp`. A registered route maps to its stored upstream URL without a generated MCP method path. Earlier public and Admin API route shapes return 404.

## Local lifecycle

```bash
make down
make clean
make clean-all
```

Compose provides PostgreSQL, Keycloak, Router, Admin Web, and Mock MCP with the local realm and test identities. Published ports bind only to `127.0.0.1`. `make down` stops services, `make clean` also removes local runtime state, and `make clean-all` removes all local data for this project.

## Local rewrite E2E

Run the isolated local verification:

```bash
make test-integration
```

This local-only command starts an isolated stack, then removes its containers, network, volume, temporary environment, and gateway configuration. It verifies token denial, typed allowlisted-claim rewrite and deletion, `replace_body`, Admin preview and proxy parity, denied and missing claim rejection, Admin group denial, and removal of inbound `Authorization` before the Mock MCP request. Its evidence records statuses, hashes, booleans, and stable error labels only. It doesn't print or retain tokens, secrets, cookies, session IDs, full claims, header values, or full request arguments.

## Inspector acceptance status

The helper commands target the seeded route:

```bash
make inspector-cli-list
make inspector-cli-call
```

The commands obtain a local `dev-user` ID token and invoke the pinned MCP Inspector 0.22.0 CLI against `http://127.0.0.1:8080/mock/mcp`. The explicit IPv4 loopback matches Compose's published Router address and avoids a different IPv6 loopback listener. `make test-inspector` starts a disposable stack and verifies initialization, the exact tool schemas, the seeded identity rewrite, invalid-tool handling, and missing-token denial before cleaning all resources.

## Migrations

With PostgreSQL healthy:

```bash
make migrate-up
make migrate-down
```

The down migration is destructive. Use it only against disposable local databases.
