# Session B — Admin API·OIDC Login·DB·Audit

작업 branch:

```text
feat/admin-api
```

소유 경로:

```text
apps/router/internal/admin
apps/router/internal/session
apps/router/internal/store
apps/router/internal/audit
apps/router/migrations
contracts/openapi
```

먼저 루트의 `AGENTS.md`, `docs/architecture.md`, 공용 interface를 읽어라.

Router proxy core는 수정하지 않는다.

## 목표

Admin OIDC 로그인, server-side session, Route CRUD, Rewrite Rule CRUD, connection test, rewrite preview, audit API와 PostgreSQL persistence를 구현한다.

## PostgreSQL Store

구현 repository:

```go
RouteRepository
RewriteRuleRepository
SessionRepository
AuditRepository
```

요구사항:

- pgx
- context
- transaction
- optimistic locking
- UUID
- migration up/down
- pagination
- deterministic ordering
- unique slug
- soft disable
- connection pool healthcheck

secret encryption:

- AES-256-GCM
- random nonce
- versioned ciphertext
- `MCP_ROUTER_SECRET_KEY`
- key 길이 검증
- API secret 비노출
- secret 변경 없이 route update 가능

## Admin OIDC 로그인

Authorization Code + PKCE S256.

```text
GET  /admin/login
GET  /admin/oidc/callback
POST /api/admin/logout
GET  /api/admin/me
```

검증:

- state
- nonce
- issuer
- signature
- audience
- exp
- PKCE
- callback exact match

환경:

```text
ADMIN_OIDC_ISSUER
ADMIN_OIDC_CLIENT_ID
ADMIN_OIDC_CLIENT_SECRET
ADMIN_OIDC_REDIRECT_URL
ADMIN_ALLOWED_GROUPS
ADMIN_GROUPS_CLAIM
ADMIN_LOGIN_ID_CLAIM
```

관리자 group이 없으면 403.

## Session

PostgreSQL server-side session.

운영 cookie:

```text
__Host-mcp-router-admin
```

속성:

- Secure
- HttpOnly
- SameSite=Lax
- Path=/
- Domain 미설정

로컬 HTTP에서는 local cookie name과 Secure=false를 명시적으로 사용한다.

- session ID hash 저장
- rotation
- idle expiry
- absolute expiry
- logout
- cleanup
- last seen update throttling

## CSRF

상태 변경 API는 CSRF 검증을 요구한다.

다음 중 검증된 방식 사용:

- synchronizer token
- signed double-submit cookie

Origin/Referer도 보조 검증한다.

## Route API

```text
GET    /api/admin/routes
POST   /api/admin/routes
GET    /api/admin/routes/{id}
PUT    /api/admin/routes/{id}
DELETE /api/admin/routes/{id}
POST   /api/admin/routes/{id}/connection-test
```

검증:

- slug
- display name
- upstream URL
- auth mode
- timeout range
- version
- duplicate slug
- secret handling

connection test 결과:

- URL/DNS 정책 통과 여부
- TCP/TLS 연결 여부
- HTTP response 여부
- latency
- status code
- content type
- sanitized error

unrestricted HTTP client를 사용하지 말고 Router core의 `UpstreamPolicy` 또는 adapter interface를 사용한다.

## Rewrite Rule API

```text
GET    /api/admin/routes/{id}/rewrite-rules
POST   /api/admin/routes/{id}/rewrite-rules
PUT    /api/admin/routes/{id}/rewrite-rules/{ruleId}
DELETE /api/admin/routes/{id}/rewrite-rules/{ruleId}
POST   /api/admin/routes/{id}/rewrite-preview
```

검증:

- operation schema
- JSON Pointer
- 보호 경로
- 허용 template
- priority
- method/name matcher

preview 입력 예:

```json
{
  "identity": {
    "sub": "preview-user",
    "loginid": "preview.loginid",
    "issuer": "preview",
    "groups": ["users"]
  },
  "body": {
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "get_weather",
      "arguments": {
        "city": "Seoul"
      }
    }
  }
}
```

응답:

```json
{
  "matchedRules": [],
  "before": {},
  "after": {},
  "operations": [],
  "warnings": []
}
```

## Audit

action:

```text
admin.login
admin.logout
route.create
route.update
route.disable
route.connection_test
rewrite_rule.create
rewrite_rule.update
rewrite_rule.delete
rewrite.preview
```

token, cookie, secret, Authorization은 저장하지 않는다.

## 테스트

- migration
- route CRUD
- optimistic lock conflict
- duplicate slug
- secret encryption
- API redaction
- OIDC state/nonce mismatch
- non-admin group 403
- session expiry/rotation
- CSRF failure
- rewrite validation
- protected path rejection
- audit redaction
- pagination

`docs/integration-notes/admin-api.md` 작성 후 commit하라.
