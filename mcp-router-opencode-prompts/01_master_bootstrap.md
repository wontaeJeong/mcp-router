# MCP Router 프로젝트 부트스트랩 및 아키텍처 계약 작성

당신은 이 저장소의 Lead Backend/Platform Engineer다.

이번 세션의 목적은 전체 기능을 혼자 구현하는 것이 아니다. 여러 OpenCode 세션이 병렬로 작업할 수 있도록 저장소 구조, 아키텍처 계약, API 계약, DB 스키마, 공용 타입과 개발 규칙을 먼저 확정하라.

## 1. 프로젝트 목표

`mcp-router`는 여러 Remote MCP 서버 앞에 배치되는 인증·라우팅·JSON-RPC 변환 프록시다.

전체 MCP OAuth/OIDC Authorization Server를 구현하지 않는다.

사용자는 외부 OIDC Provider를 통해 별도로 로그인하여 `id_token`을 얻는다. MCP Client는 다음과 같이 Router에 토큰을 전달한다.

```http
Authorization: Bearer <id_token>
```

Router는 OIDC Discovery와 JWKS를 통해 토큰을 검증한 후, 등록된 Remote MCP 서버로 요청을 전달한다.

관리자는 Web Admin UI에서 다음 작업을 수행한다.

1. Remote MCP 등록, 수정, 활성화, 비활성화
2. 공개 Router 경로와 upstream MCP URL 연결
3. JSON-RPC request body rewrite rule 관리
4. 변환 전후 JSON 미리보기
5. 연결 테스트
6. 감사 로그 확인
7. OIDC 기반 Admin 로그인

## 2. 기본 기술 스택

Backend:

- Go
- `net/http`
- `chi`
- `httputil.ReverseProxy`
- `pgx`
- PostgreSQL
- `slog`

Admin Web:

- React
- TypeScript
- Vite
- React Router
- TanStack Query

Mock MCP:

- TypeScript
- 공식 `@modelcontextprotocol/sdk`
- Streamable HTTP

Local infrastructure:

- Docker Compose
- PostgreSQL
- Keycloak
- Router
- Admin Web
- Mock MCP

## 3. 중요한 설계 원칙

### 3.1 인증 모드

초기 인증 방식은 MCP 표준 OAuth 전체 구현이 아닌 custom pre-auth 방식이다.

```go
type TokenValidator interface {
    Validate(ctx context.Context, rawToken string) (*Identity, error)
}
```

초기 구현체:

```text
OIDCIDTokenValidator
```

향후 추가 가능:

```text
OAuthAccessTokenValidator
```

코드와 문서에서 현재 방식을 다음 중 하나로 표현한다.

```text
OIDC ID Token Bearer Mode
Pre-Authenticated MCP Mode
```

### 3.2 MCP 프로토콜 투명성

Router가 MCP 프로토콜을 재구현하지 않는다.

HTTP reverse proxy로 동작하며 다음 항목을 훼손하지 않는다.

- POST Streamable HTTP
- GET/DELETE 요청
- `Accept: application/json, text/event-stream`
- `Mcp-Session-Id`
- `MCP-Protocol-Version`
- `Last-Event-ID`
- SSE streaming
- HTTP 상태 코드
- Content-Type
- chunked response
- query string
- client cancellation

공개 주소:

```text
ANY /mcp/{slug}
```

예:

```text
https://router.example.com/mcp/weather
```

실제 upstream 매핑:

```text
/mcp/weather
→ http://weather-mcp:3000/mcp
```

### 3.3 외부 토큰 전달 금지

외부에서 받은 `Authorization`과 `id_token`을 upstream MCP에 전달하지 않는다.

외부 요청의 다음 헤더는 삭제한다.

```text
X-MCP-Router-Subject
X-MCP-Router-LoginID
X-MCP-Router-Groups
X-MCP-Router-Issuer
X-MCP-Router-Request-ID
```

검증 후 Router가 새로 주입한다.

```text
X-MCP-Router-Subject
X-MCP-Router-LoginID
X-MCP-Router-Groups
X-MCP-Router-Issuer
X-MCP-Router-Request-ID
```

### 3.4 JSON-RPC rewrite

