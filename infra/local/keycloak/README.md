# Local Keycloak realm

`mcp-router-local-realm.json` is a deterministic, disposable development-only
realm import for Keycloak 26.3. It defines only the test users, clients, and
claims needed by the local MCP Router profile; its passwords and confidential
client secret must never be reused outside local development.

Set `ADMIN_OIDC_CLIENT_SECRET` in the uncommitted local `.env` to the
development-only secret configured for `mcp-router-admin` in the import. The
router requires that value to be nonempty, and the client supports only
Authorization Code with PKCE S256 at
`http://localhost:8080/admin/oidc/callback`.

`mcp-inspector-dev` is public and has Direct Access Grant enabled solely to
obtain local test ID tokens for Inspector or automation. It is not an
interactive browser client and must not be enabled, copied, or deployed in any
non-local environment. `mcp-router-admin` never enables Direct Access Grant.
