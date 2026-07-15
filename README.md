# MCP Router

[한국어](README.ko.md)

MCP Router authenticates MCP clients, routes Streamable HTTP requests, and applies declarative JSON-RPC request rewrites before forwarding to Remote MCP servers.

## Quick start

```bash
make bootstrap
make dev
make seed
make down
```

`make dev` creates an uncommitted local `.env` with random local-only secrets, builds the Compose services, and keeps them running until `make down`. The local stack binds published ports to `127.0.0.1`: Router at `http://localhost:8080`, Admin Web at `http://localhost:8081/admin/`, Mock MCP at `http://localhost:3000`, and Keycloak at `http://keycloak.localhost:8180`.

For an isolated verification that cleans its own containers, network, volume, generated environment, and temporary gateway, run:

```bash
make test-integration
```

Run `make test-inspector` for a disposable acceptance using the pinned MCP Inspector 0.22.0 against `http://127.0.0.1:8080/mock/mcp`. It verifies initialization, exact tool schemas, the seeded identity rewrite, invalid-tool handling, and missing-token denial, then removes its resources.

## Public contract

```text
POST|GET|DELETE /{mcp_name}/mcp
GET              /healthz
GET              /readyz
GET              /admin/login
GET              /admin/oidc/callback
POST             /api/v1/logout
```

For example, the seeded Mock MCP route is `http://localhost:8080/mock/mcp`. A route maps to its stored upstream URL without generating MCP method paths. Earlier public and Admin API route shapes aren't aliases and return 404.

The Admin API is rooted at `/api/v1`. Its OpenAPI contract is [`contracts/openapi/admin.yaml`](contracts/openapi/admin.yaml). The Admin UI is served at same-origin `/admin/` by the Router in the integrated application. The standalone Compose Admin Web service is an internal local service.

## Authentication and rewrites

The release uses **OIDC ID Token Bearer Mode**, also called **Pre-Authenticated MCP Mode**. Clients obtain an `id_token` from an external OIDC Provider and send `Authorization: Bearer <id_token>`. MCP OAuth discovery, authorization, registration, and token endpoints aren't provided.

Administrators can configure `set`, `delete`, and `replace_body` operations for matching JSON-RPC requests. Templates can use verified identity values and explicitly projected OIDC claims. The Router strips inbound authorization and identity headers before proxying, then adds only Router-trusted identity headers and route-owned upstream credentials.

Read [`docs/local-development.md`](docs/local-development.md) for local commands, [`docs/authentication.md`](docs/authentication.md) for token and claim rules, [`docs/architecture.md`](docs/architecture.md) for request handling, and [`docs/security-model.md`](docs/security-model.md) for security boundaries.

## Delivery documentation

[`docs/deployment.md`](docs/deployment.md), [`docs/argocd-operations.md`](docs/argocd-operations.md), and [`docs/supply-chain.md`](docs/supply-chain.md) define the approved delivery contract. See [`docs/review/prd-revalidation-2026-07-15.md`](docs/review/prd-revalidation-2026-07-15.md) for the current executable revalidation record.
