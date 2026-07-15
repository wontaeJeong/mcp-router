# ADR 0001: OIDC ID Token Bearer Mode

- Status: Accepted
- Date: 2026-07-11

## Context

Clients already authenticate with an external OIDC Provider and can obtain an ID token. Building a complete MCP OAuth Authorization Server would add discovery, registration, consent, authorization, token, refresh, and lifecycle responsibilities outside the initial product goal.

## Decision

Accept `Authorization: Bearer <id_token>` on `/{mcp_name}/mcp` and validate it using exact issuer OIDC Discovery/JWKS policy. Isolate validation behind `TokenValidator`. Name the mode OIDC ID Token Bearer Mode or Pre-Authenticated MCP Mode.

Do not expose OAuth protected-resource metadata, authorization-server metadata, registration, authorization, or token endpoints.

## Consequences

Clients obtain tokens out of band and configure the Router endpoint manually. The Router must clearly avoid implying standards-compliant MCP OAuth negotiation. A future access-token validator can replace the implementation behind the same interface without changing proxy semantics.
