# MVP 통합 진단

이 문서는 최종 통합 변경 전에 확인한 저장소 상태를 기록한다. 계획된 기능이
아니라 체크인된 구현과 local-lab 인계 문서를 기준으로 한다.

| 영역 | 현재 구현 | 현재 동작 여부 | 문제점 | MVP 필요 여부 | 조치 |
|---|---|---:|---|---|---|
| MCP 데이터 플레인 URL | Router가 `/mcp/{slug}`를 마운트함 | 아니오 | 필수 공개 계약 `/{mcp_name}/mcp`와 다르고 모든 로컬 Inspector 명령이 이전 경로를 사용함 | 필수 | FIX |
| Admin API URL | Admin handler와 Web client가 `/api/admin/*`를 사용함 | 아니오 | 안정적인 `/api/v1/*` 계약과 다름 | 필수 | FIX |
| Route 식별자 | 저장소와 API가 `slug`를 사용함 | 부분 | 예약 이름 검증이 없고 요청된 `mcp_name`과 용어가 다름 | 필수 | FIX |
| OIDC ID Token 검증 | OIDC discovery, JWKS, issuer, audience, signature, time 검증이 Router에 조합됨 | 로컬에서 아직 검증 안 됨 | 로컬 Keycloak hostname/profile 수정은 존재하지만 깨끗한 스택 검증이 필요함 | 필수 | KEEP |
| Proxy 경계 | `httputil.ReverseProxy` forwarder가 credential을 제거하고 JSON POST를 rewrite함 | 로컬에서 아직 검증 안 됨 | 통합 테스트와 명령이 이전 URL을 가리키며 GET/DELETE/SSE를 최종 route로 실행해야 함 | 필수 | FIX |
| Rewrite engine | method/name 매칭, 보호 경로, 결정적 `set`/`delete` rule이 있음 | 부분 | 문서가 이전 request template alias를 사용하고 required created-at tie-breaker가 문서화되지 않음 | 필수 | FIX |
| SSRF 정책 | 공유 policy가 proxy, OIDC, Admin connection test에서 사용됨 | 부분 | production/local profile 구분은 일반화가 아니라 E2E 검증이 필요함 | 필수 | KEEP |
| Admin OIDC와 session | Authorization Code + PKCE, state, nonce, group check, session, CSRF가 구현됨 | 로컬에서 아직 검증 안 됨 | endpoint 전환 후 same-origin Admin UI로 login을 검사해야 함 | 필수 | FIX |
| Secret 처리와 audit | write-only encrypted route secret과 redacted audit 저장이 있음 | unit test 있음 | API 이름과 문서가 오래되었지만 이 보안 경계를 제거할 근거는 없음 | 필수 | KEEP |
| PostgreSQL migration과 seed | idempotent migration 하나와 mock route/rule seed가 있음 | 로컬에서 아직 검증 안 됨 | 현재 `make dev`는 migration/seed를 수행하지 않음 | 필수 | FIX |
| Local Compose topology | PostgreSQL, Keycloak, Mock MCP, Router, Admin Web이 설정됨 | 부분 | `make dev`가 log에 attach하고 wait/migrate/seed/최종 endpoint 출력을 하지 않음. Router가 same-origin으로 제공할 Admin도 8081에 별도 노출됨 | 필수 | FIX |
| Local 명령 | bootstrap, migration, seed, token, Inspector script가 있음 | 아니오 | `status`, `clean-all`이 없고 Inspector 기본값이 mock service이며 Router CLI는 이전 경로와 guard를 사용함 | 필수 | FIX |
| Mock MCP | Streamable HTTP server가 rewrite requester field와 authorization 존재 여부를 기록함 | 로컬에서 아직 검증 안 됨 | 직접 호출뿐 아니라 Router를 경유해 관찰 결과를 확인해야 함 | 필수 | FIX |
| Admin Web | React UI가 route/rule/audit 화면을 제공함 | 로컬에서 아직 검증 안 됨 | 이전 `/api/admin` endpoint 이름에 결합됨 | 필수 | FIX |
| Metrics | 전용 metrics backend가 없음 | 해당 없음 | `/metrics`는 구현될 때까지 MVP dependency가 아니며 문서화하지 않음 | 불필수 | DEFER |
| Advanced policy와 OAuth | OAuth server, arbitrary expression, response rewrite, Redis, queue가 구현되지 않음 | 예 | 의도적으로 MVP 밖에 두어야 함 | 불필수 | DEFER |
| README와 local 문서 | 문서가 여전히 bootstrap과 이전 URL을 설명함 | 아니오 | 신규 개발자가 요청된 5분 흐름을 정확히 수행할 수 없음 | 필수 | FIX |

## 통합 결정

1. URL-safe 고유 route 식별자에는 `mcp_name`, 사용자 표시 텍스트에는
   `display_name`을 사용한다. 파괴적 migration이 필요한 경우가 아니면 기존
   DB column 이름은 내부 구현 세부사항으로만 유지한다.
2. GET, POST, DELETE에 대해 `/{mcp_name}/mcp` 데이터 플레인 경로 하나만
   제공한다. 아직 출시되지 않은 호환 경로는 유지하지 않는다.
3. Admin API prefix는 `/api/v1` 하나만 제공한다. OIDC browser endpoint는
   `/admin/login`, `/admin/oidc/callback`에 두고 Admin UI는 `/admin`에서
   제공한다.
4. 검증된 결함이 없으면 기존 concrete storage와 security 구현을 유지한다.
   확인된 위험은 library 교체가 아니라 contract wiring과 local usability다.
5. 로컬 Keycloak password, client secret, 발급 token은 일회성 개발 fixture로
   취급한다. command output, 문서, log, audit에 기록하지 않는다.
