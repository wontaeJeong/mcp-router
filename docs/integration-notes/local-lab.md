# Local Lab Handoff

## Local services, profiles, and environment

Compose defines `dev` and `production-like` profiles. Both run PostgreSQL, Keycloak, Mock MCP, Router, and Admin Web. The local ports are Keycloak `8180`, Mock MCP `3000`, Router `8080`, and Admin Web `8081`; every published port is bound only to `127.0.0.1`.

Create an uncommitted `.env` from `.env.example`. Compose forces both Router issuer settings to the one canonical value: `http://keycloak.localhost:8180/realms/mcp-router-local`. Keycloak's `KC_HOSTNAME` is the matching external base URL `http://keycloak.localhost:8180`, so discovery documents and tokens retain that issuer. The Router maps `keycloak.localhost` to Docker's `host-gateway` to reach the loopback-published Keycloak endpoint from its container. Keep `ALLOW_PRIVATE_UPSTREAMS=true`, `ADMIN_COOKIE_SECURE=false`, and a valid 32-byte `MCP_ROUTER_SECRET_KEY`. Local HTTP cookie settings and private Docker upstream access are development-only settings.

`make dev` builds the three application services from this checkout. For the
production-like profile, supply `LOCAL_ROUTER_IMAGE`, `LOCAL_ADMIN_WEB_IMAGE`,
and `LOCAL_MOCK_MCP_IMAGE` as already-available Docker image references and run
`make production-like`. Its Compose override resets all three `build`
definitions and disables pulling, so it validates prebuilt images without
inventing a registry location. PostgreSQL and Keycloak retain the same local
topology in both commands.

The imported realm is `mcp-router-local`. Its Admin client is `mcp-router-admin`, an Authorization Code plus PKCE client with callback `http://localhost:8080/admin/oidc/callback`. Its Inspector client is the public `mcp-inspector-dev`, which issues ID tokens carrying `sub`, `loginid`, `groups`, and `preferred_username`. Direct Access Grant is enabled only for this local Inspector client and must not be copied to any non-local environment.

The local test users are `dev-user` and `dev-admin`. `dev-user` has `loginid` and `preferred_username` set to `dev-user`; `dev-admin` belongs to `mcp-router-admins`. Do not record or reuse their local credentials outside the realm import.

## Startup, migrations, and seed

Run the dev profile, wait for its health checks, then apply migrations and seed data:

```bash
make dev
make migrate-up
make seed
```

`make seed` is idempotent and must run after migrations. The seed creates enabled route `mock` with upstream `http://mock-mcp:3000/mcp`, no upstream authentication, and a 30-second request timeout.

It also creates the enabled priority-100 `tools/call` and `get_weather` rule named `Inject local requester metadata`. The rule injects `requester_loginid` from `${identity.loginid}` and `router_source` as `mcp-router` under `/params/arguments`. The Mock MCP returns those fields from `get_weather`, allowing Integration to verify the rewrite.

## Mock and Inspector commands

`@modelcontextprotocol/inspector` is pinned at version `0.22.0` under `infra/local/inspector`; `scripts/inspector.sh` executes its installed `mcp-inspector` binary directly. Direct Mock MCP checks do not require Router composition:

```bash
make inspector-cli-list
make inspector-cli-call
```

Use `make token USER=dev-user` only to obtain a transient local ID token for a command. Router-targeted Inspector remains intentionally locked until Integration sets `MCP_ROUTER_INTEGRATION=1` after wiring `/mcp/mock`; then run `make inspector-router-cli-list` and `make test-integration`. Never save or document the token value.

## Required Integration composition

`apps/router/cmd/router` is still bootstrap-only. Integration must compose it with authn, store, routing, rewrite, proxy, Admin HTTP handlers, and the static Admin UI. Enable Router `/mcp/mock` through the seeded route and expose Admin at same-origin `/admin`; do not treat the separate Admin Web container on port `8081` as the final Admin origin.

The MCP pipeline must validate the ID token, load the route and rewrite rule, remove inbound `Authorization`, create trusted identity headers, and proxy the Streamable HTTP exchange. No inbound `Authorization` may reach Mock MCP. Preserve cancellation, SSE, and MCP session headers.

## Deferred final acceptance

Session D verification checks rendered Compose topology and the installed Inspector launcher before it starts the stack. Live local-stack verification may be blocked by an existing owner of port `8180`; it does not claim full end-to-end success. After composition, Integration must verify:

- `401` for a missing, invalid, malformed, expired, or wrong-audience token.
- `dev-user` can run `tools/list` and `get_weather`, and the `get_weather` result contains both seeded rewrite fields.
- Mock MCP observes no upstream `Authorization` header.
- `dev-admin` can access Admin, while `dev-user` receives `403`; serve the UI and Admin API same-origin at `/admin`.
- Route timeout, cancellation, SSE, and session-header preservation work through Router.
- The Router Inspector CLI succeeds with a `dev-user` token only after the Integration gate is enabled.
