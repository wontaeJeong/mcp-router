# MCP Router Product Requirements Document

## 1. 문서 정보

- 제품명: `mcp-router`
- 문서명: MCP Router PRD
- 대상 릴리스: MVP
- 상태: 구현 및 최종 검증 기준
- Source of Truth: 본 문서는 제품 요구사항의 최상위 기준이다.

코드, 테스트, README, 설계 문서가 본 PRD와 충돌하면 원칙적으로 구현과 문서를 PRD에 맞춘다. PRD에 명백한 모순이 있는 경우 `docs/review/prd-issues.md`에 문제와 수정 제안을 기록하고, 구현 편의를 위해 요구사항을 임의로 완화하지 않는다.

현재 재검증 기록은 `docs/review/prd-revalidation-2026-07-15.md`에 있다. 이전 보고서는 당시 상태를 보존하며, 현재 보고서는 실행 증거가 없는 requirement를 PASS로 표시하지 않는다.

---

## 2. 제품 개요

`mcp-router`는 여러 Remote MCP 서버 앞에 배치되는 인증·라우팅·JSON-RPC 요청 변환 게이트웨이다.

MCP Client는 외부 OIDC Provider에서 발급받은 ID Token을 Router에 전달한다.

```http
Authorization: Bearer <id_token>
```

Router는 ID Token을 검증하고, URL의 MCP 이름에 해당하는 Remote MCP를 조회한 뒤 MCP Streamable HTTP 요청을 upstream으로 전달한다.

요청을 upstream MCP로 전달하기 직전에, 관리자가 Admin Web UI에서 설정한 Rewrite Rule을 사용하여 JSON-RPC body를 수정할 수 있어야 한다. Rewrite 값에는 검증된 ID Token의 claim을 사용할 수 있어야 한다.

MVP에서는 MCP 표준 OAuth Authorization Server 전체를 구현하지 않는다. 현재 인증 방식은 `OIDC ID Token Bearer Mode`로 정의한다.

---

## 3. 제품 목표

### 3.1 핵심 목표

1. 외부 OIDC ID Token을 안전하게 검증한다.
2. MCP 이름을 기준으로 요청을 Remote MCP에 라우팅한다.
3. MCP Streamable HTTP 요청과 응답을 투명하게 proxy한다.
4. 관리자가 upstream 전달 전 JSON-RPC body 전체를 수정할 수 있다.
5. 검증된 OIDC claim을 JSON-RPC 변환 값으로 사용할 수 있다.
6. Admin Web UI에서 Rewrite Rule을 쉽게 생성하고 Preview할 수 있다.
7. 로컬에서 PostgreSQL, Keycloak, Router, Admin UI, Mock MCP를 실행할 수 있다.
8. 공식 MCP Inspector로 실제 연결과 tool 호출을 검증할 수 있다.

### 3.2 사용자 성공 흐름

신규 개발자는 다음 흐름으로 로컬 환경을 실행하고 검증할 수 있어야 한다.

```bash
cp .env.example .env
make bootstrap
make dev
make seed
TOKEN="$(make -s token USER=dev-user)"
make inspector-cli-list
make inspector-cli-call
```

---

## 4. 주요 사용자

### 4.1 MCP Client 사용자

- MCP Inspector, OpenCode 또는 기타 MCP Client를 사용한다.
- Router endpoint에 ID Token을 전달한다.
- 실제 Remote MCP 주소를 직접 알 필요가 없다.

### 4.2 MCP Router 관리자

- Admin Web UI에 OIDC로 로그인한다.
- Remote MCP를 등록하고 수정한다.
- JSON-RPC Rewrite Rule을 생성하고 Preview한다.
- 어떤 OIDC claim이 upstream MCP에 전달되는지 확인한다.

### 4.3 Remote MCP 운영자

- Router를 통해 인증되고 변환된 MCP 요청을 수신한다.
- Router가 JSON-RPC body 또는 trusted header에 주입한 사용자 정보를 활용할 수 있다.

