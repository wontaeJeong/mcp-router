# ADR 0002: Transparent HTTP Proxy for MCP

- Status: Accepted
- Date: 2026-07-11

## Context

Streamable HTTP and SSE already define transport, session, cancellation, content negotiation, and response semantics. Reimplementing MCP transport in the Router would create protocol drift and buffering risk.

## Decision

Use `net/http`, `chi`, and `httputil.ReverseProxy`. Route every method on `/{mcp_name}/mcp` directly to the stored upstream URL. Preserve request context, query, methods, MCP/session headers, statuses, response headers, trailers, chunking, and SSE flushing. Remove inbound credentials and inject only Router-trusted identity and configured upstream authentication.

## Consequences

The Router needs focused tests for streaming, cancellation, GET/POST/DELETE, session headers, and upstream timeouts. It does not create per-tool HTTP paths or interpret MCP responses.
