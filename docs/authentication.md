# Authentication

## MCP client authentication

The current mode is **OIDC ID Token Bearer Mode** or **Pre-Authenticated MCP Mode**. The client obtains an `id_token` outside the Router and sends:

```http
Authorization: Bearer <id_token>
```

`TokenValidator` separates the request pipeline from token format. The initial `OIDCIDTokenValidator` validates:

- exact issuer equality against configured issuer;
- OIDC Discovery metadata and cached JWKS with refresh on unknown key rotation;
- signature and an explicit algorithm allowlist;
- `exp`, `nbf`, `iat`, configured clock skew, and maximum token age;
- at least one configured audience and `azp` when required by multi-audience semantics;
- required `sub` plus configurable login ID and groups claims.

Validation failures return 401 with `WWW-Authenticate: Bearer realm="mcp-router"`. Responses do not advertise protected resource metadata.

The inbound `Authorization` header is deleted before proxying. The Router also deletes inbound subject, login ID, groups, issuer, and request ID headers before regenerating them from trusted state.

## Admin authentication

Admin login uses the external Provider's Authorization Code Flow with PKCE S256. It requires:

- cryptographically random state, nonce, and PKCE verifier;
- exact configured callback URL matching;
- state and nonce verification before session creation;
- normal issuer, signature, audience, and expiry validation;
- configured Admin group or role membership;
- session rotation after successful authentication and privilege changes.

Production uses the host-only cookie `__Host-mcp-router-admin` with `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, and no `Domain`. Local HTTP must use a distinct explicitly configured cookie name with `Secure=false`; production startup rejects that setting.

Admin sessions are server-side. The browser stores only an opaque session ID, PostgreSQL stores only its hash, and mutations require a synchronizer CSRF token plus Origin/Referer checks. Logout invalidates the server-side session and expires the cookie.

## Separation rules

- An Admin session cookie never authenticates `/{mcp_name}/mcp`.
- An MCP bearer token never becomes an Admin session.
- Tokens, cookies, session IDs, Authorization headers, full claims, and OIDC client secrets never enter logs or audit data.
- No local username/password path exists in production. Local development uses Keycloak test identities.

## Future access tokens

An `OAuthAccessTokenValidator` may later implement the same `TokenValidator` interface. That migration does not authorize adding OAuth endpoints to this Router; discovery and token issuance remain external concerns unless a future ADR explicitly changes the product boundary.
