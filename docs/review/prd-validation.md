# PRD 구현 적합성 검증 보고서

## 범위와 판정 기준

- 기준 문서: `PRD.md` (Source of Truth)
- 점검 시점: 현재 작업 트리의 미커밋 구현을 포함한 정적 코드·테스트·스크립트 검토
- 본 보고서는 구현을 수정하지 않는다. 실행이 필요한 근거가 없으면 `NOT TESTED` 또는 `PARTIAL`로 판정한다.
- 상태: `PASS`, `PARTIAL`, `FAIL`, `NOT TESTED`

## 요약

OIDC 검증, credential scrub, SSRF 방어, Admin OIDC/CSRF, 기본 Mock MCP는 상당 부분 구현되어 있다. 그러나 PRD의 공개 경로와 실제 경로가 전면 불일치하고, 전체 JSON-RPC rewrite/`replace_body`/claim schema picker/실제 Router E2E가 빠져 있으므로 MVP 완료 조건은 충족하지 못한다.

가장 우선순위가 높은 불일치:

1. PRD는 `/{mcp_name}/mcp` 및 `/api/v1/*`를 요구하지만 실제 Router는 `/mcp/{slug}` 및 `/api/admin/*`를 제공한다.
2. PRD가 요구하는 `/jsonrpc`, `/id`, `/method`, root body 수정 및 `replace_body`가 구현되지 않았다.
3. Claim picker가 API schema 기반이 아니라 하드코딩되어 있고, custom claim/roles/email/audience를 포괄하지 않는다.
4. Keycloak → Router → Mock MCP → Inspector의 실제 E2E 증거가 없다.

## Acceptance Criteria 판정

| AC | 상태 | 근거와 미충족 사유 |
| --- | --- | --- |
| AC-01 | FAIL | 요구 경로는 `/mock/mcp`이나 실제 mount는 `apps/router/cmd/router/application.go:83`의 `/mcp/{slug}`이다. 유효 token으로 요구 경로의 MCP 연결/tool list E2E가 없다. |
| AC-02 | PASS (단위) | `apps/router/internal/authn/middleware.go:25-36`이 invalid/missing bearer에서 401 후 downstream을 호출하지 않는다. 관련 middleware test가 있다. |
| AC-03 | FAIL | route lookup은 있으나 요구 `/mock/mcp` 계약이 아닌 `/mcp/mock` 계약이다. `apps/router/internal/routing/handler.go`, `application.go:83`. |
| AC-04 | PARTIAL | proxy unit test가 GET/POST/DELETE, query, session header, SSE/cancellation을 다룬다. 요구 public 경로를 통한 live MCP 증거는 없다. |
| AC-05 | FAIL | `apps/router/internal/rewrite/validate.go:57-65`가 `/jsonrpc`, `/id`, `/method`, root body를 거부한다. |
| AC-06 | PARTIAL | `set`/`delete`는 구현되어 있으나 `replace_body` operation은 `rule.go`/validation/engine/OpenAPI/UI에 없다. |
| AC-07 | PARTIAL | verified `loginid`, `groups`, custom allowlisted claim의 template projection은 있다. `apps/router/internal/authn/oidc.go:123-133`, `rewrite/template.go:150-180`. Router→Mock E2E와 Preview custom claim 입력은 없다. |
| AC-08 | PARTIAL | `UseNumber`, deep-copy, whole-template typed return 설계는 있다. custom object/boolean/number가 proxy upstream까지 보존되는 통합 증거는 없다. |
| AC-09 | PARTIAL | allow/deny projection은 구현됐으나 PRD의 schema endpoint와 UI 노출 통제가 없다. local profile의 allow-all 예외도 strict unknown-deny 원칙보다 넓다. |
| AC-10 | PARTIAL | raw token/Authorization은 template namespace에 없고 deny paths를 projection에서 제거한다. 단, local allow-all은 민감 custom claim 차단 원칙과 충돌 가능하다. |
| AC-11 | PARTIAL | preview와 proxy는 같은 engine을 호출한다. `apps/router/internal/admin/adapters.go`, `proxy/forwarder.go`. Preview identity가 custom claims/roles/email/audience를 표현하지 못하고 Mock 비교 E2E가 없다. |
| AC-12 | FAIL | `apps/admin-web/src/rule-operation.tsx:4-12`는 하드코딩 목록이며 schema API 기반 picker가 아니다. 필수 metadata와 custom claim이 없다. |
| AC-13 | PARTIAL | pointer와 일부 JSON parse 검증은 있다. claim 선택, allowlist, replace_body, duplicate rule, priority, ordering validation은 없다. |
| AC-14 | PASS (단위) | Admin OIDC Code+PKCE/state/nonce/group gate와 CSRF/session 테스트가 있다. `internal/admin/oidc.go`, `internal/session/request.go`. |
| AC-15 | PARTIAL | Admin API는 세션/CSRF로 보호된다. 단 `/admin/*` UI asset proxy는 인증 전에도 접근 가능하다. `apps/router/cmd/router/admin_ui.go:44-52`. |
| AC-16 | PASS (단위) | inbound Authorization 및 spoofed router headers는 middleware/proxy outbound boundary에서 제거한다. `internal/proxy/headers.go`. |
| AC-17 | PARTIAL | Mock은 boolean-only observation과 `echo_arguments`를 제공한다. 현재 `verify-local.sh`은 Router가 아닌 direct Mock에 header를 주입하므로 Router scrub/rewrite를 증명하지 않는다. |
| AC-18 | PARTIAL | Compose와 주요 Make target은 있으나 `clean-all`, `status`가 없고 clean-environment 기동 증거가 없다. |
| AC-19 | FAIL | Router Inspector URL도 `/mcp/mock`이며 PRD `/mock/mcp`와 다르다. `test-integration.sh`은 tools/list/get_weather 수준이고 initialize/schema/rewrite/error/session/stream assertion이 없다. |
| AC-20 | PASS (정적), NOT TESTED (실행) | `/healthz`는 liveness, `/readyz`는 DB ping 기반 readiness다. `application.go:79-80,127-135`. live DB failure proof는 없다. |
| AC-21 | PASS (정적), NOT TESTED (실행) | `scripts/seed.sql`의 route/rule upsert와 `verify-local.sh`의 two-run SQL assertion이 있다. 실제 실행 근거는 없다. |
| AC-22 | PARTIAL | write-only secret/AES-GCM/audit redaction unit evidence는 있다. API/UI/log/audit 전체 경로에서 token/cookie/secret 비노출 E2E는 없다. |
| AC-23 | PASS (단위) | `internal/security/policy.go`와 tests가 scheme/userinfo/fragment, metadata/private, redirect, DNS/dial-time 재검증 및 local profile을 다룬다. |
| AC-24 | FAIL | README와 `docs/local-development.md`가 현재 local stack, 경로, Keycloak fixture, 표준 명령과 일치하지 않는다. |

