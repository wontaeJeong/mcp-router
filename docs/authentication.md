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

## OIDC claim projection for rewrites

Rewrite rules can read only the verified identity aliases and a projection of verified ID-token claims. Projection happens after token signature, issuer, audience, time, algorithm, subject, and login ID validation. The Router does not retain or expose the raw token claim set for rewriting.

Configure the custom-claim projection with these comma-separated environment values:

- `OIDC_REWRITE_ALLOWED_CLAIMS` is the explicit allowlist. The default is no custom claims.
- `OIDC_REWRITE_DENIED_CLAIMS` adds paths that must not be projected. Deny paths take precedence over allowed paths, including an ancestor or descendant conflict.
- `OIDC_REWRITE_ALLOW_ALL_CLAIMS=true` permits every non-denied claim only when `MCP_ROUTER_LOCAL_PROFILE=true`. Startup rejects it in every non-local profile.

Claim paths use dot syntax. Each segment must start with a letter or `_`; later characters may also be digits or `-`. For example, `profile.department` is valid. Empty segments and JSON Pointer syntax are not valid claim paths. Missing and `null` values are unavailable. Projected objects and arrays are copied before template expansion.

Templates use `${...}`. A value made of exactly one template preserves the source JSON type. A template embedded in a longer string is converted to text: strings, numbers, and booleans use their text form, while arrays and objects use JSON text. The fixed keys are `${identity.sub}`, `${identity.issuer}`, `${identity.audience}`, `${identity.loginid}`, `${identity.username}`, `${identity.email}`, `${identity.groups}`, `${identity.roles}`, `${request.id}`, `${request.route}`, and `${request.request_id}`. A custom claim uses `${claims.<dot.path>}` and must resolve from the configured projection.

Unknown keys, malformed template syntax, unavailable claims, and attempts to interpolate a missing or `null` claim are invalid templates. The public proxy responds with HTTP 400 and the sanitized body `invalid request body`; it does not send the request upstream.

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
- Claim projection configuration and the rewrite-context schema are metadata, not a claim-value API. The schema endpoint never returns claims, tokens, or full policy values.
- No local username/password path exists in production. Local development uses Keycloak test identities.

## Future access tokens

An `OAuthAccessTokenValidator` may later implement the same `TokenValidator` interface. That migration does not authorize adding OAuth endpoints to this Router; discovery and token issuance remain external concerns unless a future ADR explicitly changes the product boundary.
