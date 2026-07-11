# MCP Router OpenCode 병렬 개발 프롬프트

이 압축 파일은 `mcp-router` 프로젝트를 OpenCode의 여러 세션에서 병렬로 개발하기 위한 작업 지시 프롬프트 모음이다.

## 권장 실행 순서

1. `01_master_bootstrap.md`
2. bootstrap 결과를 기본 브랜치에 반영
3. 아래 작업을 별도 branch 또는 git worktree에서 병렬 실행
   - `02_session_a_router_core.md`
   - `03_session_b_admin_api.md`
   - `04_session_c_admin_web.md`
   - `05_session_d_local_lab.md`
4. 병렬 branch를 병합
5. `06_integration.md`
6. URL과 MCP Inspector 연결 방식은 `07_endpoint_examples.md` 참고

## 권장 브랜치

```text
bootstrap/contracts
feat/router-core
feat/admin-api
feat/admin-web
feat/local-lab
integration/mcp-router
```

## 기본 아키텍처

```text
MCP Inspector / OpenCode
        |
        | Authorization: Bearer <id_token>
        v
https://router.example.com/mcp/{slug}
        |
        | OIDC ID Token 검증
        | Route 조회
        | JSON-RPC request rewrite
        | 외부 Authorization 제거
        | 검증된 identity header 주입
        v
Remote MCP Streamable HTTP endpoint
```

## 중요한 인증 전제

초기 버전은 전체 MCP OAuth/OIDC Authorization Server를 구현하지 않는다.

외부 OIDC Provider에서 별도로 발급받은 `id_token`을 다음 형식으로 Router에 전달한다.

```http
Authorization: Bearer <id_token>
```

이는 MCP 표준 OAuth 전체 구현이 아니라 `OIDC ID Token Bearer Mode` 또는 `Pre-Authenticated MCP Mode`다.

향후 `access_token` 방식으로 교체할 수 있도록 Token Validator 인터페이스를 분리한다.

## 외부 MCP 주소 형식

Router 주소가 다음이라면:

```text
https://router.example.com
```

Admin에서 등록한 MCP slug가 `weather`일 때 클라이언트가 사용하는 주소는 다음이다.

```text
https://router.example.com/mcp/weather
```

Router 내부 매핑 예:

```text
/mcp/weather
→ http://weather-mcp:3000/mcp
```