임의 JavaScript, Lua, jq expression 실행 기능을 만들지 않는다.

초기 rewrite engine은 선언형 규칙만 지원한다.

조건:

- route
- JSON-RPC `method`
- `params.name`
- enabled
- priority

operation:

```text
set
delete
```

대상 경로는 JSON Pointer를 사용한다.

기본 허용 경로:

```text
/params
/params/*
/params/_meta
/params/arguments
/params/arguments/*
```

기본 보호 경로:

```text
/jsonrpc
/id
/method
```

허용 template:

```text
${identity.sub}
${identity.loginid}
${identity.issuer}
${identity.groups}
${request.id}
${request.route}
${request.request_id}
```

예:

```json
{
  "name": "inject-loginid",
  "priority": 100,
  "match": {
    "method": "tools/call",
    "name": "get_weather"
  },
  "operations": [
    {
      "op": "set",
      "path": "/params/arguments/requester_loginid",
      "value": "${identity.loginid}"
    },
    {
      "op": "set",
      "path": "/params/arguments/router_source",
      "value": "mcp-router"
    }
  ]
}
```

기본 body 크기 제한은 2 MiB다.

### 3.5 Admin 인증

Admin 로그인은 외부 OIDC Provider의 Authorization Code Flow를 사용한다.

요구사항:

- Authorization Code
- PKCE S256
- state 검증
- nonce 검증
- callback URL exact match
- server-side session
- Secure, HttpOnly, SameSite=Lax cookie
- CSRF 방어
- session rotation
- logout
- 관리자 role/group claim 검사

운영 환경에서 local ID/password 로그인을 만들지 않는다.

로컬 개발은 Keycloak test user를 사용한다.

### 3.6 ID Token 검증

- issuer exact match
- OIDC Discovery
- JWKS cache와 rotation
- signature
- 알고리즘 allowlist
- exp
- nbf
- iat
- 최대 token age
- aud allowlist
- azp 검증
- sub 필수
- configurable login ID claim
- configurable groups claim
- clock skew

token, cookie, session ID, Authorization을 로그에 기록하지 않는다.

이 프로젝트는 MCP OAuth discovery endpoint를 제공하지 않는다.

```text
/.well-known/oauth-protected-resource
/.well-known/oauth-authorization-server
/register
/authorize
/token
```

### 3.7 SSRF 방어

- http/https만 허용
- URL userinfo 금지
- fragment 금지
- redirect 제한
- redirect 대상 재검증
- DNS resolve 결과 검증
- dial 시점 IP 재검증
- cloud metadata 차단
- link-local/multicast/unspecified 차단
- production private/loopback 기본 차단
- domain/CIDR allowlist
- local profile에서 Docker private network 허용
- timeout과 connection pool 제한

### 3.8 Upstream 인증

Route별 upstream auth mode:

```text
none
static_bearer
static_headers
```

secret은 API 응답이나 UI에서 재표시하지 않는다.

PostgreSQL 저장 시 `MCP_ROUTER_SECRET_KEY`를 사용한 AES-GCM encryption을 적용한다.

## 4. 저장소 구조

```text
mcp-router/
├── apps/
│   ├── router/
│   │   ├── cmd/router/
│   │   ├── internal/
│   │   │   ├── authn/
│   │   │   ├── identity/
│   │   │   ├── routing/
│   │   │   ├── proxy/
│   │   │   ├── rewrite/
│   │   │   ├── admin/
│   │   │   ├── session/
│   │   │   ├── store/
│   │   │   ├── audit/
│   │   │   └── security/
│   │   └── migrations/
│   ├── admin-web/
│   └── mock-mcp/
├── contracts/
│   ├── openapi/
│   ├── schemas/
│   └── examples/
├── infra/
│   └── local/
│       ├── keycloak/
│       └── compose/
├── scripts/
├── docs/
├── Makefile
├── compose.yaml
├── .env.example
├── AGENTS.md
└── README.md
```

## 5. 데이터 모델

### mcp_routes

- id UUID
- slug unique
- display_name
- description
- upstream_url
- upstream_auth_mode
- encrypted_upstream_secret nullable
- enabled
- request_timeout_ms
- created_at
- updated_at
- version

