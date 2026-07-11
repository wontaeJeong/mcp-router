# Declarative Rewrite Engine

## Scope

The engine rewrites request bodies only. It evaluates POST requests with a JSON media type and leaves GET, DELETE, streaming responses, and non-JSON bodies untouched. The default maximum buffered request body is 2 MiB.

Rules match a route plus optional exact JSON-RPC `method` and `params.name`. A null matcher is a wildcard. Enabled rules are sorted by ascending priority and stable rule ID; operations run in that order, so a larger priority value has final precedence.

## Operations

Only `set` and `delete` are valid. Paths use RFC 6901 JSON Pointer escaping.

Allowed targets:

```text
/params
/params/*
/params/_meta
/params/arguments
/params/arguments/*
```

Protected targets:

```text
/jsonrpc
/id
/method
```

The API rejects a rule before persistence if any operation escapes the allowed subtree or targets a protected field.

## Mutation semantics

- A `set` may create missing object parents under `/params`; it never guesses an array shape.
- Existing arrays support only existing non-negative indexes. The `-` append token and sparse indexes are rejected.
- Traversing through a scalar or incompatible container is a type conflict and rejects the rewrite.
- `delete` of a missing member is a no-op; deleting an array member compacts the array according to JSON Patch-style index behavior.
- A request rewrite is atomic. Any operation error leaves the original body unused and returns a sanitized 400-class error.
- After success, the proxy replaces the body reader and recalculates `Content-Length`.

## Templates

Allowed templates are fixed data references:

```text
${identity.sub}
${identity.loginid}
${identity.issuer}
${identity.groups}
${request.id}
${request.route}
${request.request_id}
```

An exact template may preserve its native JSON type; for example, `${identity.groups}` becomes an array and `${request.id}` retains the request ID type. Interpolation inside a larger string is allowed only for scalar templates. Unknown templates and attempts to interpolate groups into a string are rejected.

The engine executes no JavaScript, Lua, jq, shell, regex replacement language, network call, or filesystem access.

## Preview parity

The Admin preview endpoint must call the same parser, validator, matcher, ordering, template expansion, and mutation implementation used by live proxying. Preview returns matched rules, before/after JSON, operation trace, and warnings without persisting request content or identity samples.
