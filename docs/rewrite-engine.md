# Declarative Rewrite Engine

## Scope

The engine rewrites request bodies only. It evaluates POST requests with a JSON media type and leaves GET, DELETE, streaming responses, and non-JSON bodies untouched. The default maximum buffered request body is 2 MiB.

Rules match a route plus optional exact JSON-RPC `method` and `params.name`. A null matcher is a wildcard. Enabled rules are sorted by ascending priority, creation time, and stable rule ID; operations run in that order, so a larger priority value has final precedence.

## Operations

`set`, `delete`, and `replace_body` are valid. Paths use RFC 6901 JSON Pointer escaping, including `~0` for `~` and `~1` for `/`.

`set` and `delete` require a non-root pointer and may target any field in the JSON request body, including JSON-RPC envelope fields and custom top-level fields. `replace_body` is the sole root operation: its `path` must be `""`, its value must be an object literal or an exact template that resolves to an object, and it must be the rule's only operation. It replaces the complete JSON-RPC body. Within one rule, an operation cannot mutate a strict descendant of a path deleted by an earlier operation. The engine rejects these conflicts, an unknown operation, a root `set` or `delete`, a non-root `replace_body`, a missing required value, or an invalid pointer before persistence.

## Mutation semantics

- A `set` may create missing object parents at any non-root pointer; it never guesses an array shape.
- Existing arrays support only existing non-negative indexes. The `-` append token and sparse indexes are rejected.
- Traversing through a scalar or incompatible container is a type conflict and rejects the rewrite.
- `delete` of a missing member is a no-op; deleting an array member compacts the array according to JSON Patch-style index behavior.
- A request rewrite is atomic. Any operation error leaves the original body unused and returns a sanitized 400-class error.
- The input and final serialized body must both fit the configured limit. A too-large body returns HTTP 413; other rewrite failures return HTTP 400 with `invalid request body`, and no upstream request is made.
- After success, the proxy replaces the body reader and recalculates `Content-Length`.

The engine classifies malformed JSON, invalid rules, invalid paths, invalid templates, invalid array indexes, mutation conflicts, and oversized bodies internally. It accepts only a JSON object as the input request body and as a resolved `replace_body` result.

## Templates

Allowed fixed templates are:

```text
${identity.sub}
${identity.loginid}
${identity.issuer}
${identity.audience}
${identity.username}
${identity.email}
${identity.groups}
${identity.roles}
${request.id}
${request.route}
${request.request_id}
```

Custom templates use `${claims.<dot.path>}` and resolve only from the verified projected claim set. An exact template preserves its native JSON type. Interpolation inside a larger string converts strings, numbers, and booleans to text, and encodes arrays and objects as JSON text. Unknown, malformed, missing, or `null` templates are rejected. Template expansion applies recursively within `set` values and object `replace_body` values.

The engine executes no JavaScript, Lua, jq, shell, regex replacement language, network call, or filesystem access.

## Preview parity

The Admin preview endpoint must call the same parser, validator, matcher, ordering, template expansion, and mutation implementation used by live proxying. A successful Preview returns matched rules, before/after JSON, operation trace, used claims, warnings, and an empty errors list without persisting request content or identity samples. Fatal validation or mutation errors remain sanitized HTTP 422 responses rather than partial Preview results.
