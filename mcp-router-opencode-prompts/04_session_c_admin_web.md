# Session C — Admin Web UI

작업 branch:

```text
feat/admin-web
```

소유 경로:

```text
apps/admin-web
```

먼저 `AGENTS.md`, `contracts/openapi`, `docs/architecture.md`를 읽어라.

Backend API가 미완성이면 mock adapter를 사용하되 최종 DTO는 OpenAPI 계약을 따른다.

## 화면

### 로그인

- OIDC 로그인 버튼
- 401이면 로그인 화면
- 403이면 관리자 권한 없음
- logout

### Dashboard

- 전체 Route 수
- enabled/disabled 수
- 최근 audit event
- 최근 connection test

### MCP Route 목록

표시:

- name
- slug
- public endpoint
- upstream URL
- auth mode
- status
- timeout
- updated time
- actions

지원:

- 검색
- enabled filter
- pagination
- create/edit/disable
- connection test

public endpoint 예:

```text
https://router.example.com/mcp/weather
```

### Route 편집

입력:

- display name
- slug
- description
- upstream URL
- upstream auth mode
- bearer token 또는 static headers
- timeout
- enabled

secret은 기존 값을 다시 표시하지 않는다.

표현 상태:

```text
Secret configured
Secret not configured
Replace secret
Remove secret
```

### Rewrite Rule 목록

- priority
- name
- enabled
- method
- params.name
- operation count

### Rewrite Rule Builder

- name
- priority
- method matcher
- params.name matcher
- operations

operation:

```text
set
delete
```

입력:

- JSON Pointer path
- value type
- constant/template

허용 template을 선택 목록으로 제공한다.

임의 script editor를 만들지 않는다.

### Rewrite Preview

좌측:

- identity sample
- original JSON

우측:

- transformed JSON
- matched rules
- operation trace
- warnings

### Audit Logs

- timestamp
- actor
- action
- resource
- request ID
- detail drawer
- pagination/filter

secret field를 UI에 표시하지 않는다.

## 기술 요구사항

- React
- TypeScript strict
- Vite
- React Router
- TanStack Query
- typed API client
- loading/error/empty state
- accessible labels
- keyboard navigation
- responsive layout
- error boundary
- token localStorage 금지
- HttpOnly session cookie
- credentials 포함
- mutation에 CSRF header

## 개발 모드

```text
VITE_API_BASE_URL
VITE_USE_MOCK_API
```

Mock API가 production bundle에서 활성화되지 않게 한다.

## 테스트

- login redirect
- unauthorized/forbidden handling
- route list
- create/edit validation
- secret replacement UX
- rule builder
- invalid JSON Pointer
- preview diff
- optimistic lock conflict
- audit list
- CSRF header
- localStorage token 없음

## 완료 조건

```text
npm run typecheck
npm run lint
npm run test
npm run build
```

`docs/integration-notes/admin-web.md` 작성 후 commit하라.
