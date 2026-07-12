# Admin API Integration Handoff

Session B provides PostgreSQL adapters in `apps/router/internal/store`.

- `NewRouteStore(pool, cipher)` returns a store implementing `admin.RouteRepository` and `routing.Resolver`.
- `NewRewriteRuleStore(pool)` implements `admin.RewriteRuleRepository` and `rewrite.Repository`.
- `NewSessionStore(pool)` implements `session.Repository`, including atomic `Rotate`, active lookup, throttled touch, and expiry cleanup.
- `NewAuditStore(pool)` implements `audit.Repository`; `Append` redacts before/after documents before insertion.
- `NewSecretCipherFromBase64(os.Getenv("MCP_ROUTER_SECRET_KEY"))` constructs the AES-256-GCM codec. Route write `UpstreamSecret` is plaintext JSON at the Admin boundary; read models never expose it.

The initial migration now includes `admin_sessions.absolute_expires_at`. Integration must apply the changed unmerged bootstrap migration before composing the session manager.

This branch also adds the required relying-party dependencies in root `go.mod`/`go.sum`: `github.com/coreos/go-oidc/v3` and `golang.org/x/oauth2`. This is the sole shared-file exception needed to implement the Session B OIDC contract.

## HTTP/OIDC Integration

Session B now exposes `admin.NewHTTPHandler(admin.HTTPDependencies) (*admin.HTTPHandler, error)` and `(*admin.HTTPHandler).Router() http.Handler`.

- `OIDC` must be a `*admin.GoOIDCClient` created with `admin.NewGoOIDCClient(ctx, admin.OIDCConfigFromEnv(os.Getenv))`. Required environment variables are `ADMIN_OIDC_ISSUER`, `ADMIN_OIDC_CLIENT_ID`, `ADMIN_OIDC_CLIENT_SECRET`, `ADMIN_OIDC_REDIRECT_URL`, and `ADMIN_ALLOWED_GROUPS`. `ADMIN_GROUPS_CLAIM` and `ADMIN_LOGIN_ID_CLAIM` default to `groups` and `preferred_username`.
- Integration must provide `admin.NewPolicyConnectionTester(sharedUpstreamPolicy, policyAwareProbe)`. The probe must use the Router-core resolver, redirect checks, and dial-time policy-aware transport. An unrestricted `http.Client` is invalid. Integration tests must cover DNS rebinding and redirect-to-private-address denial.
- Integration must provide `admin.NewRewritePreviewer(routeStore, rewriteRuleStore, rewriteEngine)`. The rewrite engine owns rule execution; the adapter only constructs trusted preview input and maps matched rule operations.
- Mount the returned handler at the server root. It owns `/admin/login`, `/admin/oidc/callback`, and `/api/admin/*`; remove the bootstrap placeholders when wiring.

## Session and Environment Wiring

- Construct `session.Manager` with a 30 minute idle timeout, 8 hour absolute TTL, and 5 minute touch interval unless deployment policy supplies stricter values.
- Production uses the zero-value `session.CookieConfig`, which enforces `__Host-mcp-router-admin`, `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, and no `Domain`.
- Local HTTP must explicitly use `session.CookieModeLocalHTTP` with a distinct cookie name such as `mcp-router-admin-local`. Never reuse the production cookie name with `Secure=false`.
- Session D must pass all `ADMIN_OIDC_*`, `ADMIN_ALLOWED_GROUPS`, `ADMIN_GROUPS_CLAIM`, and `ADMIN_LOGIN_ID_CLAIM` variables from `.env` into the Router service in `compose.yaml`.
- Production startup must require HTTPS Admin issuer/redirect URLs, reject insecure Admin cookie settings, reject known development secret keys, and keep private upstream access disabled. The paired HTTP issuer/redirect allowance exists only for the documented local Keycloak profile.
- Successful login redirects to `/admin/`; the integration proxy must serve the Admin Web at that path.

## Rewrite Context Contract

- `admin.HTTPDependencies.RewriteContext` accepts the deployment-owned allow/deny registry through `admin.NewRewriteContext(allowed, denied)`. Integration must pass the Router OIDC `RewriteAllowedClaims` and `RewriteDeniedClaims`; this policy is not persisted or exposed as Admin state.
- `GET /api/admin/rewrite-context-schema` requires the existing Admin session and returns metadata only. It includes fixed template keys and non-denied configured custom `${claims.<dot.path>}` keys, never values or denied keys.
- Preview samples are projected through `RewriteContext` before the shared rewrite engine. Rule writes use `rewrite.ValidateOperation` plus the same context allowlist; `replace_body` is persisted only for an object literal or an exact template that can resolve to one at execution.
- Rule responses now include at most 32 sorted `usedClaims` template keys. The preview adapter returns the engine operation trace directly, preserving execution order.
- The OpenAPI `ConnectionTestResult` is authoritative for `tcpConnected`, `tlsConnected`, and `httpResponded`; the Admin Web owner must regenerate its client from this contract with its Session-C change.
