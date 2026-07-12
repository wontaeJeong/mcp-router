# 선언적 재작성 엔진

## 범위

engine은 request body만 재작성합니다. JSON media type의 POST request를 평가하고 GET, DELETE, streaming response 및 non-JSON body는 변경하지 않습니다. 기본 최대 buffered request body는 2 MiB입니다.

rule은 route와 선택적인 정확한 JSON-RPC `method`, `params.name`을 기준으로 match합니다. null matcher는 wildcard입니다. enabled rule은 오름차순 priority와 stable rule ID로 정렬되고 해당 순서로 operation이 실행되므로 더 큰 priority 값이 최종 우선권을 가집니다.

## Operation

유효한 operation은 `set`과 `delete`뿐입니다. path는 RFC 6901 JSON Pointer escaping을 사용합니다.

허용된 target:

```text
/params
/params/*
/params/_meta
/params/arguments
/params/arguments/*
```

보호된 target:

```text
/jsonrpc
/id
/method
```

operation이 허용된 subtree를 벗어나거나 protected field를 대상으로 하면 API는 persistence 전에 rule을 거부합니다.

## Mutation semantics

- `set`은 `/params` 아래에 없는 object parent를 만들 수 있지만 array shape를 추측하지는 않습니다.
- 기존 array는 존재하는 음수가 아닌 index만 지원합니다. `-` append token과 sparse index는 거부됩니다.
- scalar 또는 호환되지 않는 container를 통과하면 type conflict가 발생하고 재작성이 거부됩니다.
- 없는 member의 `delete`는 no-op입니다. array member 삭제는 JSON Patch-style index behavior에 따라 array를 compact합니다.
- request rewrite는 atomic합니다. operation error가 발생하면 원래 body는 사용하지 않고 sanitized 400-class error를 반환합니다.
- 성공 후 proxy는 body reader를 교체하고 `Content-Length`를 다시 계산합니다.

## Template

허용된 template은 고정 data reference입니다.

```text
${identity.sub}
${identity.loginid}
${identity.issuer}
${identity.groups}
${request.id}
${request.route}
${request.request_id}
```

정확히 하나의 template은 native JSON type을 보존할 수 있습니다. 예를 들어 `${identity.groups}`는 array가 되고 `${request.id}`는 request ID type을 유지합니다. 더 큰 string 내부의 interpolation은 scalar template에만 허용됩니다. unknown template과 groups를 string에 interpolate하려는 시도는 거부됩니다.

engine은 JavaScript, Lua, jq, shell, regex replacement language, network call 또는 filesystem access를 실행하지 않습니다.

## Preview 동등성

Admin preview endpoint는 live proxying과 동일한 parser, validator, matcher, ordering, template expansion 및 mutation implementation을 호출해야 합니다. preview는 request content나 identity sample을 persistence하지 않고 matched rule, before/after JSON, operation trace 및 warning을 반환합니다.