## 요구사항별 주요 불일치

### 공개 API와 경로

- PRD §6/§19/§21: `/{mcp_name}/mcp`, `/api/v1/*`, `/api/v1/rewrite-context-schema`
- 구현: `/mcp/{slug}`, `/api/admin/*`, schema endpoint 없음
- 영향: AC-01, AC-03, AC-12, AC-19가 직접 실패한다.

PRD가 source of truth이므로 구현을 PRD로 맞추거나, 제품 결정 후 PRD 자체를 명시적으로 개정해야 한다. 둘을 병행해 다른 이름을 유지하면 Admin Web, Inspector, README, seed, OpenAPI가 계속 분기된다.

### Rewrite 기능 축소

`apps/router/internal/rewrite/validate.go`는 params-only 제약과 immutable envelope protection을 유지한다. 이는 보안 hardening 의도는 이해되지만, PRD §11.2가 명시적으로 금지한 제한이다. 또한 operation 순서가 PRD의 `priority ASC, created_at ASC, id ASC`가 아니라 `priority ASC, id ASC`이다 (`rewrite/engine.go`, `store/rewrite_rule_store.go`).

### Preview와 UI의 계약 축소

Backend template resolver는 username/email/audience/roles/custom claims까지 처리하지만, Admin validation과 Web picker는 일부 fixed template만 허용하거나 표시한다. Preview input도 `sub/loginid/issuer/groups`로 제한되어 동일 engine 사용만으로 Preview/실제 parity를 보장할 수 없다.

### 로컬 및 Inspector 검증 부재

Compose/Keycloak/Mock/Inspector 기반은 존재하지만, `verify-local.sh`은 직접 Mock dependency만 확인하고 Router 경유 성공을 의도적으로 제외한다. `test-integration.sh`도 PRD의 전체 Inspector acceptance surface를 증명하지 않는다.

## 오버스펙 또는 의도와 다른 구현

| 항목 | 판정 | 이유 |
| --- | --- | --- |
| `/local-test/observation` | 범위 추가 | PRD Mock endpoint 목록에는 없다. local-only, one-shot, boolean-only safeguards는 적절하지만 문서화되지 않은 HTTP surface이며 direct Mock 검사에 쓰여 Router E2E의 대체물이 되면 안 된다. |
| request templates | 의도 이탈 가능 | UI fixed picker는 PRD 필수 claim을 빠뜨린 반면 `${request.id}`, `${request.route}`, `${request.request_id}`를 추가한다. 추가 지원 자체보다 필수 claim picker 누락이 문제다. |
| params-only/protected paths | 기능 축소 | 보안상 보수적이지만 PRD가 허용한 전체 JSON-RPC body authority와 충돌한다. |
| local allow-all claims | 보안 정책 확장 | local profile 제한은 있으나 PRD의 unknown-deny/allowlist 기본 원칙보다 넓다. 명시적 local-development 예외로 PRD에 문서화하거나 제거해야 한다. |

## 검증되지 않은 영역

- clean Docker Compose 기동, Keycloak realm import, token issue, migration/seed idempotency의 실제 실행
- valid/no/invalid/wrong-audience token의 Router live response와 upstream no-call assertion
- Preview JSON과 Mock이 실제 수신한 JSON의 structural equality
- Admin session/CSRF/non-admin denial의 실제 provider/browser flow
- token, cookie, secret, full claims, full arguments가 logs/audit/API/UI에 없는지의 end-to-end inspection
- official MCP Inspector의 initialize, capability negotiation, tool schema/call/error/session/stream Router 경유 검증

## 권장 정리 순서

1. PRD source-of-truth에 맞춰 public path/API version/data naming을 하나로 결정한다.
2. `replace_body`, all-body RFC 6901 mutation, rule ordering을 PRD대로 구현하거나 PRD 변경을 승인한다.
3. safe rewrite context schema API와 API-driven claim picker를 추가하고 hard-coded template lists를 제거한다.
4. Preview input/projection/validation을 production engine contract와 단일화한다.
5. Keycloak → Router → Mock → Inspector E2E를 만들어 AC-01~24를 실행 근거로 다시 판정한다.

## 변경하지 않은 것

이 감사는 현재 작업 트리의 Router/Admin/Mock/Compose 구현을 수정하거나 되돌리지 않았다. 본 파일만 PRD 적합성 검토 결과로 추가했다.
