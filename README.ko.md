# MCP Router

[English](README.md)

MCP Router는 OIDC ID Token을 인증하고, 작은 선언형 JSON-RPC 요청 rewrite를
적용한 뒤 Remote MCP Streamable HTTP server로 투명하게 proxy한다. MCP OAuth
Authorization Server는 아니다.

## 5분 로컬 실행

```bash
cp .env.example .env
make bootstrap
make dev
TOKEN="$(make -s token USER=dev-user)"
make inspector-cli-list
make inspector-cli-call
```

`make bootstrap`는 `.env`가 없으면 생성한다. `make dev` 전에
`MCP_ROUTER_SECRET_KEY`에는 32 random byte의 base64 값을,
`ADMIN_OIDC_CLIENT_SECRET`에는 `infra/local/keycloak/README.md`에 문서화된
로컬 realm 값을 설정한다.

Endpoint:

- Admin UI: `http://localhost:8080/admin`
- Mock MCP Router: `http://localhost:8080/mock/mcp`
- Keycloak: `http://keycloak.localhost:8180`
- Health / readiness: `http://localhost:8080/healthz`, `http://localhost:8080/readyz`

MCP Inspector에서 Transport는 Streamable HTTP, URL은
`http://localhost:8080/mock/mcp`, header는 `Authorization: Bearer <id_token>`을
사용한다.

## MVP 계약

- MCP data plane: `GET`, `POST`, `DELETE` `/{mcp_name}/mcp`.
- Admin API: `/api/v1/*`; browser login endpoint는 `/admin/login`과
  `/admin/oidc/callback`이다.
- MCP name은 `^[a-z][a-z0-9-]{0,62}$`에 맞고 `admin`, `api`, `healthz` 같은
  infrastructure name을 사용할 수 없다.
- Seed된 `mock` route는 `get_weather`를 호출하며
  `requester_loginid=${identity.loginid}`, `router_source=mcp-router`를 주입한다.

## Admin

`dev-admin`으로 login하여 route와 rewrite rule을 관리한다. `dev-user`는 MCP
ID Token을 얻을 수 있지만 Admin 접근은 거부된다. Secret은 write-only이며 UI는
설정 여부만 표시한다.

## 명령

`make status`, `make logs`, `make down`, `make clean`으로 local stack을
관리한다. `make clean`은 PostgreSQL data를 유지하고 `make clean-all`만 DB
volume도 삭제한다. `make test`는 unit suite를, `make test-integration`은
local Router Inspector smoke flow를 실행한다.

## 보안 경계

Router는 OIDC/JWKS로 ID Token issuer, signature, expiry, audience를 검증한다.
Forward 전에 inbound `Authorization` 및 모든 inbound `X-MCP-Router-*` header를
제거하고 신뢰할 수 있는 replacement만 만든다. Route secret은 AES-256-GCM으로
at-rest encryption되고 rewrite는 `/params` 아래에서 `set`, `delete`만 사용할 수
있으며 connection test를 포함한 모든 upstream HTTP는 공유 SSRF policy를 사용한다.
local-only private upstream access를 production에서 활성화하면 안 된다.

의도적으로 미룬 기능은 `docs/future/post-mvp.md`를 참고한다.
