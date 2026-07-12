# Security Model

## Trust boundaries

Inbound MCP requests, Admin browser requests, OIDC metadata/JWKS, PostgreSQL content, configured upstream URLs, DNS answers, redirects, and Remote MCP responses are separate trust boundaries. Validation at one boundary does not authorize data from another.

## Header and credential isolation

Before upstream forwarding, remove inbound `Authorization` and all identity headers named `X-MCP-Router-Subject`, `X-MCP-Router-LoginID`, `X-MCP-Router-Groups`, `X-MCP-Router-Issuer`, and `X-MCP-Router-Request-ID`. Generate trusted replacements only after token validation. Groups require an injection-safe serialization with a documented size limit.

Route authentication modes are `none`, `static_bearer`, and `static_headers`. Static secrets are write-only in Admin APIs, never returned to the UI, and encrypted with AES-256-GCM using `MCP_ROUTER_SECRET_KEY`. Ciphertext must be versioned and use a random nonce. Startup rejects invalid key length and known development keys in production.

## SSRF policy

Every upstream HTTP path, including Admin connection tests, uses one shared policy and transport:

1. Accept only `http` and `https`; reject URL userinfo and fragments.
2. Enforce configured domain and CIDR allowlists before dialing.
3. Resolve all addresses and reject unspecified, loopback, link-local, multicast, cloud metadata, and production-private ranges.
4. Recheck the selected IP inside custom `DialContext` to prevent DNS rebinding.
5. Disable redirects by default or limit their count and re-run the complete policy for every target.
6. Bound connect, TLS, response-header, idle, and route request timeouts plus pool sizes.

The local profile may allow Docker private ranges with `ALLOW_PRIVATE_UPSTREAMS=true`; cloud metadata remains blocked in every profile.

## Admin browser security

Admin login uses Authorization Code with PKCE, state, nonce, exact callback matching, and Provider signature validation. Authorization requires configured group membership. Server-side sessions use hashed IDs, idle and absolute expiry, rotation, and secure cookie attributes. State-changing requests require CSRF and same-origin checks.

## Logging and audit

Allowed operational fields include request ID, route slug, HTTP method, MCP method/name, status, duration, upstream status, matched rule count, stable error code, and a policy-approved subject hash. Forbidden data includes tokens, Authorization, cookies, session IDs, upstream credentials, encryption keys, full claims, and full JSON-RPC arguments.

Audit before/after documents are allowlist projections. Redaction occurs before persistence, not only at display time.

## Rewrite data boundary

Rewrite templates receive verified fixed identity values and the configured projection of OIDC claims, not raw token claims. Custom claims are deny-overrides-allow and `OIDC_REWRITE_ALLOW_ALL_CLAIMS=true` is restricted to `MCP_ROUTER_LOCAL_PROFILE=true`. `GET /api/admin/rewrite-context-schema` requires an Admin session and publishes metadata only.

Preview input is Administrator-supplied sample data, not an authenticated MCP principal. The Router projects the sample through the same custom-claim policy before previewing. Preview output and audit records must not be treated as a source for token, cookie, session, full-claim, or full JSON-RPC-argument disclosure. Failed live template expansion stops forwarding; the upstream receives no request.

## Denied endpoint surface

The Router returns 404 for these non-goals unless a future ADR changes the product:

```text
/.well-known/oauth-protected-resource
/.well-known/oauth-authorization-server
/register
/authorize
/token
```
