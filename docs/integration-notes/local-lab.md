# Local Lab Handoff

## Local services, profiles, and environment

Compose defines `dev` and `production-like` profiles. Both run PostgreSQL, Keycloak, Mock MCP, Router, and Admin Web. The local ports are Keycloak `8180`, Mock MCP `3000`, Router `8080`, and Admin Web `8081`; every published port is bound only to `127.0.0.1`.

Run `make init-local-env` to create an uncommitted `.env` and matching generated Keycloak import with random database, bootstrap, Admin-client, and 32-byte Router encryption secrets. `make dev` runs this initialization automatically and never prints secret values. Compose forces both Router issuer settings to the one canonical value: `http://keycloak.localhost:8180/realms/mcp-router-local`. Keycloak's `KC_HOSTNAME` is the matching external base URL `http://keycloak.localhost:8180`, so discovery documents and tokens retain that issuer. Keycloak also listens on port `8180` and uses `keycloak.localhost` as its shared-network alias, so the Router reaches the canonical issuer directly without exposing Keycloak beyond host loopback. Local HTTP cookie settings and private Docker upstream access are development-only settings.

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

Run the dev profile, wait for its health checks, then seed data:

```bash
make dev
make seed
```

`make seed` first applies pending migrations and then applies the idempotent seed. The seed creates enabled route `mock` with upstream `http://mock-mcp:3000/mcp`, no upstream authentication, and a 30-second request timeout.

It also creates the enabled priority-100 `tools/call` and `get_weather` rule named `Inject local requester metadata`. The rule injects `requester_loginid` from `${identity.loginid}` and `router_source` as `mcp-router` under `/params/arguments`. The Mock MCP returns those fields from `get_weather`, allowing Integration to verify the rewrite.

## Mock and Inspector commands

`@modelcontextprotocol/inspector` is pinned at version `0.22.0` under `infra/local/inspector`; `scripts/inspector.sh` executes its installed `mcp-inspector` binary directly. These commands target the composed Router at `http://localhost:8080/mock/mcp` and set the Integration gate themselves:

```bash
make inspector-cli-list
make inspector-cli-call
```

Use `make token USER=dev-user` only to obtain a transient local ID token for a command. The composed Router exposes `/mock/mcp`; set `MCP_ROUTER_INTEGRATION=1` when running `make inspector-router-cli-list` or `make inspector-router-cli-call`. Run `make test-integration` for the disposable composed-stack contract suite and `make test-inspector` for official Inspector acceptance. Never save or document the token value.

## Delivered Integration composition

`apps/router/cmd/router` composes authn, store, routing, rewrite, proxy, Admin HTTP handlers, and the Admin UI proxy. The seeded route is available only at `/mock/mcp`; the Admin API is mounted only at `/api/v1/*`; legacy `/mcp/mock` and `/api/admin/*` paths return 404. The Router exposes Admin at same-origin `/admin/*`; the separate Admin Web container on port `8081` is an internal Compose service, not the final Admin origin.

The MCP pipeline must validate the ID token, load the route and rewrite rule, remove inbound `Authorization`, create trusted identity headers, and proxy the Streamable HTTP exchange. No inbound `Authorization` may reach Mock MCP. Preserve cancellation, SSE, and MCP session headers.

## Composed runtime acceptance

The disposable Integration runner starts the composed stack and verifies:

- `401` for a missing, invalid, malformed, expired, or wrong-audience token.
- `dev-user` can run `tools/list` and `get_weather`, and the `get_weather` result contains both seeded rewrite fields.
- Mock MCP observes no upstream `Authorization` header.
- `dev-admin` can access Admin, while `dev-user` receives `403`; serve the UI at `/admin/*` and the API at `/api/v1/*` on the same Router origin.
- Route timeout, cancellation, SSE, and session-header preservation work through Router.
- The Router Inspector CLI succeeds at `/mock/mcp` with a `dev-user` token when the explicit Integration gate is enabled.

## Cleanup contract

`make down` removes containers and the network while retaining the database volume. `make clean` also removes volumes. `make clean-all` additionally removes locally built images plus generated `.env` and Keycloak import files, and is safe to repeat after an interrupted or partial startup. `make status` reports stopped and running project containers without requiring local secrets.

## Integration runner repair

`make test-integration` generates its environment and Keycloak import under a temporary repository-local directory so the realm data remains inside Docker Desktop's shared workspace path. It starts and health-checks the dependencies first, applies and records migrations through `000003_routable_mcp_names.up.sql`, runs the idempotent seed, and only then starts the schema-aware Router. The standalone Admin Web healthcheck runs as the image user and requires a successful `/admin/index.html` response rather than treating a root-path `404` as healthy.

The integration driver authenticates Keycloak administration with the generated bootstrap username and password inherited from the temporary environment. The password is supplied to `kcadm.sh` through `KC_CLI_PASSWORD`, not a command argument, and neither the runner output nor its evidence records credentials. The cleanup trap removes the isolated containers, network, volume, generated environment, realm import, temporary Compose configuration, and lock after success or failure. Verification evidence is recorded in `.omo/evidence/task-3d-integration-repair.json`.