### 4.4 개발자

- Docker Compose 기반 로컬 환경을 실행한다.
- Keycloak과 Mock MCP를 이용해 통합 테스트를 수행한다.
- 공식 MCP Inspector로 MCP 호환성을 검증한다.

---

## 5. MVP 범위

### 5.1 포함 범위

- OIDC ID Token 검증
- MCP 이름 기반 Route 조회
- Streamable HTTP reverse proxy
- POST, GET, DELETE 전달
- MCP session header 전달
- JSON-RPC request body rewrite
- `set`, `delete`, `replace_body`
- 검증된 OIDC claim 기반 template
- Admin OIDC 로그인
- Admin 권한 검사
- MCP Route CRUD
- Rewrite Rule CRUD
- Rewrite Preview
- Claim Picker UI
- PostgreSQL persistence
- Keycloak local fixture
- Mock MCP
- Docker Compose local environment
- 공식 MCP Inspector 기반 호환성 검증
- Kustomize 기반 Kubernetes deployment package
- production-like 환경의 external PostgreSQL 및 External Secrets
- Argo CD 기반 선언적 배포와 migration PreSync
- immutable image digest 기반 promotion
- image scan, SBOM, provenance, Cosign signing 및 CI-only signature verification
- `/healthz`
- `/readyz`

### 5.2 제외 범위

- 자체 OAuth Authorization Server
- MCP OAuth 전체 구현
- Dynamic Client Registration
- Protected Resource Metadata
- refresh token 관리
- 사용자별 consent
- response body rewrite
- JavaScript, Lua, jq, CEL, Rego 기반 rewrite
- 임의 외부 HTTP lookup
- Redis
- message queue
- multi-tenant
- 애플리케이션 package가 운영하는 in-cluster PostgreSQL (일회성 e2e 검증 환경 제외)
- multi-region HA
- 고급 정책 엔진
- tool 단위 권한 시스템

---

## 6. 외부 Endpoint

### 6.1 MCP Data Plane

공개 MCP endpoint 형식은 다음으로 통일한다.

```text
/{mcp_name}/mcp
```

지원 method:

```text
POST   /{mcp_name}/mcp
GET    /{mcp_name}/mcp
DELETE /{mcp_name}/mcp
```

예:

```text
/mock/mcp
/weather/mcp
/github/mcp
/database/mcp
```

Router 내부 매핑 예:

```text
/mock/mcp
→ http://mock-mcp:3000/mcp
```

### 6.2 Admin API

```text
GET    /api/v1/me
POST   /api/v1/logout

GET    /api/v1/mcps
POST   /api/v1/mcps
GET    /api/v1/mcps/{id}
PUT    /api/v1/mcps/{id}
DELETE /api/v1/mcps/{id}

POST   /api/v1/mcps/{id}/connection-test

GET    /api/v1/mcps/{id}/rewrite-rules
POST   /api/v1/mcps/{id}/rewrite-rules
PUT    /api/v1/mcps/{id}/rewrite-rules/{rule_id}
DELETE /api/v1/mcps/{id}/rewrite-rules/{rule_id}

POST   /api/v1/mcps/{id}/rewrite-preview

GET    /api/v1/rewrite-context-schema
GET    /api/v1/audit-events
```

### 6.3 Admin Web 및 OIDC

```text
GET  /admin
GET  /admin/*
GET  /admin/login
GET  /admin/oidc/callback
POST /api/v1/logout
```

### 6.4 운영 Endpoint

```text
GET /healthz
GET /readyz
```

`/metrics`는 실제 사용 계획이 확정된 경우에만 포함한다.

---

## 7. MCP 이름 규칙

URL 식별자는 `mcp_name`으로 통일한다.

사용자 표시 이름은 `display_name`을 사용한다.

형식:

```regex
^[a-z][a-z0-9-]{0,62}$
```

예약어:

```text
admin
api
healthz
readyz
metrics
debug
static
assets
v1
.well-known
```

허용 예:

