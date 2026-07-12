# MCP Router

[English](README.md)

MCP Router는 원격 MCP 서버 앞에 배치하는 인증, 라우팅 및 선언적 JSON-RPC 요청 변환 프록시입니다.

## 인증 모드

첫 번째 릴리스는 **OIDC ID Token Bearer Mode**(또는 **Pre-Authenticated MCP Mode**)를 사용합니다. 클라이언트는 외부 OIDC Provider에서 `id_token`을 받아 다음과 같이 전송합니다.

```http
Authorization: Bearer <id_token>
```

Router는 OIDC Discovery와 JWKS로 이를 검증합니다. 이 프로젝트는 MCP OAuth discovery, authorization, registration 또는 token endpoint를 노출하지 않습니다.

## 저장소 상태

이 커밋은 아키텍처 부트스트랩입니다. 모듈 소유권, 공유 타입, Admin OpenAPI 초안, 초기 PostgreSQL 스키마, 로컬 Compose 토폴로지 및 컴파일 가능한 애플리케이션 셸을 확정합니다. 인증, 프록시, 재작성 실행, Admin 기능 및 완전한 로컬 랩은 병렬 기능 세션에서 의도적으로 구현합니다.

## 빠른 확인

```bash
cp .env.example .env
make bootstrap
make check
```

Router 부트스트랩만 실행하려면 다음을 사용합니다.

```bash
go run ./apps/router/cmd/router
curl http://localhost:8080/healthz
```

로컬 셸을 실행하려면 다음을 사용합니다.

```bash
make local
```

환경 및 마이그레이션 안내는 `docs/ko/local-development.md`를 참조하세요.

## 공개 엔드포인트 계약

```text
ANY /mcp/{slug}
GET /healthz
GET /readyz
GET /admin/login
GET /admin/oidc/callback
POST /admin/logout
```

`/mcp/{slug}`는 MCP 메서드 경로를 합성하지 않고 등록된 업스트림 URL에 직접 매핑됩니다. 누락된 경로는 404를 반환하고 비활성 경로는 503을 반환합니다.

## 검증된 identity 재작성

Administrator는 route별 선언적 요청 본문 재작성 rule을 구성할 수 있습니다. rule은 인바운드 bearer token을 전달하지 않고 검증된 identity field 또는 명시적으로 allowlist에 넣은 OIDC claim을 JSON-RPC 본문에 주입할 수 있습니다. Admin API는 `GET /api/admin/rewrite-context-schema`에서 안전한 template metadata를 노출합니다. 각 `entries` item은 `key`, `label`, `type`, `description`을 포함하며 claim value, token 또는 policy value는 포함하지 않습니다.

claim projection 설정과 template grammar는 `docs/ko/authentication.md`, rule 실행은 `docs/ko/architecture.md`, 검증된 local E2E 명령은 `docs/ko/local-development.md`를 참조하세요.

## 병렬 개발

이 부트스트랩 커밋에서 시작해 `docs/ko/parallel-development.md`를 따르세요. 네 기능 세션과 최종 통합 세션의 원본 프롬프트는 `mcp-router-opencode-prompts/`에 보존됩니다.

## 보안 기준선

- 인바운드 bearer token은 업스트림 MCP 서버에 절대 전달되지 않습니다.
- 신뢰된 identity header는 Router가 제거 후 재생성합니다.
- 업스트림 대상은 DNS 및 dial 시점의 SSRF 검사를 거칩니다.
- Admin secret은 write-only이며 저장 시 암호화됩니다.
- Admin 인증은 PKCE, state, nonce, 서버 측 세션, CSRF 보호 및 그룹 인가를 사용하는 Authorization Code를 사용합니다.
- 임의 JavaScript, Lua, jq 및 응답 재작성은 비목표입니다.

전체 신뢰 경계는 `docs/ko/security-model.md`를 참조하세요.
