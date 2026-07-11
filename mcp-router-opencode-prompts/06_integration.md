# MCP Router 최종 통합·보안 검토·E2E 완성

작업 branch:

```text
integration/mcp-router
```

다음 branch가 병합되었다고 가정한다.

```text
feat/router-core
feat/admin-api
feat/admin-web
feat/local-lab
```

먼저 읽을 파일:

```text
AGENTS.md
docs/architecture.md
docs/integration-notes/router-core.md
docs/integration-notes/admin-api.md
docs/integration-notes/admin-web.md
docs/integration-notes/local-lab.md
contracts/openapi
```

## 1. Main Wiring

`apps/router/cmd/router`에서 연결:

- config loader
- structured logger
- PostgreSQL pool
- migration readiness
- OIDC ID token validator
- Admin OIDC client
- session store
- route repository
- rewrite repository
- audit repository
- authentication middleware
- route resolver
- rewrite engine
- upstream policy
- reverse proxy
- Admin API
- health/readiness
- graceful shutdown

## 2. MCP Request Pipeline

```text
request ID
→ security header normalization
→ route slug parsing
→ bearer extraction
→ ID token validation
→ route lookup
→ enabled check
→ upstream URL/SSRF validation
→ body size check
→ rewrite rule load
→ rewrite
→ external Authorization 제거
→ trusted identity header 생성
→ upstream credential 주입
→ reverse proxy
→ sanitized access log
```

Admin middleware와 MCP middleware는 분리한다.

Admin session cookie를 MCP 인증에 사용하지 않는다.

MCP bearer token을 Admin session으로 사용하지 않는다.

## 3. Config 검증

시작 시 검증:

- OIDC issuer
- audience
- PostgreSQL DSN
- encryption key
- Admin callback URL
- allowed Admin groups
- private upstream policy
- body size
- timeout
- cookie security

production 위험 설정:

```text
ALLOW_PRIVATE_UPSTREAMS=true
ADMIN_COOKIE_SECURE=false
OIDC_MAX_TOKEN_AGE 미설정
빈 audience allowlist
기본 개발 secret 사용
```

## 4. E2E

### 인증

- token 없음
- malformed bearer
- expired token
- wrong audience
- valid dev-user
- identity header spoofing

### MCP

- tools/list
- get_weather
- echo_arguments
- slow_weather timeout
- cancellation
- JSON response
- SSE streaming
- Mcp-Session-Id pass-through
- GET/DELETE pass-through

### Rewrite

- loginid injection
- constant injection
- delete
- priority ordering
- unmatched rule
- protected field rejection
- preview와 실제 결과 일치

### Admin

- dev-admin login
- dev-user 403
- Route CRUD
- connection test
- Rewrite Rule CRUD
- preview
- audit
- logout
- CSRF failure
- optimistic locking conflict

### 보안

- Authorization upstream 전달 금지
- secret API redaction
- log redaction
- audit redaction
- private IP 차단
- metadata IP 차단
- redirect SSRF 차단
- oversized body
- invalid JSON
- open redirect 없음
- callback state/nonce mismatch

## 5. MCP Inspector

다음 명령을 실제 통과시킨다.

```bash
make inspector-cli-list
make inspector-cli-call
```

README에 Inspector UI 절차를 작성한다.

MCP OAuth discovery endpoint를 임의로 추가하지 않는다. 현재 프로젝트는 manual bearer mode다.

## 6. Observability

허용 log field:

```text
request_id
route_slug
method
mcp_method
mcp_name
subject_hash
loginid_hash 또는 정책상 허용된 loginid
status
duration_ms
upstream_status
matched_rule_count
error_code
```

금지:

```text
Authorization
id_token
upstream bearer token
cookie
session ID
전체 JSON-RPC arguments
전체 claims
```

metric:

```text
mcp_router_requests_total
mcp_router_request_duration_seconds
mcp_router_auth_failures_total
mcp_router_upstream_errors_total
mcp_router_rewrite_matches_total
mcp_router_active_sse_streams
```

high-cardinality label 금지.

## 7. README 순서

1. 프로젝트 개요
2. MCP OAuth 전체 구현이 아니라는 설명
3. 아키텍처
4. 로컬 실행
5. Admin 로그인
6. MCP Route 등록
7. Rewrite Rule
8. ID token 획득
9. Inspector UI
10. Inspector CLI
11. OpenCode 연결 예시
12. 환경변수
13. 보안 모델
14. production 주의사항
15. 제한사항
16. 향후 access_token 전환

OpenCode 설정은 현재 설치된 OpenCode의 실제 지원 형식을 확인한 뒤 작성한다. 추측한 설정 키를 넣지 않는다.

## 8. Non-goals

- MCP Authorization Server
- OAuth token endpoint
- Dynamic Client Registration
- Protected Resource Metadata
- 사용자별 MCP consent
- refresh token 관리
- arbitrary script rewrite
- response body rewrite
- tool-level 정책 엔진
- Kubernetes/ArgoCD
- Redis
- queue
- multi-region HA

## 9. 품질 Gate

```bash
go test ./...
go test -race ./...
go vet ./...

npm run lint
npm run typecheck
npm run test
npm run build

docker compose config
make test-integration
make inspector-cli-list
make inspector-cli-call
```

실패 테스트를 skip하거나 숨기지 않는다.

## 10. 최종 보고

```text
구현 완료 기능
주요 설계 결정
MCP Inspector 검증 결과
보안 검증 결과
실행 명령
테스트 결과
알려진 제한사항
향후 access_token 전환 지점
변경 파일 목록
```

commit 단위:

```text
integrate router modules
wire admin and persistence
complete local environment
add end-to-end tests
harden security controls
finalize documentation
```
