# Architecture

## Purpose

MCP Router is a control plane and data plane for Remote MCP endpoints. The data plane authenticates a pre-issued OIDC ID token, resolves `/mcp/{slug}`, optionally rewrites a JSON-RPC request body, and transparently reverse proxies the HTTP exchange. The control plane provides an OIDC-authenticated Admin API and Web UI backed by PostgreSQL.

## System context

```text
MCP client
  | Authorization: Bearer <id_token>
  v
Router /mcp/{slug}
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
2. Parse `/mcp/{slug}` without adding a path suffix to the stored upstream URL.
3. Extract and validate the bearer ID token through `authn.TokenValidator`.
4. Resolve the route. Missing routes return 404; disabled routes return 503.
5. Parse and validate the upstream URL through the shared `security.UpstreamPolicy`.
6. For eligible JSON requests, load rules and invoke `rewrite.Engine` with the 2 MiB default limit.
7. Remove inbound `Authorization` and regenerate trusted identity/request headers.
8. Inject route-owned upstream credentials after inbound credential removal.
9. Delegate the HTTP exchange to `httputil.ReverseProxy` without response buffering.

## Declarative request rewrites

Rules apply only to JSON request bodies. A rule matches an exact JSON-RPC `method` and exact `params.name`; either matcher may be `null` to match any value. Enabled matching rules run in deterministic `priority ASC, ID ASC` order. A failed operation rejects the whole rewrite, leaves the original request unchanged, and prevents upstream forwarding.

Each operation uses an RFC 6901 JSON Pointer `path`. `set` writes a JSON value and creates missing object parents. `delete` removes an object member when it exists, or removes an array item at a valid index. Both operations require a non-root path and may target any part of the JSON body. Pointer tokens use RFC 6901 `~0` and `~1` escaping. Array `-`, empty indexes, leading-zero indexes, and out-of-range indexes are invalid.

`replace_body` is the only root operation. Its `path` must be `""`; its value must be either an object literal or an exact template that resolves to an object. It replaces the complete JSON-RPC body. The resulting request body must fit the configured maximum, 2 MiB by default, as must the inbound body. Responses are never rewritten.

The Admin API provides `GET /api/admin/rewrite-context-schema` for the fixed identity and request keys plus configured non-denied custom claim keys. It requires an Admin session and returns `entries` containing only `key`, `label`, `type`, and `description`. Rule responses may report sorted, deduplicated template keys in `usedClaims`, capped at 32.

`POST /api/admin/routes/{id}/rewrite-preview` requires the existing state-change protections. It accepts an Administrator-supplied sample identity and JSON object body, projects its custom claims through the same configured allow and deny policy as live OIDC requests, and invokes the shared rewrite engine. Its `before`, `after`, `matchedRules`, and operation trace describe only the supplied sample. Preview never receives a bearer token and does not call an upstream server. An unavailable projected claim produces a sanitized HTTP 422 preview error; an equivalent live request is rejected with HTTP 400 before upstream forwarding.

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