```text
mock
weather
github-enterprise
database-prod
```

금지 예:

```text
Weather
github/mcp
../../admin
admin
한글서버
```

---

## 8. MCP 요청 인증

### 8.1 인증 Header

```http
Authorization: Bearer <id_token>
```

### 8.2 필수 Token 검증

- signature
- issuer
- audience
- expiration
- not-before
- issued-at
- allowed algorithm
- subject
- JWKS key
- OIDC Discovery

검증 실패 시 upstream MCP를 호출하지 않는다.

```text
401 Unauthorized
```

### 8.3 금지 사항

다음 방식은 허용하지 않는다.

- payload decode만 수행하고 signature 미검증
- 검증 전 claim 사용
- ID Token 원문을 JSON-RPC body에 삽입
- ID Token 원문을 upstream MCP에 전달
- Authorization header를 upstream MCP에 전달

---

## 9. Admin 인증

Admin 로그인은 외부 OIDC Provider의 Authorization Code Flow를 사용한다.

필수 요구사항:

- Authorization Code
- PKCE S256
- state 검증
- nonce 검증
- callback URL exact match
- server-side session
- HttpOnly cookie
- SameSite=Lax
- production Secure cookie
- CSRF 방어
- 관리자 group 또는 role 검사
- logout

일반 사용자는 MCP 요청을 호출할 수 있어도 Admin 기능에는 접근할 수 없어야 한다.

---

## 10. OIDC Claim Rewrite Context

### 10.1 Rewrite Identity

검증된 ID Token에서 request-scoped context를 생성한다.

```go
type RewriteIdentity struct {
    Subject  string
    Issuer   string
    Audience []string
    LoginID  string
    Username string
    Email    string
    Groups   []string
    Roles    []string
    Claims   map[string]any
}
```

실제 구현 타입명은 달라도 되지만 다음 조건을 만족해야 한다.

- 원본 Token 문자열을 포함하지 않는다.
- 검증된 claim만 포함한다.
- 배열, object, 숫자, boolean 타입을 유지한다.
- request 범위를 벗어나 공유하지 않는다.

### 10.2 기본 지원 Claim

```text
sub
iss
aud
preferred_username
email
groups
roles
loginid
```

### 10.3 사용자 정의 Claim

허용된 사용자 정의 claim을 Rewrite 값으로 사용할 수 있어야 한다.

예:

```text
department
employee_id
organization.code
realm_access.roles
```

### 10.4 Claim Allowlist와 Denylist

권장 환경변수:

```text
OIDC_REWRITE_ALLOWED_CLAIMS
OIDC_REWRITE_DENIED_CLAIMS
```

기본 허용 예:

```text
sub,iss,aud,preferred_username,email,groups,roles,loginid
```

기본 deny 예:

```text
nonce
at_hash
c_hash
sid
jti
auth_time
session_state
acr
amr
```

규칙:

```text
deny가 allow보다 우선한다.
원본 Token은 항상 금지한다.
unknown claim은 기본적으로 금지한다.
```

### 10.5 Rewrite에 사용할 수 없는 값

- ID Token 원문
- Authorization header 원문
- refresh token
- client secret
- Admin session cookie
- 검증되지 않은 Token payload
- 전체 claim dump

---

## 11. JSON-RPC Rewrite

### 11.1 적용 시점

Rewrite는 upstream MCP로 전달하기 직전에 적용한다.

```text
ID Token 검증
→ Route 조회
→ Rewrite Rule 조회
→ JSON-RPC body 파싱
→ Rewrite 적용
→ 외부 Authorization 제거
→ upstream 전달
```

Preview에서만 적용되고 실제 Proxy에서 적용되지 않는 구현은 요구사항 미충족이다.

### 11.2 수정 가능 범위

Admin은 JSON-RPC body 전체를 수정할 수 있어야 한다.

지원 범위:

```text
/jsonrpc
/id
/method
/params
/params/name
/params/arguments
사용자 정의 최상위 필드
중첩 object
array element
root body
```

