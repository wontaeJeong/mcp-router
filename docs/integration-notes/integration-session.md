# Integration Session Follow-up

`cmd/router` now composes the MCP data plane and the Admin API, and proxies the
Admin Web from the Compose `admin-web` service at same-origin `/admin/` through
the shared SSRF policy. The proxy removes browser cookies and Authorization
before fetching static UI assets; `/admin/login`, `/admin/oidc/callback`, and
`/api/admin/*` remain local Router handlers.

## Required shared-contract updates

1. Session A must extend `authn.isLocalIssuer` to recognize the documented
   `keycloak.localhost` local-lab hostname. The present implementation accepts
   `localhost`, loopback addresses, and single-label Docker names, but rejects
   the exact `http://keycloak.localhost:8180/...` issuer forced by Compose.
2. Session D must pass `MCP_ROUTER_LOCAL_PROFILE=true` to the local Router
   Compose service. Integration rejects `ALLOW_PRIVATE_UPSTREAMS=true` or
   `ADMIN_COOKIE_SECURE=false` unless this explicit local-only profile flag is
   enabled. Production-like configuration must omit that flag.

These changes are needed before the documented local OIDC/Inspector acceptance
checks can start successfully.

## Rewrite Preview Parity (2026-07-12)

`cmd/router` now constructs one Admin `RewriteContext` from the MCP OIDC
rewrite allow/deny configuration and supplies it to the Admin handler. This
keeps Admin preview sample-identity projection and custom-template admission
aligned with the live token projection without introducing a feature-to-command
dependency. A missing projected claim now maps to a sanitized Admin 422 and
the live proxy rejects it before sending an upstream request.
