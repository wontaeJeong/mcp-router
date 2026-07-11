# ADR 0003: Declarative Request Rewrite Rules

- Status: Accepted
- Date: 2026-07-11

## Context

Administrators need to inject trusted identity metadata into selected JSON-RPC calls. Executable scripts would expand the attack surface, make previews non-deterministic, and complicate resource isolation.

## Decision

Support only declarative `set` and `delete` operations on allowlisted JSON Pointer paths under `/params`. Match by route, exact JSON-RPC method, and exact `params.name`, with null matchers as wildcards. Use a fixed template allowlist and a 2 MiB default body limit. Protect `/jsonrpc`, `/id`, and `/method`. Rewrite requests only; never rewrite responses.

## Consequences

Rules are deterministic, statically validatable, auditable, and safe to preview with the live engine. Complex policy, external lookups, arbitrary scripts, and response transformations remain non-goals.