다음 제한은 두지 않는다.

```text
/jsonrpc 수정 금지
/id 수정 금지
/method 수정 금지
params-only rewrite
arguments-only rewrite
```

Rewrite Rule 자체는 Admin만 생성, 수정, 삭제할 수 있어야 한다.

### 11.3 Match 조건

MVP 최소 조건:

```text
모든 요청
JSON-RPC method
params.name
```

예:

```text
method = tools/call
params.name = get_weather
```

### 11.4 Operation

필수 operation:

```text
set
delete
replace_body
```

#### set

```json
{
  "op": "set",
  "path": "/params/arguments/loginid",
  "value": "${identity.loginid}"
}
```

#### delete

```json
{
  "op": "delete",
  "path": "/params/arguments/debug"
}
```

#### replace_body

```json
{
  "op": "replace_body",
  "value": {
    "jsonrpc": "2.0",
    "id": "${request.id}",
    "method": "tools/call",
    "params": {
      "name": "get_weather",
      "arguments": {
        "loginid": "${identity.loginid}",
        "groups": "${identity.groups}",
        "department": "${claims.department}"
      }
    }
  }
}
```

### 11.5 Template 문법

기본:

```text
${identity.sub}
${identity.issuer}
${identity.audience}
${identity.loginid}
${identity.username}
${identity.email}
${identity.groups}
${identity.roles}
```

사용자 정의:

```text
${claims.department}
${claims.employee_id}
${claims.organization.code}
${claims.realm_access.roles}
```

프로젝트 전체에서 하나의 template 문법만 사용한다.

### 11.6 JSON 타입 보존

Template 전체가 하나의 claim이면 원래 JSON 타입을 유지한다.

Rule:

```json
{
  "op": "set",
  "path": "/params/arguments/groups",
  "value": "${identity.groups}"
}
```

올바른 결과:

```json
{
  "groups": ["developers", "mcp-users"]
}
```

잘못된 결과:

```json
{
  "groups": "[\"developers\",\"mcp-users\"]"
}
```

숫자, boolean, object도 원래 타입을 유지한다.

Template이 문자열 일부로 사용되면 문자열 interpolation으로 처리한다.

```text
requested-by:${identity.loginid}
```

### 11.7 Claim 누락 처리

존재하지 않는 claim을 참조하면 Rewrite를 실패시키고 upstream 호출을 중단한다.

Admin Preview에는 상세 오류를 표시할 수 있다.

실제 MCP 응답에는 내부 claim 목록이나 민감 정보를 노출하지 않는 sanitized error를 반환한다.

### 11.8 Rule 실행 순서

```text
priority ASC
created_at ASC
id ASC
```

---

## 12. MCP Proxy 요구사항

Router는 MCP protocol을 재구현하지 않고 HTTP reverse proxy로 동작한다.

보존 항목:

- HTTP method
- query string
- Content-Type
- Accept
- status code
- response header
- trailer
- client cancellation
- upstream timeout
- streaming response
- SSE flush
- `Mcp-Session-Id`
- `MCP-Protocol-Version`
- `Last-Event-ID`

Request body는 JSON-RPC Rewrite가 필요한 POST 요청일 때만 읽는다.

GET과 DELETE는 body Rewrite를 수행하지 않는다.

---

## 13. Upstream Header 정책

외부 요청에서 다음 header를 제거한다.

```text
Authorization
X-MCP-Router-Subject
X-MCP-Router-LoginID
X-MCP-Router-Groups
X-MCP-Router-Issuer
X-MCP-Router-Request-ID
```

검증 후 Router가 다음 trusted header를 새로 생성할 수 있다.

```text
X-MCP-Router-Subject
X-MCP-Router-LoginID
X-MCP-Router-Groups
X-MCP-Router-Issuer
X-MCP-Router-Request-ID
```

원본 ID Token과 Authorization header는 upstream MCP에 전달하지 않는다.

---

## 14. Admin Web UI

### 14.1 Route 관리

