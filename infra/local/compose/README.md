# Local Compose topology

Session D owns the local topology in the repository-root `compose.yaml`. The
development profile builds the Router, Admin Web, and Mock MCP from this
checkout:

```bash
make dev
```

The production-like command uses `infra/local/compose/production-like.yaml` to
reset those three local build definitions and supply required, user-provided
image references. Set
`LOCAL_ROUTER_IMAGE`, `LOCAL_ADMIN_WEB_IMAGE`, and
`LOCAL_MOCK_MCP_IMAGE` to images already available to Docker, then run:

```bash
make production-like
```

It neither builds nor pulls those images (`--pull never`); it does not invent
or publish registry image names. PostgreSQL and Keycloak retain the base
topology. `dev` is the normal disposable lab, while `production-like` verifies
the same endpoints, restart policy, and health-gated startup order against
prebuilt application images without claiming a deployable production image.

The fixed host endpoints are mock MCP at `http://localhost:3000`, Keycloak at
`http://keycloak.localhost:8180`, Router at `http://localhost:8080`, and the
standalone Admin Web at `http://localhost:8081/admin/`. Keycloak discovery,
token issuance, and both Router OIDC settings use exactly
`http://keycloak.localhost:8180/realms/mcp-router-local`; do not substitute a
container hostname or `localhost` for that issuer. All published ports bind to
`127.0.0.1`, so the local lab is unavailable to other machines. The Router maps
`keycloak.localhost` to Docker's `host-gateway`, allowing it to use the same
externally visible issuer URL from inside the Compose network. Before starting
either profile, copy `.env.example` to an uncommitted `.env` and set nonempty
`MCP_ROUTER_SECRET_KEY` and `ADMIN_OIDC_CLIENT_SECRET`; the latter must match
the local Keycloak realm import.

`/mcp/mock` and same-origin `/admin` on the Router remain Integration-owned.
`cmd/router` is still bootstrap-only, so this topology does not claim that
either endpoint is functional or wired to the mock service/Admin Web yet.
