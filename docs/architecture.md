# Architecture

## Purpose

MCP Router is a control plane and data plane for Remote MCP endpoints. The data plane authenticates a pre-issued OIDC ID token, resolves `/{mcp_name}/mcp`, optionally rewrites a JSON-RPC request body, and transparently reverse proxies the HTTP exchange. The control plane provides an OIDC-authenticated Admin API and Web UI backed by PostgreSQL.

## System context

```text
MCP client
  | Authorization: Bearer <id_token>
  v
Router /{mcp_name}/mcp
  | request id -> header scrub -> token validation -> route lookup
  | -> SSRF policy -> request rewrite -> trusted headers -> upstream auth
  v
Remote MCP Streamable HTTP server

Administrator -> external OIDC Provider -> Admin session cookie
              -> Admin Web -> Admin API -> PostgreSQL
```

The Router is not an MCP Authorization Server and does not implement MCP OAuth discovery or token issuance.

## Request pipeline

The integration composition root wires this exact order:

1. Generate a request ID and remove every inbound `X-MCP-Router-*` identity header.
2. Parse `/{mcp_name}/mcp` without adding a path suffix to the stored upstream URL.
3. Extract and validate the bearer ID token through `authn.TokenValidator`.
4. Resolve the route. Missing routes return 404; disabled routes return 503.
5. Parse and validate the upstream URL through the shared `security.UpstreamPolicy`.
6. For eligible JSON requests, load rules and invoke `rewrite.Engine` with the 2 MiB default limit.
7. Remove inbound `Authorization` and regenerate trusted identity/request headers.
8. Inject route-owned upstream credentials after inbound credential removal.
9. Delegate the HTTP exchange to `httputil.ReverseProxy` without response buffering.

## Package contracts

- `identity`: trusted principal produced by token validation. Claims are heterogeneous boundary data and are never logged wholesale.
- `authn`: `TokenValidator`; the initial implementation is `OIDCIDTokenValidator`.
- `routing`: route value, upstream auth mode, and slug resolver read contract.
- `rewrite`: declarative rule types, repository read contract, and engine request/result.
- `security`: one SSRF policy shared by proxying and Admin connection tests.
- `proxy`: transparent forwarding boundary.
- `admin`: Admin use-case repository contracts and HTTP handlers.
- `session`: server-side Admin session value and repository contract.
- `audit`: redacted audit event and append contract.
- `store`: PostgreSQL adapters implemented with `pgx`.
- `cmd/router`: integration-only composition root.

Dependency flow points toward contracts. `cmd/router` may import every internal package. Feature packages must not import `cmd/router`, and Admin Web consumes OpenAPI rather than Go internals.

## HTTP transparency contract

The proxy preserves method, query string, request context and cancellation, `Accept`, `Content-Type`, status, trailers, chunking, SSE flush behavior, and MCP headers including `Mcp-Session-Id`, `MCP-Protocol-Version`, and `Last-Event-ID`. It supports GET, POST, and DELETE on the same public URL. It does not create `/tools/list` or `/tools/call` HTTP paths because those are JSON-RPC methods.

## Data ownership

- PostgreSQL is authoritative for routes, rules, Admin sessions, and audit events.
- Session cookies contain an opaque random ID; only its cryptographic hash is stored.
- Upstream secret plaintext exists only at an API boundary and during outbound credential construction. PostgreSQL stores versioned AES-256-GCM ciphertext.
- Optimistic writes use the `version` field and fail with 409 on stale versions.

## Explicit non-goals

- MCP OAuth Authorization Server behavior, discovery, dynamic registration, authorization, or token endpoints.
- Response body rewriting or MCP protocol reimplementation.
- Arbitrary JavaScript, Lua, jq, or user-provided executable expressions.
- Local production username/password authentication.
- Kubernetes, queues, Redis, multi-region high availability, or tool-level policy in the bootstrap.