관리자는 다음을 수행할 수 있어야 한다.

- MCP 목록 조회
- MCP 등록
- MCP 수정
- MCP 비활성화
- Connection Test
- 공개 endpoint 확인
- upstream URL 확인
- timeout 설정
- upstream auth 설정

### 14.2 Rewrite Rule 사용자 흐름

```text
MCP 선택
→ Rewrite Rule 생성
→ Match 조건 선택
→ Operation 선택
→ JSON Pointer 입력
→ Value Source 선택
→ OIDC Claim 선택
→ Preview
→ 저장
→ 실제 호출 테스트
```

### 14.3 Value Source

```text
Constant
OIDC Claim
Raw JSON
```

### 14.4 Claim Picker

관리자가 template 문법을 외우지 않아도 되어야 한다.

기본 목록:

- Subject
- Login ID
- Username
- Email
- Groups
- Roles
- Issuer
- Audience
- 허용된 사용자 정의 claim

표시 항목:

```text
사용자 친화적 이름
claim 경로
JSON 타입
설명
```

### 14.5 Rewrite Context Schema API

Frontend에 claim 목록을 하드코딩하지 않는다.

```text
GET /api/v1/rewrite-context-schema
```

응답 예:

```json
{
  "claims": [
    {
      "key": "identity.loginid",
      "label": "Login ID",
      "type": "string",
      "description": "Configured login ID claim"
    },
    {
      "key": "identity.groups",
      "label": "Groups",
      "type": "array",
      "description": "OIDC group membership"
    },
    {
      "key": "claims.department",
      "label": "Department",
      "type": "string",
      "description": "Allowed custom OIDC claim"
    }
  ]
}
```

deny된 claim은 응답에 포함하지 않는다.

### 14.6 Preview

입력:

- Sample Identity
- 원본 JSON-RPC body
- 현재 Rewrite Rule

출력:

- before
- after
- matched rules
- operation trace
- used claims
- warnings
- errors

Preview와 실제 Proxy는 동일한 Rewrite Engine과 Template Resolver를 사용해야 한다.

Frontend-only Preview는 허용하지 않는다.

### 14.7 UI Validation

입력 중 다음 오류를 표시한다.

- 잘못된 JSON Pointer
- claim 미선택
- 허용되지 않은 claim
- invalid JSON
- replace_body invalid JSON
- operation 순서 충돌
- 필수값 누락
- 중복 Rule 이름
- 잘못된 priority

### 14.8 Rule 목록

표시 항목:

- Rule 이름
- enabled
- priority
- match method
- match tool
- operation 수
- 사용 중인 claim
- updated time

---

## 15. Admin API 데이터 요구사항

### 15.1 MCP Route

```text
id
display_name
mcp_name
description
upstream_url
upstream_auth_mode
enabled
request_timeout_ms
version
created_at
updated_at
```

### 15.2 Rewrite Rule

```text
id
mcp_id
name
enabled
priority
match_method
match_name
operations
version
created_at
updated_at
```

### 15.3 Upstream Secret

지원 모드:

```text
none
static_bearer
static_headers
```

Secret은 API 응답이나 UI에 원문으로 다시 표시하지 않는다.

UI 상태:

```text
Secret configured
Secret not configured
Replace secret
Remove secret
```

---

## 16. Persistence

PostgreSQL을 사용한다.

최소 테이블:

```text
mcp_routes
rewrite_rules
admin_sessions
audit_events
```

Migration은 빈 DB에서 정상 실행되어야 한다.

Seed는 여러 번 실행해도 중복 데이터가 생기지 않아야 한다.

---

## 17. Audit

최소 저장 항목:

```text
actor
action
resource_type
resource_id
request_id
sanitized_detail
created_at
```

저장 금지:

- ID Token
- Authorization
- cookie
- session ID 원문
- upstream secret
- 전체 claim
- 전체 JSON-RPC arguments

---

## 18. SSRF 방어

MVP 필수:

