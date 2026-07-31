# 선언적 재작성 엔진

## 범위

engine은 request body만 재작성합니다. JSON media type의 POST request를 평가하고 GET, DELETE, streaming response 및 non-JSON body는 변경하지 않습니다. 기본 최대 buffered request body는 2 MiB입니다.

rule은 route와 선택적인 정확한 JSON-RPC `method`, `params.name`을 기준으로 match합니다. null matcher는 wildcard입니다. enabled rule은 오름차순 priority, creation time, stable rule ID로 정렬되고 해당 순서로 operation이 실행되므로 더 큰 priority 값이 최종 우선권을 가집니다.

## Operation

유효한 operation은 `set`, `delete`, `replace_body`입니다. path는 `~`에 `~0`, `/`에 `~1`을 사용하는 RFC 6901 JSON Pointer escaping을 사용합니다.

`set`과 `delete`는 non-root pointer가 필요하며 JSON-RPC envelope field와 custom top-level field를 포함한 JSON request body의 모든 field를 대상으로 할 수 있습니다. `replace_body`는 유일한 root operation입니다. `path`는 `""`여야 하고 value는 object literal 또는 object로 해석되는 exact template이어야 하며 rule의 유일한 operation이어야 합니다. 이 operation은 완전한 JSON-RPC body를 교체합니다. 하나의 rule 안에서 앞선 operation이 delete한 path의 strict descendant를 뒤의 operation이 변경할 수 없습니다. engine은 이러한 conflict, unknown operation, root `set` 또는 `delete`, non-root `replace_body`, 누락된 required value, invalid pointer를 persistence 전에 거부합니다.

## Mutation semantics

- `set`은 모든 non-root pointer에서 없는 object parent를 만들 수 있지만 array shape를 추측하지는 않습니다.
- 기존 array는 존재하는 음수가 아닌 index만 지원합니다. `-` append token과 sparse index는 거부됩니다.
- scalar 또는 호환되지 않는 container를 통과하면 type conflict가 발생하고 재작성이 거부됩니다.
- 없는 member의 `delete`는 no-op입니다. array member 삭제는 JSON Patch-style index behavior에 따라 array를 compact합니다.
- request rewrite는 atomic합니다. operation error가 발생하면 원래 body는 사용하지 않고 sanitized 400-class error를 반환합니다.
- input 및 최종 serialized body는 모두 configured limit에 맞아야 합니다. 너무 큰 body는 HTTP 413을 반환하고, 다른 rewrite failure는 HTTP 400과 `invalid request body`를 반환하며 업스트림 요청은 발생하지 않습니다.
- 성공 후 proxy는 body reader를 교체하고 `Content-Length`를 다시 계산합니다.

engine은 내부적으로 malformed JSON, invalid rule, invalid path, invalid template, invalid array index, mutation conflict, oversized body를 분류합니다. input request body와 해석된 `replace_body` result에는 JSON object만 허용합니다.

## Template

허용된 fixed template은 다음과 같습니다.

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

custom template은 `${claims.<dot.path>}`를 사용하며 검증된 projected claim set에서만 해석됩니다. 정확히 하나의 template은 native JSON type을 보존합니다. 더 큰 string 내부의 interpolation은 string, number, boolean을 text로 변환하고 array와 object는 JSON text로 encode합니다. unknown, malformed, missing, `null` template은 거부됩니다. template expansion은 `set` value와 object `replace_body` value 내부에 재귀적으로 적용됩니다.

engine은 JavaScript, Lua, jq, shell, regex replacement language, network call 또는 filesystem access를 실행하지 않습니다.

## Preview 동등성

Admin preview endpoint는 live proxying과 동일한 parser, validator, matcher, ordering, template expansion 및 mutation implementation을 호출해야 합니다. 성공한 Preview는 request content나 identity sample을 persistence하지 않고 matched rule, before/after JSON, operation trace, used claim, warning 및 빈 errors list를 반환합니다. 치명적인 validation 또는 mutation error는 partial Preview result 대신 sanitized HTTP 422 response로 유지됩니다.
