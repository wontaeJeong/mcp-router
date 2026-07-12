# MCP Router

[한국어](README.ko.md)

MCP Router authenticates OIDC ID Tokens, applies small declarative JSON-RPC
request rewrites, and transparently proxies Remote MCP Streamable HTTP servers.
It is not an MCP OAuth Authorization Server.

## Five-minute local run

```bash
cp .env.example .env
make bootstrap
make dev
TOKEN="$(make -s token USER=dev-user)"
make inspector-cli-list
make inspector-cli-call
```

`make bootstrap` creates `.env` if it is absent. Before `make dev`, set the
local-only `MCP_ROUTER_SECRET_KEY` to base64 for 32 random bytes and set
`ADMIN_OIDC_CLIENT_SECRET` to the local realm value documented in
`infra/local/keycloak/README.md`.

Endpoints:

- Admin UI: `http://localhost:8080/admin`
- Mock MCP Router: `http://localhost:8080/mock/mcp`
- Keycloak: `http://keycloak.localhost:8180`
- Health / readiness: `http://localhost:8080/healthz`, `http://localhost:8080/readyz`

Connect MCP Inspector with Streamable HTTP, URL
`http://localhost:8080/mock/mcp`, and `Authorization: Bearer <id_token>`.

## MVP contract

- MCP data plane: `GET`, `POST`, and `DELETE` `/{mcp_name}/mcp`.
- Admin API: `/api/v1/*`; browser login endpoints are `/admin/login` and
  `/admin/oidc/callback`.
- MCP names match `^[a-z][a-z0-9-]{0,62}$` and exclude infrastructure names
  such as `admin`, `api`, and `healthz`.
- The seeded `mock` route calls `get_weather` and injects
  `requester_loginid=${identity.loginid}` and `router_source=mcp-router`.

## Admin

Log in as `dev-admin` for route and rewrite-rule management. `dev-user` can
obtain an MCP ID Token but is denied Admin access. Secrets are write-only:
the UI only shows whether a secret is configured.

## Commands

`make status`, `make logs`, `make down`, and `make clean` manage the local
stack. `make clean` preserves PostgreSQL data; `make clean-all` also removes
the database volume. `make test` runs unit suites and `make test-integration`
runs the local Router Inspector smoke flow.

## Security boundaries

The Router validates ID-token issuer, signature, expiry, and audience through
OIDC/JWKS. It strips inbound `Authorization` and all inbound
`X-MCP-Router-*` headers before forwarding trusted replacements. Route secrets
are AES-256-GCM encrypted at rest; rewrites can only use `set` and `delete`
under `/params`; and all upstream HTTP, including connection tests, uses the
shared SSRF policy. Local-only private upstream access must not be enabled in
production.

See `docs/future/post-mvp.md` for intentionally deferred capabilities.
