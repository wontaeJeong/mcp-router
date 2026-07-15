# Router Core Integration Notes

## Composition order

Wire the public MCP handler in this order:

1. Load `authn.Config` with `authn.LoadConfig`.
2. Construct one shared `security.Policy` from the runtime SSRF configuration and pass it to `authn.NewOIDCIDTokenValidator` with `authn.WithHTTPPolicy`.
3. Construct `rewrite.NewEngine` with the Session B rewrite repository.
4. Construct `proxy.NewForwarder` with that policy, the rewrite engine, and a credential provider. The forwarder always uses the policy-owned transport.
5. Construct `routing.NewHandler` with the Session B route resolver and the proxy forwarder.
6. Mount `authn.Middleware(validator)(routingHandler)` on the exact chi pattern `/{mcp_name}/mcp` so malformed or multi-segment paths remain 404 without invoking authentication. Remove the old `/mcp/{slug}` mount without adding an alias.

`authn.Middleware` generates the request ID, removes every inbound
`X-MCP-Router-*` header, validates the bearer ID token, stores the identity in
the request context, and removes inbound `Authorization`. `routing.NewHandler`
then parses exactly `/{mcp_name}/mcp`, validates `mcp_name` against the PRD name
grammar and reserved-name list, resolves the route, rejects missing or
disabled routes, and invokes the proxy.

## Required adapters

The route store must implement:

```go
routing.Resolver.ResolveBySlug(ctx context.Context, slug string) (routing.Route, error)
```

A missing route must wrap or return `routing.ErrRouteNotFound` so the public
handler can distinguish 404 from a store failure.

The rewrite store must implement:

```go
rewrite.Repository.ListEnabledByRouteID(ctx context.Context, routeID string) ([]rewrite.RewriteRule, error)
```

The returned order is not trusted; the engine sorts enabled matching rules by
ascending priority, creation time, and then rule ID.

The proxy intentionally does not decrypt `routing.Route.EncryptedSecret`.
Integration must provide a `proxy.CredentialProvider` that decrypts the route
secret at the outbound boundary and returns either `proxy.Credentials.BearerToken`
or `proxy.Credentials.Headers`. Do not cache plaintext credentials in route
values and do not log provider inputs or outputs.

## SSRF policy

Use the same `*security.Policy` for OIDC discovery/JWKS retrieval, Router
forwarding, and Admin connection tests. `Policy.Transport()` performs dial-time
DNS re-resolution and IP checks. For Admin connection tests use
`Policy.HTTPClient(timeout)` so every redirect is bounded and revalidated.

Map `ALLOW_PRIVATE_UPSTREAMS=true` to
`security.Config.AllowPrivateUpstreams` only in the local profile. Cloud
metadata, loopback, link-local, CGNAT, documentation, benchmark, multicast,
unspecified, and reserved ranges remain blocked. Production leaves this field
false. Optional host and CIDR allowlists map to `AllowedHosts` and
`AllowedCIDRs`.

OIDC issuer URLs require HTTPS except for explicit local forms: localhost,
loopback IPs, or a single-label Docker hostname such as `keycloak`. Local HTTP
discovery and JWKS targets still pass through the shared SSRF policy; the
private-upstream flag does not independently relax issuer URL validation.

## Public error mapping and transport

- route missing: 404
- route disabled: 503
- resolver, credential, policy, invalid URL, or upstream failures: 502
- route deadline: 504
- malformed or invalid rewrite body: 400
- rewrite body over the configured limit: 413
- authentication failure: 401 JSON with
  `WWW-Authenticate: Bearer realm="mcp-router"`

The forwarder replaces `/{mcp_name}/mcp` with the stored upstream path exactly,
combines a stored upstream query with the inbound query, and preserves methods,
request cancellation, response status/headers/trailers, MCP session/protocol
headers, and unbuffered SSE delivery. It never forwards inbound authorization
or inbound Router identity headers. Trusted group values are serialized as a
bounded JSON array in `X-MCP-Router-Groups`.

## Integration tests

The integration branch should add one full HTTP scenario using fake OIDC
discovery/JWKS, an in-memory route/rewrite repository, the real middleware,
router handler, security transport, and a live upstream. Cover:

- a valid bearer token reaching the exact upstream path with rewritten trusted identity;
- an invalid token returning the exact 401 contract without OAuth metadata;
- missing and disabled routes;
- static bearer and static header credential decryption adapters;
- query and MCP session header preservation;
- SSE first-event flushing and client cancellation;
- production-private and redirect-to-private SSRF rejection.

No MCP OAuth discovery, authorization, registration, or token endpoint is
required or permitted by this integration.
