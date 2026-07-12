# MVP Integration Assessment

This assessment records the repository state before the final integration
changes. It is based on the checked-in implementation and local-lab handoff
notes, not on planned features.

| Area | Current implementation | Works now? | Problem | MVP need | Action |
|---|---|---:|---|---|---|
| MCP data-plane URL | Router mounts `/mcp/{slug}` | No | It conflicts with the required `/{mcp_name}/mcp` public contract and every local Inspector command uses the old path. | Required | FIX |
| Admin API URL | Admin handler and web client use `/api/admin/*` | No | It conflicts with the required stable `/api/v1/*` contract. | Required | FIX |
| Route identifier | Storage and API use `slug` | Partly | The public name lacks reserved-name validation and the terminology differs from the requested `mcp_name`. | Required | FIX |
| OIDC ID-token validation | OIDC discovery, JWKS, issuer, audience, signature, and time validation are composed in the Router | Not yet locally proven | Local Keycloak hostname/profile fixes are present but require clean-stack validation. | Required | KEEP |
| Proxy boundary | `httputil.ReverseProxy` forwarder strips credentials and rewrites JSON POSTs | Not yet locally proven | Integration tests and commands still target the old URL; GET/DELETE/SSE must be exercised through the final route. | Required | FIX |
| Rewrite engine | Deterministic `set`/`delete` rules with method/name matching and protected paths | Partly | Documentation uses obsolete request template aliases and ordering does not document the required created-at tie-breaker. | Required | FIX |
| SSRF policy | Shared policy is used by proxy, OIDC, and Admin connection tests | Partly | The production/local profile split needs end-to-end verification, not further generalization. | Required | KEEP |
| Admin OIDC and sessions | Authorization Code + PKCE, state, nonce, group checks, sessions, and CSRF are implemented | Not yet locally proven | Login surface must be tested via the same-origin Admin UI after endpoint conversion. | Required | FIX |
| Secret handling and audit | Write-only encrypted route secrets and redacted audit persistence exist | Unit-covered | API names and documentation are out of date; no evidence supports removing this security boundary. | Required | KEEP |
| PostgreSQL migrations and seed | One idempotent migration and seed create the mock route/rule | Not yet locally proven | Startup does not presently perform migration and seed as part of `make dev`. | Required | FIX |
| Local Compose topology | PostgreSQL, Keycloak, Mock MCP, Router, and Admin Web are configured | Partly | `make dev` attaches to logs, does not wait, migrate, seed, or print final endpoints. Admin is independently exposed on 8081 although Router is intended to serve it same-origin. | Required | FIX |
| Local commands | Bootstrap, migration, seed, token, and Inspector scripts exist | No | Missing `status` and `clean-all`; Inspector defaults to the mock service and Router CLI commands use old, guarded paths. | Required | FIX |
| Mock MCP | Streamable HTTP server records rewritten requester fields and authorization presence | Not yet locally proven | Its observed output must be checked through the Router, not only directly. | Required | FIX |
| Admin Web | React UI provides route/rule/audit surfaces | Not yet locally proven | It is coupled to obsolete `/api/admin` endpoint names. | Required | FIX |
| Metrics | No dedicated metrics backend is present | N/A | `/metrics` is not an MVP dependency and should remain unadvertised until implemented. | Not required | DEFER |
| Advanced policy and OAuth | No OAuth server, arbitrary expressions, response rewrite, Redis, or queue are implemented | Yes | These are intentionally absent and must stay outside the MVP. | Not required | DEFER |
| README and local docs | Documentation still describes the bootstrap and old URLs | No | New developers cannot follow the requested five-minute flow accurately. | Required | FIX |

## Integration decisions

1. Use `mcp_name` for the URL-safe, unique route identifier and
   `display_name` for human-visible text. Existing database column names may
   remain internal implementation details only where changing them would
   require a destructive migration.
2. Expose one data-plane path only: `/{mcp_name}/mcp` for GET, POST, and
   DELETE. Do not retain an unshipped compatibility path.
3. Expose one Admin API prefix only: `/api/v1`. Keep OIDC browser endpoints
   at `/admin/login` and `/admin/oidc/callback`, and serve the Admin UI at
   `/admin`.
4. Keep the existing concrete storage and security implementations unless a
   verified defect requires change. The observed risk is contract wiring and
   local usability, not an excess of libraries or a need for a rewrite.
5. Treat local Keycloak passwords, the client secret, and issued tokens as
   ephemeral development fixtures. They must not enter command output, docs,
   logs, or audit records.
