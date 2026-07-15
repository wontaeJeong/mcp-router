# Integration Session Follow-up

`cmd/router` now composes the MCP data plane and the Admin API, and proxies the
Admin Web from the Compose `admin-web` service at same-origin `/admin/` through
the shared SSRF policy. The proxy removes browser cookies and Authorization
before fetching static UI assets; `/admin/login`, `/admin/oidc/callback`, and
`/api/v1/*` remain local Router handlers. Legacy `/api/admin/*` paths return
404 without entering an Admin handler.

## Resolved shared-contract updates

1. `authn.isLocalIssuer` recognizes the documented `keycloak.localhost`
   local-lab hostname used by the canonical
   `http://keycloak.localhost:8180/realms/mcp-router-local` issuer.
2. The local Router Compose service passes `MCP_ROUTER_LOCAL_PROFILE=true`,
   allowing the local-only `ALLOW_PRIVATE_UPSTREAMS=true` and
   `ADMIN_COOKIE_SECURE=false` settings. Production-like configuration omits
   that flag.

The composed runtime and disposable integration runner exercise these settings
with the PRD-only `/mock/mcp`, `/api/v1/*`, and same-origin `/admin/*` mounts.

## Production Proxy Boundaries (2026-07-16)

- The same-origin Admin Web proxy uses a dedicated exact-host transport policy
  that permits its internal private service address. The MCP data plane and
  Admin connection tests continue using the shared upstream policy, so
  `ALLOW_PRIVATE_UPSTREAMS=false` remains effective in production.
- `MCP_ROUTER_TRUSTED_PROXY_CIDRS` is a comma-separated deployment boundary for
  Admin callback scheme reconstruction. The Router honors one exact
  `X-Forwarded-Proto: http|https` value only when the immediate peer address is
  in those CIDRs. An empty value trusts no proxy; deployment overlays must set
  only their ingress-controller source CIDRs and must not use a public catch-all.
- The Admin Web proxy removes browser credentials and every inbound
  `X-MCP-Router-*` header before forwarding. Non-local startup rejects the
  repository-known development encryption key without including key material
  in the error.

## Rewrite Preview Parity (2026-07-12)

`cmd/router` now constructs one Admin `RewriteContext` from the MCP OIDC
rewrite allow/deny configuration and supplies it to the Admin handler. This
keeps Admin preview sample-identity projection and custom-template admission
aligned with the live token projection without introducing a feature-to-command
dependency. A missing projected claim now maps to a sanitized Admin 422 and
the live proxy rejects it before sending an upstream request.