- `http`, `https`만 허용
- URL userinfo 금지
- fragment 금지
- cloud metadata 주소 차단
- production에서 loopback/private/link-local 기본 차단
- local profile에서 private network 허용
- redirect 제한
- redirect 대상 재검증
- connection timeout
- response header timeout

Local 환경:

```text
ALLOW_PRIVATE_UPSTREAMS=true
```

Production에서 이 설정이 활성화되면 시작 실패 또는 강한 경고를 제공한다.

---

## 19. Local 개발 및 검증 환경

### 19.1 서비스

```text
postgres
keycloak
router
admin-web
mock-mcp
```

### 19.2 기본 주소

```text
Admin UI:        http://localhost:8080/admin
Mock MCP Router: http://localhost:8080/mock/mcp
Keycloak:        http://localhost:8180
Mock MCP direct: http://localhost:3000/mcp
Health:          http://localhost:8080/healthz
Readiness:       http://localhost:8080/readyz
```

### 19.3 표준 명령

```text
make bootstrap
make dev
make down
make clean
make clean-all
make logs
make status
make migrate
make seed
make token USER=dev-user
make inspector
make inspector-cli-list
make inspector-cli-call
make test
make test-integration
```

### 19.4 Seed

```text
mcp_name: mock
public endpoint: /mock/mcp
upstream: http://mock-mcp:3000/mcp
```

Rewrite Rule:

```text
method: tools/call
params.name: get_weather
```

Operations:

```text
/params/arguments/requester_loginid = ${identity.loginid}
/params/arguments/router_source = mcp-router
```

---

## 20. Mock MCP

### 20.1 Endpoint

```text
POST   /mcp
GET    /mcp
DELETE /mcp

GET /healthz
GET /readyz
```

### 20.2 Tool

#### get_weather

가짜 날씨 데이터를 반환한다.

#### echo_arguments

입력 arguments를 그대로 반환한다.

#### slow_weather

timeout과 cancellation을 검증한다.

### 20.3 Header 진단

다음 여부를 검증할 수 있어야 한다.

```text
authorization_present
trusted_identity_headers_present
```

원본 Authorization 값은 기록하거나 반환하지 않는다.

---

## 21. 공식 MCP Inspector 기반 호환성 검증

공식 MCP Inspector는 제품이 제공하는 기능이 아니라, MCP 서버를 테스트하고 디버깅하기 위한 외부 개발 도구다.

따라서 Router는 Inspector 전용 API나 기능을 구현하지 않는다. 대신 공식 MCP Inspector의 Streamable HTTP 연결을 통해 Router의 MCP 호환성을 검증할 수 있어야 한다.

공식 문서:

```text
https://modelcontextprotocol.io/docs/tools/inspector
```

### 21.1 검증 대상

- Router endpoint 연결
- Transport 선택 및 연결 성공
- initialize 및 capability negotiation
- tools 목록 조회
- tool 실행
- tool 입력 schema 확인
- tool 실행 결과 확인
- Authorization Bearer ID Token 전달
- OIDC claim 기반 JSON-RPC Rewrite 결과 확인
- MCP 오류 응답 확인
- MCP session header 전달
- streaming 응답 확인 가능한 범위

### 21.2 기본 연결 정보

```text
Transport: Streamable HTTP
URL: http://localhost:8080/mock/mcp
Header:
Authorization: Bearer <id_token>
```

### 21.3 Inspector 관련 MVP 범위

포함:

- 공식 MCP Inspector에서 Router 연결 가능
- `tools/list` 또는 Tools 탭에서 Tool 목록 확인
- `get_weather`, `echo_arguments` 실행
- Rewrite 결과 확인
- 오류 상황 확인
- 반복 가능한 CLI smoke script

제외:

- Inspector 자체 구현
- Inspector fork
- Inspector 전용 Router protocol
- Inspector에 종속된 제품 기능
- 별도 Inspector proxy service
- 과도한 Inspector automation framework

### 21.4 개발 편의 명령

