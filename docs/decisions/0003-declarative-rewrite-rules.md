# ADR 0003: Declarative Request Rewrite Rules

- Status: Accepted, amended
- Date: 2026-07-11

## Context

Administrators need to inject trusted identity metadata into selected JSON-RPC calls. Executable scripts would expand the attack surface, make previews non-deterministic, and complicate resource isolation.

## Decision

Support declarative `set`, `delete`, and `replace_body` operations. `set` and `delete` use non-root RFC 6901 JSON Pointer paths across the JSON request body. `replace_body` uses the root path `""` and accepts only an object literal or an exact template that resolves to an object. Match by route, exact JSON-RPC method, and exact `params.name`, with null matchers as wildcards. Use fixed identity/request templates plus configured projected custom-claim templates, a 2 MiB default body limit, and atomic failure behavior. Rewrite requests only; never rewrite responses.

## Decision history

The original accepted text limited mutation to `/params` and protected JSON-RPC envelope fields. The delivered implementation was expanded to full-body RFC 6901 mutation and object-only root replacement, with corresponding validation and E2E coverage. This amendment records that delivered contract rather than retaining a stale restriction.

## Consequences

Rules are deterministic, statically validatable, auditable, and safe to preview with the live engine. Complex policy, external lookups, arbitrary scripts, and response transformations remain non-goals. See `docs/rewrite-engine.md` for the current path, template, type, and error behavior.
