# Session A — Router 인증·라우팅·Proxy·Rewrite Engine

작업 branch:

```text
feat/router-core
```

소유 경로:

```text
apps/router/internal/authn
apps/router/internal/identity
apps/router/internal/routing
apps/router/internal/proxy
apps/router/internal/rewrite
apps/router/internal/security
```

먼저 루트의 `AGENTS.md`, `docs/architecture.md`, 공용 interface를 읽어라.

자신에게 배정되지 않은 디렉터리를 임의로 수정하지 않는다. 공용 계약 변경이 필요하면 `docs/integration-notes/router-core.md`에 기록한다.

## 목표

외부 MCP Client가 보낸 다음 토큰을 검증한다.

```http
Authorization: Bearer <id_token>
```

검증 후 `/mcp/{slug}` route를 선택하고, 필요한 JSON-RPC body rewrite를 적용한 뒤 upstream MCP로 투명하게 proxy한다.

## 인증 구현

환경 설정:

```text
OIDC_ISSUER
OIDC_ALLOWED_AUDIENCES
OIDC_ALLOWED_ALGORITHMS
OIDC_LOGIN_ID_CLAIM
OIDC_GROUPS_CLAIM
OIDC_CLOCK_SKEW
OIDC_MAX_TOKEN_AGE
```

검증 조건:

- exact issuer
- discovery
- JWKS cache
- key rotation
- signature
- algorithm allowlist
- exp
- nbf
- iat
- max token age
- aud allowlist
- optional azp
- required sub
- configurable login ID
- configurable groups

token과 전체 claim을 로그에 기록하지 않는다.

## Middleware

1. request ID 생성
2. 외부 `X-MCP-Router-*` 제거
3. bearer token 추출
4. token 검증
5. Identity를 context에 저장
6. 외부 Authorization 제거
7. trusted identity header는 proxy 직전에 생성

인증 실패:

```http
HTTP/1.1 401 Unauthorized
Content-Type: application/json
WWW-Authenticate: Bearer realm="mcp-router"
```

MCP OAuth discovery를 유발하는 `resource_metadata`는 넣지 않는다.

## Route 선택

공개 주소:

```text
/mcp/{slug}
```

예:

```text
/mcp/mock
→ http://mock-mcp:3000/mcp
```

upstream URL에 임의로 path를 추가하지 않는다.

- route 없음: 404
- disabled: 503
- invalid upstream: 502
- route별 timeout
- query string 보존

## SSRF 방어

production:

- public IP만 허용
- private/loopback/link-local/metadata 차단
- redirect 제한
- redirect 대상 재검증
- DNS resolve 결과 검증
- custom DialContext에서 실제 연결 IP 재검증
- userinfo/fragment 금지

local:

```text
ALLOW_PRIVATE_UPSTREAMS=true
```

일 때 Docker private network 허용.

cloud metadata는 local에서도 차단한다.

## Reverse Proxy

`httputil.ReverseProxy` 기반으로 구현한다.

보존 항목:

- method
- query
- request context
- content negotiation
- SSE streaming
- response status/header/trailer
- client disconnect
- `Mcp-Session-Id`
- `MCP-Protocol-Version`
- `Last-Event-ID`
- GET/POST/DELETE

외부 Authorization은 upstream에 전달하지 않는다.

upstream auth hook:

```text
none
static_bearer
static_headers
```

SSE response를 버퍼링하지 않는다.

## Rewrite Engine

POST + JSON body 요청만 검사한다.

조건:

```text
method exact match 또는 wildcard
params.name exact match 또는 wildcard
```

operation:

```text
set
delete
```

보호 경로:

```text
/jsonrpc
/id
/method
```

구현 항목:

- JSON Pointer parser
- missing parent 정책
- array index 정책
- type conflict
- deterministic priority ordering
- template expansion
- 허용 template 외 reject
- body size limit
- malformed JSON
- Content-Length 재계산
- request body 재사용 문제 방지

## Trusted Header

```text
X-MCP-Router-Subject
X-MCP-Router-LoginID
X-MCP-Router-Groups
X-MCP-Router-Issuer
X-MCP-Router-Request-ID
```

groups 직렬화에서 delimiter injection을 방지한다.

## 테스트

- valid token
- expired token
- wrong issuer/audience
- unknown kid 후 JWKS refresh
- alg confusion 방지
- spoofed identity header 제거
- Authorization upstream 전달 금지
- route 없음/비활성
- private IP 차단
- redirect SSRF 차단
- tools/call argument injection
- protected field 변경 거부
- malformed JSON
- body size 초과
- GET/DELETE pass-through
- SSE flush
- session header pass-through
- client cancellation
- upstream timeout

OIDC test는 `httptest.Server` 기반 fake discovery/JWKS를 사용한다.

## 완료 조건

```text
go test ./...
go test -race ./...
go vet ./...
```

`docs/integration-notes/router-core.md`를 작성하고 commit하라.
