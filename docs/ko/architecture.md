# 아키텍처

## 목적

MCP Router는 Remote MCP endpoint의 control plane과 data plane입니다. data plane은 사전 발급된 OIDC ID token을 인증하고, `/mcp/{slug}`를 해석하며, 선택적으로 JSON-RPC 요청 본문을 재작성하고, HTTP 교환을 투명하게 reverse proxy합니다. control plane은 PostgreSQL을 기반으로 하는 OIDC 인증 Admin API 및 Web UI를 제공합니다.

## 시스템 컨텍스트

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

Router는 MCP Authorization Server가 아니며 MCP OAuth discovery나 token issuance를 구현하지 않습니다.

## 요청 파이프라인

통합 composition root는 정확히 다음 순서를 연결합니다.

1. request ID를 생성하고 인바운드 `X-MCP-Router-*` identity header를 모두 제거합니다.
2. 저장된 업스트림 URL에 path suffix를 추가하지 않고 `/mcp/{slug}`를 파싱합니다.
3. `authn.TokenValidator`로 bearer ID token을 추출하고 검증합니다.
4. route를 해석합니다. 누락된 route는 404를, 비활성 route는 503을 반환합니다.
5. 공유 `security.UpstreamPolicy`로 업스트림 URL을 파싱하고 검증합니다.
6. 적격 JSON 요청에서는 rule을 로드하고 기본 2 MiB 제한으로 `rewrite.Engine`을 호출합니다.
7. 인바운드 `Authorization`을 제거하고 신뢰된 identity/request header를 다시 생성합니다.
8. 인바운드 credential을 제거한 뒤 route 소유의 업스트림 credential을 주입합니다.
9. 응답을 버퍼링하지 않고 HTTP 교환을 `httputil.ReverseProxy`에 위임합니다.

## 선언적 요청 재작성

rule은 JSON 요청 본문에만 적용됩니다. rule은 정확한 JSON-RPC `method`와 정확한 `params.name`으로 일치하며, 어느 matcher든 `null`이면 모든 value와 일치합니다. enabled matching rule은 결정적인 `priority ASC, ID ASC` 순서로 실행됩니다. operation 하나라도 실패하면 전체 재작성이 거부되고 원본 요청은 바뀌지 않으며 업스트림 forwarding이 일어나지 않습니다.

각 operation은 RFC 6901 JSON Pointer `path`를 사용합니다. `set`은 JSON value를 쓰고 누락된 object parent를 만듭니다. `delete`는 존재하는 object member를 제거하거나 valid index의 array item을 제거합니다. 두 operation 모두 non-root path가 필요하며 JSON body의 모든 부분을 대상으로 할 수 있습니다. Pointer token은 RFC 6901 `~0`와 `~1` escaping을 사용합니다. array `-`, empty index, leading-zero index 및 out-of-range index는 유효하지 않습니다.

`replace_body`는 유일한 root operation입니다. `path`는 `""`여야 하며 value는 object literal 또는 object로 해석되는 exact template이어야 합니다. 이 operation은 완전한 JSON-RPC body를 교체합니다. 결과 요청 본문은 configured maximum에 맞아야 하며 기본값은 2 MiB이고 인바운드 본문에도 적용됩니다. response는 재작성하지 않습니다.

Admin API는 fixed identity 및 request key와 configured non-denied custom claim key를 위해 `GET /api/admin/rewrite-context-schema`를 제공합니다. 이 endpoint는 Admin session이 필요하며 `key`, `label`, `type`, `description`만 포함하는 `entries`를 반환합니다. rule response는 정렬되고 deduplicate된 template key를 최대 32개까지 `usedClaims`로 보고할 수 있습니다.

`POST /api/admin/routes/{id}/rewrite-preview`는 기존 state-change protection이 필요합니다. 이 endpoint는 Administrator가 제공한 sample identity와 JSON object body를 받고, live OIDC request와 동일한 configured allow 및 deny policy로 custom claim을 projection한 뒤 shared rewrite engine을 호출합니다. `before`, `after`, `matchedRules`, operation trace는 제공된 sample만 설명합니다. preview는 bearer token을 받지 않고 upstream server를 호출하지 않습니다. 사용할 수 없는 projected claim은 sanitized HTTP 422 preview error를 만들고, 같은 live request는 upstream forwarding 전에 HTTP 400으로 거부됩니다.

## 패키지 계약

- `identity`: token validation이 만든 신뢰된 principal입니다. claims는 이질적인 boundary data이며 원문 전체를 로그에 남기지 않습니다.
- `authn`: `TokenValidator`; 초기 구현은 `OIDCIDTokenValidator`입니다.
- `routing`: route 값, upstream auth mode 및 slug resolver read contract입니다.
- `rewrite`: 선언적 rule type, repository read contract 및 engine request/result입니다.
- `security`: proxy와 Admin connection test가 공유하는 하나의 SSRF policy입니다.
- `proxy`: 투명한 forwarding boundary입니다.
- `admin`: Admin use-case repository contract 및 HTTP handler입니다.
- `session`: 서버 측 Admin session value 및 repository contract입니다.
- `audit`: redacted audit event 및 append contract입니다.
- `store`: `pgx`로 구현한 PostgreSQL adapter입니다.
- `cmd/router`: 통합 전용 composition root입니다.

의존성은 contract를 향합니다. `cmd/router`는 모든 internal package를 import할 수 있습니다. feature package는 `cmd/router`를 import해서는 안 되며 Admin Web은 Go internal 대신 OpenAPI를 소비합니다.

## HTTP 투명성 계약

proxy는 method, query string, request context와 cancellation, `Accept`, `Content-Type`, status, trailer, chunking, SSE flush 동작 및 `Mcp-Session-Id`, `MCP-Protocol-Version`, `Last-Event-ID`를 포함한 MCP header를 보존합니다. 동일한 public URL에서 GET, POST, DELETE를 지원합니다. `/tools/list`나 `/tools/call` HTTP path는 만들지 않습니다. 이들은 JSON-RPC method이기 때문입니다.

## 데이터 소유권

- PostgreSQL은 route, rule, Admin session 및 audit event의 authoritative source입니다.
- session cookie에는 opaque random ID가 포함되며 그 cryptographic hash만 저장됩니다.
- 업스트림 secret plaintext는 API boundary와 outbound credential 구성 중에만 존재합니다. PostgreSQL에는 versioned AES-256-GCM ciphertext를 저장합니다.
- optimistic write는 `version` field를 사용하며 stale version은 409로 실패합니다.

## 명시적 비목표

- MCP OAuth Authorization Server 동작, discovery, dynamic registration, authorization 또는 token endpoint.
- response body 재작성 또는 MCP protocol 재구현.
- 임의 JavaScript, Lua, jq 또는 사용자가 제공한 executable expression.
- 로컬 production username/password 인증.
- bootstrap 단계의 Kubernetes, queue, Redis, multi-region high availability 또는 tool-level policy.