```text
make inspector
make inspector-cli-list
make inspector-cli-call
```

이 명령은 로컬 검증을 위한 편의 기능이며 Router 제품 API의 일부가 아니다.

---

## 22. 오류 코드

```text
400 malformed request
401 token missing or invalid
403 authenticated but unauthorized
404 MCP 또는 Admin resource 없음
409 optimistic locking conflict
413 body too large
422 invalid route 또는 rewrite configuration
502 upstream 연결 또는 protocol 실패
503 route disabled 또는 service not ready
504 upstream timeout
```

내부 DB 오류나 Token 검증 상세를 MCP Client에 노출하지 않는다.

---

## 23. 비기능 요구사항

### 23.1 보안

- Token과 secret 로그 금지
- Authorization upstream 전달 금지
- 검증된 claim만 사용
- claim allowlist
- claim denylist
- Admin 권한 검사
- CSRF
- request body size 제한
- upstream timeout
- SSRF baseline
- graceful shutdown

### 23.2 사용성

- 신규 개발자가 README만 보고 실행 가능
- Admin UI에서 Template 문법 암기 불필요
- Preview와 실제 동작 일치
- 오류 메시지가 명확함
- Seed와 Bootstrap이 idempotent함

### 23.3 유지보수성

- 불필요한 plugin system 금지
- 임의 script engine 금지
- 사용하지 않는 abstraction 금지
- 구현체가 하나뿐인 interface 남용 금지
- 공용 용어 통일
- 문서와 코드 일치

---

## 24. Acceptance Criteria

### AC-01: 유효한 MCP 요청 인증

유효한 ID Token으로 `/mock/mcp`의 MCP 연결과 Tool 조회가 성공한다.

### AC-02: 잘못된 Token 차단

Token이 없거나 유효하지 않으면 401을 반환하고 upstream MCP를 호출하지 않는다.

### AC-03: MCP 이름 기반 라우팅

`/mock/mcp` 요청이 등록된 Mock MCP upstream으로 전달된다.

### AC-04: Streamable HTTP Proxy

POST, GET, DELETE와 MCP session 관련 header가 upstream으로 전달된다.

### AC-05: JSON-RPC 전체 수정

Admin은 `/jsonrpc`, `/id`, `/method`, `/params` 및 body 전체를 수정할 수 있다.

### AC-06: Rewrite Operation

`set`, `delete`, `replace_body`가 실제 upstream 전달 body에 적용된다.

### AC-07: OIDC Claim 활용

검증된 ID Token의 `loginid`, `groups`, 사용자 정의 허용 claim을 Rewrite 값으로 사용할 수 있다.

### AC-08: JSON 타입 보존

배열, 숫자, boolean, object claim이 문자열로 변환되지 않고 원래 JSON 타입으로 전달된다.

### AC-09: Claim Allowlist

허용된 claim만 Rewrite Context와 Admin UI에 노출된다.

### AC-10: 민감 Claim 차단

deny된 claim, ID Token 원문, Authorization 원문은 Rule에 사용할 수 없다.

### AC-11: Preview와 실제 결과 동일

Admin Preview 결과와 Mock MCP가 실제 수신한 JSON 구조가 동일하다.

### AC-12: Claim Picker

Admin은 Template 문법을 직접 입력하지 않고 UI에서 OIDC claim을 선택할 수 있다.

### AC-13: UI Validation

잘못된 JSON Pointer, claim, Raw JSON, replace_body 입력을 저장 전에 확인할 수 있다.

### AC-14: Admin 권한

관리자 group 또는 role이 있는 사용자만 Route와 Rewrite Rule을 관리할 수 있다.

### AC-15: 일반 사용자 차단

일반 사용자는 Admin UI와 Admin API에 접근할 수 없다.

### AC-16: Authorization 제거

외부 Authorization과 ID Token은 upstream MCP에 전달되지 않는다.

### AC-17: Mock MCP 검증

Mock MCP에서 Rewrite된 claim 값과 `authorization_present=false`를 확인할 수 있다.

