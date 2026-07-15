# Local Keycloak realm

`mcp-router-local-realm.json` is a template for a deterministic, disposable
development-only realm import for Keycloak 26.3. `make init-local-env` writes
the uncommitted import under `infra/local/generated/keycloak` with a random
confidential client secret shared only with the generated `.env`.

Do not replace or commit the template placeholder. The router requires the
generated value to be nonempty, and the client supports only
Authorization Code with PKCE S256 at
`http://localhost:8080/admin/oidc/callback`.

`mcp-inspector-dev` is public and has Direct Access Grant enabled solely to
obtain local test ID tokens for Inspector or automation. It is not an
interactive browser client and must not be enabled, copied, or deployed in any
non-local environment. `mcp-router-admin` never enables Direct Access Grant.
