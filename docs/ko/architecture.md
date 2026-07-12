# 아키텍처

## 목적

MCP Router는 Remote MCP endpoint의 control plane과 data plane입니다. data plane은 사전 발급된 OIDC ID token을 인증하고, `/{mcp_name}/mcp`를 해석하며, 선택적으로 JSON-RPC 요청 본문을 재작성하고, HTTP 교환을 투명하게 reverse proxy합니다. control plane은 PostgreSQL을 기반으로 하는 OIDC 인증 Admin API 및 Web UI를 제공합니다.

## 시스템 컨텍스트

```text
MCP client
  | Authorization: Bearer <id_token>
  v
Router /{mcp_name}/mcp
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
2. 저장된 업스트림 URL에 path suffix를 추가하지 않고 `/{mcp_name}/mcp`를 파싱합니다.
3. `authn.TokenValidator`로 bearer ID token을 추출하고 검증합니다.
4. route를 해석합니다. 누락된 route는 404를, 비활성 route는 503을 반환합니다.
5. 공유 `security.UpstreamPolicy`로 업스트림 URL을 파싱하고 검증합니다.
6. 적격 JSON 요청에서는 rule을 로드하고 기본 2 MiB 제한으로 `rewrite.Engine`을 호출합니다.
7. 인바운드 `Authorization`을 제거하고 신뢰된 identity/request header를 다시 생성합니다.
8. 인바운드 credential을 제거한 뒤 route 소유의 업스트림 credential을 주입합니다.
9. 응답을 버퍼링하지 않고 HTTP 교환을 `httputil.ReverseProxy`에 위임합니다.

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
