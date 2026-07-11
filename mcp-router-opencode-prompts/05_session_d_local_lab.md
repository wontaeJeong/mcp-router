# Session D — Local Keycloak·Mock MCP·Compose·Inspector Test

작업 branch:

```text
feat/local-lab
```

소유 경로:

```text
apps/mock-mcp
infra/local
scripts
compose.yaml
Makefile
```

먼저 `AGENTS.md`, `docs/architecture.md`, 공용 계약을 읽어라.

## 목표

개발자가 한 번의 명령으로 PostgreSQL, Keycloak, Router, Admin UI, Mock MCP를 실행하고 MCP Inspector로 검증할 수 있게 한다.

## Mock MCP

공식 TypeScript MCP SDK를 사용한다.

Streamable HTTP endpoint:

```text
http://mock-mcp:3000/mcp
```

도구:

### get_weather

입력:

```json
{
  "city": "string",
  "unit": "celsius | fahrenheit",
  "requester_loginid": "optional string",
  "router_source": "optional string"
}
```

고정된 가짜 날씨를 반환하되 `requester_loginid`, `router_source`를 결과에 포함한다.

### echo_arguments

입력 arguments를 그대로 반환한다.

### slow_weather

지정된 지연 후 응답하여 timeout과 cancellation을 시험한다.

추가 endpoint:

```text
/healthz
/readyz
```

Authorization은 로그에서 마스킹한다.

## Keycloak

realm:

```text
mcp-router-local
```

client:

```text
mcp-router-admin
mcp-inspector-dev
```

`mcp-router-admin`:

- Authorization Code
- PKCE S256
- callback: `http://localhost:8080/admin/oidc/callback`

`mcp-inspector-dev`:

- public client
- local ID token 발급용
- local automation에서만 Direct Access Grant 허용 가능
- 운영 사용 금지 문서화

test users:

```text
dev-admin
dev-user
```

`dev-admin`은 `mcp-router-admins` group에 포함한다.

ID token claim:

```text
loginid
groups
preferred_username
```

## Docker Compose

서비스:

```text
postgres
keycloak
router
admin-web
mock-mcp
```

요구사항:

- healthcheck
- readiness dependency
- named volume
- local network
- restart behavior
- environment validation
- dev profile
- production-like image profile

기본 endpoint:

```text
Admin UI:       http://localhost:8080/admin
Router MCP:     http://localhost:8080/mcp/mock
Keycloak:       http://localhost:8180
Mock MCP direct:http://localhost:3000/mcp
```

seed route:

```text
slug: mock
upstream: http://mock-mcp:3000/mcp
```

seed rewrite:

```text
tools/call + get_weather
/params/arguments/requester_loginid = ${identity.loginid}
/params/arguments/router_source = mcp-router
```

## Makefile

```text
make bootstrap
make dev
make down
make clean
make logs
make migrate
make seed
make token
make inspector
make inspector-cli-list
make inspector-cli-call
make test
make test-integration
```

token 사용:

```bash
TOKEN="$(make -s token USER=dev-user)"
```

stdout에는 token만 출력하고 설명 로그는 stderr로 출력한다.

## MCP Inspector CLI

실제 설치 가능한 안정 버전을 확인하고 lock file에 pin한다.

예:

```bash
TOKEN="$(make -s token USER=dev-user)"

npx -y @modelcontextprotocol/inspector \
  --cli \
  http://localhost:8080/mcp/mock \
  --transport http \
  --header "Authorization: Bearer ${TOKEN}" \
  --method tools/list
```

도구 호출:

```bash
TOKEN="$(make -s token USER=dev-user)"

npx -y @modelcontextprotocol/inspector \
  --cli \
  http://localhost:8080/mcp/mock \
  --transport http \
  --header "Authorization: Bearer ${TOKEN}" \
  --method tools/call \
  --tool-name get_weather \
  --tool-arg city=Seoul \
  --tool-arg unit=celsius
```

Inspector UI 절차:

1. Inspector 실행
2. Transport: Streamable HTTP
3. URL: `http://localhost:8080/mcp/mock`
4. Header: `Authorization`
5. Value: `Bearer <make token 결과>`
6. Connect
7. tools/list
8. get_weather 호출
9. requester_loginid와 router_source 확인

## 자동화 테스트

- token 없음: 401
- 잘못된 token: 401
- valid dev-user: tools/list 성공
- get_weather 성공
- rewrite된 loginid 확인
- Authorization이 mock server에 전달되지 않음
- dev-admin Admin 로그인 성공
- dev-user Admin 접근 403
- timeout/cancellation
- Streamable HTTP/SSE proxy 확인

`docs/integration-notes/local-lab.md` 작성 후 commit하라.