### AC-18: 로컬 실행

깨끗한 로컬 환경에서 표준 Make 명령으로 전체 stack을 실행할 수 있다.

### AC-19: 공식 MCP Inspector 호환성

공식 MCP Inspector의 Streamable HTTP transport로 다음이 성공해야 한다.

1. `http://localhost:8080/mock/mcp` 연결
2. initialize 및 capability negotiation
3. Tool 목록 확인
4. `get_weather` 또는 `echo_arguments` 실행
5. Authorization Bearer ID Token 전달
6. OIDC claim 기반 JSON-RPC Rewrite 결과 확인
7. MCP 오류 응답 확인

Inspector 전용 Router 기능을 구현해서 이 조건을 우회해서는 안 된다.

### AC-20: Health와 Readiness

`/healthz`, `/readyz`가 각각 프로세스 생존 여부와 트래픽 수신 준비 여부를 올바르게 나타낸다.

### AC-21: Seed Idempotency

`make seed`를 여러 번 실행해도 중복 Route나 Rule이 생기지 않는다.

### AC-22: Secret Redaction

Upstream secret, Token, cookie가 API, UI, 로그, audit에 원문으로 노출되지 않는다.

### AC-23: SSRF Baseline

Production 기본 설정에서 private, loopback, metadata 주소를 upstream으로 사용할 수 없다.

### AC-24: 개발환경 사용성

README의 명령과 실제 실행 방법이 일치하고 실패 시 명확한 오류가 출력된다.

### AC-25: Kustomize 배포 계약

Kustomize base와 environment overlay가 동일한 application contract를 렌더링하며, production-like overlay는 external PostgreSQL과 External Secrets만 사용한다. 일회성 e2e overlay만 검증용 PostgreSQL과 Keycloak을 포함할 수 있다.

### AC-26: Argo CD 배포 계약

Argo CD Application은 environment overlay를 대상으로 migration PreSync 성공 후 workload를 배포하며, production credential은 External Secrets를 통해 제공한다.

### AC-27: 불변 이미지와 공급망 검증

배포 manifest는 mutable tag가 아닌 immutable image digest를 사용한다. Release pipeline은 image scan에서 허용되지 않은 취약점을 차단하고 SBOM과 provenance를 생성하며 Cosign으로 서명한다. Signature verification은 credential 노출을 방지하기 위해 CI-only signature verification으로 수행한다.

---

## 25. 검증 보고 기준

최종 검증 보고서는 Acceptance Criteria 단위로 작성한다.

```text
AC ID
상태: PASS / FAIL / PARTIAL / NOT TESTED
근거
실행한 테스트
수정 내용
남은 문제
```

PRD를 구현에 맞춰 임의로 완화하지 않는다.

명백한 모순이 발견되면 다음 문서에 기록한다.

```text
docs/review/prd-issues.md
```

---

## 26. MVP 완료 정의

다음을 모두 만족해야 MVP 완료로 판단한다.

- `/mock/mcp`에서 공식 MCP Inspector 연결 성공
- 유효한 ID Token으로 Tool 목록 조회 성공
- 잘못된 Token은 401
- JSON-RPC body 전체 수정 가능
- OIDC claim 기반 Rewrite 가능
- Claim Picker와 Preview 사용 가능
- Preview와 upstream body 일치
- Authorization upstream 미전달
- Admin OIDC 로그인 성공
- 일반 사용자 Admin 접근 차단
- Route와 Rewrite Rule 관리 가능
- `/healthz`, `/readyz` 정상
- Clean environment 재실행 가능
- README 명령이 실제로 동작
- Kustomize environment overlay가 external PostgreSQL 및 External Secrets 계약으로 렌더링됨
- Argo CD가 migration PreSync와 immutable image digest를 사용함
- image scan, SBOM, provenance, Cosign signing, CI-only signature verification 완료
- 필수 보안 경계 유지
- 과도한 오버엔지니어링 없이 이해 가능한 구조 유지