### rewrite_rules

- id UUID
- route_id
- name
- enabled
- priority
- match_method nullable
- match_name nullable
- operations JSONB
- created_at
- updated_at
- version

### admin_sessions

- id
- subject
- login_id
- groups JSONB
- csrf_secret
- expires_at
- created_at
- last_seen_at

세션 ID 원문은 저장하지 말고 hash하여 저장한다.

### audit_events

- id
- actor_subject
- actor_login_id
- action
- resource_type
- resource_id
- request_id
- before_data JSONB
- after_data JSONB
- created_at

## 6. Admin API 계약

```text
GET    /api/admin/me
POST   /api/admin/logout

GET    /api/admin/routes
POST   /api/admin/routes
GET    /api/admin/routes/{id}
PUT    /api/admin/routes/{id}
DELETE /api/admin/routes/{id}

POST   /api/admin/routes/{id}/connection-test

GET    /api/admin/routes/{id}/rewrite-rules
POST   /api/admin/routes/{id}/rewrite-rules
PUT    /api/admin/routes/{id}/rewrite-rules/{ruleId}
DELETE /api/admin/routes/{id}/rewrite-rules/{ruleId}

POST   /api/admin/routes/{id}/rewrite-preview

GET    /api/admin/audit-events
```

## 7. 공개 endpoint

```text
ANY /mcp/{slug}
GET /healthz
GET /readyz

GET /admin/login
GET /admin/oidc/callback
POST /admin/logout
```

미등록 route는 404, 비활성 route는 503을 반환한다.

## 8. 병렬 작업 계약

```text
Session A:
apps/router/internal/authn
apps/router/internal/identity
apps/router/internal/proxy
apps/router/internal/rewrite
apps/router/internal/routing
apps/router/internal/security

Session B:
apps/router/internal/admin
apps/router/internal/session
apps/router/internal/store
apps/router/internal/audit
apps/router/migrations
contracts/openapi

Session C:
apps/admin-web

Session D:
apps/mock-mcp
infra/local
scripts
compose.yaml
Makefile의 local target

Integration Session:
apps/router/cmd/router
전체 wiring
cross-module integration tests
README 최종 정리
```

공용 타입을 먼저 정의한다.

```go
type Identity struct {
    Subject string
    LoginID string
    Issuer  string
    Groups  []string
    Claims  map[string]any
}

type Route struct {
    ID               string
    Slug             string
    DisplayName      string
    UpstreamURL      string
    UpstreamAuthMode string
    EncryptedSecret  []byte
    Enabled          bool
    RequestTimeout   time.Duration
    Version          int64
}

type RewriteRule struct {
    ID          string
    RouteID     string
    Name        string
    Enabled     bool
    Priority    int
    MatchMethod string
    MatchName   string
    Operations  []RewriteOperation
    Version     int64
}
```

## 9. 작성할 문서

```text
docs/architecture.md
docs/authentication.md
docs/rewrite-engine.md
docs/security-model.md
docs/local-development.md
docs/parallel-development.md
docs/decisions/0001-id-token-bearer-mode.md
docs/decisions/0002-transparent-mcp-proxy.md
docs/decisions/0003-declarative-rewrite-rules.md
```

## 10. 이번 세션 완료 조건

1. 저장소 구조 생성
2. Go module과 frontend/mock package 초기화
3. 공용 타입과 interface 정의
4. compile 가능한 최소 Router bootstrap
5. DB migration 초안
6. OpenAPI 초안
7. Docker Compose skeleton
8. 문서와 ADR 작성
9. AGENTS.md 작성
10. 병렬 file ownership 명시
11. 테스트 skeleton 작성
12. 변경사항 commit

아직 전체 기능을 구현하지 말라.

## 11. 품질 기준

- 기존 파일 먼저 읽기
- 운영 secret 하드코딩 금지
- `.env.example`만 commit
- token/secret 로그 금지
- `go test ./...`
- `go vet ./...`
- TypeScript typecheck
- migration up/down
- 공용 계약 변경 시 문서 갱신

마지막에 구현 내용, 미구현 내용, 병렬 세션 시작 방법을 요약하라.
