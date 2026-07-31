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
`127.0.0.1`, so the local lab is unavailable to other machines. Keycloak listens
on port `8180` and uses `keycloak.localhost` as a shared-network alias, allowing
the Router to use the same externally visible issuer URL without leaving the
Compose network. Before starting
either profile, run `make init-local-env`. It creates an uncommitted `.env` and
matching generated Keycloak import with random local-only secrets. `make dev`
runs that target automatically.

The integrated Router exposes the seeded Mock MCP route at
`http://localhost:8080/mock/mcp`, the Admin UI at same-origin `/admin/`, and
the Admin API at `/api/v1/*`. The standalone Admin Web service on port `8081`
is an internal local service. Earlier public and Admin API route shapes are not
aliases and return 404.
